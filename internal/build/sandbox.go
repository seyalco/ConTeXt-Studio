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

// Bubblewrap executes ConTeXt (either a standalone LMTX folder or a manually
// installed `context` command discovered via terminal PATH) inside isolated,
// network-free Linux namespaces. It never falls back to unsandboxed host execution.
type Bubblewrap struct {
	Root            string
	UsePath         bool   // resolve `context` directly from terminal PATH
	Executable      string // test override for bwrap
	LimitExecutable string // test override for prlimit
	TempDir         string
	Timeout         time.Duration
}

type resolvedEngine struct {
	Kind          string      // "standalone" or "command"
	Root          string      // standalone LMTX root or configured directory
	ContextPath   string      // absolute host path to context executable
	MtxrunPath    string      // absolute host path to mtxrun executable (optional in command mode)
	SandboxBinDir string      // bin directory path as seen inside Bubblewrap
	HostBinDir    string      // bin directory path on host (used by Direct container runner)
	ExtraRoBinds  [][2]string // additional read-only host->guest mounts inside Bubblewrap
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

func isRegularExecutable(path string) (string, bool) {
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		return "", false
	}
	info, err := os.Stat(resolved)
	if err != nil || !info.Mode().IsRegular() || info.Mode()&0111 == 0 {
		return "", false
	}
	return resolved, true
}

func isWithinBaseMount(p string) bool {
	clean := filepath.Clean(p)
	for _, base := range []string{"/usr", "/bin", "/lib", "/lib64"} {
		if clean == base || strings.HasPrefix(clean, base+string(filepath.Separator)) {
			return true
		}
	}
	return false
}

func isUnsafeBroadDir(p string) bool {
	clean := filepath.Clean(p)
	if clean == string(filepath.Separator) || clean == "/home" || clean == "/tmp" || clean == "/var" || clean == "/etc" || clean == "/opt" {
		return true
	}
	home, err := os.UserHomeDir()
	if err == nil && home != "" {
		cleanHome := filepath.Clean(home)
		resolvedHome, _ := filepath.EvalSymlinks(cleanHome)
		for _, h := range []string{cleanHome, resolvedHome} {
			if h == "" {
				continue
			}
			if clean == h || clean == filepath.Join(h, ".local") || clean == filepath.Join(h, ".local", "share") {
				return true
			}
		}
	}
	return false
}

func safeRoBindPrefix(execPath string) string {
	clean := filepath.Clean(execPath)
	if isWithinBaseMount(clean) {
		return ""
	}
	if strings.HasPrefix(clean, "/nix/store"+string(filepath.Separator)) {
		return "/nix/store"
	}
	if strings.HasPrefix(clean, "/nix"+string(filepath.Separator)) {
		return "/nix"
	}
	dir := filepath.Dir(clean)
	candidate := dir
	parent := filepath.Dir(dir)
	if filepath.Base(parent) == "bin" {
		// e.g. /opt/texlive/2025/bin/x86_64-linux/context -> /opt/texlive/2025
		candidate = filepath.Dir(parent)
	} else if filepath.Base(dir) == "bin" {
		// e.g. /opt/context/bin/context -> /opt/context
		candidate = parent
	}
	if !isUnsafeBroadDir(candidate) {
		return candidate
	}
	if !isUnsafeBroadDir(dir) {
		return dir
	}
	return ""
}

func buildStandaloneEngine(root, binaryRel string) resolvedEngine {
	ctxPath := filepath.Join(root, filepath.FromSlash(binaryRel))
	hostBinDir := filepath.Dir(ctxPath)
	return resolvedEngine{
		Kind:          "standalone",
		Root:          root,
		ContextPath:   ctxPath,
		MtxrunPath:    filepath.Join(hostBinDir, "mtxrun"),
		SandboxBinDir: "/opt/context/" + filepath.ToSlash(filepath.Dir(binaryRel)),
		HostBinDir:    hostBinDir,
		ExtraRoBinds:  [][2]string{{root, "/opt/context"}},
	}
}

