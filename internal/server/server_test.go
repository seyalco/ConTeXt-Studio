package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"image"
	"image/png"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

type fakeRunner struct {
	fail   bool
	source string
	files  map[string][]byte
}

func (f *fakeRunner) Build(_ context.Context, input build.Input) (build.Result, error) {
	f.source = input.Source
	f.files = input.Files
	return build.Result{Success: !f.fail, Log: "test runner", PDF: []byte("%PDF-1.7 test fixture")}, nil
}
func fixture(t *testing.T) (http.Handler, *fakeRunner) {
	t.Helper()
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &fakeRunner{}
	return New(app.New(store, runner), fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>ConTeXt Studio</title>")}}, "127.0.0.1:3321", ""), runner
}
func call(h http.Handler, method, path string, data []byte) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, "http://127.0.0.1:3321"+path, bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}
func TestAPIAndConflict(t *testing.T) {
	h, _ := fixture(t)
	initial := call(h, "GET", "/api/workspace", nil)
	if initial.Code != 200 {
		t.Fatal(initial.Body.String())
	}
	var w workspace.Workspace
	if err := json.Unmarshal(initial.Body.Bytes(), &w); err != nil {
		t.Fatal(err)
	}
	w.Books[0].Title = "My book"
	data, _ := json.Marshal(w)
	if got := call(h, "PUT", "/api/workspace", data); got.Code != 200 {
		t.Fatal(got.Body.String())
	}
	if got := call(h, "PUT", "/api/workspace", data); got.Code != 409 {
		t.Fatalf("stale write: %d", got.Code)
	}
	if got := call(h, "PUT", "/api/workspace", append(data, []byte(" {}")...)); got.Code != 400 {
		t.Fatal("accepted trailing JSON")
	}
	if got := call(h, "GET", "/api/missing", nil); got.Code != 404 {
		t.Fatal("unknown API returned app shell")
	}
}
func TestSourceBuildAndFailedBuildKeepsPDF(t *testing.T) {
	h, runner := fixture(t)
	source := call(h, "GET", "/api/source/welcome", nil)
	if source.Code != 200 || !strings.Contains(source.Body.String(), `\starttext`) {
		t.Fatal(source.Body.String())
	}
	result := call(h, "POST", "/api/build", []byte(`{"book_id":"welcome","revision":0}`))
	if result.Code != 200 {
		t.Fatal(result.Body.String())
	}
	if !strings.Contains(string(runner.files["section/en/body.tex"]), "Your words belong here") {
		t.Fatal("runner received wrong snapshot")
	}
	pdf := call(h, "GET", "/api/pdf/welcome", nil)
	if pdf.Code != 200 || !strings.HasPrefix(pdf.Body.String(), "%PDF-") {
		t.Fatal(pdf.Body.String())
	}
	runner.fail = true
	result = call(h, "POST", "/api/build", []byte(`{"book_id":"welcome","revision":0}`))
	if result.Code != 200 || !strings.Contains(result.Body.String(), `"success":false`) {
		t.Fatal(result.Body.String())
	}
	if got := call(h, "GET", "/api/pdf/welcome", nil); got.Body.String() != pdf.Body.String() {
		t.Fatal("failed build replaced successful PDF")
	}
	if got := call(h, "POST", "/api/build", []byte(`{"book_id":"welcome","revision":9}`)); got.Code != 409 {
		t.Fatal("stale build was accepted")
	}
}
func TestGuardsAndEmbeddedUI(t *testing.T) {
	h, _ := fixture(t)
	for _, kind := range []string{"host", "origin", "fetch-site"} {
		t.Run(kind, func(t *testing.T) {
			r := httptest.NewRequest("GET", "http://127.0.0.1:3321/api/workspace", nil)
			switch kind {
			case "host":
				r.Host = "evil.example"
			case "origin":
				r.Header.Set("Origin", "https://evil.example")
			case "fetch-site":
				r.Header.Set("Sec-Fetch-Site", "cross-site")
			}
			out := httptest.NewRecorder()
			h.ServeHTTP(out, r)
			if out.Code != 403 {
				t.Fatalf("status %d", out.Code)
			}
		})
	}
	ui := call(h, "GET", "/", nil)
	if ui.Code != 200 || !strings.Contains(ui.Body.String(), "ConTeXt Studio") {
		t.Fatal(ui.Body.String())
	}
	if ui.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("missing CSP")
	}
	r := httptest.NewRequest("PUT", "http://127.0.0.1:3321/api/workspace", io.NopCloser(strings.NewReader(`{}`)))
	out := httptest.NewRecorder()
	h.ServeHTTP(out, r)
	if out.Code != 400 {
		t.Fatal("accepted non-JSON content type")
	}
}

