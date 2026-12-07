package filesystem

import (
	"archive/zip"
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"unicode/utf8"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/source"
)

func studyZIP(t testing.TB, method uint16, prefix string, index []byte) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "Estudio Ñ.zip")
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	w := zip.NewWriter(f)
	for _, name := range []string{"NATIVE8", "NATIVE16", "DICOMDIR", "nota.txt"} {
		var data []byte
		switch name {
		case "nota.txt":
			data = []byte("not DICOM")
		case "DICOMDIR":
			if index == nil {
				continue
			}
			data = index
		default:
			data, err = os.ReadFile("../../../testdata/dicom/" + name)
			if err != nil {
				t.Fatal(err)
			}
		}
		h := &zip.FileHeader{Name: prefix + name, Method: method, NonUTF8: !utf8.ValidString(prefix)}
		r, err := w.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = r.Write(data); err != nil {
			t.Fatal(err)
		}
	}
	if err = w.Close(); err != nil {
		t.Fatal(err)
	}
	if err = f.Close(); err != nil {
		t.Fatal(err)
	}
	return file
}

// REQ-043–046: actual DICOM, both strategies, metadata reuse and cleanup.
func TestUnifiedSources(t *testing.T) {
	index, err := os.ReadFile("../../../testdata/dicom/DICOMDIR")
	if err != nil {
		t.Fatal(err)
	}
	for _, method := range []uint16{zip.Store, zip.Deflate} {
		for _, tc := range []struct {
			name, prefix string
			index        []byte
		}{{"no-index", "", nil}, {"nested", "MEDIA/", index}, {"invalid", "", []byte("broken")}, {"cp437", "Caf\x82/", nil}} {
			t.Run(fmt.Sprint(method)+"/"+tc.name, func(t *testing.T) {
				file := studyZIP(t, method, tc.prefix, tc.index)
				original, _ := os.ReadFile(file)
				parent := t.TempDir()
				sentinel := filepath.Join(parent, "unowned")
				os.WriteFile(sentinel, []byte("keep"), 0600)
				pool := source.NewTempCache(parent, 1<<20, nil)
				manager := NewManager(64<<10, pool)
				defer manager.Close()
				read := func() []Item {
					var items []Item
					err := manager.Scan(t.Context(), []string{file}, true, archive.Default(), func(p Progress) { items = append(items, p.Items...) })
					if err != nil {
						t.Fatal(err)
					}
					return items
				}
				items := read()
				if len(items) != 2 {
					t.Fatal("lost actual instances", len(items))
				}
				if manager.Metadata.Used() == 0 || manager.Metadata.Used() > 64<<10 || pool.Stats().Used != 0 {
					t.Fatal("metadata retained pixels or exceeded limit")
				}
				again := read()
				if !reflect.DeepEqual(items, again) {
					t.Fatal("metadata cache changed index semantics")
				}
				for _, item := range items {
					var access source.StudySource = item.Source()
					ctx, cancel := context.WithCancel(t.Context())
					cancel()
					if _, err := access.Open(ctx); err != context.Canceled {
						t.Fatal(err)
					}
					img, err := manager.Decode(t.Context(), item)
					if err != nil || img == nil {
						t.Fatal(err)
					}
					if _, err := manager.Decode(t.Context(), item); err != nil {
						t.Fatal(err)
					}
					if method == zip.Store && pool.Stats().Used != 0 {
						t.Fatal("Store extracted unnecessarily")
					}
				}
				if method == zip.Deflate && (pool.Stats().Files != 2 || pool.Stats().Active != 0) {
					t.Fatal("Deflate was not reused", pool.Stats())
				}
				for _, item := range items {
					manager.Forget(item)
				}
				if pool.Stats().Used != 0 {
					t.Fatal("closing study retained temporaries")
				}
				manager.Close()
				if raw, _ := os.ReadFile(file); !bytes.Equal(raw, original) {
					t.Fatal("original modified")
				}
				if raw, _ := os.ReadFile(sentinel); string(raw) != "keep" {
					t.Fatal("unowned file removed")
				}
				entries, _ := os.ReadDir(parent)
				if len(entries) != 1 {
					t.Fatal("session not cleaned", entries)
				}
			})
		}
	}
}

func TestDICOMDIRRecovery(t *testing.T) {
	for _, broken := range []bool{false, true} {
		dir := t.TempDir()
		raw, _ := os.ReadFile("../../../testdata/dicom/NATIVE8")
		os.WriteFile(filepath.Join(dir, "IM"), raw, 0600)
		index, _ := os.ReadFile("../../../testdata/dicom/DICOMDIR")
		if broken {
			index = []byte("invalid index")
		}
		path := filepath.Join(dir, "DICOMDIR")
		os.WriteFile(path, index, 0600)
		items, p, err := scan(t.Context(), []string{path}, true)
		if err != nil || len(items) != 1 || items[0].Name != "IM" || p.Skipped == 0 {
			t.Fatal("confined recovery failed", items, p, err)
		}
	}
}

func TestPhysicalSeriesOrder(t *testing.T) {
	items := make([]Item, 3)
	for n := range items {
		i := &items[n]
		i.Root = "origin"
		i.Name = fmt.Sprint(3 - n)
		i.Study = "1"
		i.Series = "2"
		i.Instance = 3 - n
		i.ImageOrientation = "1\\0\\0\\0\\1\\0"
		i.ImagePosition = fmt.Sprintf("1\\2\\%d", n*5)
	}
	Sort(items)
	if items[0].Instance != 3 || items[2].Instance != 1 {
		t.Fatal("ignored geometry", items)
	}
	items[1].ImagePosition = ""
	Sort(items)
	for n, item := range items {
		if item.Instance != n+1 {
			t.Fatal("mixed geometry comparator is not stable")
		}
	}
}

func TestZIPFirstImageProgress(t *testing.T) {
	path := studyZIP(t, zip.Deflate, "", nil)
	firstVisited := 0
	err := Scan(t.Context(), []string{path}, true, archive.Default(), func(p Progress) {
		if firstVisited == 0 && len(p.Items) > 0 {
			firstVisited = p.Visited
		}
	})
	if err != nil || firstVisited != 2 {
		t.Fatal("first ZIP image waited for entire scan", firstVisited, err)
	}
}
