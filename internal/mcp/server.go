// Package mcp implements a standard JSON-RPC 2.0 stdio Model Context Protocol
// adapter over internal/app (docs/foundation/008-ai-interface.md).
package mcp

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/auth"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

const protocolVersion = "2024-11-05"

type Proposal struct {
	ID        string    `json:"id"`
	ProjectID string    `json:"project"`
	BookID    string    `json:"book_id"`
	EntryID   string    `json:"entry_id"`
	PageID    string    `json:"page_id"`
	Revision  uint64    `json:"base_revision"`
	OldTitle  string    `json:"old_title"`
	NewTitle  string    `json:"new_title"`
	OldText   string    `json:"old_text"`
	NewText   string    `json:"new_text"`
	Diff      string    `json:"diff"`
	CreatedAt time.Time `json:"created_at"`
}

type Server struct {
	Projects   *app.Projects
	AllowWrite bool
	Audit      *auth.Audit

	mu        sync.Mutex
	proposals map[string]Proposal
}

func NewServer(projects *app.Projects, rootDir string, allowWrite bool) *Server {
	return &Server{
		Projects:   projects,
		AllowWrite: allowWrite,
		Audit:      auth.OpenAudit(filepath.Join(rootDir, ".context-studio-audit.log")),
		proposals:  map[string]Proposal{},
	}
}

type rpcRequest struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id,omitempty"`
	Method  string          `json:"method"`
	Params  json.RawMessage `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      json.RawMessage `json:"id"`
	Result  any             `json:"result,omitempty"`
	Error   *rpcError       `json:"error,omitempty"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type toolResult struct {
	Content []toolContent `json:"content"`
	IsError bool          `json:"isError,omitempty"`
}

type toolContent struct {
	Type string `json:"type"`
	Text string `json:"text"`
}

// ServeStdio processes newline-delimited JSON-RPC 2.0 MCP messages.
func (s *Server) ServeStdio(ctx context.Context, in io.Reader, out io.Writer) error {
	scanner := bufio.NewScanner(in)
	scanner.Buffer(make([]byte, 64<<10), 8<<20)
	enc := json.NewEncoder(out)
	for scanner.Scan() {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		var req rpcRequest
		if err := json.Unmarshal([]byte(line), &req); err != nil {
			_ = enc.Encode(rpcResponse{
				JSONRPC: "2.0",
				ID:      json.RawMessage("null"),
				Error:   &rpcError{Code: -32700, Message: "parse error"},
			})
			continue
		}
		// Notifications carry no ID and expect no response.
		if len(req.ID) == 0 {
			continue
		}
		resp := s.handle(ctx, req)
		if err := enc.Encode(resp); err != nil {
			return err
		}
	}
	return scanner.Err()
}

func (s *Server) handle(ctx context.Context, req rpcRequest) rpcResponse {
	switch req.Method {
	case "initialize":
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: map[string]any{
				"protocolVersion": protocolVersion,
				"capabilities": map[string]any{
					"tools": map[string]any{},
				},
				"serverInfo": map[string]any{
					"name":    "context-studio",
					"version": "1.0.0",
				},
			},
		}
	case "ping":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{}}
	case "tools/list":
		return rpcResponse{JSONRPC: "2.0", ID: req.ID, Result: map[string]any{"tools": s.toolSchemas()}}
	case "tools/call":
		var call struct {
			Name      string          `json:"name"`
			Arguments json.RawMessage `json:"arguments"`
		}
		if err := json.Unmarshal(req.Params, &call); err != nil {
			return rpcResponse{JSONRPC: "2.0", ID: req.ID, Error: &rpcError{Code: -32602, Message: "invalid tool arguments"}}
		}
		output, isErr := s.callTool(ctx, call.Name, call.Arguments)
		if s.Audit != nil {
			s.Audit.Record(auth.Event{
				Actor:  "mcp-stdio",
				Action: "mcp:" + call.Name,
				OK:     !isErr,
			})
		}
		textBytes, _ := json.MarshalIndent(output, "", "  ")
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Result: toolResult{
				IsError: isErr,
				Content: []toolContent{{Type: "text", Text: string(textBytes)}},
			},
		}
	default:
		return rpcResponse{
			JSONRPC: "2.0",
			ID:      req.ID,
			Error:   &rpcError{Code: -32601, Message: "method not found: " + req.Method},
		}
	}
}

