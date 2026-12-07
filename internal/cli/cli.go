// Package cli implements the non-interactive and interactive terminal adapters
// over internal/app (docs/foundation/002, 005, and 008).
package cli

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/seyalco/ConTeXt-Studio/internal/app"
	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/install"
	"github.com/seyalco/ConTeXt-Studio/internal/mcp"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

const (
	ExitOK           = 0
	ExitUserError    = 1
	ExitPrerequisite = 2
	ExitConflict     = 3
)

type Config struct {
	ProjectsDir string
	LegacyDir   string
	Image       string
	In          io.Reader
	Out         io.Writer
	Err         io.Writer
	IsTTY       bool
}

// Env reads primary CONTEXT_STUDIO_* variables with transparent fallback to
// legacy CONTEXT_LAB_* variables so existing deployments keep working.
func Env(studioKey, labKey, fallback string) string {
	if v := os.Getenv(studioKey); v != "" {
		return v
	}
	if labKey != "" {
		if v := os.Getenv(labKey); v != "" {
			return v
		}
	}
	return fallback
}

// DefaultProjectsRoot returns ~/Documents/ConTeXt-Studio, or reuses an existing
// ~/Documents/ConTeXt-Lab directory when upgrading an older installation.
func DefaultProjectsRoot() (string, string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", err
	}
	legacyEnv := Env("CONTEXT_STUDIO_DATA", "CONTEXT_LAB_DATA", "")
	if legacyEnv != "" {
		return filepath.Join(legacyEnv, "projects"), legacyEnv, nil
	}
	studioRoot := filepath.Join(home, "Documents", "ConTeXt-Studio")
	oldLabRoot := filepath.Join(home, "Documents", "ConTeXt-Lab")
	if _, err := os.Stat(studioRoot); errors.Is(err, os.ErrNotExist) {
		if info, oldErr := os.Stat(oldLabRoot); oldErr == nil && info.IsDir() {
			return oldLabRoot, "", nil
		}
	}
	return studioRoot, "", nil
}

// IsSubcommand reports whether args[0] selects a CLI command rather than serve flags.
func IsSubcommand(arg string) bool {
	switch arg {
	case "setup", "uninstall", "doctor", "projects", "pages", "template", "tags", "build", "export", "mcp", "version", "help":
		return true
	}
	return false
}

func writeOutput(out io.Writer, asJSON bool, value any, human string) {
	if asJSON {
		enc := json.NewEncoder(out)
		enc.SetIndent("", "  ")
		_ = enc.Encode(value)
		return
	}
	if human != "" {
		fmt.Fprintln(out, human)
	}
}

func writeError(errOut, stdOut io.Writer, asJSON bool, code int, err error) int {
	if asJSON {
		enc := json.NewEncoder(stdOut)
		enc.SetIndent("", "  ")
		_ = enc.Encode(map[string]any{
			"ok":        false,
			"exit_code": code,
			"error":     err.Error(),
		})
	} else {
		fmt.Fprintln(errOut, "Error:", err.Error())
	}
	return code
}

func mapErrCode(err error) int {
	if errors.Is(err, workspace.ErrConflict) || errors.Is(err, app.ErrBusy) {
		return ExitConflict
	}
	return ExitUserError
}

func Run(ctx context.Context, cfg Config, args []string) int {
	if len(args) == 0 || args[0] == "help" {
		printUsage(cfg.Out)
		return ExitOK
	}
	cmd := args[0]
	rest := args[1:]
	switch cmd {
	case "version":
		asJSON := len(rest) > 0 && rest[0] == "--json"
		writeOutput(cfg.Out, asJSON, map[string]string{"app": "ConTeXt Studio", "version": "1.0.0"}, "ConTeXt Studio v1.0.0")
		return ExitOK
	case "doctor":
		return runDoctor(ctx, cfg, rest)
	case "setup":
		return runSetup(ctx, cfg, rest)
	case "uninstall":
		return runUninstall(cfg, rest)
	case "projects":
		return runProjects(cfg, rest)
	case "pages":
		return runPages(cfg, rest)
	case "template":
		return runTemplate(cfg, rest)
	case "tags":
		return runTags(cfg, rest)
	case "build":
		return runBuild(ctx, cfg, rest)
	case "export":
		return runExport(cfg, rest)
	case "mcp":
		return runMCP(ctx, cfg, rest)
	default:
		fmt.Fprintf(cfg.Err, "Unknown command %q\n\n", cmd)
		printUsage(cfg.Err)
		return ExitUserError
	}
}

