package app

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"github.com/seyalco/ConTeXt-Studio/internal/build"
	"github.com/seyalco/ConTeXt-Studio/internal/media"
	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

// Projects owns independent stores. Selection belongs to a request, never global
// mutable state, so two tabs can safely work on different projects.
type Projects struct {
	root     string
	runner   build.Runner
	mu       sync.Mutex
	services map[string]*Service
}
type ProjectInfo struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
}
type ProjectList struct {
	Root     string        `json:"root"`
	Projects []ProjectInfo `json:"projects"`
}

func OpenProjects(root, legacy string, runner build.Runner) (*Projects, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	if err = os.MkdirAll(root, 0700); err != nil {
		return nil, err
	}
	root, err = filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	p := &Projects{root: root, runner: runner, services: map[string]*Service{}}
	// Copy the old single-workspace data once. Publish the whole folder atomically
	// and retain the old directory unchanged, including exact legacy JSON bytes.
	if _, err = os.Lstat(filepath.Join(root, "main")); errors.Is(err, os.ErrNotExist) {
		temp, err := os.MkdirTemp(root, ".new-")
		if err != nil {
			return nil, err
		}
		defer os.RemoveAll(temp)
		if legacy != "" {
			if _, err := os.Stat(filepath.Join(legacy, "workspace.json")); err == nil {
				if err = copyLegacy(legacy, temp); err != nil {
					return nil, err
				}
			} else if !errors.Is(err, os.ErrNotExist) {
				return nil, err
			}
		}
		store, err := workspace.Open(temp)
		if err != nil {
			return nil, err
		}
		if _, err = os.Stat(filepath.Join(temp, "workspace.json")); errors.Is(err, os.ErrNotExist) {
			if err = seedStarterWorkspace(temp, store); err != nil {
				return nil, err
			}
		}
		if err = writeProjectInfo(temp, "Main"); err != nil {
			return nil, err
		}
		if err = os.Rename(temp, filepath.Join(root, "main")); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	// A separately stored example makes Welcome available after upgrades too.
	// Seed it once; subsequent edits and successful PDFs remain user-owned.
	if _, err = os.Lstat(filepath.Join(root, "welcome")); errors.Is(err, os.ErrNotExist) {
		temp, seedErr := os.MkdirTemp(root, ".new-")
		if seedErr != nil {
			return nil, seedErr
		}
		defer os.RemoveAll(temp)
		store, seedErr := workspace.Open(temp)
		if seedErr != nil {
			return nil, seedErr
		}
		if seedErr = seedStarterWorkspace(temp, store); seedErr != nil {
			return nil, seedErr
		}
		if seedErr = writeProjectInfo(temp, "Welcome"); seedErr != nil {
			return nil, seedErr
		}
		if seedErr = os.Rename(temp, filepath.Join(root, "welcome")); seedErr != nil {
			return nil, seedErr
		}
	} else if err != nil {
		return nil, err
	}
	if _, err = p.Service("main"); err != nil {
		return nil, err
	}
	return p, nil
}
func copyLegacy(source, destination string) error {
	return filepath.WalkDir(source, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(source, path)
		if err != nil || relative == "." {
			return err
		}
		first := strings.Split(relative, string(filepath.Separator))[0]
		// Only files owned by the old workspace are migration inputs; never recurse
		// into the new projects root if it lives inside the old data directory.
		if first != "assets" && first != "outputs" && first != "workspace.json" && !strings.HasPrefix(first, "workspace-v1-backup-") && !(strings.HasPrefix(first, "output-") && strings.HasSuffix(first, ".pdf")) {
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.Type()&os.ModeSymlink != 0 {
			return errors.New("legacy data contains a symlink: " + relative)
		}
		target := filepath.Join(destination, relative)
		if d.IsDir() {
			return os.MkdirAll(target, 0700)
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return errors.New("unsupported legacy file: " + relative)
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		return os.WriteFile(target, data, 0600)
	})
}
func writeProjectInfo(dir, name string) error {
	data, err := json.Marshal(struct {
		Name string `json:"name"`
	}{name})
	if err != nil {
		return err
	}
	return workspace.AtomicWrite(dir, "project.json", data)
}
func (p *Projects) info(id string) (ProjectInfo, error) {
	if !workspace.ValidID(id) {
		return ProjectInfo{}, os.ErrNotExist
	}
	path := filepath.Join(p.root, id)
	stat, err := os.Lstat(path)
	if err != nil {
		return ProjectInfo{}, err
	}
	if !stat.IsDir() || stat.Mode()&os.ModeSymlink != 0 {
		return ProjectInfo{}, os.ErrNotExist
	}
	data, err := os.ReadFile(filepath.Join(path, "project.json"))
	if err != nil {
		return ProjectInfo{}, err
	}
	var meta struct {
		Name string `json:"name"`
	}
	if err = json.Unmarshal(data, &meta); err != nil {
		return ProjectInfo{}, err
	}
	return ProjectInfo{ID: id, Name: meta.Name, Path: path}, nil
}
func (p *Projects) List() (ProjectList, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	result := ProjectList{Root: p.root, Projects: []ProjectInfo{}}
	entries, err := os.ReadDir(p.root)
	if err != nil {
		return result, err
	}
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), ".") || !e.IsDir() {
			continue
		}
		info, err := p.info(e.Name())
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return result, err
		}
		result.Projects = append(result.Projects, info)
	}
	sort.Slice(result.Projects, func(i, j int) bool { return result.Projects[i].Name < result.Projects[j].Name })
	return result, nil
}
func seedStarterWorkspace(dir string, store *workspace.Store) error {
	assets := &media.Store{Root: filepath.Join(dir, "assets")}
	if err := assets.Seed(workspace.StarterAssetID, workspace.StarterAssetName, workspace.StarterAssetPNG()); err != nil {
		return err
	}
	_, err := store.Save(workspace.Starter())
	return err
}

func (p *Projects) Create(name string) (ProjectInfo, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 200 {
		return ProjectInfo{}, errors.New("project name must contain 1–200 bytes")
	}
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return ProjectInfo{}, err
	}
	id := hex.EncodeToString(random[:])
	temp, err := os.MkdirTemp(p.root, ".new-")
	if err != nil {
		return ProjectInfo{}, err
	}
	defer os.RemoveAll(temp)
	store, err := workspace.Open(temp)
	if err != nil {
		return ProjectInfo{}, err
	}
	if err = seedStarterWorkspace(temp, store); err != nil {
		return ProjectInfo{}, err
	}
	if err = writeProjectInfo(temp, name); err != nil {
		return ProjectInfo{}, err
	}
	if err = os.Rename(temp, filepath.Join(p.root, id)); err != nil {
		return ProjectInfo{}, err
	}
	return p.info(id)
}
func (p *Projects) Service(id string) (*Service, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	info, err := p.info(id)
	if err != nil {
		return nil, err
	}
	if service, ok := p.services[id]; ok {
		return service, nil
	}
	store, err := workspace.Open(info.Path)
	if err != nil {
		return nil, err
	}
	service := New(store, p.runner)
	service.projectID = id
	p.services[id] = service
	return service, nil
}
