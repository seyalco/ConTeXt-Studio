package build

import (
	"archive/zip"
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestDirectRunnerAndCancellation(t *testing.T) {
	root := fixtureLMTX(t)
	bin := filepath.Join(root, "tex", "texmf-linux-64", "bin")
	if err := os.WriteFile(filepath.Join(bin, "context"), []byte("#!/bin/sh\nif [ \"$1\" = \"--make\" ]; then exit 0; fi\nprintf '%%PDF-1.7\\ndirect fixture\\n' > document.pdf\necho 'compiled in direct container mode'\n"), 0755); err != nil {
		t.Fatal(err)
	}
	d := Direct{Root: root, TempDir: t.TempDir()}
	if !d.Check(context.Background()).Ready {
		t.Fatal("direct runner not ready")
	}
	var streamed string
	res, err := d.Build(context.Background(), Input{
		Source: "\\starttext Direct \\stoptext",
		OnLog:  func(s string) { streamed = s },
	})
	if err != nil || !res.Success || !strings.HasPrefix(string(res.PDF), "%PDF-") {
		t.Fatalf("direct build failed: %+v %v", res, err)
	}
	if !strings.Contains(streamed, "compiled in direct container mode") {
		t.Fatalf("missing streamed log: %q", streamed)
	}

	// Verify Compiler live cancellation in direct mode
	t.Setenv("CONTEXT_STUDIO_RUNNER", "direct")
	if err := os.WriteFile(filepath.Join(bin, "context"), []byte("#!/bin/sh\nif [ \"$1\" = \"--make\" ]; then exit 0; fi\necho 'working...'\nsleep 15\n"), 0755); err != nil {
		t.Fatal(err)
	}
	c := NewCompiler(t.TempDir(), "")
	if err := c.Configure(root); err != nil {
		t.Fatal(err)
	}
	done := make(chan Result, 1)
	go func() {
		r, _ := c.Build(context.Background(), Input{Source: "test"})
		done <- r
	}()
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if c.LiveStatus().Running {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !c.Cancel() {
		t.Fatal("expected Cancel to succeed on active build")
	}
	cancelled := <-done
	if cancelled.Success || !strings.Contains(cancelled.Log, "cancelled") {
		t.Fatalf("expected cancelled build, got %+v", cancelled)
	}
}

func TestInstallOfficialLMTXFromBootstrapMirror(t *testing.T) {
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	installScript := `#!/bin/sh
set -eu
mkdir -p tex/texmf-linux-64/bin tex/texmf-linux-aarch64/bin
for d in tex/texmf-linux-64/bin tex/texmf-linux-aarch64/bin; do
  printf '#!/bin/sh\nexit 0\n' > "$d/context"
  printf '#!/bin/sh\nexit 0\n' > "$d/mtxrun"
  chmod 0755 "$d/context" "$d/mtxrun"
done
echo "fixture LMTX installed"
`
	f, err := zw.Create("install.sh")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = f.Write([]byte(installScript))
	_ = zw.Close()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(archive.Bytes())
	}))
	defer srv.Close()

	target := filepath.Join(t.TempDir(), "lmtx")
	c := NewCompiler(t.TempDir(), "")
	t.Setenv("CONTEXT_STUDIO_RUNNER", "direct")
	status, err := c.Install(context.Background(), target, srv.URL)
	if err != nil {
		t.Fatalf("Install failed: %v", err)
	}
	if !status.Ready || status.Root == "" {
		t.Fatalf("expected ready compiler after install: %+v", status)
	}
}
