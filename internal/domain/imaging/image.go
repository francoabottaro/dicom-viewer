// Package imaging implements the monochrome display pipeline independently of Fyne.
package imaging

import (
	"context"
	"encoding/binary"
	"math"
)

type Window struct{ Center, Width float64 }
type LUT struct {
	First  int
	Bits   int
	Values []uint16
}

func (l *LUT) value(x float64) float64 {
	i := int(math.Max(0, math.Min(float64(len(l.Values)-1), math.Floor(x)-float64(l.First))))
	return float64(l.Values[i])
}

type Format struct {
	Photometric, PresentationShape         string
	Windows                                []WindowPreset
	VOIs                                   []VOIPreset
	Width, Height, Allocated, Stored, High int
	Signed, Negative                       bool
	Slope, Intercept                       float64
	Window                                 Window
	Function                               string
	Padding                                bool
	PadMin, PadMax                         int
	Modality, VOI, Presentation            *LUT
	RowSpacing, ColSpacing                 float64
	Unit                                   string
}
type Image struct {
	Format
	Data       []byte
	Default    Window
	statistics *imageStatistics
}

// ValueAt returns the modality value, before windowing, inversion or presentation.
func (i *Image) ValueAt(x, y int) (float64, bool) {
	if x < 0 || y < 0 || x >= i.Width || y >= i.Height {
		return 0, false
	}
	return i.modality(i.Sample(i.word(y*i.Width + x))), true
}

func (i *Image) word(index int) uint16 {
	if i.Allocated == 8 {
		return uint16(i.Data[index])
	}
	return binary.LittleEndian.Uint16(i.Data[index*2:])
}

// Word returns the untouched allocated word for a validated sample index.
func (i *Image) Word(index int) uint16 { return i.word(index) }
func (f Format) Sample(raw uint16) int {
	v := int(raw>>uint(f.High+1-f.Stored)) & ((1 << f.Stored) - 1)
	if f.Signed && v&(1<<(f.Stored-1)) != 0 {
		v -= 1 << f.Stored
	}
	return v
}
func (f Format) modality(v int) float64 {
	if f.Modality != nil {
		return f.Modality.value(float64(v))
	}
	return float64(v)*f.Slope + f.Intercept
}
func (i *Image) Auto(ctx context.Context) error {
	i.Default = i.Window
	if i.Window.Width > 0 {
		return nil
	}
	stats, err := i.Statistics(ctx)
	i.Default = stats.Auto
	return err
}
func Contrast(x float64, w Window, fn string) float64 {
	if !ValidWindow(w, fn) || !finite(x) {
		return 0
	}
	return contrast(x, w, fn)
}
func contrast(x float64, w Window, fn string) float64 {
	switch fn {
	case "SIGMOID":
		return 1 / (1 + math.Exp(-4*(x-w.Center)/w.Width))
	case "LINEAR_EXACT":
		return max(0, min(1, (x-w.Center)/w.Width+.5))
	}
	if w.Width <= 1 {
		if x > w.Center-.5 {
			return 1
		}
		return 0
	}
	return max(0, min(1, (x-(w.Center-.5))/(w.Width-1)+.5))
}

// Table indexes the actual allocated word (including unused bits).
func (i *Image) Table(w Window, invert, manual bool) []byte {
	t := Transform{Window: w, Function: i.Function, Invert: invert}
	if manual {
		t.Function = "LINEAR"
	} else {
		t.VOI = i.VOI
	}
	values, err := i.BuildTable(context.Background(), t)
	if err != nil {
		return make([]byte, 1<<min(16, max(0, i.Allocated)))
	}
	return values
}

func (i *Image) Gray(x, y int, table []byte) byte { return table[i.word(y*i.Width+x)] }
