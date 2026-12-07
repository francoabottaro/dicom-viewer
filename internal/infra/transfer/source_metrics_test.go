package transfer

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"sort"
	"testing"
	"time"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/source"
)

// This full extraction is a measured test baseline, never a production fallback.
func extractBaseline(ctx context.Context, input, destination string) (int64, error) {
	f, err := os.Open(input)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return 0, err
	}
	z, err := archive.OpenContext(ctx, f, st.Size(), archive.Default())
	if err != nil {
		return 0, err
	}
	var total int64
	for _, entry := range z.Files {
		path := filepath.Join(destination, filepath.FromSlash(entry.Name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			return 0, err
		}
		r, err := z.Stream(ctx, entry)
		if err != nil {
			return 0, err
		}
		w, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			r.Close()
			return 0, err
		}
		n, e := io.Copy(w, r)
		closed := w.Close()
		r.Close()
		if e != nil {
			return 0, e
		}
		if closed != nil {
			return 0, closed
		}
		total += n
	}
	return total, nil
}

// REQ-046. Each probe is a separate process so external wait4 measures its own
// peak RSS/CPU. Decode timings exclude graphics; UI startup is measured separately.
func TestSourceMetrics(t *testing.T) {
	input := os.Getenv("DICOM_SOURCE_PROBE")
	if input == "" {
		t.Skip("manual reproducible source measurement")
	}
	mode := os.Getenv("DICOM_SOURCE_STRATEGY")
	work := t.TempDir()
	pool := source.NewTempCache(filepath.Join(work, "cache"), 128<<20, nil)
	manager := filesystem.NewManager(4<<20, pool)
	defer manager.Close()
	start := time.Now()
	var temporaryPeak int64
	paths := []string{input}
	if mode == "full" {
		dir := filepath.Join(work, "full")
		os.Mkdir(dir, 0700)
		n, err := extractBaseline(t.Context(), input, dir)
		if err != nil {
			t.Fatal(err)
		}
		temporaryPeak = n
		paths = []string{dir}
	}
	var items []filesystem.Item
	var first time.Duration
	var firstDecodeCost time.Duration
	var firstTemporary int64
	scanStarted := time.Now()
	err := manager.Scan(t.Context(), paths, true, archive.Default(), func(p filesystem.Progress) {
		items = append(items, p.Items...)
		if first == 0 && len(p.Items) > 0 {
			decodeStarted := time.Now()
			if _, err := manager.Decode(t.Context(), p.Items[0]); err != nil {
				t.Fatal(err)
			}
			first = time.Since(start)
			firstDecodeCost = time.Since(decodeStarted)
			firstTemporary = max(temporaryPeak, pool.Stats().Used)
		}
		temporaryPeak = max(temporaryPeak, pool.Stats().Used)
	})
	if err != nil || len(items) < 2 {
		t.Fatal("invalid probe corpus", len(items), err)
	}
	indexed := time.Since(start)
	indexOnly := time.Since(scanStarted) - firstDecodeCost
	filesystem.Sort(items)
	var navigation []int64
	for n := range 12 {
		at := time.Now()
		if _, err := manager.Decode(t.Context(), items[n%len(items)]); err != nil {
			t.Fatal(err)
		}
		navigation = append(navigation, time.Since(at).Nanoseconds())
		temporaryPeak = max(temporaryPeak, pool.Stats().Used)
	}
	sort.Slice(navigation, func(i, j int) bool { return navigation[i] < navigation[j] })
	at := time.Now()
	lib := filepath.Join(work, "imported")
	if _, err := Import(t.Context(), lib, items, mode != "full", archive.Default(), nil); err != nil {
		t.Fatal(err)
	}
	imported := time.Since(at)
	at = time.Now()
	if err := Export(t.Context(), filepath.Join(work, "export.zip"), items, Options{Format: ZIP, Compression: "Sin compresión"}, nil); err != nil {
		t.Fatal(err)
	}
	exported := time.Since(at)
	result := struct {
		Mode                                                                                        string
		Files                                                                                       int
		FirstDecodedMS, IndexWithFirstDecodeMS, IndexOnlyMS, NavigationMedianMS, ImportMS, ExportMS float64
		TemporaryPeakBytes, TemporaryFirstImageBytes                                                int64
	}{Mode: mode, Files: len(items), FirstDecodedMS: float64(first) / 1e6, IndexWithFirstDecodeMS: float64(indexed) / 1e6, IndexOnlyMS: float64(indexOnly) / 1e6, NavigationMedianMS: float64(navigation[len(navigation)/2]) / 1e6, ImportMS: float64(imported) / 1e6, ExportMS: float64(exported) / 1e6, TemporaryPeakBytes: temporaryPeak, TemporaryFirstImageBytes: firstTemporary}
	b, err := json.Marshal(result)
	if err != nil {
		t.Fatal(err)
	}
	fmt.Println("SOURCE_METRICS " + string(b))
}

func BenchmarkSourceDecode(b *testing.B) {
	input := os.Getenv("DICOM_BENCH_ZIP")
	if input == "" {
		b.Skip("set DICOM_BENCH_ZIP to a synthetic archive")
	}
	items, _, err := Discover(b.Context(), []string{input}, archive.Default())
	if err != nil || len(items) == 0 {
		b.Fatal(err)
	}
	for _, cached := range []bool{false, true} {
		b.Run(fmt.Sprintf("temporary-cache=%t", cached), func(b *testing.B) {
			var manager *filesystem.Manager
			if cached {
				manager = filesystem.NewManager(0, source.NewTempCache(b.TempDir(), 128<<20, nil))
				defer manager.Close()
			}
			b.SetBytes(items[0].Size)
			for b.Loop() {
				if cached {
					_, err = manager.Decode(b.Context(), items[0])
				} else {
					_, err = items[0].Decode(b.Context())
				}
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
