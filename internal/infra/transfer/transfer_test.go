package transfer

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"dicomviewer"
	"dicomviewer/assets"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
)

func fixtures(t testing.TB) []filesystem.Item {
	t.Helper()
	items, _, e := Discover(t.Context(), []string{filepath.Join("..", "..", "..", "testdata", "dicom", "DICOMDIR")}, archive.Default())
	if e != nil || len(items) != 2 {
		t.Fatal(len(items), e)
	}
	return items
}
func mustRead(t testing.TB, p string) []byte {
	t.Helper()
	b, e := os.ReadFile(p)
	if e != nil {
		t.Fatal(e)
	}
	return b
}

// Transfer tests can put originals and destinations on a mounted FAT volume
// while keeping decoded ZIP temporaries in the OS's private temporary area.
func transferTestDir(t *testing.T) string {
	t.Helper()
	root := os.Getenv("DICOM_TEST_TRANSFER_ROOT")
	if root == "" {
		return t.TempDir()
	}
	dir, err := os.MkdirTemp(root, "transfer-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.RemoveAll(dir); err != nil {
			t.Error(err)
		}
	})
	return dir
}

func TestExportImport(t *testing.T) { // REQ-029–034. Reopen with standard ZIP reader, compare source hashes, then reimport.
	input := fixtures(t)
	dir := transferTestDir(t)
	for _, mode := range []string{"Sin compresión", "Rápida", "Normal"} {
		dest := filepath.Join(dir, mode+".zip")
		e := Export(t.Context(), dest, input, Options{Format: ZIP, Compression: mode}, nil)
		if e != nil {
			t.Fatal(e)
		}
		zr, e := zip.OpenReader(dest)
		if e != nil {
			t.Fatal(e)
		}
		if len(zr.File) != 2 {
			t.Fatal(len(zr.File))
		}
		for n, f := range zr.File {
			r, e := f.Open()
			if e != nil {
				t.Fatal(e)
			}
			got, e := io.ReadAll(r)
			r.Close()
			if e != nil || !bytes.Equal(got, mustRead(t, input[n].Key())) {
				t.Fatal("bytes changed", e)
			}
		}
		zr.Close()
		members, _, e := Discover(t.Context(), []string{dest}, archive.Default())
		if e != nil || len(members) != 2 {
			t.Fatal(len(members), e)
		}
		img, e := members[0].Decode(t.Context())
		if e != nil || img.Width != 4 {
			t.Fatal(e)
		}
		lib := filepath.Join(dir, "biblioteca "+mode)
		r, e := Import(t.Context(), lib, members, true, archive.Default(), nil)
		if e != nil || r.Added != 2 {
			t.Fatal(r, e)
		}
		zips, _ := filepath.Glob(filepath.Join(lib, "*", "*.zip"))
		if len(zips) != 1 || sha256.Sum256(mustRead(t, zips[0])) != sha256.Sum256(mustRead(t, dest)) {
			t.Fatal("original ZIP changed")
		}
		r, e = Import(t.Context(), lib, input, true, archive.Default(), nil)
		if e != nil || r.Duplicates != 2 || r.Added != 0 {
			t.Fatal(r, e)
		}
		if e := Export(t.Context(), dest, input, Options{Format: ZIP}, nil); e == nil {
			t.Fatal("overwrote existing destination")
		}
	}
}

