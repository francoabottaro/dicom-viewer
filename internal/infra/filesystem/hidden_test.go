package filesystem

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// REQ-006,007,028. A DICOMDIR must obey the same visibility rules as a directory walk.
func TestHiddenReferences(t *testing.T) {
	image, err := os.ReadFile("../../../testdata/dicom/NATIVE8")
	if err != nil {
		t.Fatal(err)
	}
	original, err := os.ReadFile("../../../testdata/dicom/DICOMDIR")
	if err != nil {
		t.Fatal(err)
	}
	index := bytes.ReplaceAll(original, []byte("NATIVE16"), []byte(`OK\IMAGE`))
	dir := t.TempDir()
	for _, name := range []string{".S/IM", "OK/IMAGE", ".loose"} {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, image, 0600); err != nil {
			t.Fatal(err)
		}
	}
	idx := filepath.Join(dir, "DICOMDIR")
	if err := os.WriteFile(idx, bytes.ReplaceAll(index, []byte("NATIVE8 "), []byte(`.S\IM   `)), 0600); err != nil {
		t.Fatal(err)
	}
	for _, selected := range []string{idx, dir} {
		items, p, err := scan(t.Context(), []string{selected}, true)
		if err != nil || p.Skipped != 0 || len(items) != 1 || filepath.ToSlash(items[0].Name) != "OK/IMAGE" {
			t.Fatalf("directory scan found %d images and skipped %d: %v", len(items), p.Skipped, err)
		}
	}

	file := filepath.Join(t.TempDir(), "media.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	add := func(name string, attributes uint32, data []byte) {
		t.Helper()
		w, err := z.CreateHeader(&zip.FileHeader{Name: name, ExternalAttrs: attributes})
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	add("DICOMDIR", 0, bytes.ReplaceAll(index, []byte("NATIVE8 "), []byte(`SEC\IM01`)))
	for _, name := range []string{"SEC/IM01", "OK/IMAGE", "OK/.extra", ".S/extra"} {
		add(name, 0, image)
	}
	add("SECRET", 0x02, image)
	add("SEC/", 0x12, nil) // Hidden DOS directory record can follow its child.
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	items, p, err := scan(t.Context(), []string{file}, true)
	if err != nil || p.Visited != 3 || p.Skipped != 0 || len(items) != 1 || items[0].Member != "OK/IMAGE" {
		t.Fatalf("ZIP scan found %d images in %d visits with %d errors: %v", len(items), p.Visited, p.Skipped, err)
	}
}

// REQ-004,007,028,036. Index folders stay out of discovery even through DICOMDIR.
func TestIndexDirectories(t *testing.T) {
	raw, err := os.ReadFile("../../../testdata/dicom/NATIVE8")
	if err != nil {
		t.Fatal(err)
	}
	directory, err := os.ReadFile("../../../testdata/dicom/DICOMDIR")
	if err != nil {
		t.Fatal(err)
	}
	directory = bytes.ReplaceAll(directory, []byte("NATIVE8 "), []byte("INDEX\\IM"))
	directory = bytes.ReplaceAll(directory, []byte("NATIVE16"), []byte("VISIBLE "))
	root := t.TempDir()
	for _, name := range []string{"INDEX/IM", "nested/index/IM", "files/index", "VISIBLE"} {
		file := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "DICOMDIR"), directory, 0600); err != nil {
		t.Fatal(err)
	}
	got, _, err := scan(t.Context(), []string{root}, true)
	// A regular file named index remains an ordinary original.
	if err != nil || len(got) != 2 {
		t.Fatal("index directory was discovered or an ordinary original was hidden", len(got), err)
	}
	for _, item := range got {
		if filepath.ToSlash(item.Name) != "files/index" && filepath.ToSlash(item.Name) != "VISIBLE" {
			t.Fatal("index folder reached the catalog")
		}
	}
	file := filepath.Join(t.TempDir(), "media.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"DICOMDIR", "INDEX/IM", "nested/index/IM", "files/index", "VISIBLE"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		payload := raw
		if name == "DICOMDIR" {
			payload = directory
		}
		if _, err := w.Write(payload); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	got, _, err = scan(t.Context(), []string{file}, true)
	if err != nil || len(got) != 2 {
		t.Fatal("index folder reached the ZIP catalog or a regular original was hidden", len(got), err)
	}
	for _, item := range got {
		if item.Member != "files/index" && item.Member != "VISIBLE" {
			t.Fatal("index folder reached the ZIP catalog")
		}
	}
}
