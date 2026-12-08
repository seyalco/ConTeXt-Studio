// Package app is the shared operation boundary for the browser and future AI/MCP adapters.
package app

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/seyalco/ConTeXt-Studio/internal/alp"
	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/media"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

var ErrBusy = errors.New("a build is already running; try again when it finishes")
var ErrAssetInUse = errors.New("asset is currently used by a book or template")

type Service struct {
	projectID string
	store     *workspace.Store
	runner    build.Runner
	gate      chan struct{}
	media     *media.Store
}
type BuildResult struct {
	Success     bool               `json:"success"`
	Log         string             `json:"log"`
	PDFURL      *string            `json:"pdf_url"`
	Diagnostics []build.Diagnostic `json:"diagnostics"`
}

func New(store *workspace.Store, runner build.Runner) *Service {
	return &Service{store: store, runner: runner, gate: make(chan struct{}, 1), media: &media.Store{Root: filepath.Join(store.Dir(), "assets")}}
}
func (s *Service) Workspace() (workspace.Workspace, error) { return s.store.Load() }
func (s *Service) Save(value workspace.Workspace) (workspace.Workspace, error) {
	if err := value.Validate(); err != nil {
		return workspace.Workspace{}, err
	}
	for _, t := range value.Templates {
		for id := range t.AssetFolders {
			if _, err := s.media.Read(id); err != nil {
				return workspace.Workspace{}, fmt.Errorf("folder asset %q is unavailable", id)
			}
		}
		for _, id := range append(t.Assets, append(t.Images, t.CoverDefaults.ImageID)...) {
			if id == "" {
				continue
			}
			if _, err := s.media.Read(id); err != nil {
				return workspace.Workspace{}, fmt.Errorf("template resource %q is unavailable", id)
			}
		}
	}
	for _, b := range value.Books {
		for _, id := range append(workspace.BookFigureIDs(b), b.Images...) {
			if id == "" {
				continue
			}
			if _, err := s.media.Read(id); err != nil {
				return workspace.Workspace{}, fmt.Errorf("figure image %q is unavailable", id)
			}
		}
	}
	return s.store.Save(value)
}
func (s *Service) findBook(id string) (workspace.Workspace, workspace.Book, workspace.Template, error) {
	value, err := s.store.Load()
	if err != nil {
		return value, workspace.Book{}, workspace.Template{}, err
	}
	for _, b := range value.Books {
		if b.ID == id {
			for _, t := range value.Templates {
				if t.ID == b.TemplateID {
					return value, b, t, nil
				}
			}
		}
	}
	return value, workspace.Book{}, workspace.Template{}, os.ErrNotExist
}
func (s *Service) Source(id string) (string, error) {
	_, b, t, err := s.findBook(id)
	if err != nil {
		return "", err
	}
	p, err := s.project(b, t, "book")
	return p.Main, err
}
func (s *Service) Build(ctx context.Context, id string, revision uint64) (BuildResult, error) {
	return s.BuildTarget(ctx, id, revision, "book")
}
func (s *Service) BuildTarget(ctx context.Context, id string, revision uint64, target string) (BuildResult, error) {
	return s.BuildOutput(ctx, id, revision, target, "", "")
}
func (s *Service) BuildOutput(ctx context.Context, id string, revision uint64, target, outputID, entryID string) (BuildResult, error) {
	if target != "book" && target != "cover" && target != "template-cover" {
		return BuildResult{}, errors.New("unknown build target")
	}
	select {
	case s.gate <- struct{}{}:
		defer func() { <-s.gate }()
	default:
		return BuildResult{}, ErrBusy
	}
	value, book, template, err := s.findBook(id)
	if err != nil {
		return BuildResult{}, err
	}
	if value.Revision != revision {
		return BuildResult{}, workspace.ErrConflict
	}
	if entryID != "" {
		book.EntryID = entryID
	}
	if _, ok := workspace.FindEntry(book, book.EntryID); !ok {
		return BuildResult{}, errors.New("unknown language entry")
	}
	if outputID != "" {
		book.OutputID = outputID
	}
	valid := false
	for _, o := range template.Outputs {
		if o.ID == book.OutputID {
			valid = true
		}
	}
	if !valid {
		return BuildResult{}, errors.New("unknown output profile")
	}
	compileBook := book
	selectedEntry, _ := workspace.FindEntry(book, book.EntryID)
	compileBook.Entries = []workspace.Entry{selectedEntry}
	project, err := s.project(compileBook, template, target, true)
	if err != nil {
		return BuildResult{}, err
	}
	result, err := s.runner.Build(ctx, build.Input{Source: project.Main, Files: project.Files})
	if err != nil {
		return BuildResult{}, err
	}
	output := BuildResult{Success: result.Success, Log: result.Log, Diagnostics: build.Diagnostics(result.Log)}
	if result.Success {
		dir, dirErr := s.outputDir(true)
		if dirErr != nil {
			return BuildResult{}, dirErr
		}
		if err = workspace.AtomicWrite(dir, pdfName(book.ID, target, book.OutputID, book.EntryID, tagSelectionKey(book.Tags)), result.PDF); err != nil {
			return BuildResult{}, err
		}
		url := fmt.Sprintf("/api/pdf/%s?revision=%d&target=%s&output_id=%s&entry_id=%s", book.ID, value.Revision, target, book.OutputID, book.EntryID) + "&tags=" + url.QueryEscape(tagSelectionKey(book.Tags))
		if s.projectID != "" {
			url += "&project=" + s.projectID
		}
		output.PDFURL = &url
	}
	return output, nil
}
func (s *Service) PDF(id string) (*os.File, error) { return s.PDFTarget(id, "book", "", "") }
func (s *Service) PDFTarget(id, target, outputID, entryID string, selections ...string) (*os.File, error) {
	if !workspace.ValidID(id) || (target != "book" && target != "cover" && target != "template-cover") {
		return nil, os.ErrNotExist
	}
	_, b, design, err := s.findBook(id)
	if err != nil {
		return nil, err
	}
	if len(selections) > 0 {
		if len(selections[0]) > 16384 {
			return nil, os.ErrNotExist
		}
		b.Tags = map[string]string{}
		if json.Unmarshal([]byte(selections[0]), &b.Tags) != nil {
			return nil, os.ErrNotExist
		}
		// Validate against the template before accepting a requested variant.
		if workspace.ValidateTagSelection(b, design) != nil {
			return nil, os.ErrNotExist
		}
	}
	if outputID == "" {
		outputID = b.OutputID
	}
	if entryID == "" {
		entryID = b.EntryID
	}
	if !workspace.ValidID(outputID) || !workspace.ValidID(entryID) {
		return nil, os.ErrNotExist
	}
	name := pdfName(id, target, outputID, entryID, tagSelectionKey(b.Tags))
	dir, err := s.outputDir(false)
	if err == nil {
		f, openErr := os.Open(filepath.Join(dir, name))
		if openErr == nil || !errors.Is(openErr, os.ErrNotExist) {
			return f, openErr
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	// Older releases stored successful PDFs in the project root.
	return os.Open(filepath.Join(s.store.Dir(), name))
}

func (s *Service) Assets() ([]media.Asset, error) { return s.media.List() }
func (s *Service) UploadAsset(name string, data []byte) (media.Asset, error) {
	asset, err := s.media.Upload(name, data)
	if err != nil {
		return media.Asset{}, err
	}
	_, _ = s.ALPStatus()
	return asset, nil
}
func (s *Service) Asset(id string) ([]byte, error) { return s.media.Read(id) }
func (s *Service) RenameAsset(id, name string) (media.Asset, error) {
	asset, err := s.media.Rename(id, name)
	if err != nil {
		return media.Asset{}, err
	}
	_, _ = s.ALPStatus()
	return asset, nil
}

// collectALPAssets gathers all project assets with their exact relative `sources/...`
// paths and usage status for Asset Ledger Protocol (git alp) reconciliation.
func (s *Service) collectALPAssets() ([]alp.AssetInput, error) {
	value, err := s.store.Load()
	if err != nil {
		return nil, err
	}
	assets, err := s.media.List()
	if err != nil {
		return nil, err
	}
	used := map[string]bool{}
	for _, b := range value.Books {
		for _, id := range append(workspace.BookFigureIDs(b), b.Images...) {
			used[id] = true
		}
		for _, e := range b.Entries {
			if e.Cover.ImageID != "" {
				used[e.Cover.ImageID] = true
			}
		}
	}
	for _, t := range value.Templates {
		if t.CoverDefaults.ImageID != "" {
			used[t.CoverDefaults.ImageID] = true
		}
		for _, id := range append(t.Assets, t.Images...) {
			used[id] = true
		}
	}

	// Pick the primary template that maps an asset to a resource folder (or first template).
	pathFor := func(a media.Asset) string {
		for _, t := range value.Templates {
			if t.AssetFolders[a.ID] != "" {
				return t.AssetPath(a.ID)
			}
		}
		if strings.HasPrefix(a.MediaType, "font/") || strings.HasSuffix(a.ID, ".ttf") || strings.HasSuffix(a.ID, ".otf") {
			return "sources/fonts/" + a.ID
		}
		return "sources/images/" + a.ID
	}

	inputs := make([]alp.AssetInput, 0, len(assets))
	for _, a := range assets {
		data, readErr := s.media.Read(a.ID)
		if readErr != nil {
			continue
		}
		inputs = append(inputs, alp.AssetInput{
			ID:           a.ID,
			Name:         a.Name,
			MediaType:    a.MediaType,
			Size:         a.Size,
			Data:         data,
			RelativePath: pathFor(a),
			InUse:        used[a.ID],
		})
	}
	return inputs, nil
}

// ALPStatus reconciles design-log/ ledgers with the project's assets and returns
// the current Asset Ledger Protocol (git alp) state, S3 sync config, and tool paths.
func (s *Service) ALPStatus() (alp.Status, error) {
	inputs, err := s.collectALPAssets()
	if err != nil {
		return alp.Status{}, err
	}
	return alp.Reconcile(s.store.Dir(), inputs)
}

// SaveALPConfig persists .alpconfig (S3 sync endpoint, raw remote, author handle)
// and updates all design-log/**/*.log ledgers to reflect the new export remote.
func (s *Service) SaveALPConfig(cfg alp.Config) (alp.Status, error) {
	if _, err := alp.SaveConfig(s.store.Dir(), cfg); err != nil {
		return alp.Status{}, err
	}
	return s.ALPStatus()
}

// SyncALP verifies SHA-256 checksums or syncs (pull/push) project binaries with
// the configured S3 sync address via rclone/HTTPS.
func (s *Service) SyncALP(ctx context.Context, direction string) (alp.SyncResult, alp.Status, error) {
	inputs, err := s.collectALPAssets()
	if err != nil {
		return alp.SyncResult{}, alp.Status{}, err
	}
	res, syncErr := alp.Sync(ctx, s.store.Dir(), direction, inputs)
	status, _ := s.ALPStatus()
	return res, status, syncErr
}

// DeleteAsset removes an unreferenced asset from the project library and detaches
// any folder mapping if the asset is not actively used in any book or template.
func (s *Service) DeleteAsset(id string) error {
	if !media.ValidID(id) {
		return os.ErrNotExist
	}
	value, err := s.store.Load()
	if err != nil {
		return err
	}
	usages := []string{}
	for _, b := range value.Books {
		for _, figID := range append(workspace.BookFigureIDs(b), b.Images...) {
			if figID == id {
				usages = append(usages, fmt.Sprintf("book %q", b.Title))
				break
			}
		}
		for _, e := range b.Entries {
			if e.Cover.ImageID == id {
				usages = append(usages, fmt.Sprintf("cover of %q (%s)", b.Title, e.Name))
			}
		}
	}
	for _, t := range value.Templates {
		if t.CoverDefaults.ImageID == id {
			usages = append(usages, fmt.Sprintf("template cover %q", t.Name))
		}
		for _, aid := range append(t.Assets, t.Images...) {
			if aid == id {
				usages = append(usages, fmt.Sprintf("template %q", t.Name))
				break
			}
		}
	}
	if len(usages) > 0 {
		return fmt.Errorf("%w (%s); detach it first", ErrAssetInUse, strings.Join(usages, ", "))
	}
	folderChanged := false
	for i := range value.Templates {
		if _, ok := value.Templates[i].AssetFolders[id]; ok {
			delete(value.Templates[i].AssetFolders, id)
			folderChanged = true
		}
	}
	if err := s.media.Delete(id); err != nil {
		return err
	}
	if cfg, _, cfgErr := alp.LoadConfig(s.store.Dir()); cfgErr == nil {
		alp.RemoveLedgersForID(s.store.Dir(), cfg, id)
	}
	if folderChanged {
		_, _ = s.store.Save(value)
	}
	return nil
}

// Export and Build consume exactly the same standardized project snapshot.
func (s *Service) Export(id string, revision uint64) ([]byte, error) {
	return s.exportArchive(id, revision, false)
}

// ExportLightweightALP builds a zero-bloat Git-ready ZIP archive containing
// all ConTeXt sources, .alpconfig, .gitignore, and SHA-256 verified design-log/
// ledgers — omitting heavy binary files under sources/ so users hydrate them via `git alp sync`.
func (s *Service) ExportLightweightALP(id string, revision uint64) ([]byte, error) {
	return s.exportArchive(id, revision, true)
}

func (s *Service) exportArchive(id string, revision uint64, lightweightALP bool) ([]byte, error) {
	value, b, t, err := s.findBook(id)
	if err != nil {
		return nil, err
	}
	if value.Revision != revision {
		return nil, workspace.ErrConflict
	}
	project, err := s.project(b, t, "book")
	if err != nil {
		return nil, err
	}
	alpStatus, _ := s.ALPStatus()

	var buf bytes.Buffer
	archive := zip.NewWriter(&buf)
	files := map[string][]byte{}
	for k, v := range project.Files {
		if lightweightALP && (strings.HasPrefix(k, "sources/images/") || strings.HasPrefix(k, "sources/fonts/") || strings.HasPrefix(k, "sources/folders/")) {
			continue
		}
		files[k] = v
	}
	files["main.tex"] = []byte(project.Main)
	files[alp.ConfigFileName] = []byte(alp.RenderConfig(alpStatus.Config))
	files[".gitignore"] = []byte(alp.RenderGitignore(alpStatus.Config))
	for ledgerPath, ledgerData := range alp.LedgerFiles(s.store.Dir(), alpStatus.Config) {
		files[ledgerPath] = ledgerData
	}
	readme := "ConTeXt Studio component-local project v2 (git alp enabled)\nCompile from the project root: context main.tex\nsetups/: shared design, with tag folders for differences. section/: independent language content. sources/: portable resources. design-log/: Asset Ledger Protocol (git alp) SHA-256 binary ledgers. targets/: alternative entry/output wrappers.\n"
	if lightweightALP {
		readme += "\nLightweight ALP Git archive: heavy binaries under sources/ are omitted to keep Git history clean.\nRun `git alp sync` to download & SHA-256-verify binaries from your configured S3 EXPORT_REMOTE before compiling.\n"
	}
	files["README.txt"] = []byte(readme)
	names := make([]string, 0, len(files))
	for name := range files {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		f, err := archive.Create(name)
		if err != nil {
			return nil, err
		}
		if _, err = f.Write(files[name]); err != nil {
			return nil, err
		}
	}
	if err = archive.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
func tagSelectionKey(tags map[string]string) string {
	if len(tags) == 0 {
		return "{}"
	}
	data, _ := json.Marshal(tags)
	return string(data)
}
func pdfName(id, target, outputID, entryID string, selections ...string) string {
	// Length-independent tuple encoding prevents IDs containing '-' from colliding.
	tuple := []string{id, entryID, outputID, target}
	if len(selections) > 0 && selections[0] != "{}" {
		tuple = append(tuple, selections[0])
	}
	sum := sha256.Sum256([]byte(strings.Join(tuple, "\x00")))
	return fmt.Sprintf("output-%x.pdf", sum)
}
func (s *Service) project(b workspace.Book, t workspace.Template, target string, selectedOnly ...bool) (workspace.Project, error) {
	project := workspace.Project{}
	if len(selectedOnly) > 0 && selectedOnly[0] {
		project = workspace.SelectedProject(b, t, target)
	} else {
		project = workspace.StandardProject(b, t, target)
	}
	if project.Err != nil {
		return project, project.Err
	}
	images := map[string]bool{}
	if target == "book" {
		for _, id := range append(workspace.BookFigureIDs(b), b.Images...) {
			images[id] = true
		}
	}
	for _, entry := range b.Entries {
		cover := entry.Cover
		if target == "template-cover" {
			cover = t.CoverDefaults
		}
		if (cover.Enabled || target != "book") && cover.ImageID != "" {
			images[cover.ImageID] = true
		}
	}
	for _, id := range t.Images {
		images[id] = true
	}
	for id := range t.AssetFolders {
		if strings.HasSuffix(id, ".png") || strings.HasSuffix(id, ".jpg") {
			images[id] = true
		}
	}
	fonts := append([]string{}, t.Assets...)
	for id := range t.AssetFolders {
		if strings.HasSuffix(id, ".ttf") || strings.HasSuffix(id, ".otf") {
			fonts = append(fonts, id)
		}
	}

	// Include any uploaded asset whose ID is explicitly referenced inside TeX code
	// (for example when a user copies a relative `sources/...` path into their source).
	if allAssets, listErr := s.media.List(); listErr == nil && len(allAssets) > 0 {
		var texBlob strings.Builder
		texBlob.WriteString(project.Main)
		for path, data := range project.Files {
			if strings.HasSuffix(path, ".tex") {
				texBlob.WriteByte('\n')
				texBlob.Write(data)
			}
		}
		combined := texBlob.String()
		fontSeen := map[string]bool{}
		for _, id := range fonts {
			fontSeen[id] = true
		}
		for _, a := range allAssets {
			if !strings.Contains(combined, a.ID) {
				continue
			}
			if strings.HasPrefix(a.MediaType, "font/") || strings.HasSuffix(a.ID, ".ttf") || strings.HasSuffix(a.ID, ".otf") {
				if !fontSeen[a.ID] {
					fonts = append(fonts, a.ID)
					fontSeen[a.ID] = true
				}
			} else {
				images[a.ID] = true
			}
		}
	}

	for id := range images {
		data, err := s.media.Read(id)
		if err != nil {
			return project, fmt.Errorf("image %q is unavailable", id)
		}
		project.Files["sources/images/"+id] = data
	}
	for _, id := range fonts {
		data, err := s.media.Read(id)
		if err != nil {
			return project, fmt.Errorf("font %q is unavailable", id)
		}
		project.Files["sources/fonts/"+id] = data
	}
	return workspace.OrganizeResources(project, t), nil
}

type ProjectFile struct {
	Path string  `json:"path"`
	Kind string  `json:"kind"`
	Text *string `json:"text,omitempty"`
	Size int     `json:"size"`
}

func (s *Service) ProjectFiles(id, target string) ([]ProjectFile, error) {
	if target != "book" && target != "cover" && target != "template-cover" {
		return nil, errors.New("unknown project target")
	}
	_, b, t, err := s.findBook(id)
	if err != nil {
		return nil, err
	}
	project, err := s.project(b, t, target)
	if err != nil {
		return nil, err
	}
	project.Files["main.tex"] = []byte(project.Main)
	if alpStatus, alpErr := s.ALPStatus(); alpErr == nil {
		if alpStatus.Configured || alpStatus.LedgerCount > 0 {
			project.Files[alp.ConfigFileName] = []byte(alp.RenderConfig(alpStatus.Config))
			for ledgerPath, ledgerData := range alp.LedgerFiles(s.store.Dir(), alpStatus.Config) {
				project.Files[ledgerPath] = ledgerData
			}
		}
	}
	result := []ProjectFile{}
	for path, data := range project.Files {
		file := ProjectFile{Path: path, Size: len(data), Kind: "resource"}
		if strings.HasSuffix(path, ".tex") || strings.HasSuffix(path, ".json") || strings.HasSuffix(path, ".log") || path == alp.ConfigFileName {
			text := string(data)
			file.Text = &text
			file.Kind = "source"
		}
		result = append(result, file)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Path < result[j].Path })
	return result, nil
}

func (s *Service) CompilerStatus(ctx context.Context) build.Readiness {
	if checker, ok := s.runner.(interface {
		Check(context.Context) build.Readiness
	}); ok {
		return checker.Check(ctx)
	}
	return build.Readiness{Message: "This runner does not expose a readiness check. Build PDF to test it."}
}

func (s *Service) outputDir(create bool) (string, error) {
	dir := filepath.Join(s.store.Dir(), "outputs")
	if create {
		if err := os.Mkdir(dir, 0700); err != nil && !errors.Is(err, os.ErrExist) {
			return "", err
		}
	}
	info, err := os.Lstat(dir)
	if err != nil {
		return "", err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return "", errors.New("outputs must be a real directory inside the project")
	}
	return dir, nil
}
func (s *Service) ConfigureCompiler(root string) error {
	if c, ok := s.runner.(interface{ Configure(string) error }); ok {
		return c.Configure(root)
	}
	return errors.New("this compiler cannot be configured from the app")
}
func (s *Service) ConfigureCompilerPath() error {
	if c, ok := s.runner.(interface{ ConfigurePath() error }); ok {
		return c.ConfigurePath()
	}
	return errors.New("this compiler cannot be configured from the app")
}
func (s *Service) InstallCompiler(ctx context.Context, targetDir string) (build.Readiness, error) {
	if installer, ok := s.runner.(interface {
		Install(context.Context, string, string) (build.Readiness, error)
	}); ok {
		return installer.Install(ctx, targetDir, "")
	}
	return s.CompilerStatus(ctx), errors.New("automatic compiler provisioning is unavailable on this runner")
}
func (s *Service) BuildStatus() build.LiveStatus {
	if live, ok := s.runner.(interface{ LiveStatus() build.LiveStatus }); ok {
		return live.LiveStatus()
	}
	return build.LiveStatus{}
}
func (s *Service) CancelBuild() bool {
	if canceller, ok := s.runner.(interface{ Cancel() bool }); ok {
		return canceller.Cancel()
	}
	return false
}
func (s *Service) TestCompiler(ctx context.Context) (BuildResult, error) {
	result, err := s.runner.Build(ctx, build.Input{Source: "\\starttext\nConTeXt Studio compiler is ready.\n\\stoptext\n"})
	if err != nil {
		return BuildResult{}, err
	}
	return BuildResult{Success: result.Success, Log: result.Log, Diagnostics: build.Diagnostics(result.Log)}, nil
}