// REQ-007,029,031,032. The streaming reader must resume beyond its first
// metadata window and copy the entire source exactly once in both paths.
func TestZIPMetadataWindows(t *testing.T) {
	ctx := t.Context()
	source := filepath.Join("..", "..", "..", "testdata", "metadata")
	discover := func(path string) []filesystem.Item {
		t.Helper()
		items, p, err := Discover(ctx, []string{path}, archive.Default())
		if err != nil || len(items) != 2 || p.Skipped != 0 {
			t.Fatalf("expected two complete instances: %d, skipped %d, %v", len(items), p.Skipped, err)
		}
		return items
	}
	items := discover(source)
	want := map[string][32]byte{}
	for _, item := range items {
		want[item.UID] = sha256.Sum256(mustRead(t, item.Key()))
	}
	tmp := t.TempDir()
	dest := filepath.Join(tmp, "originales.zip")
	if err := Export(ctx, dest, items, Options{Format: ZIP, Compression: "Rápida"}, nil); err != nil {
		t.Fatal(err)
	}
	members := discover(dest)
	for _, member := range members {
		im, err := member.Decode(ctx)
		if err != nil || im.Width != 64 || im.Height != 64 {
			t.Fatal("ZIP member did not decode", err)
		}
	}
	lib := filepath.Join(tmp, "biblioteca")
	if r, err := Import(ctx, lib, members, false, archive.Default(), nil); err != nil || r.Added != 2 {
		t.Fatal("incomplete import", r, err)
	}
	for _, item := range discover(lib) {
		hash, found := want[item.UID]
		if !found || hash != sha256.Sum256(mustRead(t, item.Key())) {
			t.Fatal("reimported instance changed")
		}
		delete(want, item.UID)
	}
}
func TestSelectionFileSet(t *testing.T) {
	items := fixtures(t)
	dir := transferTestDir(t)
	for _, format := range []string{Original, Folder, FileSet, FileSetZIP} {
		dst := filepath.Join(dir, format)
		if format == FileSetZIP {
			dst += ".zip"
		}
		if e := Export(t.Context(), dst, items[:1], Options{Format: format}, nil); e != nil {
			t.Fatal(format, e)
		}
		found, _, e := Discover(t.Context(), []string{dst}, archive.Default())
		if e != nil || len(found) != 1 || found[0].UID != items[0].UID {
			t.Fatal(format, len(found), e)
		}
		if format == FileSet {
			if _, e = os.Stat(filepath.Join(dst, "DICOMDIR")); e != nil {
				t.Fatal(e)
			}
			if d := os.Getenv("DICOM_VALIDATE_FILESET"); d != "" {
				if e := Export(t.Context(), d, items, Options{Format: FileSet}, nil); e != nil {
					t.Fatal(e)
				}
			}
		}
	}
}
func TestPartialConflictCancelAndRemove(t *testing.T) {
	items := fixtures(t)
	dir := transferTestDir(t)
	lib := filepath.Join(dir, "bibliotéca USB")
	r, e := Import(t.Context(), lib, items[:1], false, archive.Default(), nil)
	if e != nil || r.Added != 1 {
		t.Fatal(r, e)
	}
	r, e = Import(t.Context(), lib, items, false, archive.Default(), nil)
	if e != nil || r.Added != 1 || r.Duplicates != 1 {
		t.Fatal(r, e)
	}
	b := mustRead(t, items[0].Key())
	b[len(b)-1] ^= 1
	p := filepath.Join(dir, "changed")
	os.WriteFile(p, b, 0600)
	conflict, _, _ := Discover(t.Context(), []string{p}, archive.Default())
	if _, e = Import(t.Context(), lib, conflict, false, archive.Default(), nil); !errors.Is(e, ErrConflict) {
		t.Fatal(e)
	}
	ctx, cancel := context.WithCancel(t.Context())
	dst := filepath.Join(dir, "cancelled")
	e = Export(ctx, dst, items, Options{Format: Folder}, func(int, int) { cancel() })
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	if _, e = os.Stat(dst); !os.IsNotExist(e) {
		t.Fatal("published partial export")
	}
	ctx, cancel = context.WithCancel(t.Context())
	other := filepath.Join(dir, "other")
	_, e = Import(ctx, other, items, false, archive.Default(), func(int, int) { cancel() })
	if !errors.Is(e, context.Canceled) {
		t.Fatal(e)
	}
	dirs, _ := os.ReadDir(other)
	if len(dirs) != 0 {
		t.Fatal("partial import visible")
	}
	if e := Remove(t.Context(), lib, items, archive.Default()); e == nil {
		t.Fatal("external deletion allowed")
	}
	local, _, _ := Discover(t.Context(), []string{lib}, archive.Default())
	for j := range local {
		local[j].Local = true
	}
	if e := Remove(t.Context(), lib, local, archive.Default()); e != nil {
		t.Fatal(e)
	}
	if len(mustRead(t, items[0].Key())) == 0 {
		t.Fatal("source lost")
	}
}
func TestOpaqueCopy(t *testing.T) {
	i := fixtures(t)[0]
	raw := mustRead(t, i.Key())
	raw = bytes.Replace(raw, []byte("MONOCHROME2"), []byte("UNSUPPORTED"), 1)
	p := filepath.Join(t.TempDir(), "opaque")
	os.WriteFile(p, raw, 0600)
	items, _, e := Discover(t.Context(), []string{p}, archive.Default())
	if e != nil || len(items) != 1 || !items[0].Opaque {
		t.Fatal(e, items)
	}
	dest := filepath.Join(t.TempDir(), "copy")
	if e := Export(t.Context(), dest, items, Options{Format: Original}, nil); e != nil || !bytes.Equal(raw, mustRead(t, dest)) {
		t.Fatal(e)
	}
}
func TestPortablePackage(t *testing.T) {
	bin := os.Getenv("DICOM_VIEWER_BINARY")
	if bin == "" {
		t.Skip("requires compiled desktop artifact")
	}
	options := Options{Format: Package, Binary: bin, Target: os.Getenv("DICOM_VIEWER_TARGET")}
	dest := filepath.Join(t.TempDir(), "portable.zip")
	if e := Export(t.Context(), dest, fixtures(t)[:1], options, nil); e != nil {
		t.Fatal(e)
	}
	z, e := zip.OpenReader(dest)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	if len(z.File) != 4 {
		t.Fatal(len(z.File))
	}
	readme, e := z.Open("DICOMViewer/README.txt")
	if e != nil {
		t.Fatal(e)
	}
	content, e := io.ReadAll(readme)
	readme.Close()
	if e != nil || !bytes.Contains(content, []byte(assets.Notices)) ||
		!bytes.Contains(content, []byte("Consulte el archivo LICENSE.")) ||
		bytes.Contains(content, []byte("diagnóstico clínico")) {
		t.Fatal("portable README must reference the viewer license and retain third-party notices", e)
	}
	license, e := z.Open("DICOMViewer/LICENSE")
	if e != nil {
		t.Fatal(e)
	}
	content, e = io.ReadAll(license)
	license.Close()
	if e != nil || string(content) != dicomviewer.License ||
		!bytes.Contains(content, []byte("Carece de validación para diagnóstico")) {
		t.Fatal("portable LICENSE must retain the clinical notice", e)
	}
	for _, f := range z.File {
		if f.Name == "DICOMViewer/DICOMViewer" && f.Mode().Perm()&0111 == 0 {
			t.Fatal("lost executable mode")
		}
	}
	if path := os.Getenv("DICOM_VALIDATE_PACKAGE"); path != "" {
		if e = Export(t.Context(), path, fixtures(t)[:1], options, nil); e != nil {
			t.Fatal(e)
		}
	}
}

