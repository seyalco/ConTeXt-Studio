package build

import (
	"context"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func fixtureLMTX(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "tex", "texmf-linux-64", "bin")
	if err := os.MkdirAll(bin, 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"context", "mtxrun"} {
		if err := os.WriteFile(filepath.Join(bin, name), []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	return root
}
func TestSandboxBuildUsesBoundedIsolatedPaths(t *testing.T) {
	root := fixtureLMTX(t)
	limit := script(t, `isolated=no
network=yes
input=
output=
rootbound=no
prev=
for arg in "$@"; do
 case "$arg" in --unshare-all) isolated=yes;; --share-net) network=no;; /opt/context) rootbound=yes;; esac
 if [ "$prev" = '--ro-bind' ]; then from="$arg"; fi
 if [ "$arg" = '/input' ]; then input="$from"; fi
 if [ "$prev" = '--bind' ]; then from="$arg"; fi
 if [ "$arg" = '/output' ]; then output="$from"; fi
 prev="$arg"
done
[ "$isolated" = yes ] && [ "$network" = yes ] && [ "$rootbound" = yes ] || exit 4
[ -f "$input/document.tex" ] && [ -f "$input/setups/layout.tex" ] || exit 5
printf '%%PDF-1.7\nfixture\n' > "$output/document.pdf"
echo 'sandbox fixture success'
`)
	tmp := t.TempDir()
	runner := Bubblewrap{Root: root, Executable: script(t, "exit 99\n"), LimitExecutable: limit, TempDir: tmp}
	r, err := runner.Build(context.Background(), Input{Source: `\starttext Test \stoptext`, Files: map[string][]byte{"setups/layout.tex": []byte("layout")}})
	if err != nil || !r.Success || !strings.HasPrefix(string(r.PDF), "%PDF-") {
		t.Fatalf("%+v %v", r, err)
	}
	files, _ := os.ReadDir(tmp)
	if len(files) != 0 {
		t.Fatal("temporary files leaked")
	}
	if _, err = runner.Build(context.Background(), Input{Files: map[string][]byte{"../escape": []byte("x")}}); err == nil {
		t.Fatal("accepted traversal")
	}
}
func TestCompilerConfigurationAndFailClosed(t *testing.T) {
	root := fixtureLMTX(t)
	dir := t.TempDir()
	c := NewCompiler(dir, "")
	if err := c.Configure(root); err != nil {
		t.Fatal(err)
	}
	c = NewCompiler(dir, "")
	if c.chosenRoot() != root {
		t.Fatalf("configuration not retained: %s", c.chosenRoot())
	}
	if err := c.Configure(t.TempDir()); err == nil {
		t.Fatal("accepted missing LMTX")
	}
	if c.chosenRoot() != root {
		t.Fatal("failed update replaced saved configuration")
	}
	c.image = "local"
	if err := c.Configure(root); err == nil {
		t.Fatal("accepted local root while image override is active")
	}
	b := Bubblewrap{Root: root, Executable: "/no/such/bwrap"}
	if b.Check(context.Background()).Ready {
		t.Fatal("missing sandbox reported ready")
	}
	if _, err := b.Build(context.Background(), Input{Source: "test"}); err == nil {
		t.Fatal("fell back to unsandboxed execution")
	}
	outside := t.TempDir()
	bin := filepath.Join(root, "tex", "texmf-linux-64", "bin", "context")
	if err := os.Remove(bin); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(outside, "context"), bin); err != nil {
		t.Fatal(err)
	}
	if _, _, err := contextBinary(root); err == nil {
		t.Fatal("accepted binary outside installation")
	}
}

func TestTerminalPathDiscoveryAndSwitching(t *testing.T) {
	// Simulate a user who manually installed `context` into a custom bin dir on PATH
	// without the standalone tex/texmf-*/bin/ directory layout.
	customPrefix := t.TempDir()
	binDir := filepath.Join(customPrefix, "bin")
	if err := os.MkdirAll(binDir, 0700); err != nil {
		t.Fatal(err)
	}
	ctxBin := filepath.Join(binDir, "context")
	if err := os.WriteFile(ctxBin, []byte("#!/bin/sh\nexit 0\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("CONTEXT_STUDIO_CONTEXT_ROOT", "")
	t.Setenv("CONTEXT_LAB_CONTEXT_ROOT", "")
	t.Setenv("CONTEXT_ROOT", "")

	// Check Bubblewrap in UsePath mode with stub bwrap/prlimit
	limit := script(t, `isolated=no
network=yes
prefixbound=no
output=
prev=
for arg in "$@"; do
 case "$arg" in --unshare-all) isolated=yes;; --share-net) network=no;; esac
 if [ "$arg" = "`+customPrefix+`" ]; then prefixbound=yes; fi
 if [ "$prev" = '--bind' ]; then from="$arg"; fi
 if [ "$arg" = '/output' ]; then output="$from"; fi
 prev="$arg"
done
[ "$isolated" = yes ] && [ "$network" = yes ] && [ "$prefixbound" = yes ] || exit 4
printf '%%PDF-1.7\npath-fixture\n' > "$output/document.pdf"
`)
	runner := Bubblewrap{UsePath: true, Executable: script(t, "exit 99\n"), LimitExecutable: limit, TempDir: t.TempDir()}
	status := runner.Check(context.Background())
	if !status.Ready || status.Mode != "path" || status.ContextCommand != ctxBin {
		t.Fatalf("expected PATH-resolved readiness, got %+v", status)
	}
	res, err := runner.Build(context.Background(), Input{Source: `\starttext Path test \stoptext`})
	if err != nil || !res.Success || !strings.HasPrefix(string(res.PDF), "%PDF-") {
		t.Fatalf("PATH sandbox build failed: %+v %v", res, err)
	}

	// Verify Compiler switches cleanly between folder mode and terminal PATH mode
	cfgDir := t.TempDir()
	c := NewCompiler(cfgDir, "")
	if err := c.Configure(binDir); err != nil {
		t.Fatalf("expected direct bin dir to configure: %v", err)
	}
	if err := c.ConfigurePath(); err != nil {
		t.Fatalf("ConfigurePath failed: %v", err)
	}
	reloaded := NewCompiler(cfgDir, "")
	usePath, _ := reloaded.resolveTarget()
	if !usePath {
		t.Fatal("expected mode=path to persist across reload")
	}

	// Explicit env var stays hermetic when no config file is saved
	t.Setenv("CONTEXT_STUDIO_CONTEXT_ROOT", filepath.Join(t.TempDir(), "does-not-exist"))
	hermetic := NewCompiler(t.TempDir(), "")
	if hermetic.Check(context.Background()).Ready {
		t.Fatal("explicit env root should stay hermetic and not fall back to host PATH")
	}
}

// This opt-in check executes the real engine through the sandbox on a host that
// provides standalone LMTX and unprivileged namespaces; ordinary CI skips it.
func TestRealBubblewrapWhenConfigured(t *testing.T) {
	root := os.Getenv("CONTEXT_STUDIO_TEST_ROOT")
	if root == "" {
		root = os.Getenv("CONTEXT_LAB_TEST_ROOT")
	}
	if root == "" {
		t.Skip("set CONTEXT_STUDIO_TEST_ROOT to test a real local LMTX installation")
	}
	w := workspace.Starter()
	p := workspace.SelectedProject(w.Books[0], w.Templates[0], "book")
	if p.Err != nil {
		t.Fatal(p.Err)
	}
	p.Files["sources/images/"+workspace.StarterAssetID] = workspace.StarterAssetPNG()
	p = workspace.OrganizeResources(p, w.Templates[0])
	result, err := (Bubblewrap{Root: root}).Build(context.Background(), Input{Source: p.Main, Files: p.Files})
	if err != nil || !result.Success {
		t.Fatalf("real sandbox build: %v\n%s", err, result.Log)
	}
	if !strings.HasPrefix(string(result.PDF), "%PDF-") {
		t.Fatal("not a PDF")
	}
}
