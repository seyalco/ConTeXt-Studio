package server

import (
	"io/fs"
	"net/http"
	"sync"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
)

// NewProjects keeps every API request pinned to its URL's project. Old clients
// without a selection continue using main; invalid selections never fall back.
// The same options are applied to every per-project handler, so authentication
// is uniform across the whole installation.
func NewProjects(projects *app.Projects, assets fs.FS, authority, devOrigin string, opts ...Option) http.Handler {
	var mu sync.Mutex
	handlers := map[string]http.Handler{}
	dispatch := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/projects" {
			switch r.Method {
			case "GET":
				result, err := projects.List()
				if err != nil {
					http.Error(w, err.Error(), 500)
					return
				}
				writeJSON(w, result)
			case "POST":
				var req struct {
					Name string `json:"name"`
				}
				if err := decode(w, r, &req); err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				result, err := projects.Create(req.Name)
				if err != nil {
					http.Error(w, err.Error(), 400)
					return
				}
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
				w.WriteHeader(http.StatusCreated)
				writeJSON(w, result)
			default:
				w.Header().Set("Allow", "GET, POST")
				http.Error(w, "Method not allowed", 405)
			}
			return
		}
		id := r.URL.Query().Get("project")
		if id == "" {
			id = "main"
		}
		mu.Lock()
		handler := handlers[id]
		if handler == nil {
			service, err := projects.Service(id)
			if err != nil {
				mu.Unlock()
				http.Error(w, "Project not found or unreadable", 404)
				return
			}
			handler = New(service, assets, authority, devOrigin, opts...)
			handlers[id] = handler
		}
		mu.Unlock()
		handler.ServeHTTP(w, r)
	})
	guard := &Server{authority: authority, devOrigin: devOrigin}
	for _, opt := range opts {
		opt(guard)
	}
	return guard.guard(guard.guarded(dispatch))
}
