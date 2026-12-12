// Package install implements the self-contained user-space installer and
// complete uninstaller for ConTeXt Studio without external shell scripts.
package install

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/packaging"
)

var iconSizes = []string{"16", "32", "48", "64", "128", "256", "512"}

type Status struct {
	Platform             string               `json:"platform"`
	Arch                 string               `json:"arch"`
	ExecutablePath       string               `json:"executable_path"`
	UserBinPath          string               `json:"user_bin_path"`
	UserBinInstalled     bool                 `json:"user_bin_installed"`
	SystemManaged        bool                 `json:"system_managed"`
	DesktopEntryPath     string               `json:"desktop_entry_path"`
	DesktopInstalled     bool                 `json:"desktop_installed"`
	UserDesktopInstalled bool                 `json:"user_desktop_installed"`
	IconsInstalled       bool                 `json:"icons_installed"`
	ManagedLMTXDir       string               `json:"managed_lmtx_dir"`
	ManagedLMTXInstalled bool                 `json:"managed_lmtx_installed"`
	ManagedLMTXBytes     int64                `json:"managed_lmtx_bytes"`
	LMTXDownloadURL      string               `json:"lmtx_download_url"`
	PlannedFiles         []string             `json:"planned_files"`
	ProjectsDir          string               `json:"projects_dir"`
	ProjectsExist        bool                 `json:"projects_exist"`
	HasBwrap             bool                 `json:"has_bwrap"`
	HasPrlimit           bool                 `json:"has_prlimit"`
	HasContextOnPath     bool                 `json:"has_context_on_path"`
	ContextPath          string               `json:"context_path,omitempty"`
	TerminalCommands     []build.CommandCheck `json:"terminal_commands"`
}

type UninstallOptions struct {
	RemoveBinary      bool `json:"remove_binary"`
	RemoveDesktop     bool `json:"remove_desktop"`
	RemoveManagedLMTX bool `json:"remove_managed_lmtx"`
	RemoveProjects    bool `json:"remove_projects"`
}

type Receipt struct {
	Installed []string `json:"installed,omitempty"`
	Removed   []string `json:"removed,omitempty"`
	Notes     []string `json:"notes,omitempty"`
}

func binHome() (string, error) {
	if v := strings.TrimSpace(os.Getenv("XDG_BIN_HOME")); v != "" && filepath.IsAbs(v) {
		return filepath.Clean(v), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "bin"), nil
}