func printUsage(out io.Writer) {
	fmt.Fprint(out, `ConTeXt Studio — Publishing workspace, template studio, CLI & MCP server

Usage:
  context-studio [serve] [--open] [--projects-dir DIR]
  context-studio installer [--uninstall] [--projects-dir DIR]
  context-studio setup [--projects-dir DIR] [--install-lmtx] [--lmtx-dir DIR] [--yes] [--json]
  context-studio uninstall [--projects-dir DIR] [--with-lmtx] [--with-projects] [--yes] [--json]
  context-studio doctor [--projects-dir DIR] [--json]
  context-studio projects <list|create> [--name NAME] [--json]
  context-studio pages <list|get|edit> [--project ID] [--book ID] [--page ID] [--title T] [--text S | --stdin] [--apply] [--json]
  context-studio template <get|structure> [--project ID] [--book ID] [--target book|cover|template-cover] [--json]
  context-studio tags <list|set> [--project ID] [--book ID] [--category CAT] [--tag TAG] [--apply] [--json]
  context-studio build [--project ID] [--book ID] [--entry LANG] [--output OUT] [--target book|cover|template-cover] [-o FILE.pdf] [--json]
  context-studio export [--project ID] [--book ID] [-o FILE.zip] [--json]
  context-studio mcp [--projects-dir DIR] [--allow-write]
  context-studio version [--json]

Exit codes:
  0  Success
  1  Invalid arguments or user/data error
  2  Unmet compiler or sandbox prerequisite
  3  Workspace revision conflict or busy build
`)
}

func openProjects(cfg Config, overrideDir string) (*app.Projects, *build.Compiler, string, error) {
	dir := cfg.ProjectsDir
	if strings.TrimSpace(overrideDir) != "" {
		dir = overrideDir
	}
	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, nil, "", err
	}
	compiler := build.NewCompiler(absDir, cfg.Image)
	projects, err := app.OpenProjects(absDir, cfg.LegacyDir, compiler)
	if err != nil {
		return nil, nil, "", err
	}
	return projects, compiler, absDir, nil
}

