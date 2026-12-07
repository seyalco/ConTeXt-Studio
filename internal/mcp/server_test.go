package mcp

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/build"
)

type noopRunner struct{}

func (noopRunner) Build(context.Context, build.Input) (build.Result, error) {
	return build.Result{Success: true, PDF: []byte("%PDF-1.7\n")}, nil
}

func TestMCPProposeDiffApplyAndReadOnlyScope(t *testing.T) {
	root := t.TempDir()
	projects, err := app.OpenProjects(root, "", noopRunner{})
	if err != nil {
		t.Fatal(err)
	}

	call := func(srv *Server, lines ...string) []map[string]any {
		var out bytes.Buffer
		if err := srv.ServeStdio(context.Background(), strings.NewReader(strings.Join(lines, "\n")+"\n"), &out); err != nil {
			t.Fatal(err)
		}
		var responses []map[string]any
		for _, line := range strings.Split(strings.TrimSpace(out.String()), "\n") {
			if line == "" {
				continue
			}
			var m map[string]any
			if err := json.Unmarshal([]byte(line), &m); err != nil {
				t.Fatal(err)
			}
			responses = append(responses, m)
		}
		return responses
	}

	// Read-only server allows propose_page_edit but rejects apply_changes
	ro := NewServer(projects, root, false)
	res := call(ro,
		`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`,
		`{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"propose_page_edit","arguments":{"page_id":"body","title":"Proposed via MCP","text":"Paragraph one.\n\nParagraph two."}}}`,
	)
	if len(res) != 2 {
		t.Fatalf("expected 2 responses, got %d", len(res))
	}
	content := res[1]["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)
	var prop Proposal
	if err := json.Unmarshal([]byte(content), &prop); err != nil || !strings.HasPrefix(prop.ID, "prop-") {
		t.Fatalf("invalid proposal: %v %s", err, content)
	}
	denied := call(ro, `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"apply_changes","arguments":{"proposal_id":"`+prop.ID+`"}}}`)
	if denied[0]["result"].(map[string]any)["isError"] != true {
		t.Fatalf("read-only server permitted apply_changes: %+v", denied[0])
	}

	// Write-enabled server applies proposal and records audit entry
	rw := NewServer(projects, root, true)
	propRes := call(rw, `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"propose_page_edit","arguments":{"page_id":"body","title":"Applied via MCP","text":"Verified MCP text."}}}`)
	_ = json.Unmarshal([]byte(propRes[0]["result"].(map[string]any)["content"].([]any)[0].(map[string]any)["text"].(string)), &prop)
	applied := call(rw, `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"apply_changes","arguments":{"proposal_id":"`+prop.ID+`"}}}`)
	if applied[0]["result"].(map[string]any)["isError"] == true {
		t.Fatalf("apply_changes failed: %+v", applied[0])
	}
	svc, _ := projects.Service("main")
	w, _ := svc.Workspace()
	if w.Books[0].Entries[0].Sections[0].Title != "Applied via MCP" {
		t.Fatalf("title not updated: %s", w.Books[0].Entries[0].Sections[0].Title)
	}
}
