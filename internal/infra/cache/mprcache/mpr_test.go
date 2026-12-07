package mprcache

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	g "github.com/godicom-dev/godicom"
	tags "github.com/godicom-dev/godicom/tag"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/dicomfile"
)

// The oracle is a 4x3x5 phantom in LPS, sample=-100+x+10*y+100*z.
func phantom(plane mpr.Plane, flipCol, flipRow bool) []mpr.Source {
	dims := [3]int{4, 3, 5}
	sp := [3]float64{.5, .75, 2}
	origin := [3]float64{10, 20, 30}
	c, r, z, rs := plane.Axes()
	cs := 1
	if flipCol {
		cs = -1
	}
	if flipRow {
		rs = -rs
	}
	var col, row [3]float64
	col[c] = float64(cs)
	row[r] = float64(rs)
	var sources []mpr.Source
	for n := 0; n < dims[z]; n++ {
		f := imaging.Format{Width: dims[c], Height: dims[r], Allocated: 16, Stored: 16, High: 15, Signed: true, Slope: 2, Intercept: -10, Window: imaging.Window{Width: 400, Center: 40}, ColSpacing: sp[c], RowSpacing: sp[r], Unit: "mm (calibrados)"}
		data := make([]byte, f.Width*f.Height*2)
		for y := 0; y < f.Height; y++ {
			for x := 0; x < f.Width; x++ {
				var xyz [3]int
				xyz[c] = x
				if cs < 0 {
					xyz[c] = dims[c] - 1 - x
				}
				xyz[r] = y
				if rs < 0 {
					xyz[r] = dims[r] - 1 - y
				}
				xyz[z] = n
				sample := -100 + xyz[0] + 10*xyz[1] + 100*xyz[2]
				binary.LittleEndian.PutUint16(data[2*(y*f.Width+x):], uint16(int16(sample)))
			}
		}
		pos := origin
		pos[z] += float64(n) * sp[z]
		if cs < 0 {
			pos[c] += float64(dims[c]-1) * sp[c]
		}
		if rs < 0 {
			pos[r] += float64(dims[r]-1) * sp[r]
		}
		info := dicom.Info{Format: f, Frames: 1, Patient: "SINTETICO", PatientID: "PHANTOM", Study: "2.25.10", Series: "2.25.20", UID: fmt.Sprintf("2.25.%d", 100+n), FrameOfReference: "2.25.30", Class: "1.2.840.10008.5.1.4.1.1.2", Modality: "CT", RescaleType: "HU", ImageOrientation: vector(col) + "\\" + vector(row), ImagePosition: vector(pos), PixelSpacing: ds(sp[r]) + "\\" + ds(sp[c]), Description: "FANTOMA"}
		img := &imaging.Image{Format: f, Default: f.Window, Data: data}
		sources = append(sources, mpr.Source{Info: info, Version: fmt.Sprintf("source-%d-%d-%t-%t", plane, n, flipCol, flipRow), Decode: func(ctx context.Context) (*imaging.Image, error) {
			if e := ctx.Err(); e != nil {
				return nil, e
			}
			return img, nil
		}})
	}
	slices.Reverse(sources)
	return sources
}

