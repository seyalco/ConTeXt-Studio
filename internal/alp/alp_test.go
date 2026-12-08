package alp

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigLedgerReconcileAndSecurity(t *testing.T) {
	dir := t.TempDir()

	// Reject unsafe paths and flag-like remotes
	if _, err := SaveConfig(dir, Config{DesignLogDir: "../escape"}); err == nil {
		t.Fatal("accepted path traversal in design_log_dir")
	}
	if _, err := SaveConfig(dir, Config{ExportRemote: "--evil-flag"}); err == nil {
		t.Fatal("accepted flag-prefixed export_remote")
	}

	cfg, err := SaveConfig(dir, Config{
		DesignLogDir:  "design-log",
		ExportRemote:  "s3:book-assets/exported",
		RawRemote:     "dropbox:book-assets/raw",
		AllowedActors: "seyalco,github-actions[bot]",
		MaxBackups:    3,
		Author:        "@seyalco",
	})
	if err != nil {
		t.Fatal(err)
	}
	loaded, configured, err := LoadConfig(dir)
	if err != nil || !configured || loaded.ExportRemote != "s3:book-assets/exported" || loaded.Author != "@seyalco" {
		t.Fatalf("unexpected loaded config: %+v configured=%v err=%v", loaded, configured, err)
	}

	// Reconcile two assets (image + font) and verify ledger creation + SHA-256 + ConTeXt snippets
	imgData := []byte("fake-png-bytes-v1")
	fontData := []byte("fake-ttf-bytes-v1")
	assets := []AssetInput{
		{
			ID:           "a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png",
			Name:         "architecture.png",
			MediaType:    "image/png",
			Size:         len(imgData),
			Data:         imgData,
			RelativePath: "sources/folders/figures/a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png",
			InUse:        true,
		},
		{
			ID:           "11223344556677881122334455667788.ttf",
			Name:         "Vazirmatn.ttf",
			MediaType:    "font/ttf",
			Size:         len(fontData),
			Data:         fontData,
			RelativePath: "sources/fonts/11223344556677881122334455667788.ttf",
		},
	}

	status, err := Reconcile(dir, assets)
	if err != nil {
		t.Fatal(err)
	}
	if status.LedgerCount != 2 || len(status.Assets) != 2 {
		t.Fatalf("expected 2 ledger records, got %+v", status)
	}
	imgRec := status.Assets[0]
	if imgRec.RelativePath != "sources/folders/figures/a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png" {
		t.Fatalf("unexpected relative path: %s", imgRec.RelativePath)
	}
	if imgRec.ExportURL != "s3:book-assets/exported/sources/folders/figures/a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png" {
		t.Fatalf("unexpected export URL: %s", imgRec.ExportURL)
	}
	if !strings.Contains(imgRec.ConTeXtSnippet, `\externalfigure[sources/folders/figures/a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png]`) {
		t.Fatalf("unexpected snippet: %s", imgRec.ConTeXtSnippet)
	}
	ledgerRaw, err := os.ReadFile(filepath.Join(dir, filepath.FromSlash(imgRec.LedgerPath)))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(ledgerRaw), "TARGET_EXPORT_PATH: sources/folders/figures/a1b2c3d4e5f6a1b2c3d4e5f6a1b2c3d4.png") ||
		!strings.Contains(string(ledgerRaw), "EXPORT_SHA256: "+SHA256Hex(imgData)) {
		t.Fatalf("ledger content mismatch:\n%s", string(ledgerRaw))
	}

	// Verify sync=verify and sync=pull skip up-to-date local files cleanly
	verifyRes, err := Sync(context.Background(), dir, "verify", assets)
	if err != nil || verifyRes.Verified != 2 {
		t.Fatalf("verify failed: %+v %v", verifyRes, err)
	}
	pullRes, err := Sync(context.Background(), dir, "pull", assets)
	if err != nil || pullRes.Verified != 2 || len(pullRes.Errors) != 0 {
		t.Fatalf("pull up-to-date failed: %+v %v", pullRes, err)
	}

	// Removing an asset cleans up its ledger on next reconcile
	status2, err := Reconcile(dir, assets[:1])
	if err != nil || status2.LedgerCount != 1 {
		t.Fatalf("expected 1 ledger after deletion, got %+v %v", status2, err)
	}
	if _, err := os.Stat(filepath.Join(dir, filepath.FromSlash(LedgerRelPath(cfg, assets[1].RelativePath)))); !os.IsNotExist(err) {
		t.Fatal("expected deleted asset ledger to be removed")
	}
}
