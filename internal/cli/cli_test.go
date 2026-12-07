package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCLIDryRunApplyTagsAndExport(t *testing.T) {
	root := t.TempDir()
	run := func(stdin string, args ...string) (int, string, string) {
		var out, errBuf bytes.Buffer
		code := Run(context.Background(), Config{
			ProjectsDir: root,
			In:          strings.NewReader(stdin),
			Out:         &out,
			Err:         &errBuf,
			IsTTY:       false,
		}, args)
		return code, out.String(), errBuf.String()
	}

	// 1. Projects list & create
	code, out, _ := run("", "projects", "list", "--json")
	if code != ExitOK || !strings.Contains(out, `"main"`) {
		t.Fatalf("projects list failed (%d): %s", code, out)
	}
	code, out, _ = run("", "projects", "create", "--name", "Research Monograph", "--json")
	if code != ExitOK || !strings.Contains(out, "Research Monograph") {
		t.Fatalf("projects create failed (%d): %s", code, out)
	}

	// 2. Pages dry-run by default, then --apply, plus conflict code 3
	code, out, _ = run("", "pages", "edit", "--page", "body", "--title", "Dry Run Title", "--json")
	if code != ExitOK || !strings.Contains(out, `"dry_run": true`) {
		t.Fatalf("expected dry_run (%d): %s", code, out)
	}
	code, out, _ = run("", "pages", "get", "--page", "body", "--json")
	if code != ExitOK || strings.Contains(out, "Dry Run Title") {
		t.Fatalf("dry-run mutated disk: %s", out)
	}

	code, out, _ = run("Updated from stdin pipe.", "pages", "edit", "--page", "body", "--title", "Applied Title", "--stdin", "--apply", "--json")
	if code != ExitOK || !strings.Contains(out, `"applied": true`) {
		t.Fatalf("apply failed (%d): %s", code, out)
	}
	code, out, _ = run("", "pages", "edit", "--page", "body", "--title", "Stale", "--revision", "0", "--apply", "--json")
	if code != ExitConflict {
		t.Fatalf("expected conflict exit code 3, got %d (%s)", code, out)
	}

	// 3. Tags set & export ZIP
	code, out, _ = run("", "tags", "set", "--category", "theme", "--tag", "warm", "--apply", "--json")
	if code != ExitOK || !strings.Contains(out, `"warm"`) {
		t.Fatalf("tags set failed (%d): %s", code, out)
	}
	zipFile := filepath.Join(t.TempDir(), "out.zip")
	code, out, _ = run("", "export", "-o", zipFile, "--json")
	if code != ExitOK {
		t.Fatalf("export failed (%d): %s", code, out)
	}
	if info, err := os.Stat(zipFile); err != nil || info.Size() == 0 {
		t.Fatalf("missing exported zip: %v", err)
	}

	// 4. Doctor returns prerequisite code 2 when compiler is missing
	t.Setenv("CONTEXT_STUDIO_CONTEXT_ROOT", filepath.Join(t.TempDir(), "no-lmtx"))
	code, out, _ = run("", "doctor", "--json")
	if code != ExitPrerequisite {
		t.Fatalf("expected exit code 2 for missing compiler, got %d (%s)", code, out)
	}
	var doc map[string]any
	if err := json.Unmarshal([]byte(out), &doc); err != nil || doc["ok"] != false {
		t.Fatalf("invalid doctor JSON: %v %s", err, out)
	}
}
