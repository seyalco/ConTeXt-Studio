package server

import (
	"context"
	"errors"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/auth"
)

// sessionCookie holds the raw session token. It is httpOnly so script cannot
// read it, SameSite=Lax so a cross-site POST never carries it, and Secure
// whenever the deployment is behind TLS.
const sessionCookie = "context-lab-session"

// Auth wires the account store into the HTTP layer. A nil *Auth means the
// installation runs single-user on loopback with no login at all, which is the
// default and keeps local use frictionless.
type Auth struct {
	Store    *auth.Store
	Audit    *auth.Audit
	Limiter  *auth.Limiter
	Required bool // every API call needs a session
	Secure   bool // mark cookies Secure (deployment serves TLS)
}

// NewAuth prepares the authentication layer. storePath and auditPath live at
// the projects root, never inside a project, so project backups carry no
// credentials (docs/foundation/006-auth-and-remote-access.md).
func NewAuth(storePath, auditPath string, required, secure bool) (*Auth, error) {
	store, err := auth.Open(storePath)
	if err != nil {
		return nil, err
	}
	return &Auth{
		Store:    store,
		Audit:    auth.OpenAudit(auditPath),
		Limiter:  auth.NewLimiter(5, time.Minute),
		Required: required,
		Secure:   secure,
	}, nil
}

type userKey struct{}

// Option configures optional behaviour of New without breaking existing
// callers that do not opt in.
type Option func(*Server)

// WithAuth enables login, sessions and role checks.
func WithAuth(a *Auth) Option {
	return func(s *Server) { s.auth = a }
}

// WithPublicNames widens the Host/Origin allow-list for a network deployment:
// the given host:port names plus every address the machine actually owns. On
// loopback the list stays as strict as it was before (docs/foundation/006).
func WithPublicNames(names ...string) Option {
	return func(s *Server) {
		gate := newHostGate(s.authority, s.devOrigin, names...)
		if _, port, err := net.SplitHostPort(s.authority); err == nil {
			gate.withLocalAddresses(port)
		}
		s.hostGate = gate
	}
}

// currentUser returns the identity attached by the auth middleware, or nil for
// an unauthenticated request.
func currentUser(r *http.Request) *auth.User {
	user, _ := r.Context().Value(userKey{}).(*auth.User)
	return user
}

// publicAuthPaths are reachable without a session even when auth is required:
// health for the container probe, and the three identity calls needed to get
// in at all: learning whether setup is pending, signing in, and running setup.
func publicAuthPath(path string) bool {
	switch path {
	case "/api/health", "/api/auth/session", "/api/auth/login", "/api/auth/setup":
		return true
	}
	return false
}

// require rejects unauthenticated API traffic when the deployment is exposed.
// The static shell is still served so the browser can render the login page.
func (a *Auth) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !a.Required || !strings.HasPrefix(r.URL.Path, "/api/") || publicAuthPath(r.URL.Path) {
			next.ServeHTTP(w, r)
			return
		}
		user := a.identify(r)
		if user == nil {
			http.Error(w, "Sign in required", http.StatusUnauthorized)
			return
		}
		// Viewers are read-only (docs/foundation/006-auth-and-remote-access.md):
		// they may sign out or change their own password, never modify projects or run builds.
		if user.Role == auth.RoleViewer && mutating(r.Method) && r.URL.Path != "/api/auth/logout" && r.URL.Path != "/api/auth/password" {
			http.Error(w, "Viewer accounts are read-only", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), userKey{}, user)))
	})
}

// identify resolves the session cookie to a live user.
func (a *Auth) identify(r *http.Request) *auth.User {
	cookie, err := r.Cookie(sessionCookie)
	if err != nil || cookie.Value == "" {
		return nil
	}
	_, user, err := a.Store.LookupSession(cookie.Value)
	if err != nil {
		return nil
	}
	return user
}

// setSessionCookie installs the token. The raw token exists only here and in
// the caller's cookie jar; the store keeps its hash.
func (a *Auth) setSessionCookie(w http.ResponseWriter, raw string, expires time.Time) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    raw,
		Path:     "/",
		Expires:  expires,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.Secure,
	})
}

func (a *Auth) clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
		Secure:   a.Secure,
	})
}

// actor identifies who an audit entry belongs to without logging the token.
func actor(r *http.Request) string {
	if user := currentUser(r); user != nil {
		return user.Username
	}
	return "anonymous"
}

func remoteIP(r *http.Request) string {
	host := r.RemoteAddr
	if i := strings.LastIndex(host, ":"); i > 0 {
		return host[:i]
	}
	return host
}

// --- handlers ---------------------------------------------------------------

