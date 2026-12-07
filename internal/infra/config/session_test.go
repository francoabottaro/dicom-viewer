package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"dicomviewer/internal/infra/platform"
)

// REQ-027/044: blocked persistence and temporary library are session-owned.
func TestSessionFallback(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "viewer")
	os.WriteFile(exe, nil, 0700)
	os.WriteFile(filepath.Join(dir, "config"), []byte("keep config"), 0600)
	os.WriteFile(filepath.Join(dir, "studies"), []byte("keep studies"), 0600)
	os.WriteFile(filepath.Join(dir, "exports"), []byte("keep exports"), 0600)
	s, _ := Open(exe)
	defer s.Close()
	s.Width = 1100
	if err := s.Save(); err != ErrTemporary {
		t.Fatal(err)
	}
	if err := s.SaveRecents(nil); err != ErrTemporary {
		t.Fatal(err)
	}
	lib, temporary, err := s.ImportPath()
	if err != nil || !temporary || !s.IsTemporary(lib) || len(s.LibraryRoots()) != 2 {
		t.Fatal(lib, temporary, err)
	}
	if _, ok := s.LocalRoot(lib); !ok {
		t.Fatal("temporary library cannot be managed")
	}
	export, temporary, err := s.ExportPath()
	if err != nil || !temporary || !s.IsTemporary(export) {
		t.Fatal(export, err)
	}
	root := s.session
	if _, err := os.Stat(filepath.Join(root, "config/settings.json")); err != nil {
		t.Fatal(err)
	}
	if err := s.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(root); !os.IsNotExist(err) {
		t.Fatal("session leaked")
	}
	for _, name := range []string{"config", "studies", "exports"} {
		if raw, _ := os.ReadFile(filepath.Join(dir, name)); string(raw) != "keep "+name {
			t.Fatal("original modified", name)
		}
	}
}

func TestReadOnlySessionStorage(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission test; native Windows ACL/media require their platform")
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "viewer")
	os.WriteFile(exe, nil, 0700)
	studies := filepath.Join(root, "studies")
	os.Mkdir(studies, 0700)
	original := filepath.Join(studies, "original")
	os.WriteFile(original, []byte("synthetic original"), 0400)
	os.Chmod(studies, 0500)
	os.Chmod(root, 0500)
	defer os.Chmod(root, 0700)
	defer os.Chmod(studies, 0700)
	if platform.CanWriteDirectory(root) {
		t.Skip("current credentials bypass read-only permissions")
	}
	s, warning := Open(exe)
	defer s.Close()
	if warning != ErrTemporary {
		t.Fatal("missing persistence warning", warning)
	}
	path, temporary, err := s.ImportPath()
	if err != nil || !temporary || !s.IsTemporary(path) {
		t.Fatal(path, temporary, err)
	}
	if s.LibraryPath() != studies {
		t.Fatal("read-only library replaced")
	}
	if raw, _ := os.ReadFile(original); string(raw) != "synthetic original" {
		t.Fatal("original changed")
	}
}
