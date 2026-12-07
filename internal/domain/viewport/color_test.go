package viewport

import (
	"context"
	"image/color"
	"testing"

	"dicomviewer/internal/domain/imaging"
)

func TestColorPipelinePreservesPaddingAndSamples(t *testing.T) {
	i := &imaging.Image{Format: imaging.Format{Width: 3, Height: 1, Allocated: 8, Stored: 8, High: 7, Slope: 1, Padding: true, PadMin: 1, PadMax: 1}, Data: []byte{0, 1, 255}}
	p := &imaging.Palette{}
	for n := range p.Values {
		p.Values[n] = imaging.RGB{R: uint8(n), G: uint8(255 - n), B: 20}
	}
	p.Prepare()
	e := imaging.NewEngine(65536)
	m := (View{Original: true}).Map(3, 1, 1, 1, 5, 1)
	tf := imaging.Transform{Window: imaging.Window{Center: 128, Width: 256}}
	out, err := RenderDisplay(t.Context(), e, i, m, tf, p, false, 5, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	// Outside, sample0 (not padding), padding1, sample255, outside.
	want := []color.NRGBA{{}, {G: 255, B: 20, A: 255}, {A: 255}, {R: 255, B: 20, A: 255}, {}}
	for x, c := range want {
		if got := color.NRGBAModel.Convert(out.At(x, 0)).(color.NRGBA); got != c {
			t.Fatal(x, got, c)
		}
	}
	if i.Data[0] != 0 || i.Data[1] != 1 || i.Data[2] != 255 {
		t.Fatal("source samples changed")
	}
	tf.Invert = true
	a, _ := e.ColorTable(t.Context(), i, tf, p, false)
	tf.Invert = false
	b, _ := e.ColorTable(t.Context(), i, tf, p, true)
	for n := range a {
		if a[n] != b[n] {
			t.Fatal("index inverse confused with RGB complement")
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := RenderDisplay(ctx, e, i, m, tf, p, false, 5, 1, 1); err == nil {
		t.Fatal("cancelled color render")
	}
}

func TestScratchSurfaceReuse(t *testing.T) {
	i := &imaging.Image{Format: imaging.Format{Width: 2, Height: 1, Allocated: 8, Stored: 8, High: 7, Slope: 1}, Data: []byte{255, 255}}
	table := i.Table(imaging.Window{Center: 128, Width: 256}, false, false)
	m := (View{Original: true}).Map(2, 1, 1, 1, 4, 1)
	out, err := Render(t.Context(), i, m, table, 4, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := RenderInto(t.Context(), i, (View{Original: true, PanX: 100}).Map(2, 1, 1, 1, 4, 1), table, out, 1); err != nil {
		t.Fatal(err)
	}
	for _, v := range out.Pix {
		if v != 0 {
			t.Fatal("old pixels survived scratch reuse")
		}
	}
}
