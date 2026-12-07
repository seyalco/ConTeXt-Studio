package build

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

// LiveStatus describes an in-flight compilation or compiler provisioning job.
type LiveStatus struct {
	Running   bool   `json:"running"`
	Kind      string `json:"kind,omitempty"`
	StartedAt string `json:"started_at,omitempty"`
	ElapsedMs int64  `json:"elapsed_ms,omitempty"`
	Log       string `json:"log,omitempty"`
}

// Compiler shares one compiler configuration across projects in the root.
// CONTEXT_STUDIO_IMAGE / CONTEXT_LAB_IMAGE retains the isolated Podman mode.
type Compiler struct {
	mu        sync.RWMutex
	gate      chan struct{}
	configDir string
	root      string
	image     string
	configErr error

	liveMu    sync.RWMutex
	running   bool
	liveKind  string
	startedAt time.Time
	liveLog   string
	cancelFn  context.CancelFunc
}

const (
	compilerConfigFile       = ".context-studio-compiler.json"
	legacyCompilerConfigFile = ".context-lab-compiler.json"
)

func NewCompiler(configDir, image string) *Compiler {
	c := &Compiler{configDir: configDir, image: image, gate: make(chan struct{}, 1)}
	data, err := os.ReadFile(filepath.Join(configDir, compilerConfigFile))
	if errors.Is(err, os.ErrNotExist) {
		data, err = os.ReadFile(filepath.Join(configDir, legacyCompilerConfigFile))
	}
	if err == nil {
		var v struct {
			Root string `json:"root"`
		}
		if err = json.Unmarshal(data, &v); err != nil {
			c.configErr = errors.New("compiler configuration is unreadable; save the LMTX folder again")
		} else {
			c.root = v.Root
		}
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) && c.configErr == nil {
		c.configErr = err
	}
	return c
}