func dataHome() (string, error) {
	if v := strings.TrimSpace(os.Getenv("XDG_DATA_HOME")); v != "" && filepath.IsAbs(v) {
		return filepath.Clean(v), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local", "share"), nil
}

func dirSize(root string) int64 {
	var total int64
	_ = filepath.WalkDir(root, func(_ string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, e := d.Info(); e == nil {
			total += info.Size()
		}
		return nil
	})
	return total
}

func fileExists(path string) bool {
	if path == "" {
		return false
	}
	_, err := os.Lstat(path)
	return err == nil
}

// Inspect collects the exact current installation state on this machine.
func Inspect(projectsDir string) Status {
	execPath, _ := os.Executable()
	if real, err := filepath.EvalSymlinks(execPath); err == nil {
		execPath = real
	}
	bHome, _ := binHome()
	dHome, _ := dataHome()
	userBin := ""
	if bHome != "" {
		userBin = filepath.Join(bHome, "context-studio")
	}
	userDesktop := ""
	userIcon := ""
	if dHome != "" {
		userDesktop = filepath.Join(dHome, "applications", "context-studio.desktop")
		userIcon = filepath.Join(dHome, "icons", "hicolor", "scalable", "apps", "context-studio.svg")
	}
	sysBin := "/usr/bin/context-studio"
	sysDesktop := "/usr/share/applications/context-studio.desktop"
	sysIcon := "/usr/share/icons/hicolor/scalable/apps/context-studio.svg"

	systemManaged := strings.HasPrefix(execPath, "/usr/") || (fileExists(sysBin) && !fileExists(userBin))
	desktopPath := userDesktop
	if !fileExists(userDesktop) && fileExists(sysDesktop) {
		desktopPath = sysDesktop
	}

	lmtxDir := build.DefaultLMTXDir()
	lmtxPresent := fileExists(lmtxDir)
	var lmtxBytes int64
	if lmtxPresent {
		lmtxBytes = dirSize(lmtxDir)
	}

	termCmds := build.InspectTerminalCommands()
	hasBwrap := false
	hasPrlimit := false
	hasContextOnPath := false
	contextPath := ""
	for _, c := range termCmds {
		switch c.Name {
		case "bwrap":
			hasBwrap = c.Found
		case "prlimit":
			hasPrlimit = c.Found
		case "context":
			hasContextOnPath = c.Found
			contextPath = c.Path
		}
	}

	planned := []string{}
	if userBin != "" {
		planned = append(planned, userBin)
	}
	if userDesktop != "" {
		planned = append(planned, userDesktop)
	}
	if userIcon != "" {
		planned = append(planned, userIcon)
	}
	if dHome != "" {
		for _, sz := range iconSizes {
			planned = append(planned, filepath.Join(dHome, "icons", "hicolor", sz+"x"+sz, "apps", "context-studio.png"))
		}
	}

	lmtxArchive := "context-linux-64.zip"
	if runtime.GOARCH == "arm64" {
		lmtxArchive = "context-linux-aarch64.zip"
	}

	return Status{
		Platform:             runtime.GOOS,
		Arch:                 runtime.GOARCH,
		ExecutablePath:       execPath,
		UserBinPath:          userBin,
		UserBinInstalled:     fileExists(userBin),
		SystemManaged:        systemManaged,
		DesktopEntryPath:     desktopPath,
		DesktopInstalled:     fileExists(userDesktop) || fileExists(sysDesktop),
		UserDesktopInstalled: fileExists(userDesktop),
		IconsInstalled:       fileExists(userIcon) || fileExists(sysIcon),
		ManagedLMTXDir:       lmtxDir,
		ManagedLMTXInstalled: lmtxPresent,
		ManagedLMTXBytes:     lmtxBytes,
		LMTXDownloadURL:      "https://lmtx.pragma-ade.com/install-lmtx/" + lmtxArchive,
		PlannedFiles:         planned,
		ProjectsDir:          projectsDir,
		ProjectsExist:        fileExists(projectsDir),
		HasBwrap:             hasBwrap,
		HasPrlimit:           hasPrlimit,
		HasContextOnPath:     hasContextOnPath,
		ContextPath:          contextPath,
		TerminalCommands:     termCmds,
	}
}

func atomicCopyExecutable(src, dst string) error {
	srcReal, _ := filepath.EvalSymlinks(src)
	dstReal, _ := filepath.EvalSymlinks(dst)
	if srcReal != "" && dstReal != "" && srcReal == dstReal {
		return os.Chmod(dst, 0755)
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp, err := os.CreateTemp(filepath.Dir(dst), ".context-studio-bin-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpName)
		}
	}()
	if _, err := io.Copy(tmp, in); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Chmod(0755); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpName, dst); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func refreshDesktopCaches(appDir, iconRoot string) {
	if p, err := exec.LookPath("update-desktop-database"); err == nil {
		_ = exec.Command(p, appDir).Run()
	}
	if p, err := exec.LookPath("gtk-update-icon-cache"); err == nil {
		_ = exec.Command(p, "-f", "-t", iconRoot).Run()
	}
	if p, err := exec.LookPath("kbuildsycoca6"); err == nil {
		_ = exec.Command(p, "--noincremental").Run()
	} else if p, err := exec.LookPath("kbuildsycoca5"); err == nil {
		_ = exec.Command(p, "--noincremental").Run()
	}
}

// InstallUserDesktop installs the single executable, icons, and freedesktop
// desktop entry (with right-click Installer & Uninstall actions) per-user.
func InstallUserDesktop(execPath string) (Receipt, error) {
	if runtime.GOOS != "linux" {
		return Receipt{}, errors.New("desktop application installation is available on Linux")
	}
	if strings.TrimSpace(execPath) == "" {
		var err error
		execPath, err = os.Executable()
		if err != nil {
			return Receipt{}, err
		}
	}
	bHome, err := binHome()
	if err != nil {
		return Receipt{}, err
	}
	dHome, err := dataHome()
	if err != nil {
		return Receipt{}, err
	}
	receipt := Receipt{}
	targetBin := filepath.Join(bHome, "context-studio")
	if err := atomicCopyExecutable(execPath, targetBin); err != nil {
		return receipt, fmt.Errorf("install executable: %w", err)
	}
	receipt.Installed = append(receipt.Installed, targetBin)

	iconRoot := filepath.Join(dHome, "icons", "hicolor")
	svgDst := filepath.Join(iconRoot, "scalable", "apps", "context-studio.svg")
	if err := writeEmbedded("icons/context-studio.svg", svgDst, 0644); err != nil {
		return receipt, err
	}
	receipt.Installed = append(receipt.Installed, svgDst)

	for _, sz := range iconSizes {
		src := fmt.Sprintf("icons/context-studio-%s.png", sz)
		dst := filepath.Join(iconRoot, sz+"x"+sz, "apps", "context-studio.png")
		if err := writeEmbedded(src, dst, 0644); err != nil {
			return receipt, err
		}
		receipt.Installed = append(receipt.Installed, dst)
	}

	desktopRaw, err := packaging.Assets.ReadFile("context-studio.desktop")
	if err != nil {
		return receipt, err
	}
	// Rewrite every Exec=context-studio line so launcher and right-click actions work
	// even when ~/.local/bin is not on the display manager PATH, and point Icon= to the
	// crisp user-installed 256x256 PNG so KDE/GNOME update immediately without stale caches.
	rewritten := strings.ReplaceAll(string(desktopRaw), "Exec=context-studio", "Exec="+targetBin)
	icon256 := filepath.Join(iconRoot, "256x256", "apps", "context-studio.png")
	rewritten = strings.ReplaceAll(rewritten, "Icon=context-studio", "Icon="+icon256)
	appDir := filepath.Join(dHome, "applications")
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return receipt, err
	}
	desktopDst := filepath.Join(appDir, "context-studio.desktop")
	if err := os.WriteFile(desktopDst, []byte(rewritten), 0644); err != nil {
		return receipt, err
	}
	receipt.Installed = append(receipt.Installed, desktopDst)
	// Clean any old ConTeXt Lab launcher
	_ = os.Remove(filepath.Join(appDir, "context-lab.desktop"))

	refreshDesktopCaches(appDir, iconRoot)
	return receipt, nil
}