func runDoctor(ctx context.Context, cfg Config, args []string) int {
	fs := flag.NewFlagSet("doctor", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	asJSON := fs.Bool("json", false, "Emit machine-readable JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, compiler, root, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	status := compiler.Check(ctx)
	listing, _ := projects.List()
	termCmds := build.InspectTerminalCommands()
	_, hasBwrap := exec.LookPath("bwrap")
	_, hasPrlimit := exec.LookPath("prlimit")
	_, hasPodman := exec.LookPath("podman")
	_, hasContext := exec.LookPath("context")

	report := map[string]any{
		"ok":                status.Ready,
		"os":                runtime.GOOS,
		"arch":              runtime.GOARCH,
		"projects_root":     root,
		"project_count":     len(listing.Projects),
		"compiler":          status,
		"terminal_commands": termCmds,
		"tools": map[string]bool{
			"context": hasContext == nil,
			"bwrap":   hasBwrap == nil,
			"prlimit": hasPrlimit == nil,
			"podman":  hasPodman == nil,
		},
	}
	var summary strings.Builder
	fmt.Fprintf(&summary, "ConTeXt Studio Doctor\n")
	fmt.Fprintf(&summary, "  Platform      : %s/%s\n", runtime.GOOS, runtime.GOARCH)
	fmt.Fprintf(&summary, "  Projects root : %s (%d projects)\n", root, len(listing.Projects))
	fmt.Fprintf(&summary, "  Terminal PATH :\n")
	for _, c := range termCmds {
		state := "missing"
		if c.Found {
			state = c.Path
		} else if !c.Required {
			state = "missing (optional)"
		}
		fmt.Fprintf(&summary, "    %-11s : %s\n", c.Name, state)
	}
	fmt.Fprintf(&summary, "  Compiler      : ready=%v (%s / %s) — %s", status.Ready, status.Backend, status.Mode, status.Message)
	if status.ContextCommand != "" {
		fmt.Fprintf(&summary, "\n  Command       : %s", status.ContextCommand)
	}
	if status.Root != "" {
		fmt.Fprintf(&summary, "\n  Root folder   : %s", status.Root)
	}
	writeOutput(cfg.Out, *asJSON, report, summary.String())
	if !status.Ready {
		return ExitPrerequisite
	}
	return ExitOK
}

func runUninstall(cfg Config, args []string) int {
	fs := flag.NewFlagSet("uninstall", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	withLMTX := fs.Bool("with-lmtx", false, "Also remove the managed ConTeXt LMTX folder")
	withProjects := fs.Bool("with-projects", false, "Also delete all user projects and PDFs")
	yes := fs.Bool("yes", false, "Confirm removal without interactive prompt")
	asJSON := fs.Bool("json", false, "Emit JSON receipt")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	opts := install.UninstallOptions{
		RemoveBinary:      true,
		RemoveDesktop:     true,
		RemoveManagedLMTX: *withLMTX,
		RemoveProjects:    *withProjects,
	}
	if !*yes {
		if !cfg.IsTTY || *asJSON {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, errors.New("pass --yes to confirm non-interactive uninstall (or run 'context-studio installer --uninstall' for the graphical uninstaller)"))
		}
		fmt.Fprintf(cfg.Out, "Remove ConTeXt Studio binary and desktop launcher? (y/N): ")
		line, _ := bufio.NewReader(cfg.In).ReadString('\n')
		if !strings.HasPrefix(strings.ToLower(strings.TrimSpace(line)), "y") {
			fmt.Fprintln(cfg.Out, "Cancelled.")
			return ExitOK
		}
	}
	receipt, err := install.Uninstall(*dir, opts)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	summary := fmt.Sprintf("Uninstalled %d item(s).", len(receipt.Removed))
	for _, note := range receipt.Notes {
		summary += "\nNote: " + note
	}
	writeOutput(cfg.Out, *asJSON, receipt, summary)
	return ExitOK
}

func runSetup(ctx context.Context, cfg Config, args []string) int {
	fs := flag.NewFlagSet("setup", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	lmtxDir := fs.String("lmtx-dir", "", "Existing or target ConTeXt directory")
	usePath := fs.Bool("use-path", false, "Discover the `context` command directly from your terminal PATH")
	installLMTX := fs.Bool("install-lmtx", false, "Download and install official standalone ConTeXt LMTX if missing")
	mirror := fs.String("mirror", "", "Optional LMTX bootstrap mirror override")
	yes := fs.Bool("yes", false, "Non-interactive mode: accept defaults without prompting")
	asJSON := fs.Bool("json", false, "Emit JSON report")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}

	interactive := cfg.IsTTY && !*yes && !*asJSON
	reader := bufio.NewReader(cfg.In)
	ask := func(prompt, fallback string) string {
		if !interactive {
			return fallback
		}
		fmt.Fprintf(cfg.Out, "%s [%s]: ", prompt, fallback)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(line)
		if line == "" {
			return fallback
		}
		return line
	}

	chosenProjects := ask("Projects folder", *dir)
	projects, compiler, root, err := openProjects(cfg, chosenProjects)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}

	if *usePath {
		if cfgErr := compiler.ConfigurePath(); cfgErr != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, cfgErr)
		}
	}
	status := compiler.Check(ctx)
	if *lmtxDir != "" && !*installLMTX {
		if _, checkErr := os.Stat(*lmtxDir); checkErr == nil {
			if cfgErr := compiler.Configure(*lmtxDir); cfgErr == nil {
				status = compiler.Check(ctx)
			}
		}
	}

	shouldInstall := *installLMTX
	if !status.Ready && interactive && !shouldInstall {
		ans := ask("ConTeXt was not found on your terminal PATH yet. Download standalone ConTeXt LMTX now, or press Enter to install manually yourself? (y/N)", "n")
		shouldInstall = strings.HasPrefix(strings.ToLower(ans), "y")
	}

	if !status.Ready && shouldInstall {
		target := *lmtxDir
		if target == "" {
			target = build.DefaultLMTXDir()
		}
		target = ask("Install standalone ConTeXt LMTX into", target)
		if !*asJSON {
			fmt.Fprintf(cfg.Out, "Provisioning ConTeXt LMTX into %s ...\n", target)
		}
		installedStatus, instErr := compiler.Install(ctx, target, *mirror)
		if instErr != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitPrerequisite, instErr)
		}
		status = installedStatus
	}

	smokePassed := false
	if status.Ready {
		svc, svcErr := projects.Service("main")
		if svcErr == nil {
			if res, testErr := svc.TestCompiler(ctx); testErr == nil && res.Success {
				smokePassed = true
			}
		}
	}

	result := map[string]any{
		"ok":            status.Ready,
		"projects_root": root,
		"compiler":      status,
		"smoke_tested":  smokePassed,
		"launch_cmd":    "context-studio --open",
	}
	var msg strings.Builder
	fmt.Fprintf(&msg, "\nConTeXt Studio Setup Summary\n")
	fmt.Fprintf(&msg, "  Projects folder : %s (Showcase project seeded)\n", root)
	fmt.Fprintf(&msg, "  Compiler ready  : %v (%s)\n", status.Ready, status.Message)
	if smokePassed {
		fmt.Fprintf(&msg, "  Smoke test      : passed (isolated PDF compile verified)\n")
	}
	fmt.Fprintf(&msg, "\nStart the studio:\n  context-studio --open\n")
	writeOutput(cfg.Out, *asJSON, result, msg.String())
	if !status.Ready {
		return ExitPrerequisite
	}
	return ExitOK
}

