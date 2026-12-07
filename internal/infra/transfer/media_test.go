package transfer

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dicomviewer"
	"dicomviewer/internal/infra/archive"
)

// The integration job supplies an actual size-limited filesystem and a larger synthetic object.
func TestFullVolume(t *testing.T) {
	volume, src := os.Getenv("DICOM_TEST_SMALL_VOLUME"), os.Getenv("DICOM_TEST_LARGE_IMAGE")
	if volume == "" || src == "" {
		t.Skip("requires a size-limited test volume")
	}
	root, e := os.MkdirTemp(volume, "volume-test-")
	if e != nil {
		t.Fatal(e)
	}
	defer os.RemoveAll(root)
	items, _, e := Discover(t.Context(), []string{src}, archive.Default())
	if e != nil || len(items) != 1 {
		t.Fatal(e)
	}
	lib := filepath.Join(root, "biblioteca")
	if _, e = Import(t.Context(), lib, items, false, archive.Default(), nil); !errors.Is(e, ErrSpace) {
		t.Fatal(e)
	}
	out := filepath.Join(root, "out.zip")
	if e = Export(t.Context(), out, items, Options{Format: ZIP}, nil); !errors.Is(e, ErrSpace) {
		t.Fatal(e)
	}
	if _, e = os.Stat(out); !os.IsNotExist(e) {
		t.Fatal(e)
	}
	files, e := os.ReadDir(lib)
	if e != nil || len(files) != 0 {
		t.Fatal(files, e)
	}
}

func TestSourceDisappears(t *testing.T) {
	input := fixtures(t)
	src := transferTestDir(t)
	for n, i := range input {
		if e := os.WriteFile(filepath.Join(src, string(rune('a'+n))), mustRead(t, i.Key()), 0600); e != nil {
			t.Fatal(e)
		}
	}
	items, _, e := Discover(t.Context(), []string{src}, archive.Default())
	if e != nil || len(items) != 2 {
		t.Fatal(items, e)
	}
	out := filepath.Join(transferTestDir(t), "selección")
	e = Export(t.Context(), out, items, Options{Format: Folder}, func(done, total int) {
		if done == 1 {
			if err := os.Remove(items[1].Key()); err != nil {
				t.Fatal(err)
			}
		}
	})
	if e == nil {
		t.Fatal("removed source accepted")
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal(err)
	}
	children, err := os.ReadDir(filepath.Dir(out))
	if err != nil || len(children) != 0 {
		t.Fatal(children, err)
	}
}

func TestLocalPlatformPackages(t *testing.T) {
	dist := os.Getenv("DICOM_TEST_DISTRIBUTION")
	if dist == "" {
		t.Skip("requires local desktop binaries")
	}
	items := fixtures(t)
	for _, target := range []string{"windows/386", "windows/amd64", "linux/amd64", "linux/386", "linux/arm64"} {
		t.Run(strings.ReplaceAll(target, "/", "-"), func(t *testing.T) {
			file := "dicom-viewer"
			member := "DICOMViewer/DICOMViewer"
			if strings.HasPrefix(target, "windows/") {
				file += ".exe"
				member += ".exe"
			}
			bin := filepath.Join(dist, strings.ReplaceAll(target, "/", "-"), file)
			path := filepath.Join(t.TempDir(), "selección.zip")
			if e := Export(t.Context(), path, items[:1], Options{Format: Package, Target: target, Binary: bin}, nil); e != nil {
				t.Fatal(e)
			}
			zr, e := zip.OpenReader(path)
			if e != nil {
				t.Fatal(e)
			}
			defer zr.Close()
			expected := map[string]string{member: bin, "DICOMViewer/studies/DICOM/IM000001": items[0].Key(), "DICOMViewer/README.txt": "", "DICOMViewer/LICENSE": ""}
			for _, f := range zr.File {
				src, ok := expected[f.Name]
				if !ok {
					t.Fatal("unexpected member", f.Name)
				}
				delete(expected, f.Name)
				rc, e := f.Open()
				if e != nil {
					t.Fatal(e)
				}
				if src != "" {
					h1, h2 := sha256.New(), sha256.New()
					if _, e = io.Copy(h1, rc); e != nil {
						t.Fatal(e)
					}
					source, e := os.Open(src)
					if e != nil {
						t.Fatal(e)
					}
					_, e = io.Copy(h2, source)
					source.Close()
					if e != nil || !bytes.Equal(h1.Sum(nil), h2.Sum(nil)) {
						t.Fatal("payload changed", e)
					}
				} else if f.Name == "DICOMViewer/README.txt" {
					b, e := io.ReadAll(rc)
					if e != nil || !bytes.Contains(b, []byte(target)) {
						t.Fatal("platform README")
					}
				} else {
					b, e := io.ReadAll(rc)
					if e != nil || string(b) != dicomviewer.License {
						t.Fatal("platform LICENSE did not retain the viewer license", e)
					}
				}
				rc.Close()
			}
			if len(expected) != 0 {
				t.Fatal(expected)
			}
			if e := Export(t.Context(), path+".wrong", items, Options{Format: Package, Target: "darwin/arm64", Binary: bin}, nil); e == nil {
				t.Fatal("wrong platform accepted")
			}
		})
	}
}
