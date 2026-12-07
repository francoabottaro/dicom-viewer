package filesystem

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"dicomviewer/internal/infra/archive"
)

func scan(ctx context.Context, paths []string, recursive bool) ([]Item, Progress, error) {
	var found []Item
	var last Progress
	e := Scan(ctx, paths, recursive, archive.Default(), func(p Progress) { found = append(found, p.Items...); last = p })
	return found, last, e
}
func TestScanBoundaries(t *testing.T) {
	base := t.TempDir()
	dir := filepath.Join(base, "USB Ñ")
	sub := filepath.Join(dir, "carpeta")
	os.MkdirAll(sub, 0700)
	raw, _ := os.ReadFile("../../../testdata/dicom/NATIVE8")
	os.WriteFile(filepath.Join(sub, "imagen"), raw, 0600)
	os.WriteFile(filepath.Join(dir, "dañado.dcm"), nil, 0600)
	link := filepath.Join(sub, "loop")
	linked := os.Symlink(dir, link) == nil
	if linked {
		t.Cleanup(func() {
			if err := os.Remove(link); err != nil {
				t.Error(err)
			}
		})
	}
	got, _, _ := scan(t.Context(), []string{dir}, false)
	if len(got) != 0 {
		t.Fatal("unexpected recursion")
	}
	got, p, e := scan(t.Context(), []string{dir}, true)
	if e != nil || len(got) != 1 || p.Skipped == 0 {
		t.Fatal(got, p, e)
	}
	if linked && p.Visited != 2 {
		t.Fatal("symlink traversal")
	}
	os.Remove(got[0].Key())
	if _, e := got[0].Decode(t.Context()); e == nil {
		t.Fatal("lost source accepted")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, e := scan(ctx, []string{dir}, true); e != context.Canceled {
		t.Fatal(e)
	}
	index, _ := os.ReadFile("../../../testdata/dicom/DICOMDIR")
	index = bytes.ReplaceAll(index, []byte("NATIVE8 "), []byte("..\\EVIL "))
	os.WriteFile(filepath.Join(base, "EVIL"), raw, 0600)
	os.WriteFile(filepath.Join(dir, "DICOMDIR"), index, 0600)
	got, _, _ = scan(t.Context(), []string{filepath.Join(dir, "DICOMDIR")}, true)
	if len(got) != 0 {
		t.Fatal("escaped reference")
	}
}
func TestSortAndGrouping(t *testing.T) {
	a, b := Item{}, Item{}
	a.PatientID = "ID"
	b.PatientID = "ID"
	a.Study = "1"
	b.Study = "2"
	if a.PatientKey() == b.PatientKey() {
		t.Fatal("unknown issuer merged")
	}
	b.Study = a.Study
	b.PatientID = "OTRO"
	if a.PatientKey() == b.PatientKey() {
		t.Fatal("different patients sharing study UID merged")
	}
	b.PatientID = a.PatientID
	a.Issuer = "H"
	b.Issuer = "H"
	b.Study = "1"
	a.Instance = 2
	b.Instance = 1
	v := []Item{a, b}
	Sort(v)
	if v[0].Instance != 1 {
		t.Fatal(v)
	}
}
func BenchmarkDirectoryScan(b *testing.B) {
	for _, n := range []int{0, 100, 1000} {
		b.Run(fmt.Sprint(n), func(b *testing.B) {
			dir := b.TempDir()
			raw, err := os.ReadFile("../../../testdata/dicom/NATIVE8")
			if err != nil {
				b.Fatal(err)
			}
			for j := 0; j < n; j++ {
				// Preserve element lengths and give each study, series and SOP (including
				// file meta) a distinct UID without leading zeroes in a numeric component.
				data := bytes.ReplaceAll(raw, []byte(".543.901."), []byte(fmt.Sprintf(".%d.", 1000000+j)))
				if e := os.WriteFile(filepath.Join(dir, fmt.Sprint(j)), data, 0600); e != nil {
					b.Fatal(e)
				}
			}
			items, p, err := scan(b.Context(), []string{dir}, true)
			if err != nil || p.Skipped != 0 || len(items) != n {
				b.Fatalf("invalid benchmark catalog: %d instances, %d skipped, %v", len(items), p.Skipped, err)
			}
			studies, series, instances := map[string]bool{}, map[string]bool{}, map[string]bool{}
			for _, item := range items {
				if studies[item.Study] || series[item.Series] || instances[item.UID] {
					b.Fatal("repeated UID in benchmark catalog")
				}
				studies[item.Study], series[item.Series], instances[item.UID] = true, true, true
			}
			for b.Loop() {
				got, _, e := scan(b.Context(), []string{dir}, true)
				if e != nil || len(got) != n {
					b.Fatal(len(got), e)
				}
			}
		})
	}
}
