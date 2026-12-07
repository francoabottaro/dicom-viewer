package archive

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"io"
	"testing"
	"unicode/utf8"
)

func asZIP64(b []byte) []byte {
	le := binary.LittleEndian
	end := len(b) - 22
	record := make([]byte, 76)
	le.PutUint32(record, 0x06064b50)
	le.PutUint64(record[4:], 44)
	le.PutUint16(record[12:], 45)
	le.PutUint16(record[14:], 45)
	le.PutUint64(record[24:], uint64(le.Uint16(b[end+10:])))
	le.PutUint64(record[32:], uint64(le.Uint16(b[end+10:])))
	le.PutUint64(record[40:], uint64(le.Uint32(b[end+12:])))
	le.PutUint64(record[48:], uint64(le.Uint32(b[end+16:])))
	le.PutUint32(record[56:], 0x07064b50)
	le.PutUint64(record[64:], uint64(end))
	le.PutUint32(record[72:], 1)
	out := append(bytes.Clone(b[:end]), record...)
	out = append(out, b[end:]...)
	end += len(record)
	le.PutUint16(out[end+8:], 0xffff)
	le.PutUint16(out[end+10:], 0xffff)
	le.PutUint32(out[end+12:], 0xffffffff)
	le.PutUint32(out[end+16:], 0xffffffff)
	return out
}

// REQ-043/046: real ZIP64 end/locator records; no large allocations or files.
func TestZIP64(t *testing.T) {
	b := asZIP64(zipData([]string{"DICOM/IM"}, 0600))
	a, err := Open(bytes.NewReader(b), int64(len(b)), Default())
	if err != nil {
		t.Fatal(err)
	}
	r, err := a.Stream(t.Context(), a.Find("DICOM/IM"))
	if err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(r)
	r.Close()
	if err != nil || string(data) != "SYNTHETIC" {
		t.Fatal(string(data), err)
	}
	for _, change := range []func([]byte){
		func(v []byte) { binary.LittleEndian.PutUint64(v[len(v)-98+32:], ^uint64(0)) },
		func(v []byte) { binary.LittleEndian.PutUint64(v[len(v)-98+48:], ^uint64(0)) },
		func(v []byte) { binary.LittleEndian.PutUint64(v[len(v)-98+4:], ^uint64(0)) },
		func(v []byte) { v[len(v)-42+16] = 2 }, // multiple volumes
		func(v []byte) { v[len(v)-42] = 0 },    // missing locator
	} {
		bad := bytes.Clone(b)
		change(bad)
		if _, err := Open(bytes.NewReader(bad), int64(len(bad)), Default()); err == nil {
			t.Fatal("unsafe ZIP64 accepted")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := OpenContext(ctx, bytes.NewReader(b), int64(len(b)), Default()); err != context.Canceled {
		t.Fatal(err)
	}
}

func encodedZIP(names ...string) []byte {
	var b bytes.Buffer
	w := zip.NewWriter(&b)
	for _, name := range names {
		h := &zip.FileHeader{Name: name, NonUTF8: !utf8.ValidString(name)}
		f, _ := w.CreateHeader(h)
		f.Write([]byte("DICOM"))
	}
	w.Close()
	return b.Bytes()
}

// REQ-043/046: decode legacy names before containment and collision checks.
func TestZIPNames(t *testing.T) {
	for _, name := range []string{"Estudio Ñ/IM", "Estudio \x82/IM"} {
		b := encodedZIP(name)
		a, err := Open(bytes.NewReader(b), int64(len(b)), Default())
		if err != nil {
			t.Fatal(err)
		}
		if a.Find("Estudio Ñ/IM") == nil && a.Find("Estudio é/IM") == nil {
			t.Fatal("name was not decoded", a.Files[0].Name)
		}
	}
	for _, names := range [][]string{{"Estudio é/IM", "Estudio \x82/IM"}, {"A/", "a/IM"}, {"é/IM", "e\u0301/IM"}} {
		b := encodedZIP(names...)
		if _, err := Open(bytes.NewReader(b), int64(len(b)), Default()); err == nil {
			t.Fatal("name collision", names)
		}
	}
}

func TestForgedUncompressedSize(t *testing.T) {
	b := zipData([]string{"IM"}, 0600)
	at := bytes.Index(b, []byte("PK\x01\x02"))
	binary.LittleEndian.PutUint32(b[at+24:], 1)
	a, err := Open(bytes.NewReader(b), int64(len(b)), Default())
	if err != nil {
		t.Fatal(err)
	}
	r, err := a.Stream(t.Context(), a.Find("IM"))
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if _, err := io.Copy(io.Discard, r); err == nil {
		t.Fatal("declared size trusted")
	}
}

type zipSegment struct {
	at   int64
	data []byte
}
type sparseZIP []zipSegment

func (s sparseZIP) ReadAt(p []byte, at int64) (int, error) {
	clear(p)
	for _, part := range s {
		start, stop := max(at, part.at), min(at+int64(len(p)), part.at+int64(len(part.data)))
		if start < stop {
			copy(p[start-at:stop-at], part.data[start-part.at:stop-part.at])
		}
	}
	return len(p), nil
}

// A valid ZIP64 with the directory beyond 4 GiB. The reader has real ZIP
// records/data and sparse zero padding; no 4 GiB allocation or test file.
func TestZIP64LargeOffset(t *testing.T) {
	b := asZIP64(zipData([]string{"IM"}, 0600))
	record := len(b) - 98
	le := binary.LittleEndian
	start := int(le.Uint64(b[record+48:]))
	const delta int64 = 1 << 32
	end := bytes.Clone(b[start:])
	r := record - start
	le.PutUint64(end[r+48:], uint64(start)+uint64(delta))
	le.PutUint64(end[r+64:], uint64(record)+uint64(delta))
	reader := sparseZIP{{0, b[:start]}, {int64(start) + delta, end}}
	size := int64(len(b)) + delta
	a, err := Open(reader, size, Default())
	if err != nil {
		t.Fatal(err)
	}
	stream, err := a.Stream(t.Context(), a.Find("IM"))
	if err != nil {
		t.Fatal(err)
	}
	defer stream.Close()
	data, err := io.ReadAll(stream)
	if err != nil || string(data) != "SYNTHETIC" {
		t.Fatal(string(data), err)
	}
}
