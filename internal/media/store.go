// Package media stores bounded image/font assets under generated filenames.
package media

import (
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"

	"github.com/seyalco/ConTeXt-Studio/internal/workspace"
)

const MaxFileBytes = 5 << 20
const MaxTotalBytes = 50 << 20
const MaxFiles = 100

var validID = regexp.MustCompile(`^[a-f0-9]{32}\.(png|jpg|ttf|otf)$`)

func ValidID(s string) bool { return validID.MatchString(s) }

type Asset struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	MediaType string `json:"media_type"`
	Size      int    `json:"size"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}
type Store struct {
	Root string
	mu   sync.Mutex
}

func (s *Store) list() ([]Asset, error) {
	files, err := os.ReadDir(s.Root)
	if errors.Is(err, os.ErrNotExist) {
		return []Asset{}, nil
	}
	if err != nil {
		return nil, err
	}
	assets := []Asset{}
	for _, file := range files {
		if !strings.HasSuffix(file.Name(), ".json") {
			continue
		}
		data, err := os.ReadFile(filepath.Join(s.Root, file.Name()))
		if err != nil {
			return nil, err
		}
		var a Asset
		if err = json.Unmarshal(data, &a); err != nil || !ValidID(a.ID) || file.Name() != a.ID+".json" {
			return nil, errors.New("invalid media metadata")
		}
		assets = append(assets, a)
	}
	sort.Slice(assets, func(i, j int) bool { return assets[i].Name < assets[j].Name })
	return assets, nil
}
func (s *Store) List() ([]Asset, error) { s.mu.Lock(); defer s.mu.Unlock(); return s.list() }
func (s *Store) Upload(name string, data []byte) (Asset, error) {
	if len(data) == 0 || len(data) > MaxFileBytes {
		return Asset{}, errors.New("assets must be between 1 byte and 5 MiB")
	}
	ext, mime, width, height := "", "", 0, 0
	suffix := strings.ToLower(filepath.Ext(name))
	if suffix == ".ttf" || suffix == ".otf" {
		if !validFont(data) {
			return Asset{}, errors.New("upload a valid standalone TTF or OTF font")
		}
		ext, mime = suffix, "font/ttf"
		if suffix == ".otf" {
			mime = "font/otf"
		}
	} else {
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || (format != "png" && format != "jpeg") {
			return Asset{}, errors.New("upload a valid PNG, JPEG, TTF, or OTF file")
		}
		if config.Width < 1 || config.Height < 1 || config.Width > 10000 || config.Height > 10000 || int64(config.Width)*int64(config.Height) > 20000000 {
			return Asset{}, errors.New("image dimensions exceed the 20 megapixel limit")
		}
		if _, _, err = image.Decode(bytes.NewReader(data)); err != nil {
			return Asset{}, errors.New("image data is incomplete or invalid")
		}
		ext, mime, width, height = ".png", "image/png", config.Width, config.Height
		if format == "jpeg" {
			ext, mime = ".jpg", "image/jpeg"
		}
	}
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	if name == "" || name == "." || len(name) > 200 {
		return Asset{}, errors.New("invalid asset name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	assets, err := s.list()
	if err != nil {
		return Asset{}, err
	}
	total := len(data)
	for _, a := range assets {
		total += a.Size
	}
	if len(assets) >= MaxFiles || total > MaxTotalBytes {
		return Asset{}, errors.New("media library limit reached: 100 assets / 50 MiB")
	}
	token := make([]byte, 16)
	if _, err = rand.Read(token); err != nil {
		return Asset{}, err
	}
	a := Asset{ID: hex.EncodeToString(token) + ext, Name: name, MediaType: mime, Size: len(data), Width: width, Height: height}
	if err = os.MkdirAll(s.Root, 0700); err != nil {
		return Asset{}, err
	}
	if err = workspace.AtomicWrite(s.Root, a.ID, data); err != nil {
		return Asset{}, err
	}
	metadata, _ := json.Marshal(a)
	if err = workspace.AtomicWrite(s.Root, a.ID+".json", metadata); err != nil {
		_ = os.Remove(filepath.Join(s.Root, a.ID))
		return Asset{}, err
	}
	return a, nil
}

// Seed writes a deterministic built-in asset into the store if it is not yet present.
func (s *Store) Seed(id, name string, data []byte) error {
	if !ValidID(id) {
		return errors.New("invalid starter asset ID")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, err := os.Lstat(filepath.Join(s.Root, id+".json")); err == nil {
		return nil
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return errors.New("invalid starter image")
	}
	mime := "image/png"
	if format == "jpeg" {
		mime = "image/jpeg"
	}
	a := Asset{ID: id, Name: name, MediaType: mime, Size: len(data), Width: cfg.Width, Height: cfg.Height}
	if err = os.MkdirAll(s.Root, 0700); err != nil {
		return err
	}
	if err = workspace.AtomicWrite(s.Root, a.ID, data); err != nil {
		return err
	}
	metadata, _ := json.Marshal(a)
	return workspace.AtomicWrite(s.Root, a.ID+".json", metadata)
}

// Delete removes an asset and its metadata file atomically.
func (s *Store) Delete(id string) error {
	if !ValidID(id) {
		return os.ErrNotExist
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	metaPath := filepath.Join(s.Root, id+".json")
	if _, err := os.Lstat(metaPath); err != nil {
		return err
	}
	_ = os.Remove(metaPath)
	_ = os.Remove(filepath.Join(s.Root, id))
	return nil
}

// Rename updates the human-readable filename of an existing asset.
func (s *Store) Rename(id, name string) (Asset, error) {
	if !ValidID(id) {
		return Asset{}, os.ErrNotExist
	}
	name = filepath.Base(strings.ReplaceAll(strings.TrimSpace(name), "\\", "/"))
	if name == "" || name == "." || len(name) > 200 {
		return Asset{}, errors.New("invalid asset name")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	metaPath := filepath.Join(s.Root, id+".json")
	raw, err := os.ReadFile(metaPath)
	if err != nil {
		return Asset{}, err
	}
	var a Asset
	if err = json.Unmarshal(raw, &a); err != nil || a.ID != id {
		return Asset{}, errors.New("invalid media metadata")
	}
	a.Name = name
	updated, _ := json.Marshal(a)
	if err = workspace.AtomicWrite(s.Root, a.ID+".json", updated); err != nil {
		return Asset{}, err
	}
	return a, nil
}
func (s *Store) Read(id string) ([]byte, error) {
	if !ValidID(id) {
		return nil, os.ErrNotExist
	}
	path := filepath.Join(s.Root, id)
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !info.Mode().IsRegular() || info.Size() > MaxFileBytes {
		return nil, errors.New("invalid media file")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, MaxFileBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > MaxFileBytes {
		return nil, errors.New("media file too large")
	}
	return data, nil
}
func (s *Store) Snapshot() (map[string][]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	assets, err := s.list()
	if err != nil {
		return nil, err
	}
	result := map[string][]byte{}
	total := 0
	for _, a := range assets {
		data, err := s.Read(a.ID)
		if err != nil {
			return nil, fmt.Errorf("cannot read asset %q: %w", a.Name, err)
		}
		total += len(data)
		if total > MaxTotalBytes || len(result) >= MaxFiles {
			return nil, errors.New("media library exceeds build limit")
		}
		result[a.ID] = data
	}
	return result, nil
}

// Validate the SFNT header/table boundaries without loading fonts into the host UI/runtime.
// Actual font interpretation takes place only in the isolated compiler.
func validFont(data []byte) bool {
	if len(data) < 12 {
		return false
	}
	magic := string(data[:4])
	if magic != "\x00\x01\x00\x00" && magic != "OTTO" && magic != "true" {
		return false
	}
	n := int(binary.BigEndian.Uint16(data[4:6]))
	if n < 1 || n > 256 || len(data) < 12+16*n {
		return false
	}
	for i := 0; i < n; i++ {
		record := data[12+16*i : 12+16*(i+1)]
		offset := uint64(binary.BigEndian.Uint32(record[8:12]))
		length := uint64(binary.BigEndian.Uint32(record[12:16]))
		if offset < uint64(12+16*n) || offset+length > uint64(len(data)) {
			return false
		}
	}
	return true
}