func (c *Compiler) chosenRoot() string {
	c.mu.RLock()
	root := c.root
	c.mu.RUnlock()
	if root != "" {
		return root
	}
	for _, key := range []string{"CONTEXT_STUDIO_CONTEXT_ROOT", "CONTEXT_LAB_CONTEXT_ROOT", "CONTEXT_ROOT"} {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	if path, err := exec.LookPath("context"); err == nil {
		if path, err = filepath.Abs(path); err == nil {
			candidate := filepath.Clean(filepath.Join(filepath.Dir(path), "../../.."))
			if _, _, err = contextBinary(candidate); err == nil {
				return candidate
			}
		}
	}
	if managed := DefaultLMTXDir(); managed != "" {
		if _, _, err := contextBinary(managed); err == nil {
			return managed
		}
	}
	if home, err := os.UserHomeDir(); err == nil {
		legacyHome := filepath.Join(home, "context")
		if _, _, err := contextBinary(legacyHome); err == nil {
			return legacyHome
		}
		if managed := DefaultLMTXDir(); managed != "" {
			return managed
		}
		return legacyHome
	}
	return ""
}

func (c *Compiler) Configure(root string) error {
	root = strings.TrimSpace(root)
	real, _, err := contextBinary(root)
	if err != nil {
		return err
	}
	if c.image != "" {
		return errors.New("container image mode is active; unset CONTEXT_STUDIO_IMAGE / CONTEXT_LAB_IMAGE and restart to use local LMTX")
	}
	data, err := json.Marshal(struct {
		Root string `json:"root"`
	}{real})
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if err = os.MkdirAll(c.configDir, 0700); err != nil {
		return err
	}
	if err = workspace.AtomicWrite(c.configDir, compilerConfigFile, data); err != nil {
		return err
	}
	c.root = real
	c.configErr = nil
	return nil
}

func (c *Compiler) useDirectMode() bool {
	for _, key := range []string{"CONTEXT_STUDIO_RUNNER", "CONTEXT_LAB_RUNNER"} {
		v := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
		if v == "bwrap" || v == "bubblewrap" {
			return false
		}
		if v == "direct" || v == "direct-lmtx" {
			return true
		}
	}
	return isContainerRuntime()
}

func (c *Compiler) Check(ctx context.Context) Readiness {
	if c.image != "" {
		s := (Podman{Image: c.image}).Check(ctx)
		s.Backend = "podman"
		return s
	}
	c.mu.RLock()
	err := c.configErr
	c.mu.RUnlock()
	if err != nil {
		backend := "bubblewrap"
		if c.useDirectMode() {
			backend = "direct-lmtx"
		}
		return Readiness{Backend: backend, Configurable: true, Message: err.Error()}
	}
	if c.useDirectMode() {
		return (Direct{Root: c.chosenRoot()}).Check(ctx)
	}
	return (Bubblewrap{Root: c.chosenRoot()}).Check(ctx)
}

func (c *Compiler) beginLive(parent context.Context, kind string) (context.Context, func()) {
	ctx, cancel := context.WithCancel(parent)
	now := time.Now().UTC()
	c.liveMu.Lock()
	c.running = true
	c.liveKind = kind
	c.startedAt = now
	c.liveLog = ""
	c.cancelFn = cancel
	c.liveMu.Unlock()
	return ctx, func() {
		cancel()
		c.liveMu.Lock()
		c.running = false
		c.cancelFn = nil
		c.liveMu.Unlock()
	}
}

func (c *Compiler) setLiveLog(log string) {
	c.liveMu.Lock()
	c.liveLog = log
	c.liveMu.Unlock()
}

func (c *Compiler) appendLiveLog(chunk string) {
	c.liveMu.Lock()
	combined := c.liveLog + chunk
	if len(combined) > 65536 {
		combined = combined[len(combined)-65536:]
	}
	c.liveLog = combined
	c.liveMu.Unlock()
}

// LiveStatus returns the live progress and streaming log of any active build.
func (c *Compiler) LiveStatus() LiveStatus {
	c.liveMu.RLock()
	defer c.liveMu.RUnlock()
	if !c.running {
		return LiveStatus{Running: false, Log: c.liveLog, Kind: c.liveKind}
	}
	return LiveStatus{
		Running:   true,
		Kind:      c.liveKind,
		StartedAt: c.startedAt.Format(time.RFC3339),
		ElapsedMs: time.Since(c.startedAt).Milliseconds(),
		Log:       c.liveLog,
	}
}

// Cancel aborts an active build or compiler provisioning job.
func (c *Compiler) Cancel() bool {
	c.liveMu.RLock()
	cancel := c.cancelFn
	running := c.running
	c.liveMu.RUnlock()
	if running && cancel != nil {
		cancel()
		return true
	}
	return false
}

func (c *Compiler) Build(parent context.Context, input Input) (Result, error) {
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	default:
		return Result{}, errors.New("another build or compiler setup is already running")
	}
	ctx, finish := c.beginLive(parent, "build")
	defer finish()

	prevHook := input.OnLog
	input.OnLog = func(snapshot string) {
		c.setLiveLog(snapshot)
		if prevHook != nil {
			prevHook(snapshot)
		}
	}

	if c.image != "" {
		return (Podman{Image: c.image}).Build(ctx, input)
	}
	c.mu.RLock()
	err := c.configErr
	c.mu.RUnlock()
	if err != nil {
		return Result{}, err
	}
	if c.useDirectMode() {
		return (Direct{Root: c.chosenRoot()}).Build(ctx, input)
	}
	return (Bubblewrap{Root: c.chosenRoot()}).Build(ctx, input)
}

// Install downloads and configures standalone ConTeXt LMTX into targetDir.
func (c *Compiler) Install(parent context.Context, targetDir string, mirrorOverride string) (Readiness, error) {
	if c.image != "" {
		return c.Check(parent), errors.New("container image mode is active; unset CONTEXT_STUDIO_IMAGE / CONTEXT_LAB_IMAGE to install local LMTX")
	}
	select {
	case c.gate <- struct{}{}:
		defer func() { <-c.gate }()
	default:
		return Readiness{}, errors.New("another build or compiler setup is already running")
	}
	ctx, finish := c.beginLive(parent, "install")
	defer finish()

	resolved, err := InstallOfficialLMTX(ctx, targetDir, mirrorOverride, func(msg string) {
		// InstallOfficialLMTX emits both status lines and tailWriter snapshots.
		if strings.Contains(msg, "\n") && len(msg) > 120 {
			c.setLiveLog(msg)
		} else {
			c.appendLiveLog(msg)
		}
	})
	if err != nil {
		return c.Check(parent), err
	}
	if err := c.Configure(resolved); err != nil {
		return c.Check(parent), err
	}
	return c.Check(parent), nil
}
