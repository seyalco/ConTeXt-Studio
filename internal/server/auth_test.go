package server

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

const localOrigin = "http://127.0.0.1:3321"

// authFixture builds a server that requires sign-in, plus a clean account
// store, so each test starts with no users and no sessions.
func authFixture(t *testing.T, required bool) http.Handler {
	t.Helper()
	dir := t.TempDir()
	store, err := workspace.Open(filepath.Join(dir, "workspace"))
	if err != nil {
		t.Fatal(err)
	}
	layer, err := NewAuth(
		filepath.Join(dir, "users.json"),
		filepath.Join(dir, "audit.log"),
		required, false,
	)
	if err != nil {
		t.Fatal(err)
	}
	return New(
		app.New(store, &fakeRunner{}),
		fstest.MapFS{"index.html": {Data: []byte("<!doctype html><title>ConTeXt Lab</title>")}},
		"127.0.0.1:3321", "",
		WithAuth(layer),
	)
}

// request issues one call, carrying a session cookie and the Origin the real
// browser would send for a state-changing request.
func request(t *testing.T, h http.Handler, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, localOrigin+path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if method != "GET" && method != "HEAD" {
		req.Header.Set("Origin", localOrigin)
	}
	if cookie != nil {
		req.AddCookie(cookie)
	}
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	return out
}

// extractSession pulls the session cookie out of a login or setup response.
func extractSession(t *testing.T, out *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, cookie := range out.Result().Cookies() {
		if cookie.Name == sessionCookie && cookie.Value != "" {
			return cookie
		}
	}
	t.Fatalf("no session cookie in response: %d %s", out.Code, out.Body.String())
	return nil
}

func TestAuthIsOffByDefault(t *testing.T) {
	store, err := workspace.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	h := New(app.New(store, &fakeRunner{}), fstest.MapFS{}, "127.0.0.1:3321", "")

	status := request(t, h, "GET", "/api/auth/session", "", nil)
	if status.Code != 200 || !strings.Contains(status.Body.String(), `"required":false`) {
		t.Fatalf("status %d: %s", status.Code, status.Body.String())
	}
	// No login is demanded when auth is not configured.
	if got := request(t, h, "GET", "/api/workspace", "", nil); got.Code != 200 {
		t.Fatalf("workspace without auth: %d %s", got.Code, got.Body.String())
	}
}

func TestExposedServerRequiresSignIn(t *testing.T) {
	h := authFixture(t, true)

	if got := request(t, h, "GET", "/api/workspace", "", nil); got.Code != http.StatusUnauthorized {
		t.Fatalf("workspace without session: %d, want 401", got.Code)
	}
	// The container probe and the shell stay reachable so the login page loads.
	if got := request(t, h, "GET", "/api/health", "", nil); got.Code != 200 {
		t.Fatalf("health: %d", got.Code)
	}
	if got := request(t, h, "GET", "/", "", nil); got.Code != 200 {
		t.Fatalf("shell: %d", got.Code)
	}
	status := request(t, h, "GET", "/api/auth/session", "", nil)
	if !strings.Contains(status.Body.String(), `"needs_setup":true`) {
		t.Fatalf("expected setup screen: %s", status.Body.String())
	}
}

func TestSetupLoginLogoutCycle(t *testing.T) {
	h := authFixture(t, true)

	setup := request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	if setup.Code != 200 {
		t.Fatalf("setup: %d %s", setup.Code, setup.Body.String())
	}
	admin := extractSession(t, setup)

	// Setup is a one-shot: a second call must not mint another admin.
	again := request(t, h, "POST", "/api/auth/setup",
		`{"username":"mallory","password":"another good password"}`, nil)
	if again.Code != http.StatusConflict {
		t.Fatalf("second setup: %d, want 409", again.Code)
	}

	// The cookie from setup grants access.
	if got := request(t, h, "GET", "/api/workspace", "", admin); got.Code != 200 {
		t.Fatalf("workspace with session: %d", got.Code)
	}

	// Signing out revokes the session server-side, not just in the browser.
	logout := request(t, h, "POST", "/api/auth/logout", "", admin)
	if logout.Code != 200 {
		t.Fatalf("logout: %d", logout.Code)
	}
	if got := request(t, h, "GET", "/api/workspace", "", admin); got.Code != http.StatusUnauthorized {
		t.Fatalf("session survived logout: %d", got.Code)
	}

	// A fresh login works after the account exists.
	login := request(t, h, "POST", "/api/auth/login",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	if login.Code != 200 {
		t.Fatalf("login: %d %s", login.Code, login.Body.String())
	}
	if got := request(t, h, "GET", "/api/workspace", "", extractSession(t, login)); got.Code != 200 {
		t.Fatalf("workspace after login: %d", got.Code)
	}
}

func TestLoginNeverRevealsWhetherTheUserExists(t *testing.T) {
	h := authFixture(t, true)
	request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)

	wrongPassword := request(t, h, "POST", "/api/auth/login",
		`{"username":"ada","password":"not the password"}`, nil)
	unknownUser := request(t, h, "POST", "/api/auth/login",
		`{"username":"nobody","password":"not the password"}`, nil)

	if wrongPassword.Code != http.StatusUnauthorized || unknownUser.Code != http.StatusUnauthorized {
		t.Fatalf("codes %d and %d, want 401 for both", wrongPassword.Code, unknownUser.Code)
	}
	if wrongPassword.Body.String() != unknownUser.Body.String() {
		t.Fatalf("responses differ and would disclose the account: %q vs %q",
			wrongPassword.Body.String(), unknownUser.Body.String())
	}
}