func (s *Server) toolSchemas() []map[string]any {
	obj := func(props map[string]any, req ...string) map[string]any {
		m := map[string]any{"type": "object", "properties": props}
		if len(req) > 0 {
			m["required"] = req
		}
		return m
	}
	strProp := func(desc string) map[string]any { return map[string]any{"type": "string", "description": desc} }
	return []map[string]any{
		{
			"name":        "list_projects",
			"description": "List independent ConTeXt Studio projects in the configured projects root.",
			"inputSchema": obj(map[string]any{}),
		},
		{
			"name":        "doctor",
			"description": "Inspect ConTeXt LMTX compiler and sandbox readiness without executing untrusted TeX.",
			"inputSchema": obj(map[string]any{"project": strProp("Project ID (default: main)")}),
		},
		{
			"name":        "list_pages",
			"description": "List books, language entries, active compile tags, and ordered pages in a project.",
			"inputSchema": obj(map[string]any{
				"project": strProp("Project ID (default: main)"),
				"book_id": strProp("Optional book ID (defaults to first book)"),
			}),
		},
		{
			"name":        "get_page",
			"description": "Read a page's title, heading kind, format, and plain text / structured content.",
			"inputSchema": obj(map[string]any{
				"project":  strProp("Project ID (default: main)"),
				"book_id":  strProp("Optional book ID"),
				"entry_id": strProp("Optional language entry ID"),
				"page_id":  strProp("Page section ID"),
			}, "page_id"),
		},
		{
			"name":        "project_structure",
			"description": "Inspect the generated AdvancedKit-compatible build tree (setups/, section/, sources/, targets/).",
			"inputSchema": obj(map[string]any{
				"project": strProp("Project ID (default: main)"),
				"book_id": strProp("Optional book ID"),
				"target":  strProp("book, cover, or template-cover (default: book)"),
			}),
		},
		{
			"name":        "propose_page_edit",
			"description": "Create a reviewable diff proposal for updating a page's title and/or plain paragraphs without mutating disk yet.",
			"inputSchema": obj(map[string]any{
				"project":  strProp("Project ID (default: main)"),
				"book_id":  strProp("Optional book ID"),
				"entry_id": strProp("Optional language entry ID"),
				"page_id":  strProp("Page section ID"),
				"title":    strProp("Optional new page title"),
				"text":     strProp("New plain-text body (double newline separates paragraphs)"),
			}, "page_id", "text"),
		},
		{
			"name":        "apply_changes",
			"description": "Apply a previously reviewed proposal ID through revision-checked atomic save (requires write scope).",
			"inputSchema": obj(map[string]any{
				"proposal_id": strProp("Proposal ID returned by propose_page_edit"),
			}, "proposal_id"),
		},
		{
			"name":        "set_compile_tags",
			"description": "Update active compile tags or output profile on a book through revision-checked save (requires write scope).",
			"inputSchema": obj(map[string]any{
				"project":   strProp("Project ID (default: main)"),
				"book_id":   strProp("Optional book ID"),
				"output_id": strProp("Optional output profile ID"),
				"tags":      map[string]any{"type": "object", "description": "Category ID -> Tag ID map"},
			}),
		},
		{
			"name":        "start_build",
			"description": "Compile a saved book snapshot in the isolated sandbox and return diagnostics and PDF availability (requires write scope).",
			"inputSchema": obj(map[string]any{
				"project":   strProp("Project ID (default: main)"),
				"book_id":   strProp("Optional book ID"),
				"entry_id":  strProp("Optional language entry ID"),
				"output_id": strProp("Optional output profile ID"),
				"target":    strProp("book, cover, or template-cover"),
			}),
		},
	}
}