func runProjects(cfg Config, args []string) int {
	sub := "list"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("projects", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	name := fs.String("name", "", "Name for new project")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, _, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	switch sub {
	case "list":
		listing, err := projects.List()
		if err != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
		}
		var lines []string
		for _, p := range listing.Projects {
			lines = append(lines, fmt.Sprintf("%s\t%s\t%s", p.ID, p.Name, p.Path))
		}
		writeOutput(cfg.Out, *asJSON, listing, strings.Join(lines, "\n"))
		return ExitOK
	case "create":
		if strings.TrimSpace(*name) == "" && fs.NArg() > 0 {
			*name = strings.Join(fs.Args(), " ")
		}
		info, err := projects.Create(*name)
		if err != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
		}
		writeOutput(cfg.Out, *asJSON, info, fmt.Sprintf("Created project %s (%s) at %s", info.Name, info.ID, info.Path))
		return ExitOK
	default:
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("unknown projects action %q (use list or create)", sub))
	}
}

func resolveServiceAndBook(projects *app.Projects, projectID, bookID string) (*app.Service, workspace.Workspace, int, error) {
	if projectID == "" {
		projectID = "main"
	}
	svc, err := projects.Service(projectID)
	if err != nil {
		return nil, workspace.Workspace{}, -1, fmt.Errorf("project %q not found", projectID)
	}
	w, err := svc.Workspace()
	if err != nil {
		return nil, workspace.Workspace{}, -1, err
	}
	idx := 0
	if bookID != "" {
		idx = -1
		for i, b := range w.Books {
			if b.ID == bookID {
				idx = i
				break
			}
		}
	}
	if idx < 0 || idx >= len(w.Books) {
		return nil, workspace.Workspace{}, -1, fmt.Errorf("book %q not found", bookID)
	}
	return svc, w, idx, nil
}

func nodeText(n *workspace.Node) string {
	if n == nil {
		return ""
	}
	if n.Type == "text" {
		return n.Text
	}
	parts := []string{}
	for i := range n.Content {
		if t := nodeText(&n.Content[i]); t != "" {
			parts = append(parts, t)
		}
	}
	if n.Type == "doc" {
		return strings.Join(parts, "\n\n")
	}
	return strings.Join(parts, "")
}