func TestImageUploadAndRetrieval(t *testing.T) {
	h, _ := fixture(t)
	var imageData bytes.Buffer
	if err := png.Encode(&imageData, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	var body bytes.Buffer
	form := multipart.NewWriter(&body)
	part, err := form.CreateFormFile("file", "book.png")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = part.Write(imageData.Bytes())
	if err = form.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest("POST", "http://127.0.0.1:3321/api/assets", &body)
	req.Header.Set("Content-Type", form.FormDataContentType())
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != 200 {
		t.Fatal(out.Body.String())
	}
	var asset struct {
		ID string `json:"id"`
	}
	if err = json.Unmarshal(out.Body.Bytes(), &asset); err != nil {
		t.Fatal(err)
	}
	got := call(h, "GET", "/api/assets/"+asset.ID, nil)
	if got.Code != 200 || got.Header().Get("Content-Type") != "image/png" || !bytes.Equal(got.Body.Bytes(), imageData.Bytes()) {
		t.Fatal("image retrieval mismatch")
	}
	if got = call(h, "GET", "/api/assets", nil); got.Code != 200 || !strings.Contains(got.Body.String(), "book.png") {
		t.Fatal(got.Body.String())
	}
	if got = call(h, "GET", "/api/export/welcome?revision=0", nil); got.Code != 200 || got.Header().Get("Content-Type") != "application/zip" {
		t.Fatal(got.Body.String())
	}
}

type configurableFixture struct {
	root   string
	source string
	fail   bool
}

func (f *configurableFixture) Configure(root string) error {
	if root == "" {
		return errors.New("folder required")
	}
	f.root = root
	return nil
}
func (f *configurableFixture) ConfigurePath() error {
	f.root = "PATH"
	return nil
}
func (f *configurableFixture) Check(context.Context) build.Readiness {
	return build.Readiness{Ready: f.root != "", Root: f.root, Configurable: true}
}
func (f *configurableFixture) Build(_ context.Context, input build.Input) (build.Result, error) {
	f.source = input.Source
	return build.Result{Success: !f.fail, Log: "fixture", PDF: []byte("%PDF-fixture")}, nil
}
func TestCompilerSetupAndSmokeCheck(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	runner := &configurableFixture{}
	h := New(app.New(store, runner), fstest.MapFS{}, "127.0.0.1:3321", "")
	if got := call(h, "PUT", "/api/compiler", []byte(`{"root":""}`)); got.Code != 400 {
		t.Fatal("accepted empty folder")
	}
	if got := call(h, "PUT", "/api/compiler", []byte(`{"root":"/tmp/context"}`)); got.Code != 200 || runner.root != "/tmp/context" {
		t.Fatal(got.Body.String())
	}
	if got := call(h, "PUT", "/api/compiler", []byte(`{"mode":"path"}`)); got.Code != 200 || runner.root != "PATH" {
		t.Fatal(got.Body.String())
	}
	if got := call(h, "POST", "/api/compiler/test", nil); got.Code != 200 || !strings.Contains(got.Body.String(), `"success":true`) {
		t.Fatal(got.Body.String())
	}
	if !strings.Contains(runner.source, "ConTeXt Studio compiler is ready") || strings.Contains(runner.source, "document.tex") {
		t.Fatal("smoke test used arbitrary source")
	}
	runner.fail = true
	if got := call(h, "POST", "/api/compiler/test", nil); got.Code != 200 || !strings.Contains(got.Body.String(), `"success":false`) {
		t.Fatal(got.Body.String())
	}
}

func TestMissingCompilerDoesNotReportMissingBook(t *testing.T) {
	t.Setenv("CONTEXT_LAB_CONTEXT_ROOT", filepath.Join(t.TempDir(), "missing-context"))
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := New(app.New(store, build.NewCompiler(t.TempDir(), "")), fstest.MapFS{}, "127.0.0.1:3321", "")
	got := call(h, "POST", "/api/build", []byte(`{"book_id":"welcome","revision":0}`))
	if got.Code != 503 || !strings.Contains(got.Body.String(), "LMTX folder") || strings.Contains(got.Body.String(), "Book not found") {
		t.Fatalf("%d %s", got.Code, got.Body.String())
	}
}
