package install

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestInstallInspectAndCompleteUninstall(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux freedesktop installer test")
	}
	tmp := t.TempDir()
	binDir := filepath.Join(tmp, "bin")
	dataDir := filepath.Join(tmp, "share")
	projectsDir := filepath.Join(tmp, "projects")
	t.Setenv("XDG_BIN_HOME", binDir)
	t.Setenv("XDG_DATA_HOME", dataDir)

	fakeBin := filepath.Join(tmp, "context-studio-src")
	if err := os.WriteFile(fakeBin, []byte("#!/bin/sh\necho studio\n"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(projectsDir, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projectsDir, "sentinel.txt"), []byte("keep"), 0600); err != nil {
		t.Fatal(err)
	}

	// 1. Install per-user desktop entry, binary, and icons
	receipt, err := InstallUserDesktop(fakeBin)
	if err != nil {
		t.Fatalf("InstallUserDesktop failed: %v", err)
	}
	if len(receipt.Installed) < 9 {
		t.Fatalf("expected binary + 7 icons + desktop entry, got %v", receipt.Installed)
	}
	desktopBytes, err := os.ReadFile(filepath.Join(dataDir, "applications", "context-studio.desktop"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(desktopBytes), "Exec="+filepath.Join(binDir, "context-studio")+" installer --uninstall") {
		t.Fatalf("desktop entry missing absolute uninstall action: %s", string(desktopBytes))
	}

	// 2. Inspect verifies everything is installed
	status := Inspect(projectsDir)
	if !status.UserBinInstalled || !status.UserDesktopInstalled || !status.IconsInstalled || !status.ProjectsExist {
		t.Fatalf("unexpected status after install: %+v", status)
	}

	// 3. Partial uninstall preserves projects when RemoveProjects is false
	managedLMTX := filepath.Join(dataDir, "context-studio", "lmtx")
	if err := os.MkdirAll(managedLMTX, 0755); err != nil {
		t.Fatal(err)
	}
	unReceipt, err := Uninstall(projectsDir, UninstallOptions{
		RemoveBinary:      true,
		RemoveDesktop:     true,
		RemoveManagedLMTX: true,
		RemoveProjects:    false,
	})
	if err != nil {
		t.Fatalf("Uninstall failed: %v", err)
	}
	if len(unReceipt.Removed) < 10 {
		t.Fatalf("expected removed items, got %v", unReceipt.Removed)
	}
	if !fileExists(filepath.Join(projectsDir, "sentinel.txt")) {
		t.Fatal("projects folder was removed even though RemoveProjects was false")
	}
	afterPartial := Inspect(projectsDir)
	if afterPartial.UserBinInstalled || afterPartial.UserDesktopInstalled || afterPartial.ManagedLMTXInstalled {
		t.Fatalf("leftover files after uninstall: %+v", afterPartial)
	}

	// 4. Full uninstall with RemoveProjects=true removes projects folder cleanly
	if _, err := Uninstall(projectsDir, UninstallOptions{RemoveProjects: true}); err != nil {
		t.Fatalf("full project removal failed: %v", err)
	}
	if fileExists(projectsDir) {
		t.Fatal("projects directory still exists after RemoveProjects=true")
	}
}
