package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

// Direct executes ConTeXt directly inside an already-isolated container
// environment (docs/foundation/003-compilation-and-sandbox.md: direct-lmtx).
// It is never used as a host fallback when Bubblewrap is missing.
type Direct struct {
	Root    string
	UsePath bool
	TempDir string
	Timeout time.Duration
}

// isContainerRuntime reports whether the current process runs inside an OCI
// container or explicit direct-runner mode.
func isContainerRuntime() bool {
	for _, key := range []string{"CONTEXT_STUDIO_RUNNER", "CONTEXT_LAB_RUNNER"} {
		if strings.EqualFold(strings.TrimSpace(os.Getenv(key)), "direct") {
			return true
		}
	}
	for _, marker := range []string{"/.dockerenv", "/run/.containerenv"} {
		if _, err := os.Stat(marker); err == nil {
			return true
		}
	}
	return false
}

func (d Direct) resolveEngine() (resolvedEngine, error) {
	if d.UsePath {
		return resolveEngineFromPath()
	}
	return resolveEngineFromRoot(d.Root)
}

func (d Direct) Check(_ context.Context) Readiness {
	mode := "folder"
	if d.UsePath {
		mode = "path"
	}
	status := Readiness{Backend: "direct-lmtx", Mode: mode, Root: d.Root, Configurable: true}
	eng, err := d.resolveEngine()
	ctxCheck := CommandCheck{Name: "context", Required: true, Source: "missing", Purpose: "ConTeXt typesetting engine"}
	mtxCheck := CommandCheck{Name: "mtxrun", Required: false, Source: "missing", Purpose: "ConTeXt format & filename database helper"}
	if err == nil {
		ctxCheck.Found = true
		ctxCheck.Path = eng.ContextPath
		ctxCheck.Source = mode
		if eng.MtxrunPath != "" {
			mtxCheck.Found = true
			mtxCheck.Path = eng.MtxrunPath
			mtxCheck.Source = mode
		}
		status.Root = eng.Root
		status.ContextCommand = eng.ContextPath
		status.Ready = true
		status.Message = "Container-isolated ConTeXt engine is ready."
	} else {
		status.Message = err.Error()
	}
	status.Commands = []CommandCheck{ctxCheck, mtxCheck}
	return status
}

const directWorker = `set -eu
mkdir -p "$TEXMFCACHE"
if command -v mtxrun >/dev/null 2>&1 && [ ! -d "$TEXMFCACHE/luametatex-cache" ]; then
  printf '\n=== Preparing filename database ===\n'
  mtxrun --generate
  printf '\n=== Preparing ConTeXt formats ===\n'
  context --make
fi
printf '\n=== Compiling document ===\n'
context --nonstopmode --batchmode document.tex
if [ ! -f document.pdf ] || [ -L document.pdf ]; then
  echo 'No regular PDF produced.'
  exit 1
fi
`

func (d Direct) Build(parent context.Context, input Input) (Result, error) {
	eng, err := d.resolveEngine()
	if err != nil {
		return Result{}, err
	}
	job, err := os.MkdirTemp(d.TempDir, "context-studio-direct-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(job)
	job, err = filepath.Abs(job)
	if err != nil {
		return Result{}, err
	}
	work := filepath.Join(job, "work")
	tmp := filepath.Join(job, "tmp")
	for _, dir := range []string{work, tmp} {
		if err = os.MkdirAll(dir, 0700); err != nil {
			return Result{}, err
		}
	}
	if err = os.WriteFile(filepath.Join(work, "document.tex"), []byte(input.Source), 0600); err != nil {
		return Result{}, err
	}
	total := len(input.Source)
	for name, data := range input.Files {
		if !workspace.ValidProjectFile(name) || len(data) > 5<<20 {
			return Result{}, errors.New("invalid build asset")
		}
		total += len(data)
		if total > 64<<20 || len(input.Files) > 6000 {
			return Result{}, errors.New("build assets exceed limits")
		}
		target := filepath.Join(work, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return Result{}, err
		}
		if err = os.WriteFile(target, data, 0600); err != nil {
			return Result{}, err
		}
	}
	worker := filepath.Join(job, "worker.sh")
	if err = os.WriteFile(worker, []byte(directWorker), 0600); err != nil {
		return Result{}, err
	}
	timeout := d.Timeout
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()

	cacheDir := filepath.Join(os.TempDir(), "context-studio-texmf-cache")
	cmd := exec.CommandContext(ctx, "/bin/sh", worker)
	cmd.Dir = work
	cmd.WaitDelay = 3 * time.Second
	cmd.Env = []string{
		"HOME=" + tmp,
		"TMPDIR=" + tmp,
		"TEXMFCACHE=" + cacheDir,
		"OSFONTDIR=/usr/share/fonts",
		"LANG=C.UTF-8",
		"PATH=" + buildSandboxPath(eng.HostBinDir),
	}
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
			return Result{Log: log.String() + "\nCompiler failed. Check the log above."}, nil
		}
		return Result{}, fmt.Errorf("could not start container compiler: %w", err)
	}
	pdfPath := filepath.Join(work, "document.pdf")
	info, err := os.Lstat(pdfPath)
	if err != nil || !info.Mode().IsRegular() || info.Size() > MaxPDFBytes {
		return Result{Log: log.String() + "\nThe engine did not produce a valid PDF file."}, nil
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
