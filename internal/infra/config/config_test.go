package config

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableRelocation(t *testing.T) {
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(parent, "Unidad A")
	os.Mkdir(dir, 0700)
	exe := filepath.Join(dir, "viewer")
	os.WriteFile(exe, nil, 0700)
	s, e := Open(exe)
	if e != nil || s.LibraryPath() != filepath.Join(dir, "studies") {
		t.Fatal(s, e)
	}
	files, _ := os.ReadDir(dir)
	if len(files) != 1 {
		t.Fatal("created unused directories")
	}
	if e = s.Choose(filepath.Join(dir, "Mis estudios")); e != nil {
		t.Fatal(e)
	}
	// UI-069 / REQ-005,008: a legacy theme does not invalidate the other preferences.
	legacy := []byte(`{"Theme":"light","Width":1100,"Library":"Mis estudios"}`)
	if err := os.WriteFile(filepath.Join(dir, "config", "settings.json"), legacy, 0600); err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(parent, "Unidad Ñ")
	if e = os.Rename(dir, moved); e != nil {
		t.Fatal(e)
	}
	s, e = Open(filepath.Join(moved, "viewer"))
	if e != nil || s.Width != 1100 || s.LibraryPath() != filepath.Join(moved, "Mis estudios") {
		t.Fatal(s, e)
	}
	conf := filepath.Join(moved, "config", "settings.json")
	s.Width = 1150
	if err := s.Save(); err != nil {
		t.Fatal(err)
	}
	if data, err := os.ReadFile(conf); err != nil || bytes.Contains(data, []byte(`"Theme"`)) {
		t.Fatalf("legacy theme was written back: %s, %v", data, err)
	}
	os.WriteFile(conf, []byte("{"), 0600)
	s, e = Open(filepath.Join(moved, "viewer"))
	if e != ErrInvalid || s.Settings != Default() {
		t.Fatal(s, e)
	}
}
func TestBundleAndUnwritable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "DICOM Viewer.app", "Contents", "MacOS", "viewer")
	if Base(exe) != dir {
		t.Fatal(Base(exe))
	}
	p := filepath.Join(dir, "viewer")
	os.WriteFile(p, nil, 0700)
	os.WriteFile(filepath.Join(dir, "config"), nil, 0600)
	s, _ := Open(p)
	defer s.Close()
	s.Width = 1100
	if s.Save() != ErrTemporary || s.Width != 1100 {
		t.Fatal("in-memory preference")
	}
}