func buildCommandEngine(cmdPath, configuredRoot string) (resolvedEngine, error) {
	if runtime.GOOS != "linux" {
		return resolvedEngine{}, errors.New("the local ConTeXt sandbox requires Linux")
	}
	absCmd, err := filepath.Abs(cmdPath)
	if err != nil {
		return resolvedEngine{}, err
	}
	realCmd, ok := isRegularExecutable(absCmd)
	if !ok {
		return resolvedEngine{}, fmt.Errorf("command %q is not an executable file", absCmd)
	}

	// If this command belongs to a standalone ConTeXt LMTX installation, prefer
	// the cleaner /opt/context standalone layout automatically.
	for _, probe := range []string{absCmd, realCmd} {
		candidate := filepath.Clean(filepath.Join(filepath.Dir(probe), "../../.."))
		if root, rel, err := contextBinary(candidate); err == nil {
			return buildStandaloneEngine(root, rel), nil
		}
	}

	binDir := filepath.Dir(absCmd)
	mtxPath := ""
	if neighbor := filepath.Join(binDir, "mtxrun"); func() bool { _, ok := isRegularExecutable(neighbor); return ok }() {
		mtxPath = neighbor
	} else if found, ok := lookPathAbs("mtxrun"); ok {
		mtxPath = found
	}

	seen := map[string]bool{}
	binds := [][2]string{}
	addBind := func(path string) {
		if path == "" {
			return
		}
		clean := filepath.Clean(path)
		if isWithinBaseMount(clean) || seen[clean] {
			return
		}
		if _, err := os.Stat(clean); err != nil {
			return
		}
		seen[clean] = true
		binds = append(binds, [2]string{clean, clean})
	}

	addBind(safeRoBindPrefix(absCmd))
	addBind(safeRoBindPrefix(realCmd))
	if mtxPath != "" {
		addBind(safeRoBindPrefix(mtxPath))
		if realMtx, err := filepath.EvalSymlinks(mtxPath); err == nil {
			addBind(safeRoBindPrefix(realMtx))
		}
	}
	// System TeX Live / Debian / Fedora metadata directories (read-only if present).
	for _, sysDir := range []string{"/etc/texmf", "/etc/texlive", "/var/lib/texmf", "/etc/alternatives"} {
		addBind(sysDir)
	}

	root := configuredRoot
	if root == "" {
		root = safeRoBindPrefix(realCmd)
	}
	return resolvedEngine{
		Kind:          "command",
		Root:          root,
		ContextPath:   absCmd,
		MtxrunPath:    mtxPath,
		SandboxBinDir: binDir,
		HostBinDir:    binDir,
		ExtraRoBinds:  binds,
	}, nil
}

// resolveEngineFromPath resolves the `context` command directly from the user's
// terminal PATH, supporting standalone LMTX, distro TeX Live, Nix, or custom wrappers.
func resolveEngineFromPath() (resolvedEngine, error) {
	if runtime.GOOS != "linux" {
		return resolvedEngine{}, errors.New("the local ConTeXt sandbox requires Linux")
	}
	cmdPath, ok := lookPathAbs("context")
	if !ok {
		return resolvedEngine{}, errors.New("command 'context' was not found on your terminal PATH; install ConTeXt manually or choose an existing folder")
	}
	return buildCommandEngine(cmdPath, "")
}

