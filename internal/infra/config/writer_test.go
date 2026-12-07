package config

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// REQ-008/044/053: one canonical encoding, atomic replacement and private fallback.
func TestConfigurationWriterNormalAndFallback(t *testing.T) {
	normal := &Store{dir: t.TempDir()}
	if err := normal.SaveRecents(nil); err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile(filepath.Join(normal.dir, "recents.json"))
	if err != nil || string(expected) != "[]" {
		t.Fatal(string(expected), err)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err = os.WriteFile(blocked, []byte("KEEP"), 0600); err != nil {
		t.Fatal(err)
	}
	fallback := &Store{dir: blocked}
	defer fallback.Close()
	if err = fallback.SaveRecents(nil); !errors.Is(err, ErrTemporary) {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(filepath.Join(fallback.session, "config", "recents.json"))
	if err != nil || string(actual) != string(expected) {
		t.Fatal(string(actual), err)
	}
	if b, _ := os.ReadFile(blocked); string(b) != "KEEP" {
		t.Fatal("changed existing file")
	}
}
