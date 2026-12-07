package config

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestRecentThroughDirectoryAlias(t *testing.T) {
	root := t.TempDir()
	portable := filepath.Join(root, "portable")
	if err := os.Mkdir(portable, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(root, "alias")
	if err := os.Symlink(portable, alias); err != nil {
		if runtime.GOOS == "windows" {
			t.Skipf("directory symlink not available: %v", err)
		}
		t.Fatal(err)
	}
	exe := filepath.Join(portable, "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	store, err := Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	store.Remember(filepath.Join(alias, "studies", "pending.dcm"), "dicom", false)
	if len(store.Recents) != 1 || store.Recents[0].Path != "studies/pending.dcm" {
		t.Fatalf("portable reference did not survive the alias: %v", store.Recents)
	}
}

// REQ-041. Relative accesses survive moving the portable directory with their aliases.
func TestRecentRelocation(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	s, err := Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "studies", "extraño.zip")
	s.Remember(path, "zip", true)
	s.Recents[0].Alias = "Control anual"
	s.Recents[0].Favorite = true
	before := s.Recents[0].OpenedAt
	s.Remember(path, "zip", false)
	if len(s.Recents) != 1 || s.Recents[0].Alias != "Control anual" || !s.Recents[0].Favorite ||
		s.Recents[0].OpenedAt.Before(before) || filepath.IsAbs(s.Recents[0].Path) {
		t.Fatal(s.Recents)
	}
	if err := s.SaveRecents(s.Recents); err != nil {
		t.Fatal(err)
	}
	parent, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	moved := filepath.Join(parent, "USB Ñ")
	if err := os.Rename(root, moved); err != nil {
		t.Fatal(err)
	}
	loaded, err := Open(filepath.Join(moved, "viewer"))
	if err != nil || len(loaded.Recents) != 1 {
		t.Fatal(err)
	}
	r := loaded.Recents[0]
	if loaded.RecentPath(r) != filepath.Join(moved, "studies", "extraño.zip") || r.Alias != "Control anual" || !r.Favorite || r.Recursive {
		t.Fatal(r)
	}
	// Removing the last access persists an empty list.
	if err := loaded.SaveRecents(nil); err != nil {
		t.Fatal(err)
	}
	loaded, err = Open(filepath.Join(moved, "viewer"))
	if err != nil || len(loaded.Recents) != 0 {
		t.Fatal("empty recent history was lost", err)
	}
}

// REQ-041. Bounded history evicts the oldest ordinary access and retains favorites.
func TestRecentLimitAndInvalidFile(t *testing.T) {
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	s, _ := Open(exe)
	s.Remember(filepath.Join(root, "favorito"), "folder", true)
	s.Recents[0].Favorite = true
	s.Recents[0].OpenedAt = time.Unix(1, 0)
	for i := 0; i < MaxRecents+5; i++ {
		s.Remember(filepath.Join(root, fmt.Sprintf("%d.dcm", i)), "dicom", true)
	}
	if len(s.Recents) != MaxRecents || !s.Recents[len(s.Recents)-1].Favorite {
		t.Fatal("favorite was evicted")
	}
	if err := s.SaveRecents(s.Recents); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "config", "recents.json"), []byte("[{"), 0600); err != nil {
		t.Fatal(err)
	}
	loaded, err := Open(exe)
	if err != ErrInvalid || len(loaded.Recents) != 0 || loaded.Settings != Default() {
		t.Fatal("invalid history affected default settings", err)
	}
}
