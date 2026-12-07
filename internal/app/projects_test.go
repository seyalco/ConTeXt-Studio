package app

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

func TestProjectsMigrateOnceAndIsolateStores(t *testing.T) {
	legacy := t.TempDir()
	original := workspace.Default()
	original.Books[0].Title = "Preserved book"
	original.Revision = 42
	data, _ := json.MarshalIndent(original, "", "  ")
	if err := os.WriteFile(filepath.Join(legacy, "workspace.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(legacy, "assets"), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(legacy, "assets", "fixture.png"), []byte("resource"), 0600); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(legacy, "projects")
	projects, err := OpenProjects(root, legacy, &captureRunner{})
	if err != nil {
		t.Fatal(err)
	}
	copied, _ := os.ReadFile(filepath.Join(root, "main", "workspace.json"))
	if !bytes.Equal(copied, data) {
		t.Fatal("migration changed JSON")
	}
	asset, _ := os.ReadFile(filepath.Join(root, "main", "assets", "fixture.png"))
	if string(asset) != "resource" {
		t.Fatal("missing asset")
	}
	next, err := projects.Create("کتاب مستقل")
	if err != nil {
		t.Fatal(err)
	}
	main, _ := projects.Service("main")
	other, _ := projects.Service(next.ID)
	a, _ := main.Workspace()
	b, _ := other.Workspace()
	if a.Books[0].Title != "Preserved book" || b.Books[0].Title == a.Books[0].Title {
		t.Fatal("projects share content")
	}
	b.Books[0].Title = "Changed independently"
	if _, err = other.Save(b); err != nil {
		t.Fatal(err)
	}
	if _, err = other.Asset("fixture.png"); err == nil {
		t.Fatal("projects share assets")
	}
	still, _ := main.Workspace()
	if still.Revision != 42 {
		t.Fatal("save leaked into main")
	}
	again, err := OpenProjects(root, legacy, &captureRunner{})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := again.Service(next.ID)
	if err != nil {
		t.Fatal(err)
	}
	loaded, _ := svc.Workspace()
	if loaded.Books[0].Title != "Changed independently" {
		t.Fatal("restart lost project")
	}
	unchanged, _ := os.ReadFile(filepath.Join(legacy, "workspace.json"))
	if !bytes.Equal(unchanged, data) {
		t.Fatal("legacy data changed")
	}
	if _, err = projects.Service("../main"); err == nil {
		t.Fatal("accepted traversal")
	}
	if err = os.Symlink(filepath.Join(root, "main"), filepath.Join(root, "linked")); err != nil {
		t.Fatal(err)
	}
	if _, err = projects.Service("linked"); err == nil {
		t.Fatal("accepted symlink project")
	}
}
func TestCorruptLegacyDoesNotPublishPartialProject(t *testing.T) {
	legacy := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(legacy, "workspace.json"), []byte("broken"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenProjects(root, legacy, &captureRunner{}); err == nil {
		t.Fatal("accepted corrupt legacy")
	}
	if _, err := os.Stat(filepath.Join(root, "main")); !os.IsNotExist(err) {
		t.Fatal("published partial migration")
	}
}

func TestWelcomeSeedPreservesUserChanges(t *testing.T) {
	root := t.TempDir()
	projects, err := OpenProjects(root, "", &captureRunner{})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := projects.Service("welcome")
	if err != nil {
		t.Fatal(err)
	}
	w, err := svc.Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Templates[0].Components) < 3 {
		t.Fatal("missing showcase components")
	}
	w.Books[0].Title = "My edited Welcome"
	if _, err = svc.Save(w); err != nil {
		t.Fatal(err)
	}
	again, err := OpenProjects(root, "", &captureRunner{})
	if err != nil {
		t.Fatal(err)
	}
	svc, _ = again.Service("welcome")
	w, err = svc.Workspace()
	if err != nil {
		t.Fatal(err)
	}
	if w.Books[0].Title != "My edited Welcome" {
		t.Fatal("reseeded user project")
	}
}
