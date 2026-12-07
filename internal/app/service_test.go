package app

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

type blockingRunner struct {
	entered chan struct{}
	release chan struct{}
}

func (b blockingRunner) Build(ctx context.Context, _ build.Input) (build.Result, error) {
	close(b.entered)
	select {
	case <-b.release:
		return build.Result{Log: "done"}, nil
	case <-ctx.Done():
		return build.Result{}, ctx.Err()
	}
}
func TestBusyBuildDoesNotCreateAnotherJob(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := blockingRunner{make(chan struct{}), make(chan struct{})}
	s := New(store, runner)
	done := make(chan error, 1)
	go func() { _, err := s.Build(context.Background(), "welcome", 0); done <- err }()
	<-runner.entered
	if _, err := s.Build(context.Background(), "welcome", 0); !errors.Is(err, ErrBusy) {
		t.Fatalf("wanted busy, got %v", err)
	}
	close(runner.release)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}

type captureRunner struct{ input build.Input }

func (c *captureRunner) Build(_ context.Context, input build.Input) (build.Result, error) {
	c.input = input
	return build.Result{Log: "fixture"}, nil
}
func TestProjectExportAndBuildIncludeImages(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &captureRunner{}
	s := New(store, runner)
	var encoded bytes.Buffer
	if err = png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	asset, err := s.UploadAsset("image.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	unused, err := s.UploadAsset("unused.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	w, _ := s.Workspace()
	w.Books[0].Entries[0].Sections[0].Document.Content = append(w.Books[0].Entries[0].Sections[0].Document.Content, workspace.Node{Type: "figure", Attrs: &workspace.Attributes{AssetID: asset.ID, Caption: "A figure", Width: 80}})
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Build(context.Background(), "welcome", w.Revision); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(runner.input.Files["sources/images/"+asset.ID], encoded.Bytes()) {
		t.Fatal("build omitted image")
	}
	data, err := s.Export("welcome", w.Revision)
	if err != nil {
		t.Fatal(err)
	}
	archive, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]bool{}
	for _, f := range archive.File {
		files[f.Name] = true
	}
	for _, name := range []string{"main.tex", "setups/layout.tex", "setups/typography.tex", "section/en/body.tex", "sources/images/" + asset.ID, "project.json"} {
		if !files[name] {
			t.Fatalf("export lacks %s", name)
		}
	}
	if files["sources/images/"+unused.ID] {
		t.Fatal("structured export included an unrelated image")
	}
	if _, err = s.Export("welcome", 0); !errors.Is(err, workspace.ErrConflict) {
		t.Fatal("accepted stale export")
	}
}

func TestPDFNamesEncodeWholeTuple(t *testing.T) {
	seen := map[string]bool{}
	for _, tuple := range [][4]string{{"a-b", "book", "c", "d"}, {"a", "book", "c", "b-d"}, {"a", "book", "c-d", "b"}, {"a", "cover", "c-d", "b"}, {"a", "template-cover", "c-d", "b"}} {
		name := pdfName(tuple[0], tuple[1], tuple[2], tuple[3])
		if seen[name] {
			t.Fatal("variant filename collision")
		}
		seen[name] = true
	}
}

type successfulRunner struct{ inputs []build.Input }

func (r *successfulRunner) Build(_ context.Context, input build.Input) (build.Result, error) {
	r.inputs = append(r.inputs, input)
	return build.Result{Success: true, PDF: []byte("%PDF-1.7\n" + input.Source)}, nil
}
func TestBuildsRetainIndependentProfilesAndCoverTargets(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &successfulRunner{}
	s := New(store, runner)
	w, _ := s.Workspace()
	w.Books[0].Entries[0].Cover = workspace.Cover{Enabled: true, Title: "An author cover"}
	w.Templates[0].CoverDefaults = workspace.Cover{Title: "A template cover"}
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range []struct{ target, output string }{{"book", "reading"}, {"book", "print"}, {"cover", "reading"}, {"template-cover", "reading"}} {
		result, err := s.BuildOutput(context.Background(), "welcome", w.Revision, item.target, item.output, "en")
		if err != nil || !result.Success || result.PDFURL == nil {
			t.Fatal("build failed", err)
		}
		f, err := s.PDFTarget("welcome", item.target, item.output, "en")
		if err != nil {
			t.Fatal("missing variant PDF", err)
		}
		f.Close()
		if item.target != "book" {
			for path, data := range runner.inputs[len(runner.inputs)-1].Files {
				if bytes.Contains(data, []byte("Your words belong here")) {
					t.Fatal("cover leaked body", path)
				}
			}
		}
	}
	if _, err := s.BuildOutput(context.Background(), "welcome", w.Revision, "book", "missing", "en"); err == nil {
		t.Fatal("accepted unknown output")
	}
	if _, err := s.BuildOutput(context.Background(), "welcome", w.Revision, "book", "reading", "missing"); err == nil {
		t.Fatal("accepted unknown entry")
	}
}

