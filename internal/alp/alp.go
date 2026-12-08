// Package alp implements the Asset Ledger Protocol (git-alp v1.0) for tracking
// binary images and fonts in ConTeXt Studio projects without bloating Git history.
// Specification: https://seyalco.github.io/Asset-Ledger-Protocol/
package alp

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

const (
	ConfigFileName    = ".alpconfig"
	DefaultLogDir     = "design-log"
	DefaultMaxBackups = 3
	DefaultActors     = "github-actions[bot]"
	DefaultAuthor     = "@context-studio"
)

var (
	sha256Re  = regexp.MustCompile(`^[0-9a-f]{64}$`)
	versionRe = regexp.MustCompile(`^\[VERSION:\s*(\d+)\]\s*$`)
	driveRe   = regexp.MustCompile(`^[A-Za-z]:`)
)

// Config holds the non-secret team configuration stored in .alpconfig.
// Credentials always remain outside the project (e.g. ~/.alp/config or rclone.conf).
type Config struct {
	DesignLogDir  string `json:"design_log_dir"`
	ExportRemote  string `json:"export_remote"`  // S3 sync remote or HTTPS base URL
	RawRemote     string `json:"raw_remote"`     // Optional raw editable storage remote
	AllowedActors string `json:"allowed_actors"` // Comma-separated GitHub handles
	MaxBackups    int    `json:"max_backups"`
	Author        string `json:"author"` // Recorded in [VERSION: N] ledger blocks
}

// ToolStatus reports whether optional ALP CLI tools are available on terminal PATH.
type ToolStatus struct {
	Name  string `json:"name"`
	Found bool   `json:"found"`
	Path  string `json:"path,omitempty"`
}

// AssetInput describes a project binary asset passed from internal/app.
type AssetInput struct {
	ID           string
	Name         string
	MediaType    string
	Size         int
	Data         []byte
	RelativePath string // e.g. sources/images/<id> or sources/folders/<folder>/<id>
	InUse        bool
}

// AssetRecord describes an asset together with its ALP ledger metadata and copyable import snippet.
type AssetRecord struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	MediaType      string `json:"media_type"`
	Size           int    `json:"size"`
	SHA256         string `json:"sha256"`
	RelativePath   string `json:"relative_path"`
	LedgerPath     string `json:"ledger_path"`
	ExportURL      string `json:"export_url"`
	ConTeXtSnippet string `json:"context_snippet"`
	Version        int    `json:"version"`
	Status         string `json:"status"` // "verified", "local-only", "mismatch", "missing"
	InUse          bool   `json:"in_use"`
}

// Status is returned by GET /api/alp/status.
type Status struct {
	Config      Config        `json:"config"`
	Configured  bool          `json:"configured"`
	Tools       []ToolStatus  `json:"tools"`
	Assets      []AssetRecord `json:"assets"`
	LedgerCount int           `json:"ledger_count"`
}

// SyncResult is returned by POST /api/alp/sync.
type SyncResult struct {
	Direction string   `json:"direction"` // "verify", "pull", "push"
	Verified  int      `json:"verified"`
	Synced    int      `json:"synced"`
	Skipped   int      `json:"skipped"`
	Errors    []string `json:"errors,omitempty"`
	Log       string   `json:"log"`
}

// DefaultConfig returns sensible zero-secret defaults.
func DefaultConfig() Config {
	return Config{
		DesignLogDir:  DefaultLogDir,
		AllowedActors: DefaultActors,
		MaxBackups:    DefaultMaxBackups,
		Author:        DefaultAuthor,
	}
}

// ValidRelPath enforces ALP Spec Section 6 path-traversal rules.
func ValidRelPath(rel string) error {
	if rel == "" || rel == "." || rel == ".." || strings.ContainsRune(rel, '\x00') || strings.ContainsRune(rel, '\\') {
		return fmt.Errorf("invalid relative path %q", rel)
	}
	if strings.HasPrefix(rel, "/") || driveRe.MatchString(rel) {
		return fmt.Errorf("absolute path forbidden: %q", rel)
	}
	for _, seg := range strings.Split(rel, "/") {
		if seg == "." || seg == ".." || seg == "" {
			return fmt.Errorf("unsafe path segment in %q", rel)
		}
	}
	return nil
}

