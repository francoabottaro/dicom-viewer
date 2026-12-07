package config

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPortableDisplayPreferences(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "viewer")
	os.WriteFile(exe, []byte("synthetic"), 0700)
	s, err := Open(exe)
	if err != nil || !s.Display.Valid() || s.Catalog == nil {
		t.Fatal(err, s.Display)
	}
	d := DefaultDisplay()
	d.Advanced = true
	d.GroupPatients = true
	d.Sync.LUT = true
	d.Shortcuts["Invert"] = "V"
	if err := s.SaveDisplay(d); err != nil {
		t.Fatal(err)
	}
	s2, err := Open(exe)
	if err != nil || !s2.Display.Advanced || !s2.Display.GroupPatients || !s2.Display.Sync.LUT || s2.Display.Shortcuts["Invert"] != "V" {
		t.Fatal("preference roundtrip", err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "config", "display.json"))
	var fields map[string]any
	json.Unmarshal(raw, &fields)
	if len(fields) != 6 || fields["Patient"] != nil || fields["Palette"] != nil {
		t.Fatal("study presentation persisted", fields)
	}
	d.Shortcuts["Restore"] = "V"
	if s.SaveDisplay(d) == nil {
		t.Fatal("duplicate shortcut accepted")
	}
	os.WriteFile(filepath.Join(dir, "config", "display.json"), []byte(`{"Version":9}`), 0600)
	s3, err := Open(exe)
	if err == nil || !s3.Display.Valid() || s3.Display.Advanced {
		t.Fatal("invalid config not isolated", err)
	}
	// Block config with a file: fallback is the existing private session policy.
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "viewer"), []byte("test"), 0700)
	os.WriteFile(filepath.Join(root, "config"), nil, 0600)
	s4, _ := Open(filepath.Join(root, "viewer"))
	defer s4.Close()
	if err := s4.SaveDisplay(DefaultDisplay()); !errors.Is(err, ErrTemporary) {
		t.Fatal("readonly/block fallback not reported", err)
	}
}
