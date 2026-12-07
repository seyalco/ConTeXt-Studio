package server

import (
	"encoding/json"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

func TestProjectRoutingPinsWritesAndPDFs(t *testing.T) {
	projects, err := app.OpenProjects(t.TempDir(), "", &fakeRunner{})
	if err != nil {
		t.Fatal(err)
	}
	h := NewProjects(projects, fstest.MapFS{}, "127.0.0.1:3321", "")
	created := call(h, "POST", "/api/projects", []byte(`{"name":"Second project"}`))
	if created.Code != 201 {
		t.Fatal(created.Body.String())
	}
	var info app.ProjectInfo
	if err = json.Unmarshal(created.Body.Bytes(), &info); err != nil {
		t.Fatal(err)
	}
	query := "?project=" + info.ID
	read := call(h, "GET", "/api/workspace"+query, nil)
	var w workspace.Workspace
	if err = json.Unmarshal(read.Body.Bytes(), &w); err != nil {
		t.Fatal(err)
	}
	w.Books[0].Title = "Second only"
	data, _ := json.Marshal(w)
	if response := call(h, "PUT", "/api/workspace"+query, data); response.Code != 200 {
		t.Fatal(response.Body.String())
	}
	main := call(h, "GET", "/api/workspace", nil)
	if strings.Contains(main.Body.String(), "Second only") {
		t.Fatal("cross-project write")
	}
	build := call(h, "POST", "/api/build"+query, []byte(`{"book_id":"welcome","revision":2}`))
	if build.Code != 200 {
		t.Fatal(build.Body.String())
	}
	var result app.BuildResult
	if err = json.Unmarshal(build.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.PDFURL == nil || !strings.Contains(*result.PDFURL, "project="+info.ID) {
		t.Fatal("PDF link not pinned")
	}
	if pdf := call(h, "GET", *result.PDFURL, nil); pdf.Code != 200 {
		t.Fatal(pdf.Body.String())
	}
	if pdf := call(h, "GET", "/api/pdf/welcome", nil); pdf.Code != 404 {
		t.Fatal("cross-project PDF")
	}
	if invalid := call(h, "PUT", "/api/workspace?project=missing", data); invalid.Code != 404 {
		t.Fatal("invalid project fell back to main")
	}
}
