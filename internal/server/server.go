package server

import (
	"bytes"
	"encoding/json"
	"errors"

	"io"
	"io/fs"
	"net/http"
	"os"

	"github.com/seyalco/ConTeXt-Studio/internal/media"
	"strconv"
	"strings"

	"github.com/seyalco/ConTeXt-Studio/internal/alp"
	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/install"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

type Server struct {
	service      *app.Service
	assets       fs.FS
	authority    string
	devOrigin    string
	auth         *Auth
	hostGate     *hostGate
	projectsRoot string
	shutdownFn   func()
}

// WithProjectsRoot informs installer/uninstaller routes of the projects root path.
func WithProjectsRoot(root string) Option {
	return func(s *Server) { s.projectsRoot = root }
}

// WithShutdown allows the standalone graphical installer window to close cleanly.
func WithShutdown(fn func()) Option {
	return func(s *Server) { s.shutdownFn = fn }
}

// New serves one local workspace. Authentication is opt-in through WithAuth;
// without it the server is a single-user local tool, which is the default.
func New(service *app.Service, assets fs.FS, authority, devOrigin string, opts ...Option) http.Handler {
	s := &Server{service: service, assets: assets, authority: authority, devOrigin: devOrigin}
	for _, opt := range opts {
		opt(s)
	}
	mux := http.NewServeMux()
	s.authRoutes(mux)
	mux.HandleFunc("GET /api/workspace", s.read)
	mux.HandleFunc("PUT /api/workspace", s.save)
	mux.HandleFunc("POST /api/build", s.compile)
	mux.HandleFunc("GET /api/build/status", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.service.BuildStatus()) })
	mux.HandleFunc("POST /api/build/cancel", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]bool{"cancelled": s.service.CancelBuild()})
	})
	mux.HandleFunc("GET /api/compiler", func(w http.ResponseWriter, r *http.Request) { writeJSON(w, s.service.CompilerStatus(r.Context())) })
	mux.HandleFunc("PUT /api/compiler", s.configureCompiler)
	mux.HandleFunc("POST /api/compiler/install", s.installCompiler)
	mux.HandleFunc("POST /api/compiler/test", s.testCompiler)
	mux.HandleFunc("GET /api/install/status", s.installStatus)
	mux.HandleFunc("POST /api/install/desktop", s.installDesktop)
	mux.HandleFunc("POST /api/install/uninstall", s.installUninstall)
	mux.HandleFunc("POST /api/install/quit", s.installQuit)
	mux.HandleFunc("GET /api/source/{id}", s.source)
	mux.HandleFunc("GET /api/pdf/{id}", s.pdf)
	mux.HandleFunc("GET /api/assets", s.listAssets)
	mux.HandleFunc("POST /api/assets", s.uploadAsset)
	mux.HandleFunc("GET /api/assets/{id}", s.asset)
	mux.HandleFunc("DELETE /api/assets/{id}", s.deleteAsset)
	mux.HandleFunc("PATCH /api/assets/{id}", s.renameAsset)
	mux.HandleFunc("GET /api/alp/status", s.alpStatus)
	mux.HandleFunc("PUT /api/alp/config", s.alpSaveConfig)
	mux.HandleFunc("POST /api/alp/sync", s.alpSync)
	mux.HandleFunc("GET /api/export/{id}", s.export)
	mux.HandleFunc("GET /api/project/{id}", s.project)
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		writeJSON(w, map[string]string{"status": "ok", "app": "context-studio", "backend": "go", "version": "1.0.0"})
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			http.NotFound(w, r)
			return
		}
		if r.URL.Path == "/" {
			page, err := fs.ReadFile(s.assets, "index.html")
			if err != nil {
				http.Error(w, "Build the interface with: npm --prefix web ci && npm --prefix web run build", http.StatusServiceUnavailable)
				return
			}
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write(s.withAuthAttribute(page, r))
			return
		}
		http.FileServer(http.FS(s.assets)).ServeHTTP(w, r)
	})
	return s.guard(s.guarded(mux))
}
func (s *Server) guard(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'self'; frame-src 'self'; base-uri 'none'; frame-ancestors 'none'")
		gate := s.hostGate
		if gate == nil {
			gate = newHostGate(s.authority, s.devOrigin)
		}
		if !gate.hostOK(r.Host) {
			http.Error(w, "Untrusted host", http.StatusForbidden)
			return
		}
		origin := r.Header.Get("Origin")
		if !gate.originOK(origin) {
			http.Error(w, "Untrusted origin", http.StatusForbidden)
			return
		}
		// With a session cookie in play, a state-changing request must carry an
		// Origin we recognise. Browsers always send it for cross-site calls, so
		// its absence means the request did not come from our own interface.
		if s.auth != nil && s.auth.Required && origin == "" && mutating(r.Method) {
			http.Error(w, "Missing origin", http.StatusForbidden)
			return
		}
		if r.Header.Get("Sec-Fetch-Site") == "cross-site" {
			http.Error(w, "Cross-site requests are not permitted", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	_ = json.NewEncoder(w).Encode(v)
}

// withAuthAttribute stamps the sign-in state onto the served shell's root
// element. The interface reads it synchronously before its first render, so a
// local installation paints the workspace with no extra round trip, and an
// exposed one never flashes the workspace while the session is still unknown.
func (s *Server) withAuthAttribute(page []byte, r *http.Request) []byte {
	state := "off"
	if s.auth != nil {
		state = "out"
		if s.auth.identify(r) != nil {
			state = "in"
		}
	}
	return bytes.Replace(page, []byte("<html"), []byte(`<html data-auth="`+state+`"`), 1)
}
func decode(w http.ResponseWriter, r *http.Request, v any) error {
	if strings.Split(r.Header.Get("Content-Type"), ";")[0] != "application/json" {
		return errors.New("expected application/json")
	}
	r.Body = http.MaxBytesReader(w, r.Body, workspace.MaxBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(v); err != nil {
		return err
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return errors.New("expected a single JSON object")
	}
	return nil
}
func (s *Server) read(w http.ResponseWriter, r *http.Request) {
	value, err := s.service.Workspace()
	if err != nil {
		http.Error(w, "Cannot read workspace", 500)
		return
	}
	writeJSON(w, value)
}
func (s *Server) save(w http.ResponseWriter, r *http.Request) {
	var value workspace.Workspace
	if err := decode(w, r, &value); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := value.Normalize(); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	result, err := s.service.Save(value)
	if errors.Is(err, workspace.ErrConflict) {
		http.Error(w, err.Error(), 409)
		return
	}
	if err != nil {
		http.Error(w, "Cannot save workspace: "+err.Error(), 500)
		return
	}
	writeJSON(w, result)
}
func (s *Server) source(w http.ResponseWriter, r *http.Request) {
	source, err := s.service.Source(r.PathValue("id"))
	if err != nil {
		http.Error(w, "Book not found", 404)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = io.WriteString(w, source)
}
func (s *Server) compile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		BookID   string `json:"book_id"`
		Revision uint64 `json:"revision"`
		Target   string `json:"target"`
		OutputID string `json:"output_id"`
		EntryID  string `json:"entry_id"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if req.Target == "" {
		req.Target = "book"
	}
	if req.Target != "book" && req.Target != "cover" && req.Target != "template-cover" {
		http.Error(w, "Unknown build target", 400)
		return
	}
	result, err := s.service.BuildOutput(r.Context(), req.BookID, req.Revision, req.Target, req.OutputID, req.EntryID)
	if errors.Is(err, workspace.ErrConflict) || errors.Is(err, app.ErrBusy) {
		http.Error(w, err.Error(), 409)
		return
	}
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Book not found", 404)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 503)
		return
	}
	writeJSON(w, result)
}
func (s *Server) pdf(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !workspace.ValidID(id) {
		http.NotFound(w, r)
		return
	}
	target := r.URL.Query().Get("target")
	if target == "" {
		target = "book"
	}
	selections := []string{}
	if r.URL.Query().Has("tags") {
		selections = append(selections, r.URL.Query().Get("tags"))
	}
	f, err := s.service.PDFTarget(id, target, r.URL.Query().Get("output_id"), r.URL.Query().Get("entry_id"), selections...)
	if err != nil {
		http.Error(w, "No successful PDF yet", 404)
		return
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "application/pdf")
	http.ServeContent(w, r, id+".pdf", info.ModTime(), f)
}

func (s *Server) listAssets(w http.ResponseWriter, r *http.Request) {
	assets, err := s.service.Assets()
	if err != nil {
		http.Error(w, "Cannot read media library", 500)
		return
	}
	writeJSON(w, assets)
}
func (s *Server) uploadAsset(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, media.MaxFileBytes+(64<<10))
	if err := r.ParseMultipartForm(1 << 20); err != nil {
		http.Error(w, "Upload a PNG, JPEG, TTF, or OTF file up to 5 MiB", 400)
		return
	}
	defer r.MultipartForm.RemoveAll()
	file, header, err := r.FormFile("file")
	if err != nil {
		http.Error(w, "An asset file is required", 400)
		return
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, media.MaxFileBytes+1))
	if err != nil {
		http.Error(w, "Cannot read upload", 400)
		return
	}
	result, err := s.service.UploadAsset(header.Filename, data)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, result)
}
func (s *Server) asset(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	data, err := s.service.Asset(id)
	if err != nil {
		http.NotFound(w, r)
		return
	}
	mime := "image/png"
	if strings.HasSuffix(id, ".ttf") {
		mime = "font/ttf"
	}
	if strings.HasSuffix(id, ".otf") {
		mime = "font/otf"
	}
	if strings.HasSuffix(id, ".jpg") {
		mime = "image/jpeg"
	}
	w.Header().Set("Content-Type", mime)
	_, _ = w.Write(data)
}
func (s *Server) deleteAsset(w http.ResponseWriter, r *http.Request) {
	err := s.service.DeleteAsset(r.PathValue("id"))
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Asset not found", http.StatusNotFound)
		return
	}
	if errors.Is(err, app.ErrAssetInUse) {
		http.Error(w, err.Error(), http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]bool{"deleted": true})
}
func (s *Server) renameAsset(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	asset, err := s.service.RenameAsset(r.PathValue("id"), req.Name)
	if errors.Is(err, os.ErrNotExist) {
		http.Error(w, "Asset not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, asset)
}
func (s *Server) export(w http.ResponseWriter, r *http.Request) {
	revision, err := strconv.ParseUint(r.URL.Query().Get("revision"), 10, 64)
	if err != nil {
		http.Error(w, "A saved workspace revision is required", 400)
		return
	}
	lightweight := r.URL.Query().Get("alp") == "1" || strings.EqualFold(r.URL.Query().Get("alp"), "true")
	var data []byte
	if lightweight {
		data, err = s.service.ExportLightweightALP(r.PathValue("id"), revision)
	} else {
		data, err = s.service.Export(r.PathValue("id"), revision)
	}
	if errors.Is(err, workspace.ErrConflict) {
		http.Error(w, err.Error(), 409)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	filename := "context-studio-project.zip"
	if lightweight {
		filename = "context-studio-alp-git.zip"
	}
	w.Header().Set("Content-Type", "application/zip")
	w.Header().Set("Content-Disposition", `attachment; filename="`+filename+`"`)
	_, _ = w.Write(data)
}

func (s *Server) alpStatus(w http.ResponseWriter, r *http.Request) {
	status, err := s.service.ALPStatus()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	writeJSON(w, status)
}

func (s *Server) alpSaveConfig(w http.ResponseWriter, r *http.Request) {
	var cfg alp.Config
	if err := decode(w, r, &cfg); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	status, err := s.service.SaveALPConfig(cfg)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, status)
}

func (s *Server) alpSync(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Direction string `json:"direction"`
	}
	if r.ContentLength != 0 {
		if err := decode(w, r, &req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
	}
	result, status, err := s.service.SyncALP(r.Context(), req.Direction)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{
		"result": result,
		"status": status,
	})
}

func (s *Server) project(w http.ResponseWriter, r *http.Request) {
	target := r.URL.Query().Get("target")
	if target == "" {
		target = "book"
	}
	files, err := s.service.ProjectFiles(r.PathValue("id"), target)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, files)
}

func (s *Server) configureCompiler(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	var req struct {
		Root string `json:"root"`
		Mode string `json:"mode"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	var err error
	if strings.EqualFold(strings.TrimSpace(req.Mode), "path") {
		err = s.service.ConfigureCompilerPath()
	} else {
		err = s.service.ConfigureCompiler(req.Root)
	}
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	writeJSON(w, s.service.CompilerStatus(r.Context()))
}
func (s *Server) installCompiler(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	var req struct {
		Root string `json:"root"`
	}
	if r.ContentLength != 0 {
		if err := decode(w, r, &req); err != nil {
			http.Error(w, err.Error(), 400)
			return
		}
	}
	status, err := s.service.InstallCompiler(r.Context(), req.Root)
	if err != nil {
		http.Error(w, err.Error(), http.StatusServiceUnavailable)
		return
	}
	writeJSON(w, status)
}
func (s *Server) testCompiler(w http.ResponseWriter, r *http.Request) {
	result, err := s.service.TestCompiler(r.Context())
	if err != nil {
		http.Error(w, err.Error(), 503)
		return
	}
	writeJSON(w, result)
}

func (s *Server) installStatus(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	writeJSON(w, map[string]any{
		"install":  install.Inspect(s.projectsRoot),
		"compiler": s.service.CompilerStatus(r.Context()),
		"can_quit": s.shutdownFn != nil,
	})
}

func (s *Server) installDesktop(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	receipt, err := install.InstallUserDesktop("")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{
		"receipt":  receipt,
		"install":  install.Inspect(s.projectsRoot),
		"compiler": s.service.CompilerStatus(r.Context()),
	})
}

func (s *Server) installUninstall(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	var opts install.UninstallOptions
	if err := decode(w, r, &opts); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	receipt, err := install.Uninstall(s.projectsRoot, opts)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	writeJSON(w, map[string]any{
		"receipt": receipt,
		"install": install.Inspect(s.projectsRoot),
	})
}

func (s *Server) installQuit(w http.ResponseWriter, r *http.Request) {
	if s.auth != nil && s.auth.Required && s.requireAdmin(w, r) == nil {
		return
	}
	if s.shutdownFn != nil {
		go s.shutdownFn()
	}
	writeJSON(w, map[string]bool{"closing": s.shutdownFn != nil})
}