func runPages(cfg Config, args []string) int {
	sub := "list"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("pages", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	projectID := fs.String("project", "main", "Project ID")
	bookID := fs.String("book", "", "Book ID")
	entryID := fs.String("entry", "", "Language entry ID")
	pageID := fs.String("page", "", "Page section ID")
	title := fs.String("title", "", "Updated page title")
	text := fs.String("text", "", "Updated plain text body")
	fromStdin := fs.Bool("stdin", false, "Read updated text from stdin")
	revision := fs.Int64("revision", -1, "Expected workspace revision")
	apply := fs.Bool("apply", false, "Write changes to disk (default is dry-run)")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, _, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	svc, w, bIdx, err := resolveServiceAndBook(projects, *projectID, *bookID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	b := &w.Books[bIdx]
	targetEntry := *entryID
	if targetEntry == "" {
		targetEntry = b.EntryID
	}
	eIdx := -1
	for i, e := range b.Entries {
		if e.ID == targetEntry {
			eIdx = i
			break
		}
	}
	if eIdx < 0 {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("language entry %q not found", targetEntry))
	}

	switch sub {
	case "list":
		pages := []map[string]any{}
		var lines []string
		for i, s := range b.Entries[eIdx].Sections {
			pages = append(pages, map[string]any{"index": i + 1, "id": s.ID, "title": s.Title, "kind": s.Kind, "level": s.Level, "format": s.Format})
			lines = append(lines, fmt.Sprintf("%d. [%s] %s (%s)", i+1, s.ID, s.Title, s.Kind))
		}
		writeOutput(cfg.Out, *asJSON, map[string]any{"revision": w.Revision, "book_id": b.ID, "entry_id": targetEntry, "pages": pages}, strings.Join(lines, "\n"))
		return ExitOK
	case "get":
		if *pageID == "" {
			*pageID = b.Entries[eIdx].Sections[0].ID
		}
		for _, s := range b.Entries[eIdx].Sections {
			if s.ID == *pageID {
				body := s.Source
				if s.Format == "structured" {
					body = nodeText(s.Document)
				}
				writeOutput(cfg.Out, *asJSON, map[string]any{"revision": w.Revision, "id": s.ID, "title": s.Title, "kind": s.Kind, "format": s.Format, "text": body}, fmt.Sprintf("# %s (%s)\n\n%s", s.Title, s.ID, body))
				return ExitOK
			}
		}
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("page %q not found", *pageID))
	case "edit":
		if *pageID == "" {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, errors.New("--page is required for pages edit"))
		}
		if *revision >= 0 && uint64(*revision) != w.Revision {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitConflict, workspace.ErrConflict)
		}
		newBody := *text
		if *fromStdin {
			raw, readErr := io.ReadAll(cfg.In)
			if readErr != nil {
				return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, readErr)
			}
			newBody = strings.TrimRight(string(raw), "\r\n")
		}
		for i := range b.Entries[eIdx].Sections {
			sec := &b.Entries[eIdx].Sections[i]
			if sec.ID != *pageID {
				continue
			}
			oldTitle := sec.Title
			if strings.TrimSpace(*title) != "" {
				sec.Title = strings.TrimSpace(*title)
			}
			if *fromStdin || *text != "" {
				if sec.Format == "structured" {
					paragraphs := []workspace.Node{}
					for _, blk := range strings.Split(newBody, "\n\n") {
						if trimmed := strings.TrimSpace(blk); trimmed != "" {
							paragraphs = append(paragraphs, workspace.Node{Type: "paragraph", Content: []workspace.Node{{Type: "text", Text: trimmed}}})
						}
					}
					if len(paragraphs) == 0 {
						sec.Document = workspace.EmptyDocument()
					} else {
						sec.Document = &workspace.Node{Type: "doc", Content: paragraphs}
					}
				} else {
					sec.Source = newBody
				}
			}
			if !*apply {
				writeOutput(cfg.Out, *asJSON, map[string]any{
					"dry_run":       true,
					"applied":       false,
					"base_revision": w.Revision,
					"page_id":       sec.ID,
					"old_title":     oldTitle,
					"new_title":     sec.Title,
				}, fmt.Sprintf("Dry-run for page %q (revision %d). Re-run with --apply to save.", sec.ID, w.Revision))
				return ExitOK
			}
			saved, saveErr := svc.Save(w)
			if saveErr != nil {
				return writeError(cfg.Err, cfg.Out, *asJSON, mapErrCode(saveErr), saveErr)
			}
			writeOutput(cfg.Out, *asJSON, map[string]any{"applied": true, "revision": saved.Revision, "page_id": sec.ID}, fmt.Sprintf("Saved page %q at revision %d.", sec.ID, saved.Revision))
			return ExitOK
		}
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("page %q not found", *pageID))
	default:
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("unknown pages action %q", sub))
	}
}