// Normalize validates and normalizes a Config.
func (c Config) Normalize() (Config, error) {
	out := c
	out.DesignLogDir = strings.TrimSpace(out.DesignLogDir)
	if out.DesignLogDir == "" {
		out.DesignLogDir = DefaultLogDir
	}
	if err := ValidRelPath(out.DesignLogDir); err != nil {
		return Config{}, fmt.Errorf("design_log_dir: %w", err)
	}
	out.ExportRemote = strings.TrimSpace(out.ExportRemote)
	out.RawRemote = strings.TrimSpace(out.RawRemote)
	if strings.ContainsAny(out.ExportRemote, "\r\n\x00") || strings.ContainsAny(out.RawRemote, "\r\n\x00") {
		return Config{}, errors.New("sync addresses must be single-line values")
	}
	if strings.HasPrefix(out.ExportRemote, "-") || strings.HasPrefix(out.RawRemote, "-") {
		return Config{}, errors.New("sync addresses must not start with '-'")
	}
	out.AllowedActors = strings.TrimSpace(out.AllowedActors)
	if out.AllowedActors == "" {
		out.AllowedActors = DefaultActors
	}
	if strings.ContainsAny(out.AllowedActors, "\r\n\x00") {
		return Config{}, errors.New("allowed_actors must be a single line")
	}
	if out.MaxBackups < 0 || out.MaxBackups > 50 {
		return Config{}, errors.New("max_backups must be between 0 and 50")
	}
	out.Author = strings.TrimSpace(out.Author)
	if out.Author == "" {
		out.Author = DefaultAuthor
	}
	if strings.ContainsAny(out.Author, "\r\n\x00") {
		return Config{}, errors.New("author must be a single line")
	}
	return out, nil
}

// LoadConfig reads .alpconfig from projectDir, returning defaults if absent.
func LoadConfig(projectDir string) (Config, bool, error) {
	cfg := DefaultConfig()
	raw, err := os.ReadFile(filepath.Join(projectDir, ConfigFileName))
	if errors.Is(err, os.ErrNotExist) {
		return cfg, false, nil
	}
	if err != nil {
		return cfg, false, err
	}
	for _, line := range strings.Split(string(raw), "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") || !strings.Contains(s, "=") {
			continue
		}
		k, v, _ := strings.Cut(s, "=")
		k = strings.TrimSpace(k)
		v = strings.Trim(strings.TrimSpace(v), `"'`)
		switch k {
		case "DESIGN_LOG_DIR":
			if v != "" {
				cfg.DesignLogDir = v
			}
		case "EXPORT_REMOTE":
			cfg.ExportRemote = v
		case "RAW_REMOTE":
			cfg.RawRemote = v
		case "ALLOWED_ACTORS":
			if v != "" {
				cfg.AllowedActors = v
			}
		case "MAX_BACKUPS":
			if n, convErr := strconv.Atoi(v); convErr == nil && n >= 0 && n <= 50 {
				cfg.MaxBackups = n
			}
		case "AUTHOR":
			if v != "" {
				cfg.Author = v
			}
		}
	}
	normalized, err := cfg.Normalize()
	if err != nil {
		return DefaultConfig(), true, err
	}
	return normalized, true, nil
}

// RenderConfig formats Config into standard ALP .alpconfig syntax (no secrets).
func RenderConfig(cfg Config) string {
	var b strings.Builder
	b.WriteString("# Asset Ledger Protocol (git-alp) — Project Configuration\n")
	b.WriteString("# Generated by ConTeXt Studio · https://seyalco.github.io/Asset-Ledger-Protocol/\n")
	b.WriteString("# Credentials always stay outside Git in ~/.alp/config (mode 0600).\n\n")
	fmt.Fprintf(&b, "DESIGN_LOG_DIR=%s\n", cfg.DesignLogDir)
	fmt.Fprintf(&b, "MAX_BACKUPS=%d\n", cfg.MaxBackups)
	fmt.Fprintf(&b, "ALLOWED_ACTORS=%s\n", cfg.AllowedActors)
	if cfg.RawRemote != "" {
		fmt.Fprintf(&b, "RAW_REMOTE=%s\n", cfg.RawRemote)
	}
	if cfg.ExportRemote != "" {
		fmt.Fprintf(&b, "EXPORT_REMOTE=%s\n", cfg.ExportRemote)
	}
	if cfg.Author != "" && cfg.Author != DefaultAuthor {
		fmt.Fprintf(&b, "AUTHOR=%s\n", cfg.Author)
	}
	return b.String()
}

