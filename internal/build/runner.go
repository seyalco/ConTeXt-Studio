// Package build executes an immutable source snapshot outside the HTTP layer.
package build

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const MaxPDFBytes = 64 << 20

type Result struct {
	Success bool
	Log     string
	PDF     []byte
}
type Input struct {
	Source string
	Files  map[string][]byte
	OnLog  func(string)
}
type Runner interface {
	Build(context.Context, Input) (Result, error)
}
type Podman struct {
	Image      string
	Executable string
	TempDir    string
	Timeout    time.Duration
}

// tailWriter bounds captured diagnostics even if the engine floods stdout.
type tailWriter struct {
	mu      sync.Mutex
	data    []byte
	onWrite func(string)
}

func (w *tailWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	n := len(p)
	if len(p) >= 65536 {
		w.data = append(w.data[:0], p[len(p)-65536:]...)
	} else {
		w.data = append(w.data, p...)
		if len(w.data) > 65536 {
			w.data = append([]byte(nil), w.data[len(w.data)-65536:]...)
		}
	}
	cb := w.onWrite
	snapshot := ""
	if cb != nil {
		snapshot = strings.ToValidUTF8(string(w.data), "")
	}
	w.mu.Unlock()
	if cb != nil {
		cb(snapshot)
	}
	return n, nil
}
func (w *tailWriter) String() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return strings.ToValidUTF8(string(w.data), "�")
}
func (p Podman) Build(parent context.Context, input Input) (Result, error) {
	if p.Image == "" || strings.HasPrefix(p.Image, "-") {
		return Result{}, errors.New("configure CONTEXT_LAB_IMAGE with a trusted, locally available ConTeXt image before building")
	}
	executable := p.Executable
	if executable == "" {
		executable = "podman"
	}
	timeout := p.Timeout
	if timeout == 0 {
		timeout = 90 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	job, err := os.MkdirTemp(p.TempDir, "context-lab-build-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(job)
	job, err = filepath.Abs(job)
	if err != nil {
		return Result{}, err
	}
	if err = os.WriteFile(filepath.Join(job, "document.tex"), []byte(input.Source), 0600); err != nil {
		return Result{}, err
	}
	total := 0
	for name, data := range input.Files {
		if !workspace.ValidProjectFile(name) || len(data) > 5<<20 {
			return Result{}, errors.New("invalid build asset")
		}
		total += len(data)
		if total > 64<<20 || len(input.Files) > 6000 {
			return Result{}, errors.New("build assets exceed limits")
		}
		if err = os.MkdirAll(filepath.Dir(filepath.Join(job, name)), 0700); err != nil {
			return Result{}, err
		}
		if err = os.WriteFile(filepath.Join(job, name), data, 0600); err != nil {
			return Result{}, err
		}
	}
	random := make([]byte, 16)
	if _, err = rand.Read(random); err != nil {
		return Result{}, err
	}
	name := "context-studio-" + hex.EncodeToString(random)
	cleanup := func() {
		cleanupCtx, c := context.WithTimeout(context.Background(), 5*time.Second)
		defer c()
		_ = exec.CommandContext(cleanupCtx, executable, "rm", "--force", name).Run()
	}
	defer cleanup()
	args := []string{"run", "--rm", "--name", name, "--pull=never", "--network=none", "--read-only", "--cap-drop=all", "--security-opt=no-new-privileges", "--pids-limit=128", "--memory=1g", "--cpus=2", "--userns=keep-id", "--tmpfs", "/tmp:rw,nosuid,nodev,size=128m", "--volume", job + ":/work:rw,Z", "--workdir", "/work", "--entrypoint", "context", p.Image, "--batchmode", "document.tex"}
	cmd := exec.CommandContext(ctx, executable, args...)
	cmd.WaitDelay = 3 * time.Second
	log := &tailWriter{onWrite: input.OnLog}
	cmd.Stdout = log
	cmd.Stderr = log
	err = cmd.Run()
	if ctx.Err() != nil {
		return Result{Log: log.String() + "\nBuild cancelled or timed out."}, nil
	}
	if err != nil {
		var exit *exec.ExitError
		if errors.As(err, &exit) {
			return Result{Log: log.String()}, nil
		}
		return Result{}, fmt.Errorf("could not execute Podman: %w", err)
	}
	// Reject symlinks and bound output before reading anything back onto the host.
	pdfPath := filepath.Join(job, "document.pdf")
	info, err := os.Lstat(pdfPath)
	if err != nil || !info.Mode().IsRegular() {
		return Result{Log: log.String() + "\nThe engine did not produce a regular PDF file."}, nil
	}
	if info.Size() > MaxPDFBytes {
		return Result{Log: log.String() + "\nPDF exceeds the 64 MiB output limit."}, nil
	}
	f, err := os.Open(pdfPath)
	if err != nil {
		return Result{}, err
	}
	defer f.Close()
	pdf, err := io.ReadAll(io.LimitReader(f, MaxPDFBytes+1))
	if err != nil {
		return Result{}, err
	}
	if len(pdf) > MaxPDFBytes || !strings.HasPrefix(string(pdf[:min(5, len(pdf))]), "%PDF-") {
		return Result{Log: log.String() + "\nInvalid PDF output."}, nil
	}
	return Result{Success: true, Log: log.String(), PDF: pdf}, nil
}
