package viewport

import (
	"encoding/binary"
	"fmt"
	"image"
	"testing"

	"dicomviewer/internal/domain/imaging"
)

func benchmarkDisplay(size int) (*imaging.Image, *imaging.Palette, imaging.Transform) {
	i := &imaging.Image{Format: imaging.Format{Width: size, Height: size, Allocated: 16, Stored: 12, High: 11, Slope: 1}, Data: make([]byte, size*size*2)}
	for n := 0; n < size*size; n++ {
		binary.LittleEndian.PutUint16(i.Data[2*n:], uint16(n%4096))
	}
	p := &imaging.Palette{}
	for n := range p.Values {
		p.Values[n] = imaging.RGB{R: uint8(n), G: uint8(255 - n), B: uint8(n / 2)}
	}
	p.Prepare()
	return i, p, imaging.Transform{Window: imaging.Window{Center: 2048, Width: 4096}, Function: "LINEAR"}
}

func BenchmarkDisplayRender(b *testing.B) {
	for _, size := range []int{512, 1024, 2048, 4096} {
		i, p, tf := benchmarkDisplay(size)
		m := (View{}).Map(size, size, 1, 1, float64(size), float64(size))
		engine := imaging.NewEngine(2 << 20)
		for _, mode := range []string{"Gray", "RGBA", "GrayReuse"} {
			b.Run(fmt.Sprintf("%d/%s", size, mode), func(b *testing.B) {
				gray, _ := engine.Table(b.Context(), i, tf)
				rgba, _ := engine.ColorTable(b.Context(), i, tf, p, false)
				var scratch *image.Gray
				if mode == "GrayReuse" {
					scratch = image.NewGray(image.Rect(0, 0, size, size))
				}
				b.ReportAllocs()
				b.SetBytes(int64(size * size * 2))
				b.ResetTimer()
				for b.Loop() {
					var err error
					switch mode {
					case "Gray":
						_, err = Render(b.Context(), i, m, gray, size, size, 1)
					case "RGBA":
						_, err = RenderColor(b.Context(), i, m, rgba, size, size, 1)
					case "GrayReuse":
						err = RenderInto(b.Context(), i, m, gray, scratch, 1)
					}
					if err != nil {
						b.Fatal(err)
					}
				}
			})
		}
	}
}

// Compare packed3-byte RGB with direct4-byte RGBA. Fyne accepts RGBA directly;
// packed RGB needs an expansion before upload; this isolates table application.
func BenchmarkDisplayApply(b *testing.B) {
	for _, size := range []int{512, 1024, 2048, 4096} {
		i, p, tf := benchmarkDisplay(size)
		e := imaging.NewEngine(2 << 20)
		gray, _ := e.Table(b.Context(), i, tf)
		rgba, _ := e.ColorTable(b.Context(), i, tf, p, false)
		rgb := make([]byte, len(gray)*3)
		for raw := range gray {
			copy(rgb[3*raw:3*raw+3], rgba[4*raw:4*raw+3])
		}
		for _, stride := range []int{1, 3, 4} {
			b.Run(fmt.Sprintf("%d/%dbytes", size, stride), func(b *testing.B) {
				out := make([]byte, size*size*stride)
				b.ReportAllocs()
				b.ResetTimer()
				switch stride {
				case 1:
					for b.Loop() {
						for n := 0; n < size*size; n++ {
							raw := int(binary.LittleEndian.Uint16(i.Data[2*n:]))
							out[n] = gray[raw]
						}
					}
				case 3:
					for b.Loop() {
						for n := 0; n < size*size; n++ {
							raw := int(binary.LittleEndian.Uint16(i.Data[2*n:]))
							copy(out[3*n:3*n+3], rgb[3*raw:3*raw+3])
						}
					}
				case 4:
					for b.Loop() {
						for n := 0; n < size*size; n++ {
							raw := int(binary.LittleEndian.Uint16(i.Data[2*n:]))
							copy(out[4*n:4*n+4], rgba[4*raw:4*raw+4])
						}
					}
				}
			})
		}
	}
}
func BenchmarkDisplayWindowUpdate(b *testing.B) {
	i, _, tf := benchmarkDisplay(512)
	engine := imaging.NewEngine(2 << 20)
	n := 0
	b.ReportAllocs()
	for b.Loop() {
		tf.Window.Center = float64(n % 4096)
		n++
		if _, err := engine.Table(b.Context(), i, tf); err != nil {
			b.Fatal(err)
		}
	}
}
func BenchmarkDisplayMultipleViews(b *testing.B) {
	for _, views := range []int{1, 4} {
		b.Run(fmt.Sprint(views), func(b *testing.B) {
			i, _, tf := benchmarkDisplay(1024)
			e := imaging.NewEngine(2 << 20)
			table, _ := e.Table(b.Context(), i, tf)
			m := (View{}).Map(1024, 1024, 1, 1, 1024, 1024)
			b.ReportAllocs()
			b.ResetTimer()
			for b.Loop() {
				for range views {
					if _, err := Render(b.Context(), i, m, table, 1024, 1024, 1); err != nil {
						b.Fatal(err)
					}
				}
			}
		})
	}
}

func BenchmarkDisplaySeries(b *testing.B) {
	var frames []*imaging.Image
	for n := 0; n < 8; n++ {
		i, _, _ := benchmarkDisplay(512)
		i.Data[0] = byte(n)
		frames = append(frames, i)
	}
	e := imaging.NewEngine(2 << 20)
	tf := imaging.Transform{Window: imaging.Window{Center: 2048, Width: 4096}, Function: "LINEAR"}
	m := (View{}).Map(512, 512, 1, 1, 512, 512)
	n := 0
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		i := frames[n%len(frames)]
		n++
		table, err := e.Table(b.Context(), i, tf)
		if err != nil {
			b.Fatal(err)
		}
		if _, err := Render(b.Context(), i, m, table, 512, 512, 1); err != nil {
			b.Fatal(err)
		}
	}
}