// resolveEngineFromRoot resolves an explicitly configured ConTeXt path:
//  1. A standalone ConTeXt LMTX directory containing tex/texmf-*/bin/context
//  2. A direct `bin` directory containing an executable `context`
//  3. A direct path to an executable `context` binary
func resolveEngineFromRoot(root string) (resolvedEngine, error) {
	if runtime.GOOS != "linux" {
		return resolvedEngine{}, errors.New("the local LMTX sandbox requires Linux")
	}
	if !filepath.IsAbs(root) {
		return resolvedEngine{}, errors.New("enter an absolute path to your ConTeXt installation or bin folder")
	}
	real, err := filepath.EvalSymlinks(root)
	if err != nil {
		return resolvedEngine{}, fmt.Errorf("cannot open LMTX folder: %v", err)
	}
	home, _ := os.UserHomeDir()
	resolvedHome, _ := filepath.EvalSymlinks(home)
	if real == string(filepath.Separator) || real == resolvedHome {
		return resolvedEngine{}, errors.New("choose a dedicated ConTeXt folder or bin directory, not your home or filesystem root")
	}

	// 1. Standalone LMTX layout (strictest check)
	if standaloneRoot, binaryRel, err := contextBinary(root); err == nil {
		return buildStandaloneEngine(standaloneRoot, binaryRel), nil
	}

	info, err := os.Stat(real)
	if err != nil {
		return resolvedEngine{}, fmt.Errorf("cannot open LMTX folder: %v", err)
	}

	// 2. Direct path to the `context` executable itself
	if !info.IsDir() {
		if filepath.Base(root) == "context" && info.Mode().IsRegular() && info.Mode()&0111 != 0 {
			return buildCommandEngine(root, filepath.Dir(root))
		}
		return resolvedEngine{}, errors.New("no standalone LMTX executable and mtxrun were found in tex/texmf-*/bin inside that folder")
	}

	// 3. Direct bin directory containing `context` (e.g. /usr/local/texlive/2025/bin/x86_64-linux)
	directCmd := filepath.Join(real, "context")
	if resolvedCmd, ok := isRegularExecutable(directCmd); ok {
		rel, relErr := filepath.Rel(real, resolvedCmd)
		staysInside := relErr == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
		if staysInside || isWithinBaseMount(resolvedCmd) || strings.HasPrefix(resolvedCmd, "/nix/store"+string(filepath.Separator)) {
			return buildCommandEngine(directCmd, real)
		}
	}

	return resolvedEngine{}, errors.New("no standalone LMTX executable (tex/texmf-*/bin/context) or 'context' binary was found inside that folder")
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
		return "", "", errors.New("Bubblewrap is missing. Install bubblewrap (Fedora: sudo dnf install bubblewrap util-linux; Ubuntu/Debian: sudo apt install bubblewrap util-linux).")
	}
	if _, err := exec.LookPath(limit); err != nil {
		return "", "", errors.New("prlimit is missing. Install util-linux.")
	}
	return exe, limit, nil
}

func (b Bubblewrap) resolveEngine() (resolvedEngine, error) {
	if b.UsePath {
		return resolveEngineFromPath()
	}
	return resolveEngineFromRoot(b.Root)
}

func (b Bubblewrap) commandChecks(eng *resolvedEngine) []CommandCheck {
	source := "folder"
	if b.UsePath {
		source = "path"
	}
	ctxCheck := CommandCheck{
		Name:     "context",
		Required: true,
		Source:   "missing",
		Purpose:  "ConTeXt typesetting engine",
	}
	mtxCheck := CommandCheck{
		Name:     "mtxrun",
		Required: false,
		Source:   "missing",
		Purpose:  "ConTeXt format & filename database helper",
	}
	if eng != nil {
		ctxCheck.Found = true
		ctxCheck.Path = eng.ContextPath
		ctxCheck.Source = source
		if eng.MtxrunPath != "" {
			mtxCheck.Found = true
			mtxCheck.Path = eng.MtxrunPath
			mtxCheck.Source = source
		}
	} else if b.UsePath {
		if p, ok := lookPathAbs("mtxrun"); ok {
			mtxCheck.Found = true
			mtxCheck.Path = p
			mtxCheck.Source = "path"
		}
	}

	exe := b.Executable
	if exe == "" {
		exe = "bwrap"
	}
	limit := b.LimitExecutable
	if limit == "" {
		limit = "prlimit"
	}
	bwrapPath, bwrapOK := lookPathAbs(exe)
	prlimitPath, prlimitOK := lookPathAbs(limit)
	bwrapSrc := "missing"
	if bwrapOK {
		bwrapSrc = "path"
	}
	prlimitSrc := "missing"
	if prlimitOK {
		prlimitSrc = "path"
	}
	return []CommandCheck{
		ctxCheck,
		mtxCheck,
		{
			Name:     "bwrap",
			Required: true,
			Found:    bwrapOK,
			Path:     bwrapPath,
			Source:   bwrapSrc,
			Purpose:  "Bubblewrap isolated build sandbox",
		},
		{
			Name:     "prlimit",
			Required: true,
			Found:    prlimitOK,
			Path:     prlimitPath,
			Source:   prlimitSrc,
			Purpose:  "CPU, memory & file-descriptor limits",
		},
	}
}

