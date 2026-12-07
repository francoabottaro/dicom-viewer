package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"io/fs"
	"testing"

	"dicomviewer/internal/shared/stream"
)

func zipData(names []string, mode fs.FileMode) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, n := range names {
		h := &zip.FileHeader{Name: n, Method: zip.Store}
		h.SetMode(mode)
		f, _ := w.CreateHeader(h)
		f.Write([]byte("SYNTHETIC"))
	}
	w.Close()
	return b.Bytes()
}
func TestBoundary(t *testing.T) {
	for _, names := range [][]string{{"../x"}, {"/abs"}, {`C:\x`}, {"a", "A"}, {"a", "a/b"}, {"AUX."}, {"x:ads"}, {"A/b", "a/c"}, {"\\server"}, {"foo/../../x"}} {
		b := zipData(names, 0600)
		if _, e := Open(bytes.NewReader(b), int64(len(b)), Default()); e == nil {
			t.Fatalf("accepted %q", names)
		}
	}
	b := zipData([]string{"link"}, fs.ModeSymlink|0777)
	if _, e := Open(bytes.NewReader(b), int64(len(b)), Default()); e == nil {
		t.Fatal("symlink")
	}
	b = zipData([]string{"safe", "other"}, 0600)
	l := Default()
	l.Entries = 1
	if _, e := Open(bytes.NewReader(b), int64(len(b)), l); e == nil {
		t.Fatal("entry limit")
	}
	for _, change := range []func([]byte){func(v []byte) { v[bytes.Index(v, []byte("PK\x01\x02"))+8] |= 1 }, func(v []byte) { binary.LittleEndian.PutUint32(v[bytes.Index(v, []byte("PK\x01\x02"))+24:], 0xffffffff) }, func(v []byte) { binary.LittleEndian.PutUint16(v[len(v)-12:], 1) }} {
		v := bytes.Clone(b)
		change(v)
		if _, e := Open(bytes.NewReader(v), int64(len(v)), Default()); e == nil {
			t.Fatal("accepted invalid directory")
		}
	}
	if _, e := Open(bytes.NewReader(b[:len(b)-10]), int64(len(b)-10), Default()); e == nil {
		t.Fatal("truncated")
	}
}
func TestCRC(t *testing.T) {
	b := zipData([]string{"x"}, 0600)
	b[bytes.Index(b, []byte("SYNTHETIC"))] ^= 1
	a, e := Open(bytes.NewReader(b), int64(len(b)), Default())
	if e != nil {
		t.Fatal(e)
	}
	r, e := a.Stream(t.Context(), a.Find("x"))
	if e != nil {
		t.Fatal(e)
	}
	defer r.Close()
	if _, e = io.Copy(io.Discard, r); e == nil {
		t.Fatal("corrupted data accepted")
	}
}
func FuzzDirectory(f *testing.F) {
	f.Add(zipData([]string{"DIR/IMG"}, 0600))
	f.Add(asZIP64(zipData([]string{"DICOM/IM"}, 0600)))
	f.Add(encodedZIP("Caf\x82/IM"))
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 1<<20 {
			return
		}
		_, _ = Open(bytes.NewReader(b), int64(len(b)), Default())
	})
}
func BenchmarkOpenZIP(b *testing.B) {
	d := zipData([]string{"DICOM/IM1", "DICOM/IM2"}, 0600)
	for b.Loop() {
		if _, e := Open(bytes.NewReader(d), int64(len(d)), Default()); e != nil {
			b.Fatal(e)
		}
	}
}

func TestStreamLimitsAndCancellation(t *testing.T) {
	b := zipData([]string{"valid"}, 0600)
	a, e := Open(bytes.NewReader(b), int64(len(b)), Default())
	if e != nil {
		t.Fatal(e)
	}
	if _, e = a.Stream(t.Context(), nil); e == nil {
		t.Fatal("accepted foreign member")
	}
	ctx, cancel := context.WithCancel(t.Context())
	r, e := a.Stream(ctx, a.Find("valid"))
	if e != nil {
		t.Fatal(e)
	}
	cancel()
	if _, e = io.ReadAll(r); e != context.Canceled {
		t.Fatal(e)
	}
	r.Close()
	var buf [4]byte
	p := stream.Prefix{Stream: bytes.NewReader([]byte("abcdef")), Max: 8}
	if n, e := p.ReadAt(buf[:], 1); e != nil || n != 4 || string(buf[:]) != "bcde" {
		t.Fatal(n, e, string(buf[:]))
	}
	if _, e := p.ReadAt(buf[:], 5); e != ErrUnsafe {
		t.Fatal(e)
	}
	if n, e := p.ReadAt(buf[:], 4); e != io.EOF || n != 2 {
		t.Fatal(n, e)
	}
	if n, e := p.ReadAt(buf[:1], 0); e != nil || n != 1 || buf[0] != 'a' {
		t.Fatal(n, e)
	}
}