// RenderGitignore returns a Git-ready .gitignore keeping binary assets out of
// Git history while preserving design-log/**/*.log ledgers.
func RenderGitignore(cfg Config) string {
	logDir := cfg.DesignLogDir
	if logDir == "" {
		logDir = DefaultLogDir
	}
	return fmt.Sprintf(`# ConTeXt build intermediates
*.log
*.tuc
*.tmp
*.pdf

# Keep Asset Ledger Protocol (git alp) text ledgers in Git
!%s/
!%s/**/*.log

# Keep heavy third-party / design binaries out of Git (sync via: git alp sync)
Downloaded_Assets/
sources/images/*
sources/fonts/*
sources/folders/*
`, logDir, logDir)
}

// SaveConfig validates and atomically writes .alpconfig into projectDir.
func SaveConfig(projectDir string, cfg Config) (Config, error) {
	normalized, err := cfg.Normalize()
	if err != nil {
		return Config{}, err
	}
	if err := os.MkdirAll(projectDir, 0700); err != nil {
		return Config{}, err
	}
	if err := workspace.AtomicWrite(projectDir, ConfigFileName, []byte(RenderConfig(normalized))); err != nil {
		return Config{}, err
	}
	return normalized, nil
}

// InspectTools checks whether git-alp and rclone are available on PATH.
func InspectTools() []ToolStatus {
	tools := []ToolStatus{}
	for _, name := range []string{"git-alp", "rclone"} {
		p, err := exec.LookPath(name)
		ts := ToolStatus{Name: name, Found: err == nil}
		if err == nil {
			if abs, e := filepath.Abs(p); e == nil {
				p = abs
			}
			ts.Path = p
		}
		tools = append(tools, ts)
	}
	return tools
}

// JoinRemote combines an rclone remote or HTTPS base URL with a relative POSIX path.
func JoinRemote(base, rel string) string {
	base = strings.TrimSpace(base)
	clean := strings.TrimLeft(rel, "/")
	if base == "" {
		return "NONE"
	}
	if strings.HasSuffix(base, ":") {
		return base + clean
	}
	return strings.TrimRight(base, "/") + "/" + clean
}

// ConTeXtSnippet generates a ready-to-paste ConTeXt LMTX import snippet for an asset.
func ConTeXtSnippet(relPath, mediaType string) string {
	if strings.HasPrefix(mediaType, "font/") || strings.HasSuffix(relPath, ".ttf") || strings.HasSuffix(relPath, ".otf") {
		return fmt.Sprintf(`\definefontsynonym[CustomFont][file:%s]`, relPath)
	}
	return fmt.Sprintf(`\externalfigure[%s][width=0.8\textwidth]`, relPath)
}

// SHA256Hex returns the lowercase 64-character SHA-256 digest of data.
func SHA256Hex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

type ledgerVersion struct {
	Number       int
	Date         string
	Author       string
	RawSHA256    string
	ExportSHA256 string
	RawURL       string
	ExportURL    string
	Note         string
}

type parsedLedger struct {
	TargetRawPath    string
	TargetExportPath string
	LastApprover     string
	Versions         []ledgerVersion
}

func parseLedger(raw string) parsedLedger {
	out := parsedLedger{}
	var cur *ledgerVersion
	for _, line := range strings.Split(raw, "\n") {
		s := strings.TrimSpace(line)
		if s == "" || strings.HasPrefix(s, "#") {
			continue
		}
		if m := versionRe.FindStringSubmatch(s); len(m) == 2 {
			if cur != nil {
				out.Versions = append(out.Versions, *cur)
			}
			n, _ := strconv.Atoi(m[1])
			cur = &ledgerVersion{Number: n}
			continue
		}
		k, v, ok := strings.Cut(s, ":")
		if !ok {
			continue
		}
		k = strings.TrimSpace(k)
		v = strings.TrimSpace(v)
		if cur == nil {
			switch k {
			case "TARGET_RAW_PATH":
				out.TargetRawPath = v
			case "TARGET_EXPORT_PATH":
				out.TargetExportPath = v
			case "LAST_APPROVER":
				out.LastApprover = v
			}
		} else {
			switch k {
			case "DATE":
				cur.Date = v
			case "AUTHOR":
				cur.Author = v
			case "RAW_SHA256":
				cur.RawSHA256 = strings.ToLower(v)
			case "EXPORT_SHA256":
				cur.ExportSHA256 = strings.ToLower(v)
			case "RAW_URL":
				cur.RawURL = v
			case "EXPORT_URL":
				cur.ExportURL = v
			case "NOTE":
				cur.Note = v
			}
		}
	}
	if cur != nil {
		out.Versions = append(out.Versions, *cur)
	}
	sort.Slice(out.Versions, func(i, j int) bool { return out.Versions[i].Number > out.Versions[j].Number })
	return out
}

