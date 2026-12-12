package main

import (
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListenForServeDetectsRunningStudioAndFallsBack(t *testing.T) {
	// 1. Running ConTeXt Studio on loopback should be detected as alreadyRunning when --open is set.
	studioSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/health" {
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"status":"ok","app":"context-studio"}`))
			return
		}
		http.NotFound(w, r)
	}))
	defer studioSrv.Close()

	studioPort := studioSrv.Listener.Addr().(*net.TCPAddr).Port
	ln, auth, actualPort, alreadyRunning, err := listenForServe("127.0.0.1", studioPort, true, false)
	if err != nil {
		t.Fatalf("expected already-running studio to succeed, got %v", err)
	}
	if ln != nil {
		_ = ln.Close()
		t.Fatal("expected nil listener when studio is already running")
	}
	if !alreadyRunning || actualPort != studioPort || auth == "" {
		t.Fatalf("expected alreadyRunning=true on port %d, got running=%v port=%d auth=%q", studioPort, alreadyRunning, actualPort, auth)
	}

	// Without --open, a port collision must still return an error.
	if _, _, _, _, err := listenForServe("127.0.0.1", studioPort, false, false); err == nil {
		t.Fatal("expected listen error when --open is false and port is in use")
	}

	// 2. Unrelated server on the default port should trigger an ephemeral loopback fallback when --open is set.
	otherSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	}))
	defer otherSrv.Close()

	otherPort := otherSrv.Listener.Addr().(*net.TCPAddr).Port
	ln2, auth2, actualPort2, alreadyRunning2, err := listenForServe("127.0.0.1", otherPort, true, false)
	if err != nil {
		t.Fatalf("expected fallback listener when unrelated server holds default port, got %v", err)
	}
	defer ln2.Close()
	if alreadyRunning2 {
		t.Fatal("expected alreadyRunning=false for unrelated server")
	}
	if actualPort2 == otherPort || actualPort2 <= 0 || auth2 == "" {
		t.Fatalf("expected distinct ephemeral port, got port=%d auth=%q", actualPort2, auth2)
	}
}
