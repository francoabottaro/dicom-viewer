package imaging

import (
	"context"
	"encoding/binary"
	"math"
	"sync"
	"testing"
)

// REQ-047/054. Numeric anchors transcribed from PS3.3 C.11.2, not from the
// implementation under test. LINEAR and LINEAR_EXACT have different endpoints.
func TestStandardWindowFunctions(t *testing.T) {
	for _, test := range []struct {
		fn      string
		w       Window
		x, want float64
	}{
		{"LINEAR", Window{40, 400}, -160, 0}, {"LINEAR", Window{40, 400}, 39.5, .5}, {"LINEAR", Window{40, 400}, 239, 1},
		{"LINEAR_EXACT", Window{40, 400}, -160, 0}, {"LINEAR_EXACT", Window{40, 400}, 40, .5}, {"LINEAR_EXACT", Window{40, 400}, 240, 1},
		{"LINEAR", Window{7, 1}, 6.5, 0}, {"LINEAR", Window{7, 1}, math.Nextafter(6.5, 7), 1},
		{"SIGMOID", Window{0, 4}, 0, .5}, {"SIGMOID", Window{0, 4}, 1, .7310585786300049},
		{"SIGMOID", Window{0, 4}, -1, .2689414213699951}, {"SIGMOID", Window{0, 4}, 1e20, 1},
	} {
		if got := Contrast(test.x, test.w, test.fn); math.Abs(got-test.want) > 1e-12 {
			t.Fatalf("%+v got %.15g", test, got)
		}
	}
	for _, fn := range []string{"LINEAR", "LINEAR_EXACT", "SIGMOID", "LOG"} {
		for _, width := range []float64{0, -1, math.NaN(), math.Inf(1)} {
			if ValidWindow(Window{Width: width}, fn) {
				t.Fatal("invalid width accepted", fn, width)
			}
		}
	}
	if ValidWindow(Window{Width: .5}, "LINEAR") || !ValidWindow(Window{Width: .5}, "LINEAR_EXACT") {
		t.Fatal("linear width domains conflated")
	}
}

func TestHighBitUnsignedAndModality(t *testing.T) {
	i := &Image{Format: Format{Width: 3, Height: 1, Allocated: 16, Stored: 16, High: 15, Slope: -2, Intercept: 100}, Data: make([]byte, 6)}
	for n, v := range []uint16{0, 32768, 65535} {
		binary.LittleEndian.PutUint16(i.Data[2*n:], v)
	}
	for n, want := range []float64{100, -65436, -130970} {
		v, ok := i.ValueAt(n, 0)
		if !ok || v != want {
			t.Fatal("unsigned16 truncated", n, v, want)
		}
	}
	s, err := i.Statistics(t.Context())
	if err != nil || s.Full.Center != -65434.5 || s.Full.Width != 131071 {
		t.Fatal(s, err)
	}
	i.Stored = 12
	i.High = 14
	i.Signed = true
	i.Slope = 1
	i.Intercept = 0
	if i.Sample(0xfff8) != -1 || i.Sample(0x4000) != -2048 {
		t.Fatal("signed12 HighBit")
	}
}

func TestHistogramAndCachePipeline(t *testing.T) {
	i := &Image{Format: Format{Allocated: 16, Stored: 16, High: 15, Slope: 1, Padding: true, PadMin: 0, PadMax: 0}, Data: make([]byte, 2000)}
	for n := 0; n < 1000; n++ {
		v := uint16(100)
		if n == 999 {
			v = 65000
		}
		binary.LittleEndian.PutUint16(i.Data[2*n:], v)
	}
	s, err := i.Statistics(t.Context())
	if err != nil || s.Full.Width != 64901 || s.Auto.Width != 1 || s.Auto.Center != 100.5 {
		t.Fatal(s, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := i.Statistics(ctx); err == nil {
		t.Fatal("cached stats ignored cancel")
	}
	e := NewEngine(140000)
	transform := Transform{Window: Window{100, 200}, Function: "LINEAR"}
	table, err := e.Table(t.Context(), i, transform)
	if err != nil {
		t.Fatal(err)
	}
	second, _ := e.Table(t.Context(), i, transform)
	if &table[0] != &second[0] {
		t.Fatal("table rebuilt")
	}
	if table[0] != 0 {
		t.Fatal("padding was displayed")
	}
	transform.Invert = true
	inverted, _ := e.Table(t.Context(), i, transform)
	if inverted[100] != 255-table[100] || inverted[0] != 0 {
		t.Fatal("manual inversion or padding")
	}
	i.Slope = 2
	changed, _ := e.Table(t.Context(), i, transform)
	if changed[100] == inverted[100] {
		t.Fatal("stale rescale cache")
	}
	i.Modality = &LUT{Bits: 8, Values: []uint16{1, 20}}
	a, _ := e.Table(t.Context(), i, transform)
	i.Modality.Values[1] = 200
	b, _ := e.Table(t.Context(), i, transform)
	if a[1] == b[1] {
		t.Fatal("cache keyed by pointer, not LUT content")
	}
	if e.Used() > 140000 {
		t.Fatal("cache exceeded bytes")
	}
	if _, err := e.Table(ctx, i, transform); err == nil {
		t.Fatal("cancelled lookup succeeded")
	}
	var wg sync.WaitGroup
	for n := 0; n < 4; n++ {
		wg.Go(func() {
			for k := 0; k < 5; k++ {
				e.Table(t.Context(), i, transform)
			}
		})
	}
	wg.Wait()
	e.Clear()
	if e.Used() != 0 {
		t.Fatal("cache retained tables")
	}
}

func FuzzContrastFinite(f *testing.F) {
	f.Add(1.0, 40.0, 400.0, uint8(0))
	f.Fuzz(func(t *testing.T, x, c, w float64, n uint8) {
		fn := []string{"LINEAR", "LINEAR_EXACT", "SIGMOID"}[n%3]
		v := Contrast(x, Window{c, w}, fn)
		if math.IsNaN(v) || math.IsInf(v, 0) || v < 0 || v > 1 {
			t.Fatal(v)
		}
	})
}
