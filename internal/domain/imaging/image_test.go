package imaging

import (
	"context"
	"math"
	"testing"
)

func TestStoredAndWindow(t *testing.T) {
	f := Format{Allocated: 16, Stored: 12, High: 14, Signed: true, Slope: 2, Intercept: -1}
	for _, v := range []int{-2048, -511, -1, 0, 1, 2047} {
		if got := f.Sample(uint16(v&4095)<<3 | 7); got != v {
			t.Fatal(got, v)
		}
	}
	for _, v := range []struct {
		x, c, w, want float64
		fn            string
	}{{0, 1, 1, 0, ""}, {1, 1, 1, 1, ""}, {1, 1.5, 3, .5, "LINEAR"}, {-100, 0, 4, 0, "LINEAR_EXACT"}, {0, 0, 4, .5, "LINEAR_EXACT"}, {0, 0, 4, .5, "SIGMOID"}, {100, 0, 5, 1, ""}} {
		if math.Abs(Contrast(v.x, Window{v.c, v.w}, v.fn)-v.want) > 1e-9 {
			t.Fatal(v)
		}
	}
}
func TestPipeline(t *testing.T) {
	img := &Image{Format: Format{Width: 4, Height: 1, Allocated: 8, Stored: 8, High: 7, Slope: 1, Padding: true, PadMin: 0, PadMax: 1}, Data: []byte{0, 1, 2, 4}}
	if e := img.Auto(t.Context()); e != nil || img.Default != (Window{3.5, 3}) {
		t.Fatal(img.Default, e)
	}
	tab := img.Table(img.Default, false, false)
	if img.Gray(3, 0, tab) != 255 || tab[1] != 0 {
		t.Fatal(tab[:5])
	}
	img.Negative = true
	if img.Table(img.Default, false, false)[4] != 0 || img.Table(img.Default, true, false)[4] != 255 {
		t.Fatal("polarity")
	}
	img.Negative = false
	img.Modality = &LUT{First: 2, Bits: 8, Values: []uint16{0, 1, 2}}
	img.VOI = &LUT{Bits: 8, Values: []uint16{0, 32, 255}}
	img.Presentation = &LUT{Bits: 8, Values: []uint16{255, 0}}
	if img.Table(img.Default, false, false)[4] != 0 {
		t.Fatal("presentation LUT")
	}
	if img.Table(Window{1, 2}, true, true)[4] != 255 {
		t.Fatal("manual LUT override")
	}
	img.Padding = true
	img.PadMax = 255
	img.Auto(t.Context())
	if img.Default.Width != 1 {
		t.Fatal(img.Default)
	}
	img.Window = Window{1, 10}
	img.Auto(t.Context())
	if img.Default != img.Window {
		t.Fatal("metadata window")
	}
	img.Window = Window{}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if img.Auto(ctx) == nil {
		t.Fatal("cancel")
	}
}
func BenchmarkWindowLevel(b *testing.B) {
	img := &Image{Format: Format{Allocated: 16, Stored: 12, High: 11, Slope: 1}}
	for b.Loop() {
		img.Table(Window{2048, 4096}, false, false)
	}
}
