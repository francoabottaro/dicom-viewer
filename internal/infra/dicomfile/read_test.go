package dicomfile

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dicomviewer/internal/domain/dicom"
)

func fixture(name string) string { return filepath.Join("..", "..", "..", "testdata", "dicom", name) }
func TestPydicomReference(t *testing.T) { // REQ-012,013,022. Independent samples and windowing from pydicom.
	var gold map[string]struct {
		Samples []int
		Gray    []int
	}
	b, e := os.ReadFile(fixture("expected.json"))
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &gold); e != nil {
		t.Fatal(e)
	}
	for name, want := range gold {
		t.Run(name, func(t *testing.T) {
			f, e := os.Open(fixture(name))
			if e != nil {
				t.Fatal(e)
			}
			defer f.Close()
			info, img, e := Decode(t.Context(), f)
			if e != nil {
				t.Fatal(e)
			}
			if info.PatientID != "PHANTOM" || img.Unit != "mm (calibrados)" || img.RowSpacing != .6 || img.ColSpacing != .3 {
				t.Fatalf("wrong metadata %+v", info)
			}
			lut := img.Table(img.Default, false, false)
			for n, v := range want.Samples {
				raw := uint16(img.Data[n])
				if img.Allocated == 16 {
					raw = binary.LittleEndian.Uint16(img.Data[2*n:])
				}
				if img.Sample(raw) != v || int(lut[raw]) != want.Gray[n] {
					t.Fatalf("pixel %d: sample=%d gray=%d want=%d/%d", n, img.Sample(raw), lut[raw], v, want.Gray[n])
				}
				if value, ok := img.ValueAt(n%img.Width, n/img.Width); !ok || value != float64(v)*2-10 {
					t.Fatal("cursor modality value differs from independent reference", n, value)
				}
			}
		})
	}
}
func TestMediaDirectory(t *testing.T) {
	f, e := os.Open(fixture("DICOMDIR"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	i, e := Inspect(t.Context(), f)
	if e != nil || len(i.References) != 2 || i.References[0] != "NATIVE8" {
		t.Fatal(i.References, e)
	}
}
func TestPublicRadiograph(t *testing.T) {
	p := os.Getenv("DICOM_PUBLIC_CR")
	if p == "" {
		t.Skip("public TCIA fixture not supplied")
	}
	f, e := os.Open(p)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	_, img, e := Decode(t.Context(), f)
	if e != nil {
		t.Fatal(e)
	}
	if img.Width != 1760 || img.Height != 2140 || img.Stored != 10 || img.Default.Width != 1023 {
		t.Fatal("unexpected public fixture")
	}
	// Independent digest of dcmread(path).PixelData for the public CR.
	if fmt.Sprintf("%x", sha256.Sum256(img.Data)) != "a2df1d74dcb8c510cf03d943b132cf53ef4a92c1b67c2a28d294cfcb45c5fab9" {
		t.Fatal("public image differs from pydicom")
	}
	gray := sha256.New()
	lut := img.Table(img.Default, false, false)
	row := make([]byte, img.Width)
	for y := 0; y < img.Height; y++ {
		for x := range row {
			row[x] = img.Gray(x, y, lut)
		}
		gray.Write(row)
	}
	if fmt.Sprintf("%x", gray.Sum(nil)) != "fac68459f0fe4b321e325d17a4b2944f41d87244cc18af00a44c0a12f9d03ce7" {
		t.Fatal("public display values differ from pydicom")
	}
}
func TestInvalidFiles(t *testing.T) {
	b, e := os.ReadFile(fixture("NATIVE16"))
	if e != nil {
		t.Fatal(e)
	}
	for _, n := range []int{0, 127, 143, len(b) - 2} {
		if _, e := dicom.Read(t.Context(), bytes.NewReader(b[:n]), int64(n)); e == nil {
			t.Errorf("accepted truncation %d", n)
		}
	}
	bad := bytes.Replace(b, []byte("1.2.840.10008.1.2.1\x00"), []byte("1.2.840.10008.1.2.9\x00"), 1)
	if _, e = dicom.Read(t.Context(), bytes.NewReader(bad), int64(len(bad))); e != dicom.Unsupported {
		t.Fatal(e)
	}
}

// REQ-045: raw datasets remain outside the explicitly validated Part10 reader.
func TestPreamblePolicy(t *testing.T) {
	b, err := os.ReadFile(fixture("NATIVE16"))
	if err != nil {
		t.Fatal(err)
	}
	end := 144 + int(binary.LittleEndian.Uint32(b[140:]))
	if _, err := dicom.Read(t.Context(), bytes.NewReader(b[end:]), int64(len(b)-end)); err != dicom.Invalid {
		t.Fatal("guessed transfer syntax for a raw dataset", err)
	}
	bad := bytes.Clone(b)
	bad[128] = 'X'
	if _, err := dicom.Read(t.Context(), bytes.NewReader(bad), int64(len(bad))); err != dicom.Invalid {
		t.Fatal("accepted a missing DICM signature", err)
	}
}
func FuzzRead(f *testing.F) {
	for _, name := range []string{"NATIVE16", "NATIVE8", "DICOMDIR"} {
		b, e := os.ReadFile(fixture(name))
		if e != nil {
			f.Fatal(e)
		}
		f.Add(b)
	}
	for _, name := range []string{"short-header", "long-header"} {
		b, err := os.ReadFile(filepath.Join("..", "..", "..", "testdata", "metadata", name))
		if err != nil {
			f.Fatal(err)
		}
		f.Add(b)
	}
	f.Fuzz(func(t *testing.T, b []byte) {
		if len(b) > 1<<20 {
			return
		}
		_, _ = dicom.Read(context.Background(), bytes.NewReader(b), int64(len(b)))
	})
}
func BenchmarkDICOMParse(b *testing.B) {
	data, e := os.ReadFile(fixture("NATIVE16"))
	if e != nil {
		b.Fatal(e)
	}
	for b.Loop() {
		if _, e := dicom.Read(b.Context(), bytes.NewReader(data), int64(len(data))); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkDecodeImage(b *testing.B) {
	f, e := os.Open(fixture("NATIVE16"))
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	for b.Loop() {
		if _, _, e := Decode(b.Context(), f); e != nil {
			b.Fatal(e)
		}
	}
}

func TestModalityVOIPydicom(t *testing.T) {
	dir := filepath.Join("..", "..", "..", "testdata", "lut")
	f, e := os.Open(filepath.Join(dir, "MODVOI"))
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	_, img, e := Decode(t.Context(), f)
	if e != nil {
		t.Fatal(e)
	}
	oracle, e := os.ReadFile(filepath.Join(dir, "expected.json"))
	if e != nil {
		t.Fatal(e)
	}
	var expected []int
	if e = json.Unmarshal(oracle, &expected); e != nil {
		t.Fatal(e)
	}
	lut := img.Table(img.Default, false, false)
	if len(expected) != img.Width*img.Height {
		t.Fatal("oracle size")
	}
	for j, v := range expected {
		if actual := img.Gray(j%img.Width, j/img.Width, lut); int(actual) != v {
			t.Fatalf("pixel %d got %d want %d", j, actual, v)
		}
	}
}

func TestDetectorPaddingAndAspect(t *testing.T) {
	for _, v := range []struct {
		name, unit string
		row, col   float64
	}{{"DETECTOR", "mm (detector)", .6, .3}, {"ASPECT", "px", 3, 2}} {
		f, e := os.Open(filepath.Join("..", "..", "..", "testdata", "lut", v.name))
		if e != nil {
			t.Fatal(e)
		}
		info, img, e := Decode(t.Context(), f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if img.Unit != v.unit || img.RowSpacing != v.row || img.ColSpacing != v.col || !img.Negative || !img.Padding || img.PadMin != -2048 || img.PadMax != -100 {
			t.Fatal(v.name, img.Format)
		}
		lut := img.Table(img.Default, false, false)
		if img.Gray(0, 0, lut) != 0 || img.Gray(1, 0, lut) != 0 || img.Gray(2, 0, lut) == 0 {
			t.Fatal("padding classification")
		}
		if v.name == "ASPECT" && info.Orientation != "1.0\\0.0\\0.0\\0.0\\1.0\\0.0" && info.Orientation != "1\\0\\0\\0\\1\\0" {
			t.Fatal(info.Orientation)
		}
	}
}

func TestLargeNativeCopyOnly(t *testing.T) {
	src, e := os.ReadFile(fixture("NATIVE16"))
	if e != nil {
		t.Fatal(e)
	}
	rows := []byte{0x28, 0, 0x10, 0, 'U', 'S', 2, 0}
	cols := bytes.Clone(rows)
	cols[2] = 0x11
	for _, key := range [][]byte{rows, cols} {
		j := bytes.Index(src, key)
		if j < 0 {
			t.Fatal("missing dimensions")
		}
		binary.LittleEndian.PutUint16(src[j+8:], 5000)
	}
	n := bytes.Index(src, []byte{0xe0, 0x7f, 0x10, 0, 'O', 'W', 0, 0})
	if n < 0 {
		t.Fatal("missing Pixel Data")
	}
	const size = 5000 * 5000 * 2
	binary.LittleEndian.PutUint32(src[n+8:], size)
	f, e := os.CreateTemp(t.TempDir(), "large")
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	if _, e = f.Write(src); e != nil {
		t.Fatal(e)
	}
	if e = f.Truncate(int64(n + 12 + size)); e != nil {
		t.Fatal(e)
	}
	i, e := Inspect(t.Context(), f)
	if e != nil || !i.Opaque || i.Bytes != 0 {
		t.Fatal("large image not available for original copy", e)
	}
	if _, _, e = Decode(t.Context(), f); e != dicom.Unsupported {
		t.Fatal(e)
	}
	if e = f.Truncate(int64(n + 12 + size - 2)); e != nil {
		t.Fatal(e)
	}
	if _, e = Inspect(t.Context(), f); e != dicom.Invalid {
		t.Fatal("truncated large image accepted", e)
	}
}
func BenchmarkDecodeRadiograph(b *testing.B) {
	path := os.Getenv("DICOM_TEST_LARGE_IMAGE")
	if path == "" {
		b.Skip("requires 3000 x 3000 synthetic fixture")
	}
	f, e := os.Open(path)
	if e != nil {
		b.Fatal(e)
	}
	defer f.Close()
	b.SetBytes(3000 * 3000 * 2)
	for b.Loop() {
		_, im, e := Decode(b.Context(), f)
		if e != nil || im.Width != 3000 || im.Height != 3000 {
			b.Fatal(e)
		}
	}
}