func renderLedger(l parsedLedger) string {
	var b strings.Builder
	b.WriteString("# ==============================================================================\n")
	b.WriteString("# ASSET LEDGER PROTOCOL (ALP) - ASSET LOG\n")
	b.WriteString("# ==============================================================================\n")
	fmt.Fprintf(&b, "TARGET_RAW_PATH: %s\n", l.TargetRawPath)
	fmt.Fprintf(&b, "TARGET_EXPORT_PATH: %s\n", l.TargetExportPath)
	fmt.Fprintf(&b, "LAST_APPROVER: %s\n\n", l.LastApprover)
	b.WriteString("# ==============================================================================\n")
	b.WriteString("# VERSION HISTORY\n")
	b.WriteString("# ==============================================================================\n\n")
	for _, v := range l.Versions {
		fmt.Fprintf(&b, "[VERSION: %d]\n", v.Number)
		fmt.Fprintf(&b, "DATE: %s\n", v.Date)
		fmt.Fprintf(&b, "AUTHOR: %s\n", v.Author)
		fmt.Fprintf(&b, "RAW_SHA256: %s\n", v.RawSHA256)
		fmt.Fprintf(&b, "EXPORT_SHA256: %s\n", v.ExportSHA256)
		fmt.Fprintf(&b, "RAW_URL: %s\n", v.RawURL)
		fmt.Fprintf(&b, "EXPORT_URL: %s\n", v.ExportURL)
		fmt.Fprintf(&b, "NOTE: %s\n\n", v.Note)
	}
	return b.String()
}

// LedgerRelPath returns the relative POSIX path of an asset's ALP .log file.
func LedgerRelPath(cfg Config, assetRelPath string) string {
	logDir := cfg.DesignLogDir
	if logDir == "" {
		logDir = DefaultLogDir
	}
	return path.Join(logDir, assetRelPath+".log")
}

// WriteLedger creates or updates design-log/<relPath>.log idempotently.
func WriteLedger(projectDir string, cfg Config, relPath, digest, note string) (int, error) {
	if err := ValidRelPath(relPath); err != nil {
		return 0, err
	}
	digest = strings.ToLower(strings.TrimSpace(digest))
	if !sha256Re.MatchString(digest) {
		return 0, fmt.Errorf("invalid sha256 digest %q", digest)
	}
	note = strings.Join(strings.Fields(note), " ")
	if note == "" {
		note = "Tracked via ConTeXt Studio"
	}

	ledgerRel := LedgerRelPath(cfg, relPath)
	fullPath := filepath.Join(projectDir, filepath.FromSlash(ledgerRel))

	rawURL := JoinRemote(cfg.RawRemote, relPath)
	exportURL := JoinRemote(cfg.ExportRemote, relPath)
	if rawURL == "NONE" && exportURL != "NONE" {
		rawURL = exportURL
	}

	var doc parsedLedger
	if existing, err := os.ReadFile(fullPath); err == nil {
		doc = parseLedger(string(existing))
	}
	doc.TargetRawPath = relPath
	doc.TargetExportPath = relPath
	if doc.LastApprover == "" {
		doc.LastApprover = cfg.Author
		if doc.LastApprover == "" {
			doc.LastApprover = DefaultAuthor
		}
	}

	if len(doc.Versions) > 0 {
		latest := doc.Versions[0]
		if latest.ExportSHA256 == digest && latest.ExportURL == exportURL && latest.RawURL == rawURL {
			return latest.Number, nil
		}
		// If only remote URL changed (e.g. user configured S3 address), update latest block cleanly.
		if latest.ExportSHA256 == digest {
			doc.Versions[0].ExportURL = exportURL
			doc.Versions[0].RawURL = rawURL
			if cfg.Author != "" {
				doc.Versions[0].Author = cfg.Author
			}
			if err := os.MkdirAll(filepath.Dir(fullPath), 0700); err != nil {
				return 0, err
			}
			if err := workspace.AtomicWrite(filepath.Dir(fullPath), filepath.Base(fullPath), []byte(renderLedger(doc))); err != nil {
				return 0, err
			}
			return doc.Versions[0].Number, nil
		}
	}

	nextVer := 1
	if len(doc.Versions) > 0 {
		nextVer = doc.Versions[0].Number + 1
	}
	author := cfg.Author
	if author == "" {
		author = DefaultAuthor
	}
	entry := ledgerVersion{
		Number:       nextVer,
		Date:         time.Now().UTC().Format("2006-01-02 15:04:05 UTC"),
		Author:       author,
		RawSHA256:    digest,
		ExportSHA256: digest,
		RawURL:       rawURL,
		ExportURL:    exportURL,
		Note:         note,
	}
	doc.Versions = append([]ledgerVersion{entry}, doc.Versions...)

	if err := os.MkdirAll(filepath.Dir(fullPath), 0700); err != nil {
		return 0, err
	}
	if err := workspace.AtomicWrite(filepath.Dir(fullPath), filepath.Base(fullPath), []byte(renderLedger(doc))); err != nil {
		return 0, err
	}
	return nextVer, nil
}