func runTemplate(cfg Config, args []string) int {
	sub := "get"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("template", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	projectID := fs.String("project", "main", "Project ID")
	bookID := fs.String("book", "", "Book ID")
	target := fs.String("target", "book", "Target: book, cover, or template-cover")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, _, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	svc, w, bIdx, err := resolveServiceAndBook(projects, *projectID, *bookID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	b := w.Books[bIdx]
	switch sub {
	case "get":
		for _, t := range w.Templates {
			if t.ID == b.TemplateID {
				writeOutput(cfg.Out, *asJSON, t, fmt.Sprintf("Template: %s (%s) · %d outputs · %d languages · %d components", t.Name, t.ID, len(t.Outputs), len(t.Languages), len(t.Components)))
				return ExitOK
			}
		}
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, errors.New("template not found"))
	case "structure":
		files, err := svc.ProjectFiles(b.ID, *target)
		if err != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
		}
		var paths []string
		for _, f := range files {
			paths = append(paths, fmt.Sprintf("%s (%d B)", f.Path, f.Size))
		}
		writeOutput(cfg.Out, *asJSON, files, strings.Join(paths, "\n"))
		return ExitOK
	default:
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("unknown template action %q", sub))
	}
}

func runTags(cfg Config, args []string) int {
	sub := "list"
	if len(args) > 0 && !strings.HasPrefix(args[0], "-") {
		sub = args[0]
		args = args[1:]
	}
	fs := flag.NewFlagSet("tags", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	projectID := fs.String("project", "main", "Project ID")
	bookID := fs.String("book", "", "Book ID")
	category := fs.String("category", "", "Tag category ID")
	tag := fs.String("tag", "", "Tag ID (empty clears category)")
	apply := fs.Bool("apply", false, "Apply tag change to disk")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, _, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	svc, w, bIdx, err := resolveServiceAndBook(projects, *projectID, *bookID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	b := &w.Books[bIdx]
	var tmpl workspace.Template
	for _, t := range w.Templates {
		if t.ID == b.TemplateID {
			tmpl = t
			break
		}
	}
	switch sub {
	case "list":
		payload := map[string]any{"revision": w.Revision, "active_tags": b.Tags, "categories": tmpl.TagCategories}
		var lines []string
		for _, c := range tmpl.TagCategories {
			names := []string{}
			for _, tg := range c.Tags {
				names = append(names, tg.ID)
			}
			lines = append(lines, fmt.Sprintf("%s (%s): [%s] active=%q", c.Name, c.ID, strings.Join(names, ", "), b.Tags[c.ID]))
		}
		writeOutput(cfg.Out, *asJSON, payload, strings.Join(lines, "\n"))
		return ExitOK
	case "set":
		if *category == "" {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, errors.New("--category is required"))
		}
		if b.Tags == nil {
			b.Tags = map[string]string{}
		}
		if *tag == "" {
			delete(b.Tags, *category)
		} else {
			b.Tags[*category] = *tag
		}
		if err := workspace.ValidateTagSelection(*b, tmpl); err != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
		}
		if !*apply {
			writeOutput(cfg.Out, *asJSON, map[string]any{"dry_run": true, "applied": false, "proposed_tags": b.Tags}, "Dry-run valid. Pass --apply to save tag selection.")
			return ExitOK
		}
		saved, err := svc.Save(w)
		if err != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, mapErrCode(err), err)
		}
		writeOutput(cfg.Out, *asJSON, map[string]any{"applied": true, "revision": saved.Revision, "active_tags": saved.Books[bIdx].Tags}, fmt.Sprintf("Saved compile tags at revision %d.", saved.Revision))
		return ExitOK
	default:
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, fmt.Errorf("unknown tags action %q", sub))
	}
}

