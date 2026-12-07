package dicom

import (
	"bytes"
	"context"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// REQ-007,017,023. Count calls to the file descriptor as well as time spent
// inspecting metadata. The public CR can be supplied through DICOM_PUBLIC_CR.
type countedReads struct {
	io.ReaderAt
	calls int64
	bytes int64
}

func (r *countedReads) ReadAt(p []byte, off int64) (int, error) {
	n, err := r.ReaderAt.ReadAt(p, off)
	r.calls++
	r.bytes += int64(n)
	return n, err
}

func BenchmarkFileMetadata(b *testing.B) {
	benchmarkFileMetadata(b, Read)
}

// Reference for the same native fixtures with the full metadata extent.
func BenchmarkFileMetadataFullParse(b *testing.B) {
	benchmarkFileMetadata(b, func(ctx context.Context, r io.ReaderAt, size int64) (Info, error) {
		if err := preflight(r, size); err != nil {
			return Info{}, err
		}
		return inspectDataset(ctx, io.NewSectionReader(r, 0, min(size, maxHeader)), size, 0)
	})
}

func benchmarkFileMetadata(b *testing.B, read func(context.Context, io.ReaderAt, int64) (Info, error)) {
	for _, tc := range []struct{ name, path string }{
		{"native16", fixture("NATIVE16")},
		{"shortHeader", filepath.Join("..", "..", "..", "testdata", "metadata", "short-header")},
		{"longHeader", filepath.Join("..", "..", "..", "testdata", "metadata", "long-header")},
		{"publicCR", os.Getenv("DICOM_PUBLIC_CR")},
	} {
		b.Run(tc.name, func(b *testing.B) {
			if tc.path == "" {
				b.Skip("public fixture not supplied")
			}
			file, err := os.Open(tc.path)
			if err != nil {
				b.Fatal(err)
			}
			defer file.Close()
			stat, err := file.Stat()
			if err != nil {
				b.Fatal(err)
			}
			r := countedReads{ReaderAt: file}
			for b.Loop() {
				if _, err := read(b.Context(), &r, stat.Size()); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(r.calls)/float64(b.N), "reads/op")
			b.ReportMetric(float64(r.bytes)/float64(b.N), "file-B/op")
		})
	}
}

// REQ-007,013,020. Both pydicom fixtures contain an undefined-length sequence
// and identical native pixels. One needs the full metadata path.
func TestFileMetadataWindow(t *testing.T) {
	original, err := os.Open(fixture("NATIVE16"))
	if err != nil {
		t.Fatal(err)
	}
	defer original.Close()
	_, source, err := decodeFixture(t.Context(), original)
	if err != nil {
		t.Fatal(err)
	}
	wantPixels := bytes.Repeat(source.Data, 512)
	for _, name := range []string{"short-header", "long-header"} {
		t.Run(name, func(t *testing.T) {
			f, err := os.Open(filepath.Join("..", "..", "..", "testdata", "metadata", name))
			if err != nil {
				t.Fatal(err)
			}
			defer f.Close()
			st, err := f.Stat()
			if err != nil {
				t.Fatal(err)
			}
			r := countedReads{ReaderAt: f}
			got, err := Read(t.Context(), &r, st.Size())
			if err != nil {
				t.Fatal(err)
			}
			full, err := inspectDataset(t.Context(), io.NewSectionReader(f, 0, st.Size()), st.Size(), 0)
			if err != nil || !reflect.DeepEqual(got, full) {
				t.Fatal("metadata differs from the complete parse", err)
			}
			if name == "short-header" && (r.bytes > 5120 || r.calls > 4 || got.Offset >= 4096) {
				t.Fatalf("small header: %d calls, %d bytes, pixel offset %d", r.calls, r.bytes, got.Offset)
			}
			if name == "long-header" && got.Offset <= 4096 {
				t.Fatal("fixture did not exercise the fallback")
			}
			// A partial tag, VR or value length at the edge of the input window
			// must never yield usable pixels, even when the full file exists.
			for _, end := range []int64{got.Offset - 10, got.Offset - 6, got.Offset - 2} {
				partial, err := inspectDataset(t.Context(), io.NewSectionReader(f, 0, end), st.Size(), 0)
				if err == nil && partial.Bytes > 0 {
					t.Fatalf("partial Pixel Data header accepted at %d", end)
				}
			}
			_, pixels, err := decodeFixture(t.Context(), f)
			if err != nil || pixels.Width != 64 || pixels.Height != 64 || !bytes.Equal(wantPixels, pixels.Data) {
				t.Fatal("native pixel data changed", err)
			}
			for _, cut := range []int64{got.Offset - 2, got.Offset + 2, st.Size() - 1} {
				if _, err := Read(t.Context(), io.NewSectionReader(f, 0, cut), cut); err == nil {
					t.Fatalf("accepted truncated image of %d bytes", cut)
				}
			}
		})
	}
}
