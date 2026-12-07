// Package config stores portable preferences and explicit recent accesses.
package config

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"

	"dicomviewer/internal/domain/presets"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/platform"
)

type Settings struct {
	Cache         CacheLimits
	Library       string
	ZIP           archive.Limits
	Width, Height int
	LowPower      bool
	Recursive     bool
}

// Budgets are independently configurable in settings.json; no extra UI controls.
type CacheLimits struct {
	Images, Metadata int
	Temporary        int64
}

func (c CacheLimits) Valid() bool {
	return c.Images >= 1<<20 && c.Images <= 128<<20 && c.Metadata >= 64<<10 && c.Metadata <= 16<<20 && c.Temporary >= 1<<20 && c.Temporary <= 1<<30
}

type Store struct {
	Display        DisplaySettings
	Catalog        *presets.Catalog
	Recents        []Recent
	PatientAliases map[string]string
	Settings
	dir                     string
	base                    string
	original                Settings
	sessionMu               sync.Mutex
	session, sessionLibrary string
	sessionClosed           bool
}

func Default() Settings {
	c := CacheLimits{Images: 32 << 20, Metadata: 4 << 20, Temporary: 128 << 20}
	if runtime.GOARCH == "386" {
		c = CacheLimits{Images: 16 << 20, Metadata: 2 << 20, Temporary: 64 << 20}
	}
	return Settings{Cache: c, Width: 960, Height: 640, Recursive: true, ZIP: archive.Default(), Library: "studies"}
}
func Base(exe string) string {
	dir := filepath.Dir(exe)
	if filepath.Base(dir) == "MacOS" && filepath.Base(filepath.Dir(dir)) == "Contents" {
		bundle := filepath.Dir(filepath.Dir(dir))
		if strings.HasSuffix(bundle, ".app") {
			return filepath.Dir(bundle)
		}
	}
	return dir
}

var ErrTemporary = errors.New("Preferencias temporales en memoria")
var ErrInvalid = errors.New("Preferencias inválidas. Se usarán los valores iniciales")

func Open(exe string) (*Store, error) {
	s := &Store{Settings: Default(), original: Default(), Display: DefaultDisplay(), Catalog: presets.Defaults()}
	if exe == "" || !filepath.IsAbs(exe) {
		return s, ErrTemporary
	}
	real, err := platform.ResolveExecutable(exe)
	if err != nil {
		return s, ErrTemporary
	}
	s.base = Base(real)
	s.dir = filepath.Join(s.base, "config")
	parent := s.dir
	if _, err := os.Stat(parent); os.IsNotExist(err) {
		parent = s.base
	}
	warning := s.loadRecents()
	if displayWarning := s.loadDisplay(); displayWarning != nil {
		warning = errors.Join(warning, displayWarning)
	}
	if !platform.CanWriteDirectory(parent) {
		if warning == nil {
			warning = ErrTemporary
		} else {
			warning = errors.Join(warning, ErrTemporary)
		}
	}
	f, err := os.Open(filepath.Join(s.dir, "settings.json"))
	if os.IsNotExist(err) {
		return s, warning
	}
	if err != nil {
		return s, ErrInvalid
	}
	defer f.Close()
	v := Default()
	data, err := io.ReadAll(io.LimitReader(f, 8193))
	if err != nil || len(data) > 8192 || json.Unmarshal(data, &v) != nil || !v.ZIP.Valid() || !v.Cache.Valid() || filepath.IsAbs(v.Library) || v.Width < 320 || v.Height < 240 || v.Width > 8192 || v.Height > 8192 {
		return s, ErrInvalid
	}
	s.Settings = v
	s.original = v
	return s, warning
}
func (s *Store) Save() error {
	if filepath.IsAbs(s.Library) {
		return ErrTemporary
	}
	if s.Settings == s.original {
		return nil
	}
	data, err := json.Marshal(s.Settings)
	if err != nil {
		return ErrTemporary
	}
	if err = s.saveFile("settings.json", data); err != nil {
		return err
	}
	s.original = s.Settings
	return nil
}

func (s *Store) LibraryPath() string {
	if s.Library == "" {
		return ""
	}
	if filepath.IsAbs(s.Library) {
		return s.Library
	}
	if s.base == "" {
		return ""
	}
	return filepath.Join(s.base, s.Library)
}

// Cross-volume choices remain session-only because they have no relative representation.
func (s *Store) Choose(path string) error {
	rel, err := filepath.Rel(s.base, path)
	if err != nil {
		s.Library = path
		return ErrTemporary
	}
	s.Library = rel
	return s.Save()
}
func (s *Store) BaseDir() string { return s.base }