// authRoutes registers the identity endpoints. Without an auth layer only the
// status endpoint exists, and it reports auth as off so the UI can skip login
// entirely on a local installation.
func (s *Server) authRoutes(mux *http.ServeMux) {
	if s.auth == nil {
		mux.HandleFunc("GET /api/auth/session", func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, authStatus{})
		})
		return
	}
	mux.HandleFunc("GET /api/auth/session", s.authSession)
	mux.HandleFunc("POST /api/auth/setup", s.authSetup)
	mux.HandleFunc("POST /api/auth/login", s.authLogin)
	mux.HandleFunc("POST /api/auth/logout", s.authLogout)
	mux.HandleFunc("POST /api/auth/password", s.authPassword)
	mux.HandleFunc("GET /api/auth/users", s.authListUsers)
	mux.HandleFunc("POST /api/auth/users", s.authCreateUser)
	mux.HandleFunc("POST /api/auth/users/{id}/role", s.authSetRole)
	mux.HandleFunc("POST /api/auth/users/{id}/state", s.authSetState)
	mux.HandleFunc("DELETE /api/auth/users/{id}", s.authDeleteUser)
	mux.HandleFunc("GET /api/auth/audit", s.authAudit)
}

// guarded wraps the router with authentication when one is configured.
func (s *Server) guarded(next http.Handler) http.Handler {
	if s.auth == nil {
		return next
	}
	return s.auth.require(next)
}

type authStatus struct {
	Required      bool   `json:"required"`
	NeedsSetup    bool   `json:"needs_setup"`
	Username      string `json:"username,omitempty"`
	Role          string `json:"role,omitempty"`
	Authenticated bool   `json:"authenticated"`
}

func (s *Server) authSession(w http.ResponseWriter, r *http.Request) {
	status := authStatus{Required: s.auth.Required, NeedsSetup: !s.auth.Store.HasUsers()}
	if user := s.auth.identify(r); user != nil {
		status.Authenticated = true
		status.Username = user.Username
		status.Role = string(user.Role)
	}
	writeJSON(w, status)
}

// authSetup creates the first admin. It is only open while no account exists,
// so it cannot be used to add an unauthorised admin later.
func (s *Server) authSetup(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if s.auth.Store.HasUsers() {
		http.Error(w, "Setup has already been completed", http.StatusConflict)
		return
	}
	user, err := s.auth.Store.CreateUser(req.Username, req.Password, auth.RoleAdmin)
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.auth.Audit.Record(auth.Event{
		Actor: user.Username, Action: "setup", Remote: remoteIP(r), OK: true,
	})
	s.startSession(w, r, user)
}

func (s *Server) authLogin(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	// Two keys: guessing one account from many addresses, and hammering one
	// address with many accounts.
	for _, key := range []string{"user:" + strings.ToLower(strings.TrimSpace(req.Username)), "ip:" + remoteIP(r)} {
		if ok, retry := s.auth.Limiter.Allow(key); !ok {
			s.auth.Audit.Record(auth.Event{
				Actor: req.Username, Action: "login", Remote: remoteIP(r),
				OK: false, Detail: "rate limited",
			})
			w.Header().Set("Retry-After", formatSeconds(retry))
			http.Error(w, "Too many attempts. Try again shortly.", http.StatusTooManyRequests)
			return
		}
	}

	user, err := s.auth.Store.Authenticate(req.Username, req.Password)
	if err != nil {
		s.auth.Audit.Record(auth.Event{
			Actor: req.Username, Action: "login", Remote: remoteIP(r),
			OK: false, Detail: "bad credentials",
		})
		// Never disclose whether the username exists.
		http.Error(w, "Invalid username or password", http.StatusUnauthorized)
		return
	}
	s.auth.Limiter.Reset("user:" + strings.ToLower(strings.TrimSpace(req.Username)))
	s.auth.Audit.Record(auth.Event{
		Actor: user.Username, Action: "login", Remote: remoteIP(r), OK: true,
	})
	s.startSession(w, r, user)
}

func (s *Server) startSession(w http.ResponseWriter, r *http.Request, user *auth.User) {
	raw, session, err := s.auth.Store.CreateSession(user.ID, auth.SessionMeta{
		UserAgent: r.UserAgent(),
		IP:        remoteIP(r),
	})
	if err != nil {
		http.Error(w, "Cannot start a session", http.StatusInternalServerError)
		return
	}
	s.auth.setSessionCookie(w, raw, session.ExpiresAt)
	writeJSON(w, authStatus{
		Required: s.auth.Required, Authenticated: true,
		Username: user.Username, Role: string(user.Role),
	})
}

func (s *Server) authLogout(w http.ResponseWriter, r *http.Request) {
	if cookie, err := r.Cookie(sessionCookie); err == nil {
		_ = s.auth.Store.RevokeSession(cookie.Value)
	}
	s.auth.clearSessionCookie(w)
	s.auth.Audit.Record(auth.Event{
		Actor: actor(r), Action: "logout", Remote: remoteIP(r), OK: true,
	})
	writeJSON(w, authStatus{Required: s.auth.Required})
}