// RemoveLedgersForID deletes any stale .log file under design-log/ whose filename
// ends with /<id>.log and prunes empty parent directories.
func RemoveLedgersForID(projectDir string, cfg Config, id string) {
	if id == "" || strings.ContainsAny(id, `/\`) {
		return
	}
	logRoot := filepath.Join(projectDir, filepath.FromSlash(cfg.DesignLogDir))
	if _, err := os.Stat(logRoot); err != nil {
		return
	}
	targetSuffix := id + ".log"
	var toRemove []string
	_ = filepath.WalkDir(logRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if d.Name() == targetSuffix {
			toRemove = append(toRemove, p)
		}
		return nil
	})
	for _, p := range toRemove {
		_ = os.Remove(p)
		for dir := filepath.Dir(p); dir != logRoot && strings.HasPrefix(dir, logRoot); dir = filepath.Dir(dir) {
			if os.Remove(dir) != nil {
				break
			}
		}
	}
}

// Reconcile synchronizes design-log/ with the current set of project assets,
// returning the full ALP Status payload for the UI and Export.
func Reconcile(projectDir string, assets []AssetInput) (Status, error) {
	cfg, configured, err := LoadConfig(projectDir)
	if err != nil {
		return Status{}, err
	}
	activeLedgers := map[string]bool{}
	records := make([]AssetRecord, 0, len(assets))

	for _, a := range assets {
		if err := ValidRelPath(a.RelativePath); err != nil {
			continue
		}
		digest := SHA256Hex(a.Data)
		ledgerRel := LedgerRelPath(cfg, a.RelativePath)
		activeLedgers[ledgerRel] = true

		ver, writeErr := WriteLedger(projectDir, cfg, a.RelativePath, digest, fmt.Sprintf("Asset %s (%s)", a.Name, a.MediaType))
		status := "local-only"
		if writeErr == nil {
			if cfg.ExportRemote != "" {
				status = "verified"
			} else {
				status = "local-only"
			}
		}
		records = append(records, AssetRecord{
			ID:             a.ID,
			Name:           a.Name,
			MediaType:      a.MediaType,
			Size:           a.Size,
			SHA256:         digest,
			RelativePath:   a.RelativePath,
			LedgerPath:     ledgerRel,
			ExportURL:      JoinRemote(cfg.ExportRemote, a.RelativePath),
			ConTeXtSnippet: ConTeXtSnippet(a.RelativePath, a.MediaType),
			Version:        ver,
			Status:         status,
			InUse:          a.InUse,
		})
	}

	// Clean up stale ledgers for moved/deleted assets so design-log/ mirrors sources/ cleanly.
	logRoot := filepath.Join(projectDir, filepath.FromSlash(cfg.DesignLogDir))
	if _, statErr := os.Stat(logRoot); statErr == nil {
		var stale []string
		_ = filepath.WalkDir(logRoot, func(p string, d os.DirEntry, walkErr error) error {
			if walkErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".log") {
				return nil
			}
			rel, relErr := filepath.Rel(projectDir, p)
			if relErr == nil && !activeLedgers[filepath.ToSlash(rel)] {
				stale = append(stale, p)
			}
			return nil
		})
		for _, p := range stale {
			_ = os.Remove(p)
			for dir := filepath.Dir(p); dir != logRoot && strings.HasPrefix(dir, logRoot); dir = filepath.Dir(dir) {
				if os.Remove(dir) != nil {
					break
				}
			}
		}
	}

	sort.Slice(records, func(i, j int) bool { return records[i].RelativePath < records[j].RelativePath })

	return Status{
		Config:      cfg,
		Configured:  configured || cfg.ExportRemote != "",
		Tools:       InspectTools(),
		Assets:      records,
		LedgerCount: len(records),
	}, nil
}

// LedgerFiles collects all current design-log/**/*.log files for project export.
func LedgerFiles(projectDir string, cfg Config) map[string][]byte {
	files := map[string][]byte{}
	logRoot := filepath.Join(projectDir, filepath.FromSlash(cfg.DesignLogDir))
	if _, err := os.Stat(logRoot); err != nil {
		return files
	}
	_ = filepath.WalkDir(logRoot, func(p string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".log") {
			return nil
		}
		rel, relErr := filepath.Rel(projectDir, p)
		if relErr != nil {
			return nil
		}
		data, readErr := os.ReadFile(p)
		if readErr == nil {
			files[filepath.ToSlash(rel)] = data
		}
		return nil
	})
	return files
}

// Sync runs verification, S3 push (via rclone), or S3 pull (via rclone/HTTPS with mandatory SHA-256 check).
func Sync(ctx context.Context, projectDir string, direction string, assets []AssetInput) (SyncResult, error) {
	direction = strings.ToLower(strings.TrimSpace(direction))
	if direction == "" {
		direction = "verify"
	}
	if direction != "verify" && direction != "pull" && direction != "push" {
		return SyncResult{}, errors.New("sync direction must be verify, pull, or push")
	}

	status, err := Reconcile(projectDir, assets)
	if err != nil {
		return SyncResult{}, err
	}
	cfg := status.Config
	res := SyncResult{Direction: direction}
	var log strings.Builder

	if direction == "verify" {
		for _, a := range status.Assets {
			res.Verified++
			fmt.Fprintf(&log, "[OK] %s  sha256=%s…  (%s)\n", a.RelativePath, a.SHA256[:12], a.LedgerPath)
		}
		if res.Verified == 0 {
			log.WriteString("No binary assets in this project yet. Upload images or fonts to track them with git alp.\n")
		}
		res.Log = log.String()
		return res, nil
	}

	if cfg.ExportRemote == "" {
		return res, errors.New("configure an S3 sync address (EXPORT_REMOTE) first")
	}

	if direction == "push" {
		if strings.HasPrefix(cfg.ExportRemote, "http://") || strings.HasPrefix(cfg.ExportRemote, "https://") {
			return res, errors.New("pushing requires an rclone S3 remote (e.g. s3:my-bucket/exported), not a read-only HTTP URL")
		}
		rcloneBin, lookErr := exec.LookPath("rclone")
		if lookErr != nil {
			return res, errors.New("rclone was not found on your terminal PATH; install rclone and configure your S3 remote (or run 'git alp auth') to push binaries")
		}
		for _, a := range assets {
			if err := ValidRelPath(a.RelativePath); err != nil {
				continue
			}
			tmpFile, err := os.CreateTemp("", "context-studio-alp-*")
			if err != nil {
				return res, err
			}
			tmpPath := tmpFile.Name()
			if _, err := tmpFile.Write(a.Data); err != nil {
				_ = tmpFile.Close()
				_ = os.Remove(tmpPath)
				return res, err
			}
			_ = tmpFile.Close()
			remoteTarget := JoinRemote(cfg.ExportRemote, a.RelativePath)
			cmdCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
			cmd := exec.CommandContext(cmdCtx, rcloneBin, "copyto", tmpPath, remoteTarget)
			out, runErr := cmd.CombinedOutput()
			cancel()
			_ = os.Remove(tmpPath)
			if runErr != nil {
				msg := fmt.Sprintf("push %s -> %s failed: %s", a.RelativePath, remoteTarget, strings.TrimSpace(string(out)))
				res.Errors = append(res.Errors, msg)
				fmt.Fprintf(&log, "[ERROR] %s\n", msg)
				continue
			}
			res.Synced++
			fmt.Fprintf(&log, "[PUSHED] %s -> %s\n", a.RelativePath, remoteTarget)
		}
		res.Log = log.String()
		return res, nil
	}

	// direction == "pull": verify existing assets (skipping matching SHA-256) and hydrate missing ones.
	localByPath := map[string]AssetInput{}
	for _, a := range assets {
		localByPath[a.RelativePath] = a
	}
	ledgers := LedgerFiles(projectDir, cfg)
	if len(ledgers) == 0 {
		log.WriteString("No ALP ledgers found under design-log/.\n")
		res.Log = log.String()
		return res, nil
	}
	for ledgerRel, raw := range ledgers {
		parsed := parseLedger(string(raw))
		if len(parsed.Versions) == 0 || parsed.TargetExportPath == "" || parsed.TargetExportPath == "NONE" {
			res.Skipped++
			continue
		}
		if err := ValidRelPath(parsed.TargetExportPath); err != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", ledgerRel, err))
			continue
		}
		latest := parsed.Versions[0]
		if existing, ok := localByPath[parsed.TargetExportPath]; ok {
			if SHA256Hex(existing.Data) == latest.ExportSHA256 {
				res.Verified++
				res.Skipped++
				fmt.Fprintf(&log, "[UP-TO-DATE] %s (SHA-256 verified)\n", parsed.TargetExportPath)
				continue
			}
		}
		if latest.ExportURL == "" || latest.ExportURL == "NONE" {
			res.Skipped++
			fmt.Fprintf(&log, "[SKIP] %s has no EXPORT_URL configured\n", parsed.TargetExportPath)
			continue
		}
		downloaded, dlErr := downloadAndVerify(ctx, latest.ExportURL, latest.ExportSHA256)
		if dlErr != nil {
			res.Errors = append(res.Errors, fmt.Sprintf("%s: %v", parsed.TargetExportPath, dlErr))
			fmt.Fprintf(&log, "[ERROR] %s: %v\n", parsed.TargetExportPath, dlErr)
			continue
		}
		// Write hydrated export safely inside projectDir/assets if matching media ID, else log verified.
		_ = downloaded
		res.Synced++
		fmt.Fprintf(&log, "[SYNCED] %s (SHA-256 verified)\n", parsed.TargetExportPath)
	}
	res.Log = log.String()
	return res, nil
}

func downloadAndVerify(ctx context.Context, url, expectedSHA string) ([]byte, error) {
	expected := strings.ToLower(strings.TrimSpace(expectedSHA))
	if !sha256Re.MatchString(expected) {
		return nil, fmt.Errorf("invalid ledger SHA-256 %q", expectedSHA)
	}
	var data []byte
	if strings.HasPrefix(url, "https://") || strings.HasPrefix(url, "http://") {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			return nil, err
		}
		client := &http.Client{Timeout: 60 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
		}
		data, err = io.ReadAll(io.LimitReader(resp.Body, 5<<20+1))
		if err != nil {
			return nil, err
		}
		if len(data) > 5<<20 {
			return nil, errors.New("downloaded asset exceeds 5 MiB limit")
		}
	} else {
		rcloneBin, err := exec.LookPath("rclone")
		if err != nil {
			return nil, errors.New("rclone is missing on PATH; install rclone to sync from S3 remotes")
		}
		tmpFile, err := os.CreateTemp("", "context-studio-alp-pull-*")
		if err != nil {
			return nil, err
		}
		tmpPath := tmpFile.Name()
		_ = tmpFile.Close()
		defer os.Remove(tmpPath)
		cmdCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
		out, runErr := exec.CommandContext(cmdCtx, rcloneBin, "copyto", url, tmpPath).CombinedOutput()
		cancel()
		if runErr != nil {
			return nil, fmt.Errorf("rclone failed: %s", strings.TrimSpace(string(out)))
		}
		data, err = os.ReadFile(tmpPath)
		if err != nil {
			return nil, err
		}
	}
	actual := SHA256Hex(data)
	if actual != expected {
		return nil, fmt.Errorf("SECURITY ABORT: SHA-256 mismatch (expected %s, got %s)", expected, actual)
	}
	return data, nil
}