func extractPlainText(n *workspace.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == "text" {
		return n.Text
	}
	parts := []string{}
	for i := range n.Content {
		child := extractPlainText(&n.Content[i])
		if child != "" {
			parts = append(parts, child)
		}
	}
	if n.Type == "doc" {
		return strings.Join(parts, "\n\n")
	}
	return strings.Join(parts, "")
}

func buildStructuredDoc(text string) *workspace.Node {
	blocks := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n\n")
	nodes := []workspace.Node{}
	for _, blk := range blocks {
		trimmed := strings.TrimSpace(blk)
		if trimmed == "" {
			continue
		}
		nodes = append(nodes, workspace.Node{
			Type:    "paragraph",
			Content: []workspace.Node{{Type: "text", Text: trimmed}},
		})
	}
	if len(nodes) == 0 {
		return workspace.EmptyDocument()
	}
	return &workspace.Node{Type: "doc", Content: nodes}
}

func simpleDiff(oldTitle, newTitle, oldText, newText string) string {
	var b strings.Builder
	if oldTitle != newTitle {
		fmt.Fprintf(&b, "- title: %s\n+ title: %s\n", oldTitle, newTitle)
	}
	for _, line := range strings.Split(oldText, "\n") {
		if line != "" {
			fmt.Fprintf(&b, "- %s\n", line)
		}
	}
	for _, line := range strings.Split(newText, "\n") {
		if line != "" {
			fmt.Fprintf(&b, "+ %s\n", line)
		}
	}
	return b.String()
}

func (s *Server) resolveBook(projectID, bookID, entryID string) (*app.Service, workspace.Workspace, int, int, error) {
	if projectID == "" {
		projectID = "main"
	}
	svc, err := s.Projects.Service(projectID)
	if err != nil {
		return nil, workspace.Workspace{}, -1, -1, fmt.Errorf("project %q not found", projectID)
	}
	w, err := svc.Workspace()
	if err != nil {
		return nil, workspace.Workspace{}, -1, -1, err
	}
	bIdx := 0
	if bookID != "" {
		bIdx = -1
		for i, b := range w.Books {
			if b.ID == bookID {
				bIdx = i
				break
			}
		}
	}
	if bIdx < 0 || bIdx >= len(w.Books) {
		return nil, workspace.Workspace{}, -1, -1, errors.New("book not found")
	}
	targetEntry := entryID
	if targetEntry == "" {
		targetEntry = w.Books[bIdx].EntryID
	}
	eIdx := 0
	for i, e := range w.Books[bIdx].Entries {
		if e.ID == targetEntry {
			eIdx = i
			break
		}
	}
	return svc, w, bIdx, eIdx, nil
}