// An optional external directory lets developers repeat the transfer timings
// with the 3000 x 3000 synthetic radiographs on a selected storage medium.
func benchmarkItems(b *testing.B) []filesystem.Item {
	b.Helper()
	if dir := os.Getenv("DICOM_BENCH_STUDIES"); dir != "" {
		items, progress, err := Discover(b.Context(), []string{dir}, archive.Default())
		if err != nil || len(items) == 0 || progress.Skipped != 0 {
			b.Fatalf("invalid benchmark dataset: %d items, %d skipped, %v", len(items), progress.Skipped, err)
		}
		return items
	}
	return fixtures(b)
}

func BenchmarkExportZIP(b *testing.B) {
	items := benchmarkItems(b)
	for _, compression := range []string{"Sin compresión", "Rápida", "Normal"} {
		b.Run(compression, func(b *testing.B) {
			b.SetBytes(Summarize(items).Bytes)
			dst := filepath.Join(b.TempDir(), "out")
			for b.Loop() {
				if e := Export(b.Context(), dst, items, Options{Format: ZIP, Compression: compression}, nil); e != nil {
					b.Fatal(e)
				}
				os.Remove(dst)
			}
		})
	}
}
func BenchmarkImportFolder(b *testing.B) {
	items := benchmarkItems(b)
	b.SetBytes(Summarize(items).Bytes)
	root := filepath.Join(b.TempDir(), "lib")
	for b.Loop() {
		if _, e := Import(b.Context(), root, items, false, archive.Default(), nil); e != nil {
			b.Fatal(e)
		}
		os.RemoveAll(root)
	}
}
func BenchmarkPackage(b *testing.B) {
	bin := os.Getenv("DICOM_VIEWER_BINARY")
	if bin == "" {
		b.Skip("requires built viewer")
	}
	items := benchmarkItems(b)
	b.SetBytes(Summarize(items).Bytes)
	dst := filepath.Join(b.TempDir(), "out.zip")
	for b.Loop() {
		if e := Export(b.Context(), dst, items, Options{Format: Package, Binary: bin}, nil); e != nil {
			b.Fatal(e)
		}
		os.Remove(dst)
	}
}