func writeEmbedded(embedPath, dst string, mode os.FileMode) error {
	data, err := packaging.Assets.ReadFile(embedPath)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0755); err != nil {
		return err
	}
	return os.WriteFile(dst, data, mode)
}

// Uninstall removes selected user-installed components cleanly and transparently.
func Uninstall(projectsDir string, opts UninstallOptions) (Receipt, error) {
	receipt := Receipt{}
	bHome, _ := binHome()
	dHome, _ := dataHome()

	if opts.RemoveDesktop && dHome != "" {
		appDir := filepath.Join(dHome, "applications")
		iconRoot := filepath.Join(dHome, "icons", "hicolor")
		candidates := []string{
			filepath.Join(appDir, "context-studio.desktop"),
			filepath.Join(appDir, "context-lab.desktop"),
			filepath.Join(iconRoot, "scalable", "apps", "context-studio.svg"),
			filepath.Join(iconRoot, "scalable", "apps", "context-lab.svg"),
		}
		for _, sz := range iconSizes {
			candidates = append(candidates,
				filepath.Join(iconRoot, sz+"x"+sz, "apps", "context-studio.png"),
				filepath.Join(iconRoot, sz+"x"+sz, "apps", "context-lab.png"),
			)
		}
		for _, path := range candidates {
			if fileExists(path) {
				if err := os.Remove(path); err != nil {
					return receipt, err
				}
				receipt.Removed = append(receipt.Removed, path)
			}
		}
		refreshDesktopCaches(appDir, iconRoot)
	}

	if opts.RemoveBinary && bHome != "" {
		for _, name := range []string{"context-studio", "context-lab"} {
			p := filepath.Join(bHome, name)
			if fileExists(p) {
				if err := os.Remove(p); err != nil {
					return receipt, err
				}
				receipt.Removed = append(receipt.Removed, p)
			}
		}
		if fileExists("/usr/bin/context-studio") {
			receipt.Notes = append(receipt.Notes,
				"System package detected at /usr/bin/context-studio. Remove it via your OS package manager (e.g. 'sudo apt remove context-studio' or 'sudo dnf remove context-studio').",
			)
		}
	}

	if opts.RemoveManagedLMTX {
		managed := build.DefaultLMTXDir()
		if managed != "" && fileExists(managed) {
			home, _ := os.UserHomeDir()
			clean := filepath.Clean(managed)
			if clean == string(filepath.Separator) || (home != "" && clean == filepath.Clean(home)) {
				return receipt, errors.New("refusing to remove unsafe LMTX path")
			}
			if err := os.RemoveAll(clean); err != nil {
				return receipt, err
			}
			receipt.Removed = append(receipt.Removed, clean)
			// Remove empty parent ~/.local/share/context-studio if empty
			_ = os.Remove(filepath.Dir(clean))
		}
		if projectsDir != "" {
			cfg := filepath.Join(projectsDir, ".context-studio-compiler.json")
			if fileExists(cfg) {
				_ = os.Remove(cfg)
				receipt.Removed = append(receipt.Removed, cfg)
			}
		}
	}

	if opts.RemoveProjects && strings.TrimSpace(projectsDir) != "" {
		clean, err := filepath.Abs(projectsDir)
		if err != nil {
			return receipt, err
		}
		home, _ := os.UserHomeDir()
		if clean == string(filepath.Separator) || (home != "" && clean == filepath.Clean(home)) {
			return receipt, errors.New("refusing to remove home or root directory")
		}
		if info, statErr := os.Lstat(clean); statErr == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return receipt, errors.New("refusing to remove symlinked projects directory")
			}
			if err := os.RemoveAll(clean); err != nil {
				return receipt, err
			}
			receipt.Removed = append(receipt.Removed, clean)
		}
	}

	return receipt, nil
}