func TestLoginIsRateLimited(t *testing.T) {
	h := authFixture(t, true)
	request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)

	var last *httptest.ResponseRecorder
	for i := 0; i < 6; i++ {
		last = request(t, h, "POST", "/api/auth/login",
			`{"username":"ada","password":"not the password"}`, nil)
	}
	if last.Code != http.StatusTooManyRequests {
		t.Fatalf("attempt 6: %d, want 429", last.Code)
	}
	if last.Header().Get("Retry-After") == "" {
		t.Fatal("rate limit must tell the client when to retry")
	}
}

func TestRolesAreEnforced(t *testing.T) {
	h := authFixture(t, true)
	setup := request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	admin := extractSession(t, setup)

	created := request(t, h, "POST", "/api/auth/users",
		`{"username":"grace","password":"another good password","role":"viewer"}`, admin)
	if created.Code != 201 && created.Code != 200 {
		t.Fatalf("create viewer: %d %s", created.Code, created.Body.String())
	}

	login := request(t, h, "POST", "/api/auth/login",
		`{"username":"grace","password":"another good password"}`, nil)
	if login.Code != 200 {
		t.Fatalf("viewer login: %d %s", login.Code, login.Body.String())
	}
	viewer := extractSession(t, login)

	// A viewer reads the workspace but cannot modify it or administer accounts.
	if got := request(t, h, "GET", "/api/workspace", "", viewer); got.Code != 200 {
		t.Fatalf("viewer workspace: %d", got.Code)
	}
	if got := request(t, h, "POST", "/api/build", `{"book_id":"welcome","revision":0}`, viewer); got.Code != http.StatusForbidden {
		t.Fatalf("viewer triggered build: %d, want 403", got.Code)
	}
	if got := request(t, h, "GET", "/api/auth/users", "", viewer); got.Code != http.StatusForbidden {
		t.Fatalf("viewer listed users: %d, want 403", got.Code)
	}
	if got := request(t, h, "GET", "/api/auth/audit", "", viewer); got.Code != http.StatusForbidden {
		t.Fatalf("viewer read the audit log: %d, want 403", got.Code)
	}
	if got := request(t, h, "GET", "/api/auth/users", "", admin); got.Code != 200 {
		t.Fatalf("admin listed users: %d", got.Code)
	}
}

func TestStateChangingRequestWithoutOriginIsRefused(t *testing.T) {
	h := authFixture(t, true)
	setup := request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	admin := extractSession(t, setup)

	req := httptest.NewRequest("POST", localOrigin+"/api/auth/logout", strings.NewReader(""))
	req.AddCookie(admin) // no Origin header
	out := httptest.NewRecorder()
	h.ServeHTTP(out, req)
	if out.Code != http.StatusForbidden {
		t.Fatalf("mutating request without Origin: %d, want 403", out.Code)
	}
}

func TestAuditLogRecordsSignIns(t *testing.T) {
	dir := t.TempDir()
	store, err := workspace.Open(filepath.Join(dir, "workspace"))
	if err != nil {
		t.Fatal(err)
	}
	layer, err := NewAuth(filepath.Join(dir, "users.json"), filepath.Join(dir, "audit.log"), true, false)
	if err != nil {
		t.Fatal(err)
	}
	h := New(app.New(store, &fakeRunner{}), fstest.MapFS{}, "127.0.0.1:3321", "", WithAuth(layer))

	request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	request(t, h, "POST", "/api/auth/login",
		`{"username":"ada","password":"not the password"}`, nil)

	events, err := layer.Audit.Recent(50)
	if err != nil {
		t.Fatal(err)
	}
	actions := map[string]bool{}
	for _, event := range events {
		actions[event.Action] = true
		if event.Actor == "" {
			t.Fatalf("event without an actor: %+v", event)
		}
	}
	if !actions["setup"] || !actions["login"] {
		t.Fatalf("audit log missing events: %v", actions)
	}
}

