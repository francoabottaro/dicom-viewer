package config

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"dicomviewer/internal/infra/platform"
)

// All fallback files belong to one private session, independent of cwd. Nothing
// is moved from the configured library, and temporary imports remain distinct.
func (s *Store) sessionPath(kind string) (string, error) {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if s.sessionClosed {
		return "", ErrTemporary
	}
	if s.session == "" {
		dir, err := os.MkdirTemp("", ".dicom-portable-")
		if err != nil {
			return "", ErrTemporary
		}
		if err := platform.PrivateDirectory(dir); err != nil {
			os.Remove(dir)
			return "", ErrTemporary
		}
		s.session = dir
	}
	p := filepath.Join(s.session, kind)
	if err := os.MkdirAll(p, 0700); err != nil {
		return "", ErrTemporary
	}
	return p, nil
}

func writableDestination(path string) bool {
	if !filepath.IsAbs(path) {
		return false
	}
	for {
		st, err := os.Stat(path)
		if err == nil {
			return st.IsDir() && platform.CanWriteDirectory(path)
		}
		if !os.IsNotExist(err) {
			return false
		}
		parent := filepath.Dir(path)
		if parent == path {
			return false
		}
		path = parent
	}
}
func (s *Store) LibraryWritable() bool { return writableDestination(s.LibraryPath()) }
func (s *Store) ImportPath() (string, bool, error) {
	return s.ImportPathFor(s.LibraryPath())
}

// ImportPathFor consumes the destination captured on the UI thread.
func (s *Store) ImportPathFor(library string) (string, bool, error) {
	if writableDestination(library) {
		return library, false, nil
	}
	p, err := s.sessionPath("studies")
	if err != nil {
		return "", false, err
	}
	s.sessionMu.Lock()
	s.sessionLibrary = p
	s.sessionMu.Unlock()
	return p, true, nil
}
func (s *Store) LibraryRoots() []string {
	paths := []string{s.LibraryPath()}
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if s.sessionLibrary != "" {
		paths = append(paths, s.sessionLibrary)
	}
	return paths
}
func (s *Store) ExportPath() (string, bool, error) {
	p := filepath.Join(s.base, "exports")
	if s.base != "" && writableDestination(p) {
		return p, false, nil
	}
	p, err := s.sessionPath("exports")
	return p, true, err
}
func (s *Store) IsTemporary(path string) bool {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	if s.session == "" {
		return false
	}
	rel, err := filepath.Rel(s.session, path)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
func (s *Store) LocalRoot(root string) (string, bool) {
	for _, lib := range s.LibraryRoots() {
		if filepath.Clean(root) == filepath.Clean(lib) {
			return lib, true
		}
	}
	return "", false
}

// Write configuration only to our session when portable persistence fails.
// ErrTemporary remains visible even when this fallback succeeds.
func (s *Store) saveTemporary(name string, data []byte) error {
	dir, err := s.sessionPath("config")
	if err != nil {
		return err
	}
	if err = os.WriteFile(filepath.Join(dir, name), data, 0600); err != nil {
		return ErrTemporary
	}
	return ErrTemporary
}
func (s *Store) Close() error {
	s.sessionMu.Lock()
	defer s.sessionMu.Unlock()
	s.sessionClosed = true
	if s.session != "" {
		if err := os.RemoveAll(s.session); err != nil {
			return errors.New("No se pudo limpiar el almacenamiento temporal de la sesión")
		}
		s.session = ""
		s.sessionLibrary = ""
	}
	return nil
}
