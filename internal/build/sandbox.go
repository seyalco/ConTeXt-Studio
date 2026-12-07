package build

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

// Bubblewrap executes the existing standalone LMTX installation in isolated,
// network-free namespaces. It never falls back to host execution.
type Bubblewrap struct {
	Root            string
	Executable      string // test override for bwrap
	LimitExecutable string // test override for prlimit
	TempDir         string
	Timeout         time.Duration
}

func contextBinary(root string) (string, string, error) {
	if runtime.GOOS != "linux" {
		return "", "", errors.New("the local LMTX sandbox requires Linux")
	}
	if !filepath.IsAbs(root) {
		return "", "", errors.New("enter an absolute path to your LMTX installation")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "", fmt.Errorf("cannot open LMTX folder: %v", err)
	}
	home, _ := os.UserHomeDir()
	resolvedHome, _ := filepath.EvalSymlinks(home)
	if real == string(filepath.Separator) || real == resolvedHome {
		return "", "", errors.New("choose the dedicated LMTX installation folder, not your home or filesystem root")
	}
	dirs, err := filepath.Glob(filepath.Join(real, "tex", "texmf-*", "bin", "context"))
	if err != nil {
		return "", "", err
	}
	preferred := "linux-64"
	if runtime.GOARCH == "arm64" {
		preferred = "linux-aarch64"
	}
	sort.SliceStable(dirs, func(i, j int) bool {
		return strings.Contains(dirs[i], preferred) && !strings.Contains(dirs[j], preferred)
	})
	for _, candidate := range dirs {
		resolved, e := filepath.EvalSymlinks(candidate)
		if e != nil {
			continue
		}
		rel, e := filepath.Rel(real, resolved)
		if e != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
			continue
		}
		info, e := os.Stat(resolved)
		if e != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
			continue
		}
		neighbor := filepath.Join(filepath.Dir(candidate), "mtxrun")
		mr, e := filepath.EvalSymlinks(neighbor)
		if e != nil {
			continue
		}
		relmr, e := filepath.Rel(real, mr)
		if e != nil || relmr == ".." || strings.HasPrefix(relmr, ".."+string(filepath.Separator)) {
			continue
		}
		mi, e := os.Stat(mr)
		if e != nil || !mi.Mode().IsRegular() || mi.Mode()&0111 == 0 {
			continue
		}
		binaryRel, e := filepath.Rel(real, candidate)
		if e == nil {
			return real, filepath.ToSlash(binaryRel), nil
		}
	}
	return "", "", errors.New("no standalone LMTX executable and mtxrun were found in tex/texmf-*/bin inside that folder")
}

func (b Bubblewrap) binaries() (string, string, error) {
	exe := b.Executable
	if exe == "" {
		exe = "bwrap"
	}
	limit := b.LimitExecutable
	if limit == "" {
		limit = "prlimit"
	}
	if _, err := exec.LookPath(exe); err != nil {
		return "", "", errors.New("Bubblewrap is missing. Install bubblewrap (Fedora: sudo dnf install bubblewrap util-linux).")
	}
	if _, err := exec.LookPath(limit); err != nil {
		return "", "", errors.New("prlimit is missing. Install util-linux.")
	}
	return exe, limit, nil
}
func (b Bubblewrap) Check(_ context.Context) Readiness {
	status := Readiness{Backend: "bubblewrap", Root: b.Root, Configurable: true}
	if _, _, err := b.binaries(); err != nil {
		status.Message = err.Error()
		return status
	}
	root, _, err := contextBinary(b.Root)
	if err != nil {
		status.Message = err.Error()
		return status
	}
	status.Root = root
	status.Ready = true
	status.Message = "LMTX and sandbox tools were found. Test compiler to verify isolated execution."
	return status
}

const sandboxWorker = `set -eu
printf '\n=== Preparing filename database ===\n'
mtxrun --generate
printf '\n=== Preparing ConTeXt formats ===\n'
context --make
printf '\n=== Compiling document ===\n'
cp -R /input/. /work/
context --nonstopmode --batchmode document.tex
if [ ! -f /work/document.pdf ] || [ -L /work/document.pdf ]; then echo 'No regular PDF produced.'; exit 1; fi
cp /work/document.pdf /output/document.pdf
`

func (b Bubblewrap) Build(parent context.Context, input Input) (Result, error) {
	root, binary, err := contextBinary(b.Root)
	if err != nil {
		return Result{}, err
	}
	exe, limit, err := b.binaries()
	if err != nil {
		return Result{}, err
	}
	job, err := os.MkdirTemp(b.TempDir, "context-lab-build-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(job)
	job, err = filepath.Abs(job)
	if err != nil {
		return Result{}, err
	}
	in := filepath.Join(job, "input")
	out := filepath.Join(job, "output")
	for _, dir := range []string{in, out} {
		if err = os.Mkdir(dir, 0700); err != nil {
			return Result{}, err
		}
	}
	if err = os.WriteFile(filepath.Join(in, "document.tex"), []byte(input.Source), 0600); err != nil {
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
		target := filepath.Join(in, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(target), 0700); err != nil {
			return Result{}, err
		}
		if err = os.WriteFile(target, data, 0600); err != nil {
			return Result{}, err
		}
	}
	worker := filepath.Join(job, "worker.sh")
	if err = os.WriteFile(worker, []byte(sandboxWorker), 0600); err != nil {
		return Result{}, err
	}
	args := []string{"--cpu=110", "--as=2147483648", "--fsize=67108864", "--nofile=128", "--", exe, "--unshare-all", "--die-with-parent", "--new-session", "--cap-drop", "ALL", "--clearenv", "--ro-bind", "/usr", "/usr"}
	for _, path := range []string{"/bin", "/lib", "/lib64", "/etc/ld.so.cache", "/etc/fonts"} {
		if _, e := os.Stat(path); e == nil {
			args = append(args, "--ro-bind", path, path)
		}
	}
	args = append(args, "--proc", "/proc", "--dev", "/dev", "--size", "268435456", "--tmpfs", "/tmp", "--size", "134217728", "--tmpfs", "/work",
		"--ro-bind", root, "/opt/context", "--ro-bind", in, "/input", "--bind", out, "/output", "--ro-bind", worker, "/worker.sh", "--chdir", "/work",
		"--setenv", "HOME", "/tmp", "--setenv", "TMPDIR", "/tmp", "--setenv", "TEXMFCACHE", "/tmp/texmf-cache", "--setenv", "OSFONTDIR", "/usr/share/fonts", "--setenv", "LANG", "C.UTF-8",
		"--setenv", "PATH", "/opt/context/"+filepath.ToSlash(filepath.Dir(binary))+":/usr/bin:/bin", "/bin/sh", "/worker.sh")
	timeout := b.Timeout
	if timeout == 0 {
		timeout = 120 * time.Second
	}
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, limit, args...)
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
			return Result{Log: log.String() + "\nSandbox or compiler failed. Check the log above."}, nil
		}
		return Result{}, fmt.Errorf("could not start isolated compiler: %w", err)
	}
	pdfPath := filepath.Join(out, "document.pdf")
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