// authPassword lets a signed-in user change their own password, ending every
// other session so a stolen device cannot keep access.
func (s *Server) authPassword(w http.ResponseWriter, r *http.Request) {
	user := currentUser(r)
	if user == nil {
		http.Error(w, "Sign in required", http.StatusUnauthorized)
		return
	}
	var req struct {
		Current string `json:"current"`
		Next    string `json:"next"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	if err := s.auth.Store.ChangePassword(user.ID, req.Current, req.Next); err != nil {
		if errors.Is(err, auth.ErrBadCredentials) {
			http.Error(w, "Current password is incorrect", http.StatusForbidden)
			return
		}
		http.Error(w, err.Error(), 400)
		return
	}
	s.auth.Audit.Record(auth.Event{
		Actor: user.Username, Action: "change-password", Remote: remoteIP(r), OK: true,
	})
	writeJSON(w, map[string]bool{"changed": true})
}

// --- user administration (admin only) --------------------------------------

func (s *Server) requireAdmin(w http.ResponseWriter, r *http.Request) *auth.User {
	user := currentUser(r)
	if user == nil {
		http.Error(w, "Sign in required", http.StatusUnauthorized)
		return nil
	}
	if !user.Role.Allows(auth.RoleAdmin) {
		http.Error(w, "Administrator access required", http.StatusForbidden)
		return nil
	}
	return user
}

type userView struct {
	ID          string     `json:"id"`
	Username    string     `json:"username"`
	Role        string     `json:"role"`
	Disabled    bool       `json:"disabled"`
	CreatedAt   time.Time  `json:"created_at"`
	LastLoginAt *time.Time `json:"last_login_at,omitempty"`
}

func toUserView(user auth.User) userView {
	return userView{
		ID: user.ID, Username: user.Username, Role: string(user.Role),
		Disabled: user.Disabled, CreatedAt: user.CreatedAt, LastLoginAt: user.LastLoginAt,
	}
}

func (s *Server) authListUsers(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	users := s.auth.Store.Users()
	views := make([]userView, 0, len(users))
	for _, user := range users {
		views = append(views, toUserView(user))
	}
	writeJSON(w, views)
}

func (s *Server) authCreateUser(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var req struct {
		Username string `json:"username"`
		Password string `json:"password"`
		Role     string `json:"role"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	user, err := s.auth.Store.CreateUser(req.Username, req.Password, auth.Role(req.Role))
	if err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	s.auth.Audit.Record(auth.Event{
		Actor: admin.Username, Action: "create-user", Target: user.Username,
		Remote: remoteIP(r), OK: true,
	})
	writeJSON(w, toUserView(*user))
}

func (s *Server) authSetRole(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var req struct {
		Role string `json:"role"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	id := r.PathValue("id")
	err := s.auth.Store.SetRole(id, auth.Role(req.Role))
	if s.writeRoleError(w, err) {
		return
	}
	s.auth.Audit.Record(auth.Event{
		Actor: admin.Username, Action: "set-role", Target: id,
		Remote: remoteIP(r), OK: true, Detail: req.Role,
	})
	writeJSON(w, map[string]bool{"changed": true})
}

func (s *Server) authSetState(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	var req struct {
		Disabled bool `json:"disabled"`
	}
	if err := decode(w, r, &req); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	id := r.PathValue("id")
	err := s.auth.Store.SetDisabled(id, req.Disabled)
	if s.writeRoleError(w, err) {
		return
	}
	// Locking an account must also end its sessions immediately.
	if req.Disabled {
		_, _ = s.auth.Store.RevokeUserSessions(id)
	}
	action := "enable-user"
	if req.Disabled {
		action = "disable-user"
	}
	s.auth.Audit.Record(auth.Event{
		Actor: admin.Username, Action: action, Target: id, Remote: remoteIP(r), OK: true,
	})
	writeJSON(w, map[string]bool{"changed": true})
}

func (s *Server) authDeleteUser(w http.ResponseWriter, r *http.Request) {
	admin := s.requireAdmin(w, r)
	if admin == nil {
		return
	}
	id := r.PathValue("id")
	if err := s.auth.Store.DeleteUser(id); s.writeRoleError(w, err) {
		return
	}
	s.auth.Audit.Record(auth.Event{
		Actor: admin.Username, Action: "delete-user", Target: id, Remote: remoteIP(r), OK: true,
	})
	writeJSON(w, map[string]bool{"deleted": true})
}

// writeRoleError maps the store's guard errors to HTTP. ErrLastAdmin is a
// conflict the admin can act on, not a server fault.
func (s *Server) writeRoleError(w http.ResponseWriter, err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, auth.ErrLastAdmin) {
		http.Error(w, err.Error(), http.StatusConflict)
		return true
	}
	if errors.Is(err, auth.ErrUnknownUser) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return true
	}
	http.Error(w, err.Error(), http.StatusBadRequest)
	return true
}

func (s *Server) authAudit(w http.ResponseWriter, r *http.Request) {
	if s.requireAdmin(w, r) == nil {
		return
	}
	events, err := s.auth.Audit.Recent(200)
	if err != nil {
		http.Error(w, "Cannot read the audit log", http.StatusInternalServerError)
		return
	}
	if events == nil {
		events = []auth.Event{}
	}
	writeJSON(w, events)
}

func formatSeconds(d time.Duration) string {
	seconds := int(d.Seconds())
	if seconds < 1 {
		seconds = 1
	}
	return strconv.Itoa(seconds)
}