func TestTagPDFsStayIndependentAndConflictsStopBeforeRunner(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &successfulRunner{}
	s := New(store, runner)
	w, _ := s.Workspace()
	w.Templates[0].TagCategories = []workspace.TagCategory{{ID: "edition", Name: "Edition", Tags: []workspace.Tag{{ID: "a", Name: "A"}, {ID: "b", Name: "B"}}}}
	w.Books[0].Tags = map[string]string{"edition": "a"}
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	result, err := s.Build(context.Background(), "welcome", w.Revision)
	if err != nil || !result.Success {
		t.Fatal(err)
	}
	// Another valid selection must not restore the previous edition's PDF.
	w.Books[0].Tags["edition"] = "b"
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	if f, err := s.PDFTarget("welcome", "book", "reading", "en"); err == nil {
		f.Close()
		t.Fatal("restored a different edition")
	}
	f, err := s.PDFTarget("welcome", "book", "reading", "en", `{"edition":"a"}`)
	if err != nil {
		t.Fatal("lost previous edition", err)
	}
	f.Close()
	w.Templates[0].FileVariants = map[string][]workspace.FileVariant{"cover": {{ID: "one", Tags: []string{"output:print"}}, {ID: "two", Tags: []string{"output:print"}}}}
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	// A conflict in an inactive output must not prevent the selected reading build.
	if _, err = s.Build(context.Background(), "welcome", w.Revision); err != nil {
		t.Fatal("inactive output interfered", err)
	}
	count := len(runner.inputs)
	if _, err = s.BuildOutput(context.Background(), "welcome", w.Revision, "book", "print", "en"); err == nil {
		t.Fatal("ambiguous file compiled")
	}
	if len(runner.inputs) != count {
		t.Fatal("runner invoked on unresolved conditions")
	}
	if _, err = s.Export("welcome", w.Revision); err == nil {
		t.Fatal("export hid an unresolved variant")
	}
}
func TestResourceFolderMovesRoundTripThroughBuildAndExport(t *testing.T) {
	store, _ := workspace.Open(t.TempDir())
	runner := &captureRunner{}
	s := New(store, runner)
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	asset, err := s.UploadAsset("figure.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	w, _ := s.Workspace()
	w.Templates[0].Folders = []workspace.AssetFolder{{ID: "en", Name: "en", Tags: []string{"language:en"}}, {ID: "figures", Name: "figures", ParentID: "en"}}
	w.Templates[0].AssetFolders = map[string]string{asset.ID: "figures"}
	w.Books[0].Entries[0].Sections[0].Document.Content = append(w.Books[0].Entries[0].Sections[0].Document.Content, workspace.Node{Type: "figure", Attrs: &workspace.Attributes{AssetID: asset.ID, Width: 80}})
	w, err = s.Save(w)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = s.Build(context.Background(), "welcome", w.Revision); err != nil {
		t.Fatal(err)
	}
	path := "sources/folders/en/figures/" + asset.ID
	if !bytes.Equal(runner.input.Files[path], encoded.Bytes()) {
		t.Fatal("build lost organized resource")
	}
	if !bytes.Contains(runner.input.Files["section/en/body.tex"], []byte(path)) {
		t.Fatal("figure reference was not remapped")
	}
	archiveData, err := s.Export("welcome", w.Revision)
	if err != nil {
		t.Fatal(err)
	}
	archive, _ := zip.NewReader(bytes.NewReader(archiveData), int64(len(archiveData)))
	found := false
	for _, file := range archive.File {
		if file.Name == path {
			found = true
		}
		if file.Name == "sources/images/"+asset.ID {
			t.Fatal("export duplicated organized resource")
		}
	}
	if !found {
		t.Fatal("export omitted organized resource")
	}
}

func TestOutputsFolderAndLegacyPDF(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &outputFixtureRunner{}
	s := New(store, runner)
	b := workspace.Default().Books[0]
	old := pdfName(b.ID, "book", b.OutputID, b.EntryID, tagSelectionKey(b.Tags))
	if err = os.WriteFile(filepath.Join(store.Dir(), old), []byte("%PDF-old"), 0600); err != nil {
		t.Fatal(err)
	}
	f, err := s.PDF(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	oldData, _ := io.ReadAll(f)
	f.Close()
	if string(oldData) != "%PDF-old" {
		t.Fatal("legacy PDF unreadable")
	}
	if _, err = s.Build(context.Background(), b.ID, 0); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(store.Dir(), "outputs", old))
	if err != nil || string(data) != "%PDF-new" {
		t.Fatal("new PDF not stored in outputs", err)
	}
	f, err = s.PDF(b.ID)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	newData, _ := io.ReadAll(f)
	if string(newData) != "%PDF-new" {
		t.Fatal("new output not preferred")
	}
}

type outputFixtureRunner struct{}

func (*outputFixtureRunner) Build(_ context.Context, _ build.Input) (build.Result, error) {
	return build.Result{Success: true, PDF: []byte("%PDF-new")}, nil
}

func TestDeleteAndRenameAssetChecksUsage(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	s := New(store, &captureRunner{})
	var encoded bytes.Buffer
	if err = png.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	used, err := s.UploadAsset("used.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	unused, err := s.UploadAsset("unused.png", encoded.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	w, _ := s.Workspace()
	w.Books[0].Entries[0].Sections[0].Document.Content = append(
		w.Books[0].Entries[0].Sections[0].Document.Content,
		workspace.Node{Type: "figure", Attrs: &workspace.Attributes{AssetID: used.ID, Width: 80}},
	)
	w.Templates[0].Folders = []workspace.AssetFolder{{ID: "figs", Name: "figs"}}
	w.Templates[0].AssetFolders = map[string]string{unused.ID: "figs"}
	if _, err = s.Save(w); err != nil {
		t.Fatal(err)
	}
	if err = s.DeleteAsset(used.ID); !errors.Is(err, ErrAssetInUse) {
		t.Fatalf("expected ErrAssetInUse, got %v", err)
	}
	renamed, err := s.RenameAsset(unused.ID, "diagram-clean.png")
	if err != nil || renamed.Name != "diagram-clean.png" {
		t.Fatalf("rename failed: %+v %v", renamed, err)
	}
	if err = s.DeleteAsset(unused.ID); err != nil {
		t.Fatalf("delete unused failed: %v", err)
	}
	after, _ := s.Workspace()
	if _, exists := after.Templates[0].AssetFolders[unused.ID]; exists {
		t.Fatal("deleted asset remained in AssetFolders")
	}
}
