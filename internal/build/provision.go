package build

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const maxBootstrapZipBytes = 32 << 20

var defaultLMTXMirrors = []string{
	"https://lmtx.pragma-ade.com/install-lmtx",
	"https://lmtx.pragma-ade.nl/install-lmtx",
	"https://lmtx.contextgarden.net/install-lmtx",
}

// DefaultLMTXDir returns the recommended per-user standalone LMTX directory.
func DefaultLMTXDir() string {
	if xdg := os.Getenv("XDG_DATA_HOME"); xdg != "" && filepath.IsAbs(xdg) {
		return filepath.Join(xdg, "context-studio", "lmtx")
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		return filepath.Join(home, ".local", "share", "context-studio", "lmtx")
	}
	return ""
}

func lmtxArchiveName() (string, error) {
	if runtime.GOOS != "linux" {
		return "", errors.New("automatic standalone LMTX provisioning requires Linux (use Docker/Podman on macOS or Windows)")
	}
	musl := false
	if out, err := exec.Command("ldd", "--version").CombinedOutput(); err == nil && strings.Contains(strings.ToLower(string(out)), "musl") {
		musl = true
	}
	switch runtime.GOARCH {
	case "amd64":
		if musl {
			return "context-linuxmusl-64.zip", nil
		}
		return "context-linux-64.zip", nil
	case "arm64":
		if musl {
			return "context-linuxmusl-aarch64.zip", nil
		}
		return "context-linux-aarch64.zip", nil
	default:
		return "", fmt.Errorf("unsupported Linux architecture %q for automatic LMTX bootstrap", runtime.GOARCH)
	}
}

// InstallOfficialLMTX downloads and runs the official Pragma ADE standalone
// ConTeXt LMTX bootstrap into targetDir as an external runtime prerequisite
// (ConTeXt LMTX is GPLv3 software; see docs/foundation/009-licensing.md).
func InstallOfficialLMTX(ctx context.Context, targetDir string, mirrorOverride string, onLog func(string)) (string, error) {
	emit := func(msg string) {
		if onLog != nil {
			onLog(msg)
		}
	}
	targetDir = strings.TrimSpace(targetDir)
	if targetDir == "" {
		targetDir = DefaultLMTXDir()
	}
	if !filepath.IsAbs(targetDir) {
		return "", errors.New("choose an absolute folder path for standalone ConTeXt LMTX")
	}
	home, _ := os.UserHomeDir()
	cleanTarget := filepath.Clean(targetDir)
	if cleanTarget == string(filepath.Separator) || (home != "" && cleanTarget == filepath.Clean(home)) {
		return "", errors.New("choose a dedicated folder for ConTeXt LMTX, not your home or root directory")
	}
	archiveName, err := lmtxArchiveName()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(cleanTarget, 0755); err != nil {
		return "", fmt.Errorf("cannot create LMTX folder: %w", err)
	}
	// If already installed in targetDir, validate and return early or update.
	if resolved, _, checkErr := contextBinary(cleanTarget); checkErr == nil {
		emit("Standalone ConTeXt LMTX is already present at " + resolved + "\n")
		return resolved, nil
	}

	emit("Notice: ConTeXt LMTX is separate GPLv3 software from Pragma ADE, installed as an external runtime tool.\n")
	mirrors := defaultLMTXMirrors
	if strings.TrimSpace(mirrorOverride) != "" {
		mirrors = []string{strings.TrimRight(strings.TrimSpace(mirrorOverride), "/")}
	}

	var zipBytes []byte
	var lastErr error
	client := &http.Client{Timeout: 60 * time.Second}
	for _, base := range mirrors {
		url := base + "/" + archiveName
		emit("Downloading official bootstrap: " + url + " ...\n")
		req, reqErr := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if reqErr != nil {
			lastErr = reqErr
			continue
		}
		resp, doErr := client.Do(req)
		if doErr != nil {
			lastErr = doErr
			emit("Mirror unreachable (" + doErr.Error() + "), trying next...\n")
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(resp.Body, maxBootstrapZipBytes+1))
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			lastErr = fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
			continue
		}
		if readErr != nil || len(data) == 0 || len(data) > maxBootstrapZipBytes {
			lastErr = errors.New("invalid bootstrap archive size")
			continue
		}
		zipBytes = data
		break
	}
	if len(zipBytes) == 0 {
		return "", fmt.Errorf("could not download ConTeXt LMTX bootstrap: %v", lastErr)
	}

	if err := extractBootstrapZip(zipBytes, cleanTarget); err != nil {
		return "", err
	}
	installScript := filepath.Join(cleanTarget, "install.sh")
	if _, err := os.Stat(installScript); err != nil {
		return "", errors.New("bootstrap archive did not contain install.sh")
	}
	if err := os.Chmod(installScript, 0755); err != nil {
		return "", err
	}
	mtxrunInit := filepath.Join(cleanTarget, "bin", "mtxrun")
	if _, err := os.Stat(mtxrunInit); err == nil {
		_ = os.Chmod(mtxrunInit, 0755)
	}

	emit("Running Pragma ADE standalone installer (downloading LMTX tree & formats)...\n")
	installCtx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(installCtx, "/bin/sh", "./install.sh")
	cmd.Dir = cleanTarget
	logWriter := &tailWriter{onWrite: onLog}
	cmd.Stdout = logWriter
	cmd.Stderr = logWriter
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("LMTX installer failed: %w\n%s", err, logWriter.String())
	}

	resolved, _, err := contextBinary(cleanTarget)
	if err != nil {
		return "", fmt.Errorf("installer completed, but LMTX binary validation failed: %w", err)
	}
	emit("ConTeXt LMTX ready at " + resolved + "\n")
	return resolved, nil
}

func extractBootstrapZip(data []byte, dest string) error {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return fmt.Errorf("invalid bootstrap zip: %w", err)
	}
	cleanDest := filepath.Clean(dest)
	for _, f := range reader.File {
		rel := filepath.Clean(filepath.FromSlash(f.Name))
		// Strip top-level context-* prefix if archive nests inside one directory.
		parts := strings.Split(filepath.ToSlash(rel), "/")
		if len(parts) > 1 && strings.HasPrefix(parts[0], "context-") {
			rel = filepath.Join(parts[1:]...)
		}
		if rel == "." || rel == "" || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			continue
		}
		target := filepath.Join(cleanDest, rel)
		if !strings.HasPrefix(target, cleanDest+string(filepath.Separator)) {
			return errors.New("unsafe path inside bootstrap archive")
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0755); err != nil {
				return err
			}
			continue
		}
		if f.Mode()&os.ModeSymlink != 0 {
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		content, readErr := io.ReadAll(io.LimitReader(rc, maxBootstrapZipBytes))
		rc.Close()
		if readErr != nil {
			return readErr
		}
		mode := os.FileMode(0644)
		if strings.HasSuffix(target, ".sh") || strings.Contains(filepath.ToSlash(target), "/bin/") {
			mode = 0755
		}
		if err := os.WriteFile(target, content, mode); err != nil {
			return err
		}
	}
	return nil
}