// REQ-042/013: every source plane and axis sign reconstructs the same oracle.
func TestOrthogonalResampling(t *testing.T) {
	for source := mpr.Axial; source <= mpr.Sagittal; source++ {
		for _, fc := range []bool{false, true} {
			for _, fr := range []bool{false, true} {
				t.Run(fmt.Sprintf("%s/%t/%t", source, fc, fr), func(t *testing.T) {
					v, e := buildVolume(t.Context(), phantom(source, fc, fr), mpr.DefaultMaxBytes, nil)
					if e != nil {
						t.Fatal(e)
					}
					if v.Geometry.Dimensions != [3]int{4, 3, 5} || v.Geometry.Spacing != [3]float64{.5, .75, 2} || v.Geometry.Origin != [3]float64{10, 20, 30} || v.Geometry.SourcePlane != source {
						t.Fatal("wrong canonical geometry", v.Geometry)
					}
					for p := mpr.Axial; p <= mpr.Sagittal; p++ {
						c, r, z, sign := p.Axes()
						for index := 0; index < v.Geometry.Dimensions[z]; index++ {
							info, img, e := v.Slice(t.Context(), p, index)
							if e != nil {
								t.Fatal(e)
							}
							if img.Width != v.Geometry.Dimensions[c] || img.Height != v.Geometry.Dimensions[r] || img.ColSpacing != v.Geometry.Spacing[c] || img.RowSpacing != v.Geometry.Spacing[r] || info.FrameOfReference != "2.25.30" || info.ImageType != "DERIVED\\SECONDARY\\MPR" {
								t.Fatal("derived geometry", p, info)
							}
							table := img.Table(imaging.Window{Width: 500, Center: 10}, true, true)
							for y := 0; y < img.Height; y++ {
								for x := 0; x < img.Width; x++ {
									var xyz [3]int
									xyz[c] = x
									xyz[r] = y
									if sign < 0 {
										xyz[r] = img.Height - 1 - y
									}
									xyz[z] = index
									sample := -100 + xyz[0] + 10*xyz[1] + 100*xyz[2]
									value, ok := img.ValueAt(x, y)
									if !ok || value != float64(sample*2-10) {
										t.Fatal("wrong voxel", p, index, x, y, value, xyz)
									}
									want := byte(math.Floor(255*(1-imaging.Contrast(float64(sample*2-10), imaging.Window{Width: 500, Center: 10}, "LINEAR")) + .5))
									if got := img.Gray(x, y, table); got != want {
										t.Fatal("window/inversion changed resampled intensity", got, want)
									}
								}
							}
						}
					}
					point := [3]int{2, 1, 3}
					for p := mpr.Axial; p <= mpr.Sagittal; p++ {
						x, y := v.Geometry.Crosshair(p, point)
						if got := v.Geometry.Pick(p, x, y, point); got != point {
							t.Fatal("crosshair mapping", p, got)
						}
					}
				})
			}
		}
	}
}

