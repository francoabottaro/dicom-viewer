package platform

import (
	"os"
	"path/filepath"
	"testing"
)

func TestXDGAndPublication(t *testing.T) {
	root := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", root)
	t.Setenv("HOME", root)
	customized := filepath.Join(root, "Descargas locales")
	if err := os.WriteFile(filepath.Join(root, "user-dirs.dirs"), []byte("XDG_DOWNLOAD_DIR=\"$HOME/Descargas locales\"\nXDG_DESKTOP_DIR=\"relative\""), 0600); err != nil {
		t.Fatal(err)
	}
	found := false
	for _, l := range Locations() {
		if l.Label == "Descargas" && l.Path == customized {
			found = true
		}
		if !filepath.IsAbs(l.Path) {
			t.Fatal(l.Path)
		}
	}
	if !found {
		t.Fatal("missing XDG shortcut")
	}
	if n, e := Free(root); e != nil || n == 0 || !CanWriteDirectory(root) {
		t.Fatal(n, e)
	}
	src := filepath.Join(root, "origen")
	dst := filepath.Join(root, "destino")
	if err := os.WriteFile(src, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := Publish(src, dst); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(src, []byte("otra"), 0600); err != nil {
		t.Fatal(err)
	}
	if Publish(src, dst) == nil {
		t.Fatal("destination overwritten")
	}
	b, e := os.ReadFile(dst)
	if e != nil || string(b) != "original" {
		t.Fatal(string(b), e)
	}
}
