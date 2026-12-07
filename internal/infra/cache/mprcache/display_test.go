package mprcache

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/dicomfile"
)

// REQ-047/048/052: derived files preserve all manufacturer alternatives, and
// volume statistics do not change when a different orthogonal slice is selected.
func TestDerivedDisplayAlternatives(t *testing.T) {
	sources := phantom(mpr.Axial, false, false)
	for n := range sources {
		img, err := sources[n].Decode(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		img.Function = "LINEAR_EXACT"
		img.Windows = []imaging.WindowPreset{{Name: "Primero", Window: imaging.Window{Center: 10, Width: 100}, Function: "LINEAR_EXACT"}, {Name: "Segundo", Window: imaging.Window{Center: 50, Width: 200}, Function: "LINEAR_EXACT"}}
		img.Window = img.Windows[0].Window
		img.Default = img.Window
		img.VOIs = []imaging.VOIPreset{{Name: "A", LUT: &imaging.LUT{First: -100, Bits: 8, Values: []uint16{0, 100, 255}}}, {Name: "B", LUT: &imaging.LUT{First: -100, Bits: 8, Values: []uint16{255, 120, 0}}}}
		img.VOI = img.VOIs[0].LUT
		// Cosmetic labels may vary without changing an intensity transform.
		img.Windows[0].Name = fmt.Sprintf("Primero %d", n)
		img.VOIs[0].Name = fmt.Sprintf("A%d", n)
		sources[n].Info.Format = img.Format
		sources[n].Decode = func(ctx context.Context) (*imaging.Image, error) { return img, ctx.Err() }
	}
	v, err := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
	if err != nil {
		t.Fatal(err)
	}
	s1, err := v.Statistics(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	info, img, err := v.Slice(t.Context(), mpr.Coronal, 1)
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "derived.dcm")
	if err := WriteDerived(t.Context(), file, info, img); err != nil {
		t.Fatal(err)
	}
	f, _ := os.Open(file)
	_, read, err := dicomfile.Decode(t.Context(), f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(img.Windows, read.Windows) || !reflect.DeepEqual(img.VOIs, read.VOIs) {
		t.Fatal("derived alternatives changed", read.Windows, read.VOIs)
	}
	s2, err := v.Statistics(t.Context())
	if err != nil || s1 != s2 {
		t.Fatal("volume contrast depends on slice")
	}
}