// REQ-042/023: measure the canonical copy and each output plane separately.
func BenchmarkVolume(b *testing.B) {
	const side, depth = 512, 64
	template := phantom(mpr.Axial, false, false)[0]
	info := template.Info
	info.Format.Width, info.Format.Height = side, side
	pixels := &imaging.Image{Format: info.Format, Default: info.Format.Window, Data: make([]byte, side*side*2)}
	for i := range pixels.Data {
		pixels.Data[i] = byte(i)
	}
	sources := make([]mpr.Source, depth)
	for n := range sources {
		info.UID = fmt.Sprintf("2.25.%d", 100+n)
		info.ImagePosition = vector([3]float64{10, 20, 30 + 2*float64(n)})
		sources[n] = mpr.Source{Info: info, Decode: func(ctx context.Context) (*imaging.Image, error) {
			return pixels, ctx.Err()
		}}
	}
	b.Run("build", func(b *testing.B) {
		b.SetBytes(int64(len(pixels.Data) * depth))
		ctx := b.Context()
		for b.Loop() {
			if _, err := buildVolume(ctx, sources, mpr.DefaultMaxBytes, nil); err != nil {
				b.Fatal(err)
			}
		}
	})
	volume, err := buildVolume(b.Context(), sources, mpr.DefaultMaxBytes, nil)
	if err != nil {
		b.Fatal(err)
	}
	for plane := mpr.Axial; plane <= mpr.Sagittal; plane++ {
		b.Run(plane.String(), func(b *testing.B) {
			col, row, axis, _ := plane.Axes()
			size := volume.Geometry.Dimensions
			b.SetBytes(int64(size[col] * size[row] * 2))
			ctx := b.Context()
			for b.Loop() {
				if _, _, err := volume.Slice(ctx, plane, size[axis]/2); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}

// REQ-042/MPR-008. Position rounding must not accumulate across an otherwise
// uniform stack, and both the local intervals and full grid must be regular.
func TestGeometrySliceSpacing(t *testing.T) {
	base := phantom(mpr.Axial, false, false)[0].Info
	for _, tc := range []struct {
		name      string
		positions []float64
		wantError string
	}{
		{name: "rounded", positions: []float64{0, .626, 1.251, 1.876, 2.502}},
		{name: "missing-slice", positions: []float64{0, 1, 3, 4, 5}, wantError: "espaciado de cortes irregular"},
		{name: "duplicate-position", positions: []float64{0, 1, 1, 3, 4}, wantError: "cortes duplicados"},
		{name: "local-irregularity", positions: []float64{0, .994, 2.006, 3, 4}, wantError: "espaciado de cortes irregular"},
		{name: "accumulated-drift", positions: []float64{0, 1.009, 2.018, 3.009, 4}, wantError: "espaciado de cortes irregular"},
		{name: "tolerance-boundary", positions: []float64{0, 1.01, 2, 3, 4}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			infos := make([]dicom.Info, len(tc.positions))
			for i, position := range tc.positions {
				info := base
				info.UID = fmt.Sprintf("2.25.%d", 200+i)
				info.ImagePosition = vector([3]float64{10, 20, position + 30})
				infos[len(infos)-1-i] = info // file order is unrelated to position
			}
			g, err := mpr.Validate(infos, mpr.DefaultMaxBytes)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("got %v, want %q", err, tc.wantError)
				}
				return
			}
			want := tc.positions[len(tc.positions)-1] / float64(len(tc.positions)-1)
			if err != nil || math.Abs(g.Spacing[2]-want) > 1e-9 || g.Origin[2] != 30 {
				t.Fatalf("spacing %.9g, origin %v, error %v; want spacing %.9g and origin Z=30", g.Spacing[2], g.Origin, err, want)
			}
		})
	}
}

func TestGeometryRejections(t *testing.T) {
	base := phantom(mpr.Axial, false, false)
	for _, tc := range []struct {
		name   string
		change func([]mpr.Source)
	}{
		{"missing-position", func(s []mpr.Source) { s[0].Info.ImagePosition = "" }},
		{"missing-frame", func(s []mpr.Source) { s[0].Info.FrameOfReference = "" }},
		{"missing-spacing", func(s []mpr.Source) { s[0].Info.PixelSpacing = "" }},
		{"duplicate", func(s []mpr.Source) { s[0].Info.UID = s[1].Info.UID }},
		{"irregular", func(s []mpr.Source) { s[2].Info.ImagePosition = "10\\20\\34.5" }},
		{"tilt", func(s []mpr.Source) { s[0].Info.GantryTilt = "4" }},
		{"lateral-drift", func(s []mpr.Source) { s[0].Info.ImagePosition = "10.2\\20\\38" }},
		{"oblique", func(s []mpr.Source) {
			for i := range s {
				s[i].Info.ImageOrientation = "0.70710678\\0.70710678\\0\\-0.70710678\\0.70710678\\0"
			}
		}},
		{"heterogeneous", func(s []mpr.Source) { s[0].Info.Format.Intercept = 7 }},
		{"mixed-modality", func(s []mpr.Source) { s[0].Info.Modality = "MR" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := slices.Clone(base)
			tc.change(s)
			if _, e := buildVolume(t.Context(), s, mpr.DefaultMaxBytes, nil); e == nil {
				t.Fatal("accepted invalid stack")
			}
		})
	}
	if _, e := buildVolume(t.Context(), base, 1, nil); e == nil {
		t.Fatal("ignored memory limit")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := buildVolume(ctx, base, mpr.DefaultMaxBytes, nil); !errors.Is(e, context.Canceled) {
		t.Fatal("ignored cancellation", e)
	}
}

// REQ-042/MPR-010. Series laterality is preserved only when all source
// slices agree. Confirm the value survives writing and reading a derivative.
func TestDerivedSeriesLaterality(t *testing.T) {
	sources := phantom(mpr.Axial, false, false)
	for i := range sources {
		sources[i].Info.Laterality = "R"
	}
	for _, want := range []string{"R", ""} {
		if want == "" {
			sources[1].Info.Laterality = "L"
		}
		volume, err := buildVolume(t.Context(), sources, mpr.DefaultMaxBytes, nil)
		if err != nil {
			t.Fatal(err)
		}
		info, pixels, err := volume.Slice(t.Context(), mpr.Coronal, 0)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(t.TempDir(), "derived.dcm")
		if err := WriteDerived(t.Context(), path, info, pixels); err != nil {
			t.Fatal(err)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		got, _, err := dicomfile.Decode(t.Context(), f)
		f.Close()
		if err != nil || got.Laterality != want {
			t.Fatalf("laterality %q, want %q, error %v", got.Laterality, want, err)
		}
		f, err = os.Open(path)
		if err != nil {
			t.Fatal(err)
		}
		dataset, err := g.ReadContext(t.Context(), f, nil)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		if !dataset.Has(tags.Laterality) || !dataset.Has(tags.PatientOrientation) {
			t.Fatal("missing conditional Secondary Capture attributes")
		}
	}
}

func TestDerivedCache(t *testing.T) {
	sources := phantom(mpr.Axial, false, false)
	reads := 0
	for i := range sources {
		decode := sources[i].Decode
		sources[i].Decode = func(ctx context.Context) (*imaging.Image, error) { reads++; return decode(ctx) }
	}
	root := t.TempDir()
	v, hit, e := LoadOrBuild(t.Context(), root, sources, mpr.DefaultMaxBytes, nil)
	if e != nil || hit {
		t.Fatal("initial cache build", hit, e)
	}
	key, _ := Key(sources)
	files, e := filepath.Glob(filepath.Join(root, key, "plane-*", "*.dcm"))
	if e != nil || len(files) != 7 {
		t.Fatal("missing two derived series", files, e)
	}
	for _, path := range files {
		f, e := os.Open(path)
		if e != nil {
			t.Fatal(e)
		}
		info, img, e := dicomfile.Decode(t.Context(), f)
		f.Close()
		if e != nil {
			t.Fatal("derived DICOM readback", e)
		}
		if info.FrameOfReference != v.Base.FrameOfReference || info.Series == v.Base.Series || info.UID == v.Base.UID || info.Description != "FANTOMA [MPR]" || info.ImageType != "DERIVED\\SECONDARY\\MPR" {
			t.Fatal("wrong derived identity", info)
		}
		p := mpr.Coronal
		if strings.Contains(path, "plane-2") {
			p = mpr.Sagittal
		}
		_, expected, e := v.Slice(t.Context(), p, info.Instance-1)
		if e != nil || !reflect.DeepEqual(img.Data, expected.Data) || img.Slope != 2 || img.Intercept != -10 || info.ImagePosition == "" || info.ImageOrientation == "" {
			t.Fatal("cached pixels/geometry changed", e)
		}
	}
	prior := reads
	cached, hit, e := LoadOrBuild(t.Context(), root, sources, mpr.DefaultMaxBytes, nil)
	if e != nil || !hit || reads != prior || cached.SeriesUID != v.SeriesUID || !slices.Equal(cached.Data, v.Data) {
		t.Fatal("cache was not reused", hit, e, reads, prior)
	}
	file := filepath.Join(root, key, "volume.bin")
	raw, _ := os.ReadFile(file)
	raw[0] ^= 0xff
	os.WriteFile(file, raw, 0600)
	rebuilt, hit, e := LoadOrBuild(t.Context(), root, sources, mpr.DefaultMaxBytes, nil)
	if e != nil || hit || reads != prior+len(sources) || !slices.Equal(rebuilt.Data, v.Data) {
		t.Fatal("corrupt cache survived", hit, e)
	}
	manifestPath := filepath.Join(root, key, "manifest.json")
	raw, e = os.ReadFile(manifestPath)
	if e != nil {
		t.Fatal(e)
	}
	// A valid JSON edit must not silently alter presentation on cache reuse.
	raw = append(raw, '\n')
	if e = os.WriteFile(manifestPath, raw, 0600); e != nil {
		t.Fatal(e)
	}
	_, hit, e = LoadOrBuild(t.Context(), root, sources, mpr.DefaultMaxBytes, nil)
	if e != nil || hit || reads != prior+2*len(sources) {
		t.Fatal("modified cache metadata survived", hit, e)
	}
	sources[0].Version += "-new"
	other, _ := Key(sources)
	if key == other {
		t.Fatal("source version did not invalidate cache")
	}
	ctx, cancel := context.WithCancel(t.Context())
	dir := t.TempDir()
	_, _, e = LoadOrBuild(ctx, dir, sources, mpr.DefaultMaxBytes, func(n, total int, action string) {
		if strings.HasPrefix(action, "Reconstruyendo") {
			cancel()
		}
	})
	if !errors.Is(e, context.Canceled) {
		t.Fatal("cache build did not cancel", e)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatal("partial cache published", entries)
	}
}
