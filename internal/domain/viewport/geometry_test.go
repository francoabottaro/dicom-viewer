package viewport

import (
	"context"
	"encoding/binary"
	"math"
	"testing"

	"dicomviewer/internal/domain/imaging"
)

func TestMapping(t *testing.T) {
	for turns := 0; turns < 4; turns++ {
		for _, flip := range []bool{false, true} {
			v := View{Zoom: 2.3, PanX: 12, PanY: -8, Turns: turns, FlipX: flip, FlipY: !flip}
			m := v.Map(200, 100, .2, .6, 709, 420)
			p := Point{45.5, 62}
			q := m.Inverse(m.Forward(p))
			if math.Hypot(q.X-p.X, q.Y-p.Y) > 1e-7 {
				t.Fatal(p, q)
			}
		}
	}
}
func TestRaster(t *testing.T) {
	img := &imaging.Image{Format: imaging.Format{Width: 2, Height: 1, Allocated: 8, Stored: 8, High: 7, Slope: 1}, Data: []byte{0, 255}}
	m := (View{}).Map(2, 1, 1, 1, 2, 1)
	out, e := Render(t.Context(), img, m, img.Table(imaging.Window{Center: 128, Width: 256}, false, false), 2, 1, 1)
	if e != nil || out.Pix[0] != 0 || out.Pix[1] != 255 {
		t.Fatal(out, e)
	}
}
func rasterBench(b *testing.B, w, h int) {
	img := &imaging.Image{Format: imaging.Format{Width: 3000, Height: 3000, Allocated: 16, Stored: 12, High: 11, Slope: 1}, Data: make([]byte, 18000000)}
	table := img.Table(imaging.Window{Center: 2048, Width: 4096}, false, false)
	m := (View{Turns: 1}).Map(3000, 3000, 1, 1, float64(w), float64(h))
	for b.Loop() {
		if _, e := Render(b.Context(), img, m, table, w, h, 1); e != nil {
			b.Fatal(e)
		}
	}
}
func BenchmarkImageTransform(b *testing.B)    { rasterBench(b, 960, 640) }
func BenchmarkGenerateThumbnail(b *testing.B) { rasterBench(b, 48, 48) }
func TestOrientation(t *testing.T) {
	v := View{Turns: 1, FlipY: true}
	for _, s := range []string{"L\\P", "1\\0\\0\\0\\1\\0"} {
		x, y := v.EdgeLabels(s)
		if x != "P" || y != "L" {
			t.Fatal(x, y)
		}
	}
	if x, _ := (View{}).EdgeLabels("0\\0\\0\\0\\0\\0"); x != "" {
		t.Fatal("invalid direction")
	}
}

func BenchmarkInteractive1080p(b *testing.B) { rasterBench(b, 1920, 1080) }
func BenchmarkInteractive4K(b *testing.B)    { rasterBench(b, 3840, 2160) }

// Every displayed pixel must round to the same source centre as annotations,
// including letterboxing, the far side of a strip and physical HiDPI pixels.
func TestRenderedPixelsMatchMapping(t *testing.T) {
	img := &imaging.Image{Format: imaging.Format{Width: 17, Height: 11, Allocated: 16, Stored: 12, High: 11, Slope: 1}, Data: make([]byte, 17*11*2)}
	for j := range 17 * 11 {
		binary.LittleEndian.PutUint16(img.Data[2*j:], uint16(j*19))
	}
	table := img.Table(imaging.Window{Center: 1600, Width: 3200}, false, false)
	for _, size := range [][2]int{{69, 35}, {1081, 9}} {
		w, h := size[0], size[1]
		for turns := -3; turns <= 3; turns++ {
			for _, zoom := range []float64{.8, 1, 2.3} {
				v := View{Turns: turns, Zoom: zoom, PanX: 1.25, PanY: -2.5, FlipX: turns%2 != 0, FlipY: zoom != 1}
				const dpi = 1.5
				m := v.Map(img.Width, img.Height, .3, .7, float64(w)/dpi, float64(h)/dpi)
				got, e := Render(t.Context(), img, m, table, w, h, dpi)
				if e != nil {
					t.Fatal(e)
				}
				for y := range h {
					for x := range w {
						p := m.Inverse(Point{(float64(x) + .5) / dpi, (float64(y) + .5) / dpi})
						ix, iy := int(math.Floor(p.X+.5)), int(math.Floor(p.Y+.5))
						var want byte
						if ix >= 0 && ix < img.Width && iy >= 0 && iy < img.Height {
							want = img.Gray(ix, iy, table)
						}
						if got.Pix[got.PixOffset(x, y)] != want {
							t.Fatalf("turn=%d zoom=%g dst=(%d,%d) source=(%d,%d)", turns, zoom, x, y, ix, iy)
						}
					}
				}
			}
		}
	}
}

func TestInvalidRenderSurface(t *testing.T) {
	for _, v := range []struct {
		w, h  int
		scale float64
	}{{0, 1, 1}, {1, -1, 1}, {math.MaxInt, math.MaxInt, 1}, {1, 1, math.Inf(1)}, {1, 1, math.NaN()}} {
		if _, e := Render(t.Context(), nil, Mapping{}, nil, v.w, v.h, v.scale); e != ErrSurface {
			t.Fatal(v, e)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, e := Render(ctx, nil, Mapping{}, nil, 1, 1, 1); e != context.Canceled {
		t.Fatal(e)
	}
}