func TestDeflatedOriginal(t *testing.T) {
	src := filepath.Join("..", "..", "..", "testdata", "lut", "DEFLATED")
	items, _, e := Discover(t.Context(), []string{src}, archive.Default())
	if e != nil || len(items) != 1 || !items[0].Opaque || items[0].Syntax != "1.2.840.10008.1.2.1.99" {
		t.Fatal(items, e)
	}
	dst := filepath.Join(t.TempDir(), "copia")
	if e := Export(t.Context(), dst, items, Options{Format: Original}, nil); e != nil || !bytes.Equal(mustRead(t, src), mustRead(t, dst)) {
		t.Fatal(e)
	}
}

// REQ-029,031,032. Replace a source after discovery, keeping the UID and
// byte length. A ZIP can also retain its timestamp while a member CRC changes.
func TestSourceReplacement(t *testing.T) {
	dir := transferTestDir(t)
	raw := append([]byte(nil), mustRead(t, filepath.Join("..", "..", "..", "testdata", "dicom", "NATIVE8"))...)
	file := filepath.Join(dir, "original")
	zipped := filepath.Join(dir, "entrada.zip")
	write := func(stamp int64) {
		t.Helper()
		if err := os.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
		var buf bytes.Buffer
		zw := zip.NewWriter(&buf)
		entry, err := zw.Create("carpeta/imagen")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := entry.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := zw.Close(); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(zipped, buf.Bytes(), 0600); err != nil {
			t.Fatal(err)
		}
		for p, sec := range map[string]int64{file: stamp, zipped: 1700000000} {
			at := time.Unix(sec, 0)
			if err := os.Chtimes(p, at, at); err != nil {
				t.Fatal(err)
			}
		}
	}
	find := func() []filesystem.Item {
		t.Helper()
		items, _, err := Discover(t.Context(), []string{file, zipped}, archive.Default())
		if err != nil || len(items) != 2 {
			t.Fatal(err, len(items))
		}
		return items
	}
	write(1700000000)
	stale := find()
	raw[len(raw)-1] ^= 0xff
	write(1700000050)
	fresh := find()
	for j, old := range stale {
		if fresh[j].ImageKey() == old.ImageKey() {
			t.Fatal("unchanged cache identity")
		}
		if _, err := old.Decode(t.Context()); err == nil {
			t.Fatal("decoded a changed source")
		}
		dst := filepath.Join(dir, "salida")
		if err := Export(t.Context(), dst, []filesystem.Item{old}, Options{Format: Original}, nil); err == nil {
			t.Fatal("exported a changed source")
		}
		if _, err := os.Stat(dst); !os.IsNotExist(err) {
			t.Fatal(err)
		}
		img, err := fresh[j].Decode(t.Context())
		if err != nil || img.Data[len(img.Data)-1] != raw[len(raw)-1] {
			t.Fatal("new source not decoded", err)
		}
	}
	lib := filepath.Join(dir, "biblioteca")
	if _, err := Import(t.Context(), lib, stale[1:], true, archive.Default(), nil); !errors.Is(err, ErrConflict) {
		t.Fatal("copied a changed ZIP", err)
	}
	if files, err := os.ReadDir(lib); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
	// Keep the same SOP UID but replace a managed original after selection.
	if _, err := Import(t.Context(), lib, fresh[:1], false, archive.Default(), nil); err != nil {
		t.Fatal(err)
	}
	local, _, err := Discover(t.Context(), []string{lib}, archive.Default())
	if err != nil || len(local) != 1 {
		t.Fatal(err, len(local))
	}
	local[0].Local = true
	moved := local[0].Key()
	raw[len(raw)-1] ^= 0xff
	if err := os.WriteFile(moved, raw, 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(moved, time.Unix(1600000000, 0), time.Unix(1600000000, 0)); err != nil {
		t.Fatal(err)
	}
	if err := Remove(t.Context(), lib, local, archive.Default()); !errors.Is(err, ErrConflict) {
		t.Fatal("deleted a replaced local copy", err)
	}
	if !bytes.Equal(mustRead(t, moved), raw) {
		t.Fatal("lost the replacement")
	}

}