func TestHostAllowListWidensForNetworkDeployments(t *testing.T) {
	gate := newHostGate("0.0.0.0:3321", "")
	gate.withLocalAddresses("3321")

	if !gate.hostOK("127.0.0.1:3321") {
		t.Fatal("loopback must stay allowed")
	}
	// The bind address itself is not what a browser sends, but a real one is.
	if gate.hostOK("evil.example:3321") {
		t.Fatal("an unrecognised host must be refused")
	}
	if gate.originOK("https://evil.example") {
		t.Fatal("an unrecognised origin must be refused")
	}
	if !gate.originOK("http://127.0.0.1:3321") {
		t.Fatal("our own origin must be allowed")
	}
	if !gate.originOK("") {
		t.Fatal("absent origin is handled by the caller, not the gate")
	}
}

func TestSessionStatusReportsIdentity(t *testing.T) {
	h := authFixture(t, true)
	setup := request(t, h, "POST", "/api/auth/setup",
		`{"username":"ada","password":"correct horse battery staple"}`, nil)
	admin := extractSession(t, setup)

	status := request(t, h, "GET", "/api/auth/session", "", admin)
	var payload struct {
		Authenticated bool   `json:"authenticated"`
		Username      string `json:"username"`
		Role          string `json:"role"`
	}
	if err := json.Unmarshal(status.Body.Bytes(), &payload); err != nil {
		t.Fatal(err)
	}
	if !payload.Authenticated || payload.Username != "ada" || payload.Role != "admin" {
		t.Fatalf("unexpected status: %+v", payload)
	}
}

// The shell carries the sign-in state on its root element so the interface can
// gate without a round trip. All three states must be reachable.
func TestShellCarriesAuthState(t *testing.T) {
	const shell = `<!doctype html><html lang="en"><body><div id="root"></div></body></html>`
	page := func(h http.Handler) string {
		out := request(t, h, "GET", "/", "", nil)
		if out.Code != 200 {
			t.Fatalf("shell: %d", out.Code)
		}
		return out.Body.String()
	}

	t.Run("no auth layer", func(t *testing.T) {
		store, err := workspace.Open(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		h := New(app.New(store, &fakeRunner{}),
			fstest.MapFS{"index.html": {Data: []byte(shell)}}, "127.0.0.1:3321", "")
		body := page(h)
		if !strings.Contains(body, `<html data-auth="off"`) {
			t.Fatalf("missing off state: %s", body)
		}
	})

	t.Run("signed out", func(t *testing.T) {
		dir := t.TempDir()
		store, err := workspace.Open(filepath.Join(dir, "workspace"))
		if err != nil {
			t.Fatal(err)
		}
		layer, err := NewAuth(filepath.Join(dir, "users.json"), filepath.Join(dir, "audit.log"), true, false)
		if err != nil {
			t.Fatal(err)
		}
		h := New(app.New(store, &fakeRunner{}),
			fstest.MapFS{"index.html": {Data: []byte(shell)}}, "127.0.0.1:3321", "", WithAuth(layer))
		if body := page(h); !strings.Contains(body, `<html data-auth="out"`) {
			t.Fatalf("missing out state: %s", body)
		}
	})

	t.Run("signed in", func(t *testing.T) {
		dir := t.TempDir()
		store, err := workspace.Open(filepath.Join(dir, "workspace"))
		if err != nil {
			t.Fatal(err)
		}
		layer, err := NewAuth(filepath.Join(dir, "users.json"), filepath.Join(dir, "audit.log"), true, false)
		if err != nil {
			t.Fatal(err)
		}
		h := New(app.New(store, &fakeRunner{}),
			fstest.MapFS{"index.html": {Data: []byte(shell)}}, "127.0.0.1:3321", "", WithAuth(layer))

		setup := request(t, h, "POST", "/api/auth/setup",
			`{"username":"ada","password":"correct horse battery staple"}`, nil)
		cookie := extractSession(t, setup)

		req := httptest.NewRequest("GET", localOrigin+"/", nil)
		req.AddCookie(cookie)
		out := httptest.NewRecorder()
		h.ServeHTTP(out, req)
		if !strings.Contains(out.Body.String(), `<html data-auth="in"`) {
			t.Fatalf("missing in state: %s", out.Body.String())
		}
	})
}
