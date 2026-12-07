package session

import (
	"fmt"
	"testing"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/filesystem"
)

// REQ-014/017/044: retain order, original/origin boundaries and opaque skipping.
func TestCatalogClinicalOrderAndOrigins(t *testing.T) {
	var items []filesystem.Item
	for _, n := range []int{3, 1, 2} {
		items = append(items, filesystem.Item{Root: "/synthetic", Name: fmt.Sprint(n), Info: dicom.Info{Study: "s", Series: "r", PatientID: "p", Issuer: "i", Instance: n}})
	}
	items[2].Opaque = true
	local := items[0]
	local.Local = true
	items = append(items, local)
	index := NewCatalog(items)
	series := index.Series(items[0])
	if len(series) != 3 || series[0].Instance != 1 || series[2].Instance != 3 {
		t.Fatal(series)
	}
	if next, ok := index.Next(series[0], 1); !ok || next.Instance != 3 || next.Local {
		t.Fatal(next, ok)
	}
	if previous, ok := index.Next(series[2], -1); !ok || previous.Instance != 1 {
		t.Fatal(previous, ok)
	}
	if _, ok := index.Next(local, -1); ok {
		t.Fatal("crossed origin")
	}
	if pos, total := index.Position(items[2]); pos != 2 || total != 3 {
		t.Fatal(pos, total)
	}
	if _, ok := index.Lookup("missing"); ok {
		t.Fatal("invented record")
	}
	// A replacement snapshot must not mutate slices still held by the UI.
	items[0].Instance = 9
	newer := NewCatalog(items)
	if index.Series(series[0])[2].Instance != 3 || newer.Series(items[0])[2].Instance != 9 {
		t.Fatal("mutable snapshot")
	}
}

func BenchmarkCatalogNext(b *testing.B) {
	for _, n := range []int{100, 1000, 10000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			items := make([]filesystem.Item, n)
			for i := range items {
				items[i] = filesystem.Item{Root: "/synthetic", Name: fmt.Sprint(i), Info: dicom.Info{Study: "s", Series: "r", Instance: i}}
			}
			index := NewCatalog(items)
			current := items[n/2]
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				_, _ = index.Next(current, 1)
			}
		})
	}
}
