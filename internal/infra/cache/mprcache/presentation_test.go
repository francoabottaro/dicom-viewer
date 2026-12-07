package mprcache

import (
	"context"
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/dicomfile"
)

func TestRotatedInput(t *testing.T) {
	for source := mpr.Axial; source <= mpr.Sagittal; source++ {
		sources := phantom(source, false, false)
		expected, e := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
		if e != nil {
			t.Fatal(e)
		}
		for i := range sources {
			s := &sources[i]
			old, e := s.Decode(t.Context())
			if e != nil {
				t.Fatal(e)
			}
			f := old.Format
			f.Width, f.Height = old.Height, old.Width
			f.ColSpacing, f.RowSpacing = old.RowSpacing, old.ColSpacing
			img := &imaging.Image{Format: f, Default: old.Default, Data: make([]byte, len(old.Data))}
			for y := 0; y < f.Height; y++ {
				for x := 0; x < f.Width; x++ {
					src := ((old.Height-1-x)*old.Width + y) * 2
					dst := (y*f.Width + x) * 2
					copy(img.Data[dst:dst+2], old.Data[src:src+2])
				}
			}
			v, _ := mpr.ParseCoordinates(s.Info.ImageOrientation, 6)
			pos, _ := mpr.ParseCoordinates(s.Info.ImagePosition, 3)
			var col, row, position [3]float64
			for axis := 0; axis < 3; axis++ {
				col[axis] = -v[axis+3]
				row[axis] = v[axis]
				position[axis] = pos[axis] + v[axis+3]*float64(old.Height-1)*old.RowSpacing
			}
			s.Info.Format = f
			s.Info.PixelSpacing = ds(f.RowSpacing) + "\\" + ds(f.ColSpacing)
			s.Info.ImageOrientation = vector(col) + "\\" + vector(row)
			s.Info.ImagePosition = vector(position)
			s.Version += "-rotated"
			s.Decode = func(ctx context.Context) (*imaging.Image, error) { return img, ctx.Err() }
		}
		actual, e := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
		if e != nil || !slices.Equal(actual.Data, expected.Data) || actual.Geometry.Origin != expected.Geometry.Origin {
			t.Fatal("in-plane rotation changed physical voxels", source, e)
		}
	}
}

func TestDerivedLUTsAndUnsignedPixels(t *testing.T) {
	for _, unsigned := range []bool{false, true} {
		sources := phantom(mpr.Axial, false, false)
		for i := range sources {
			img, _ := sources[i].Decode(t.Context())
			clone := *img
			clone.Data = slices.Clone(img.Data)
			if unsigned {
				clone.Allocated, clone.Stored, clone.High, clone.Signed = 8, 8, 7, false
				clone.Data = make([]byte, len(img.Data)/2)
				for j := range clone.Data {
					clone.Data[j] = byte(binary.LittleEndian.Uint16(img.Data[j*2:]))
				}
			}
			clone.Modality = &imaging.LUT{First: -100, Bits: 16, Values: make([]uint16, 1024)}
			for j := range clone.Modality.Values {
				clone.Modality.Values[j] = uint16((j * j) / 50)
			}
			clone.VOI = &imaging.LUT{First: 0, Bits: 8, Values: make([]uint16, 512)}
			for j := range clone.VOI.Values {
				clone.VOI.Values[j] = uint16(j % 256)
			}
			clone.Presentation = &imaging.LUT{First: 0, Bits: 8, Values: make([]uint16, 256)}
			for j := range clone.Presentation.Values {
				clone.Presentation.Values[j] = uint16(255 - j)
			}
			sources[i].Info.Format = clone.Format
			sources[i].Info.ModalityUnits = "HU"
			sources[i].Decode = func(ctx context.Context) (*imaging.Image, error) { return &clone, ctx.Err() }
		}
		v, e := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
		if e != nil {
			t.Fatal(e)
		}
		info, img, e := v.Slice(t.Context(), mpr.Coronal, 1)
		if e != nil {
			t.Fatal(e)
		}
		file := filepath.Join(t.TempDir(), "derived.dcm")
		if e = WriteDerived(t.Context(), file, info, img); e != nil {
			t.Fatal(e)
		}
		f, e := os.Open(file)
		if e != nil {
			t.Fatal(e)
		}
		meta, read, e := dicomfile.Decode(t.Context(), f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		if meta.ModalityUnits != "HU" || read.Modality == nil || read.Modality.First != -100 || read.VOI == nil || read.Presentation == nil || !slices.Equal(read.Data, img.Data) {
			t.Fatal("lookup tables or unsigned pixels lost")
		}
		for _, manual := range []bool{true, false} {
			for _, inverse := range []bool{true, false} {
				a := img.Table(imaging.Window{Center: 50, Width: 600}, inverse, manual)
				b := read.Table(imaging.Window{Center: 50, Width: 600}, inverse, manual)
				if !slices.Equal(a, b) {
					t.Fatal("derived lookup/window mapping changed", unsigned, manual, inverse)
				}
			}
		}
	}
}

// REQ-042: nominal acquisition thickness and distance between centres differ.
func TestThicknessAndSliceSpacing(t *testing.T) {
	sources := phantom(mpr.Axial, false, false)
	for i := range sources {
		sources[i].Info.Thickness = "1.5"
	}
	v, err := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
	if err != nil {
		t.Fatal(err)
	}
	for plane := mpr.Axial; plane <= mpr.Sagittal; plane++ {
		info, _, err := v.Slice(t.Context(), plane, 0)
		_, _, axis, _ := plane.Axes()
		thickness := ds(v.Geometry.Spacing[axis])
		if plane == mpr.Axial {
			thickness = "1.5"
		}
		if err != nil || info.Thickness != thickness || info.SliceSpacing != ds(v.Geometry.Spacing[axis]) {
			t.Fatal("nominal thickness replaced physical spacing", plane, info.Thickness, info.SliceSpacing, err)
		}
	}
}

func TestSharedPresentation(t *testing.T) {
	v, e := buildVolume(t.Context(), phantom(mpr.Axial, false, false), mpr.DefaultMaxBytes, nil)
	if e != nil {
		t.Fatal(e)
	}
	s := mpr.NewState(v)
	s.Magnify(2)
	s.Move(v.Geometry, mpr.Coronal, 6, -9, 3)
	if s.Pan[0] != 2 || s.Pan[2] != 3 || s.Zoom != 2 {
		t.Fatal("pan not expressed in patient millimetres", s)
	}
	for p := mpr.Axial; p <= mpr.Sagittal; p++ {
		c, r, _, _ := p.Axes()
		view := s.View(v.Geometry, p, 3)
		m := view.Map(v.Geometry.Dimensions[c], v.Geometry.Dimensions[r], v.Geometry.Spacing[c], v.Geometry.Spacing[r], 400, 300)
		a, b := m.Forward(viewport.Point{}), m.Forward(viewport.Point{X: 1})
		if math.Abs(math.Hypot(b.X-a.X, b.Y-a.Y)/v.Geometry.Spacing[c]-3) > 1e-8 {
			t.Fatal("planes have different physical zoom")
		}
	}
}