func (b Bubblewrap) Check(_ context.Context) Readiness {
	mode := "folder"
	if b.UsePath {
		mode = "path"
	}
	status := Readiness{
		Backend:      "bubblewrap",
		Mode:         mode,
		Root:         b.Root,
		Configurable: true,
	}
	eng, engErr := b.resolveEngine()
	var engPtr *resolvedEngine
	if engErr == nil {
		engPtr = &eng
		status.Root = eng.Root
		status.ContextCommand = eng.ContextPath
	}
	status.Commands = b.commandChecks(engPtr)

	if _, _, err := b.binaries(); err != nil {
		status.Message = err.Error()
		return status
	}
	if engErr != nil {
		status.Message = engErr.Error()
		return status
	}
	status.Ready = true
	if b.UsePath {
		status.Message = fmt.Sprintf("Using terminal command %s with isolated Bubblewrap sandbox. Test compiler to verify.", eng.ContextPath)
	} else {
		status.Message = "ConTeXt and sandbox tools were found. Test compiler to verify isolated execution."
	}
	return status
}

const sandboxWorker = `set -eu
if command -v mtxrun >/dev/null 2>&1; then
  printf '\n=== Preparing filename database ===\n'
  mtxrun --generate
  printf '\n=== Preparing ConTeXt formats ===\n'
  context --make
fi
printf '\n=== Compiling document ===\n'
cp -R /input/. /work/
context --nonstopmode --batchmode document.tex
if [ ! -f /work/document.pdf ] || [ -L /work/document.pdf ]; then echo 'No regular PDF produced.'; exit 1; fi
cp /work/document.pdf /output/document.pdf
`

func buildSandboxPath(binDir string) string {
	parts := []string{}
	seen := map[string]bool{}
	for _, p := range []string{binDir, "/usr/local/bin", "/usr/bin", "/bin"} {
		if p == "" || seen[p] {
			continue
		}
		seen[p] = true
		parts = append(parts, p)
	}
	return strings.Join(parts, ":")
}

func (b Bubblewrap) Build(parent context.Context, input Input) (Result, error) {
	eng, err := b.resolveEngine()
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
	args = append(args, "--proc", "/proc", "--dev", "/dev", "--size", "268435456", "--tmpfs", "/tmp", "--size", "134217728", "--tmpfs", "/work")
	for _, bind := range eng.ExtraRoBinds {
		args = append(args, "--ro-bind", bind[0], bind[1])
	}
	args = append(args,
		"--ro-bind", in, "/input", "--bind", out, "/output", "--ro-bind", worker, "/worker.sh", "--chdir", "/work",
		"--setenv", "HOME", "/tmp", "--setenv", "TMPDIR", "/tmp", "--setenv", "TEXMFCACHE", "/tmp/texmf-cache", "--setenv", "OSFONTDIR", "/usr/share/fonts", "--setenv", "LANG", "C.UTF-8",
		"--setenv", "PATH", buildSandboxPath(eng.SandboxBinDir), "/bin/sh", "/worker.sh")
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