func runBuild(ctx context.Context, cfg Config, args []string) int {
	fs := flag.NewFlagSet("build", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	projectID := fs.String("project", "main", "Project ID")
	bookID := fs.String("book", "", "Book ID")
	entryID := fs.String("entry", "", "Language entry ID")
	outputID := fs.String("output", "", "Output profile ID")
	target := fs.String("target", "book", "Build target: book, cover, or template-cover")
	outPath := fs.String("o", "", "Optional output PDF file path")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, compiler, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	if status := compiler.Check(ctx); !status.Ready {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitPrerequisite, errors.New(status.Message))
	}
	svc, w, bIdx, err := resolveServiceAndBook(projects, *projectID, *bookID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	b := w.Books[bIdx]
	res, err := svc.BuildOutput(ctx, b.ID, w.Revision, *target, *outputID, *entryID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, mapErrCode(err), err)
	}
	if !res.Success {
		writeOutput(cfg.Out, *asJSON, res, "Build failed:\n"+res.Log)
		return ExitUserError
	}
	writtenTo := ""
	if *outPath != "" {
		f, pdfErr := svc.PDFTarget(b.ID, *target, *outputID, *entryID)
		if pdfErr != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, pdfErr)
		}
		pdfBytes, _ := io.ReadAll(f)
		f.Close()
		if writeErr := os.WriteFile(*outPath, pdfBytes, 0644); writeErr != nil {
			return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, writeErr)
		}
		writtenTo = *outPath
	}
	payload := map[string]any{
		"success":     true,
		"pdf_url":     res.PDFURL,
		"output_file": writtenTo,
		"diagnostics": res.Diagnostics,
	}
	msg := "PDF compiled successfully."
	if writtenTo != "" {
		msg += " Saved to " + writtenTo
	}
	writeOutput(cfg.Out, *asJSON, payload, msg)
	return ExitOK
}

func runExport(cfg Config, args []string) int {
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	projectID := fs.String("project", "main", "Project ID")
	bookID := fs.String("book", "", "Book ID")
	outPath := fs.String("o", "context-studio-project.zip", "Destination ZIP file path")
	asJSON := fs.Bool("json", false, "Emit JSON")
	if err := fs.Parse(args); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	projects, _, _, err := openProjects(cfg, *dir)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	svc, w, bIdx, err := resolveServiceAndBook(projects, *projectID, *bookID)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	archive, err := svc.Export(w.Books[bIdx].ID, w.Revision)
	if err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, mapErrCode(err), err)
	}
	if err := os.WriteFile(*outPath, archive, 0644); err != nil {
		return writeError(cfg.Err, cfg.Out, *asJSON, ExitUserError, err)
	}
	writeOutput(cfg.Out, *asJSON, map[string]any{"ok": true, "file": *outPath, "bytes": len(archive)}, fmt.Sprintf("Exported %s (%d bytes)", *outPath, len(archive)))
	return ExitOK
}

func runMCP(ctx context.Context, cfg Config, args []string) int {
	fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	dir := fs.String("projects-dir", cfg.ProjectsDir, "Projects root folder")
	allowWrite := fs.Bool("allow-write", mcp.DefaultScopeFromEnv(), "Allow revision-checked write and build tools")
	if err := fs.Parse(args); err != nil {
		fmt.Fprintln(cfg.Err, "Error:", err)
		return ExitUserError
	}
	projects, _, root, err := openProjects(cfg, *dir)
	if err != nil {
		fmt.Fprintln(cfg.Err, "Error:", err)
		return ExitUserError
	}
	srv := mcp.NewServer(projects, root, *allowWrite)
	if err := srv.ServeStdio(ctx, cfg.In, cfg.Out); err != nil && !errors.Is(err, context.Canceled) {
		fmt.Fprintln(cfg.Err, "MCP error:", err)
		return ExitUserError
	}
	return ExitOK
}