func (s *Server) callTool(ctx context.Context, name string, raw json.RawMessage) (any, bool) {
	errObj := func(msg string) (any, bool) { return map[string]any{"error": msg}, true }
	if len(raw) == 0 {
		raw = []byte("{}")
	}
	switch name {
	case "list_projects":
		list, err := s.Projects.List()
		if err != nil {
			return errObj(err.Error())
		}
		return list, false
	case "doctor":
		var args struct {
			Project string `json:"project"`
		}
		_ = json.Unmarshal(raw, &args)
		if args.Project == "" {
			args.Project = "main"
		}
		svc, err := s.Projects.Service(args.Project)
		if err != nil {
			return errObj(err.Error())
		}
		return svc.CompilerStatus(ctx), false
	case "list_pages":
		var args struct {
			Project string `json:"project"`
			BookID  string `json:"book_id"`
		}
		_ = json.Unmarshal(raw, &args)
		_, w, bIdx, _, err := s.resolveBook(args.Project, args.BookID, "")
		if err != nil {
			return errObj(err.Error())
		}
		b := w.Books[bIdx]
		entries := []map[string]any{}
		for _, e := range b.Entries {
			pages := []map[string]any{}
			for _, sec := range e.Sections {
				pages = append(pages, map[string]any{
					"id":     sec.ID,
					"title":  sec.Title,
					"kind":   sec.Kind,
					"level":  sec.Level,
					"format": sec.Format,
				})
			}
			entries = append(entries, map[string]any{
				"id":          e.ID,
				"name":        e.Name,
				"language_id": e.LanguageID,
				"pages":       pages,
			})
		}
		return map[string]any{
			"revision":  w.Revision,
			"book_id":   b.ID,
			"title":     b.Title,
			"entry_id":  b.EntryID,
			"output_id": b.OutputID,
			"tags":      b.Tags,
			"entries":   entries,
		}, false
	case "get_page":
		var args struct {
			Project string `json:"project"`
			BookID  string `json:"book_id"`
			EntryID string `json:"entry_id"`
			PageID  string `json:"page_id"`
		}
		_ = json.Unmarshal(raw, &args)
		_, w, bIdx, eIdx, err := s.resolveBook(args.Project, args.BookID, args.EntryID)
		if err != nil {
			return errObj(err.Error())
		}
		for _, sec := range w.Books[bIdx].Entries[eIdx].Sections {
			if sec.ID == args.PageID {
				text := sec.Source
				if sec.Format == "structured" {
					text = extractPlainText(sec.Document)
				}
				return map[string]any{
					"revision": w.Revision,
					"page_id":  sec.ID,
					"title":    sec.Title,
					"kind":     sec.Kind,
					"format":   sec.Format,
					"text":     text,
					"document": sec.Document,
				}, false
			}
		}
		return errObj("page not found")
	case "project_structure":
		var args struct {
			Project string `json:"project"`
			BookID  string `json:"book_id"`
			Target  string `json:"target"`
		}
		_ = json.Unmarshal(raw, &args)
		if args.Target == "" {
			args.Target = "book"
		}
		svc, w, bIdx, _, err := s.resolveBook(args.Project, args.BookID, "")
		if err != nil {
			return errObj(err.Error())
		}
		files, err := svc.ProjectFiles(w.Books[bIdx].ID, args.Target)
		if err != nil {
			return errObj(err.Error())
		}
		return map[string]any{"revision": w.Revision, "files": files}, false
	case "propose_page_edit":
		var args struct {
			Project string `json:"project"`
			BookID  string `json:"book_id"`
			EntryID string `json:"entry_id"`
			PageID  string `json:"page_id"`
			Title   string `json:"title"`
			Text    string `json:"text"`
		}
		if err := json.Unmarshal(raw, &args); err != nil {
			return errObj("invalid arguments")
		}
		if args.Project == "" {
			args.Project = "main"
		}
		_, w, bIdx, eIdx, err := s.resolveBook(args.Project, args.BookID, args.EntryID)
		if err != nil {
			return errObj(err.Error())
		}
		for _, sec := range w.Books[bIdx].Entries[eIdx].Sections {
			if sec.ID == args.PageID {
				oldText := sec.Source
				if sec.Format == "structured" {
					oldText = extractPlainText(sec.Document)
				}
				newTitle := sec.Title
				if strings.TrimSpace(args.Title) != "" {
					newTitle = strings.TrimSpace(args.Title)
				}
				var token [12]byte
				_, _ = rand.Read(token[:])
				prop := Proposal{
					ID:        "prop-" + hex.EncodeToString(token[:]),
					ProjectID: args.Project,
					BookID:    w.Books[bIdx].ID,
					EntryID:   w.Books[bIdx].Entries[eIdx].ID,
					PageID:    sec.ID,
					Revision:  w.Revision,
					OldTitle:  sec.Title,
					NewTitle:  newTitle,
					OldText:   oldText,
					NewText:   args.Text,
					Diff:      simpleDiff(sec.Title, newTitle, oldText, args.Text),
					CreatedAt: time.Now().UTC(),
				}
				s.mu.Lock()
				s.proposals[prop.ID] = prop
				s.mu.Unlock()
				return prop, false
			}
		}
		return errObj("page not found")
	case "apply_changes":
		if !s.AllowWrite {
			return errObj("MCP server is running in read-only scope; pass --allow-write to permit mutations")
		}
		var args struct {
			ProposalID string `json:"proposal_id"`
		}
		_ = json.Unmarshal(raw, &args)
		s.mu.Lock()
		prop, ok := s.proposals[args.ProposalID]
		if ok {
			delete(s.proposals, args.ProposalID)
		}
		s.mu.Unlock()
		if !ok {
			return errObj("unknown or already-used proposal_id")
		}
		svc, w, bIdx, eIdx, err := s.resolveBook(prop.ProjectID, prop.BookID, prop.EntryID)
		if err != nil {
			return errObj(err.Error())
		}
		if w.Revision != prop.Revision {
			return errObj(fmt.Sprintf("revision conflict: proposal base %d != current %d", prop.Revision, w.Revision))
		}
		found := false
		for i := range w.Books[bIdx].Entries[eIdx].Sections {
			sec := &w.Books[bIdx].Entries[eIdx].Sections[i]
			if sec.ID == prop.PageID {
				sec.Title = prop.NewTitle
				if sec.Format == "structured" {
					sec.Document = buildStructuredDoc(prop.NewText)
				} else {
					sec.Source = prop.NewText
				}
				found = true
				break
			}
		}
		if !found {
			return errObj("page no longer exists")
		}
		saved, err := svc.Save(w)
		if err != nil {
			return errObj(err.Error())
		}
		return map[string]any{"applied": true, "revision": saved.Revision, "page_id": prop.PageID}, false
	case "set_compile_tags":
		if !s.AllowWrite {
			return errObj("MCP server is running in read-only scope; pass --allow-write to permit mutations")
		}
		var args struct {
			Project  string            `json:"project"`
			BookID   string            `json:"book_id"`
			OutputID string            `json:"output_id"`
			Tags     map[string]string `json:"tags"`
		}
		_ = json.Unmarshal(raw, &args)
		svc, w, bIdx, _, err := s.resolveBook(args.Project, args.BookID, "")
		if err != nil {
			return errObj(err.Error())
		}
		if args.OutputID != "" {
			w.Books[bIdx].OutputID = args.OutputID
		}
		if args.Tags != nil {
			w.Books[bIdx].Tags = args.Tags
		}
		saved, err := svc.Save(w)
		if err != nil {
			return errObj(err.Error())
		}
		return map[string]any{"applied": true, "revision": saved.Revision, "tags": saved.Books[bIdx].Tags, "output_id": saved.Books[bIdx].OutputID}, false
	case "start_build":
		if !s.AllowWrite {
			return errObj("MCP server is running in read-only scope; pass --allow-write to run builds")
		}
		var args struct {
			Project  string `json:"project"`
			BookID   string `json:"book_id"`
			EntryID  string `json:"entry_id"`
			OutputID string `json:"output_id"`
			Target   string `json:"target"`
		}
		_ = json.Unmarshal(raw, &args)
		if args.Target == "" {
			args.Target = "book"
		}
		svc, w, bIdx, _, err := s.resolveBook(args.Project, args.BookID, args.EntryID)
		if err != nil {
			return errObj(err.Error())
		}
		res, err := svc.BuildOutput(ctx, w.Books[bIdx].ID, w.Revision, args.Target, args.OutputID, args.EntryID)
		if err != nil {
			return errObj(err.Error())
		}
		return res, !res.Success
	default:
		return errObj("unknown tool: " + name)
	}
}

// DefaultScopeFromEnv checks CONTEXT_STUDIO_MCP_SCOPE for explicit write permission.
func DefaultScopeFromEnv() bool {
	v := strings.ToLower(strings.TrimSpace(os.Getenv("CONTEXT_STUDIO_MCP_SCOPE")))
	return v == "write" || v == "read-write"
}
