package transfer

import (
	"bufio"
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/sys/unix"

	"dicomviewer/internal/infra/archive"
)

func fatVolume(t *testing.T, mode string) string {
	t.Helper()
	path := os.Getenv("DICOM_TEST_FAT_VOLUME")
	if path == "" || os.Getenv("DICOM_TEST_FAT_MODE") != mode {
		t.Skip("requires a dedicated mounted FAT32 test image")
	}
	var stat unix.Statfs_t
	if err := unix.Statfs(path, &stat); err != nil {
		t.Fatal(err)
	}
	if stat.Type != unix.MSDOS_SUPER_MAGIC || (stat.Flags&unix.ST_RDONLY != 0) != (mode == "ro") {
		t.Fatal("unexpected test filesystem or mount mode")
	}
	return path
}

// REQ-026,029,032,040. An oversized offset must fail without allocating 4 GiB.
func TestFATFileLimit(t *testing.T) {
	root := fatVolume(t, "rw")
	file, err := os.CreateTemp(root, "límite-*.tmp")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(file.Name())
	defer file.Close()
	if n, err := file.WriteAt([]byte{1}, (1<<32)-1); n != 0 || !errors.Is(err, unix.EFBIG) {
		t.Fatalf("write beyond the FAT32 file limit: %d, %v", n, err)
	}
	st, err := file.Stat()
	if err != nil || st.Size() != 0 {
		t.Fatal("oversize write modified original", err)
	}
}

// REQ-027,028,029,040. Exercise the same APIs as the application after
// remounting the delivered study volume read-only.
func TestFATReadOnlyStudy(t *testing.T) {
	root := fatVolume(t, "ro")
	lib := filepath.Join(root, "DICOMViewer", "studies")
	items, progress, err := Discover(t.Context(), []string{lib}, archive.Default())
	if err != nil || len(items) != 1 || progress.Skipped != 0 {
		t.Fatal("packaged study was not found", err, len(items), progress.Skipped)
	}
	img, err := items[0].Decode(t.Context())
	if err != nil || img.Width != 4 || img.Height != 2 {
		t.Fatal("read-only study did not decode", err)
	}
	before := mustRead(t, items[0].Key())
	dest := filepath.Join(root, "forbidden.zip")
	if err := Export(t.Context(), dest, items, Options{Format: ZIP}, nil); err == nil {
		t.Fatal("published an export on a read-only volume")
	}
	if _, err := Import(t.Context(), lib, items, false, archive.Default(), nil); err == nil {
		t.Fatal("import on read-only volume")
	}
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatal("incomplete destination", err)
	}
	if !bytes.Equal(mustRead(t, items[0].Key()), before) {
		t.Fatal("read-only study changed")
	}
}

// REQ-029,032,040. The preflight succeeds. A competing write uses the last
// clusters after the first object, so the actual output write returns ENOSPC.
func TestFATSpaceDuringCopy(t *testing.T) {
	root := fatVolume(t, "low")
	items := fixtures(t)
	for _, operation := range []string{"import", "folder", "zip"} {
		t.Run(operation, func(t *testing.T) {
			work, err := os.MkdirTemp(root, "capacity-")
			if err != nil {
				t.Fatal(err)
			}
			defer os.RemoveAll(work)
			reserve, err := os.Create(filepath.Join(work, "reserva"))
			if err != nil {
				t.Fatal(err)
			}
			defer reserve.Close()
			called := false
			progress := func(n, total int) {
				if n != 1 || called {
					return
				}
				called = true
				var fs unix.Statfs_t
				if err := unix.Statfs(work, &fs); err != nil {
					t.Fatal(err)
				}
				free := int64(fs.Bavail) * int64(fs.Bsize)
				if free < 4096 || free > 2<<20 {
					t.Fatalf("expected a dedicated nearly full test volume, free=%d", free)
				}
				data := make([]byte, free)
				if _, err := reserve.Write(data); err != nil {
					t.Fatal(err)
				}
				if err := reserve.Sync(); err != nil {
					t.Fatal(err)
				}
			}
			target := filepath.Join(work, "destino")
			if operation == "import" {
				_, err = Import(t.Context(), target, items, false, archive.Default(), progress)
			} else {
				format := Folder
				if operation == "zip" {
					format = ZIP
				}
				err = Export(t.Context(), target, items, Options{Format: format}, progress)
			}
			if !called || !errors.Is(err, unix.ENOSPC) || Message(err) != ErrSpace.Error() {
				t.Fatalf("expected ENOSPC after first object, callback=%v, error=%v", called, err)
			}
			if operation == "import" {
				entries, err := os.ReadDir(target)
				if err != nil || len(entries) != 0 {
					t.Fatalf("partial import visible: %v, %v", entries, err)
				}
			} else if _, err := os.Lstat(target); !os.IsNotExist(err) {
				t.Fatal("partial export visible", err)
			}
		})
	}
}

// REQ-040. The VM harness unplugs the destination once the first object has
// been verified. It acknowledges the kernel device removal on standard input.
func TestFATDetachDuringExport(t *testing.T) {
	root := fatVolume(t, "detach")
	items := fixtures(t)
	original := mustRead(t, items[0].Key())
	dest := filepath.Join(root, "selección-interrumpida")
	if _, err := os.Lstat(dest); !os.IsNotExist(err) {
		t.Fatal("test requires an unused destination")
	}
	detached := false
	err := Export(t.Context(), dest, items, Options{Format: Folder}, func(n, total int) {
		if n != 1 {
			return
		}
		t.Log("DICOM_DETACH_NOW")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil || line != "retirado\n" {
			t.Fatal("device removal was not confirmed", err)
		}
		detached = true
	})
	if !detached || err == nil {
		t.Fatal("unexpected export result", err)
	}
	if !bytes.Equal(original, mustRead(t, items[0].Key())) {
		t.Fatal("external source changed")
	}
	t.Logf("interrupted transfer: %T", err)
}
