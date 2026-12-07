package viewport

import (
	"context"
	"errors"
	"image"
	"math"

	"dicomviewer/internal/domain/imaging"
)

var ErrSurface = errors.New("El tamaño de la superficie de visualización excede los límites")

// Render samples the original image at physical screen pixel centres. A right-angle
// rotation maps each screen axis to exactly one source axis, even after a flip.
func Render(ctx context.Context, img *imaging.Image, m Mapping, table []byte, w, h int, scale float64) (*image.Gray, error) {
	if w < 1 || h < 1 || w > (32<<20)/h || scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, ErrSurface
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := image.NewGray(image.Rect(0, 0, w, h))
	return out, renderInto(ctx, img, m, table, out, scale, false)
}

// RenderInto reuses a caller-owned scratch surface. A published Fyne image must
// remain immutable; the caller may reuse it only after all consumers release it.
func RenderInto(ctx context.Context, img *imaging.Image, m Mapping, table []byte, out *image.Gray, scale float64) error {
	return renderInto(ctx, img, m, table, out, scale, true)
}
func renderInto(ctx context.Context, img *imaging.Image, m Mapping, table []byte, out *image.Gray, scale float64, reset bool) error {
	if out == nil {
		return ErrSurface
	}
	w, h := out.Rect.Dx(), out.Rect.Dy()
	if w < 1 || h < 1 || w > (32<<20)/h || out.Rect.Min != (image.Point{}) || out.Stride != w || len(out.Pix) < w*h || scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return ErrSurface
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if reset {
		clear(out.Pix)
	}
	err := sampleRows(ctx, img, m, w, h, scale, func(start, base, step int, strip []int) {
		row := out.Pix[start : start+len(strip)]
		for j, col := range strip {
			if col >= 0 {
				row[j] = table[img.Word(base+col*step)]
			}
		}
	})
	return err
}

// sampleRows shares geometric sampling between monochrome and RGB renderers.
// The callback runs per row/strip, never through an interface per pixel.
func sampleRows(ctx context.Context, img *imaging.Image, m Mapping, w, h int, scale float64, put func(start, base, step int, columns []int)) error {
	swapped := m.turns%2 != 0
	colLimit, rowLimit := img.Width, img.Height
	if swapped {
		colLimit, rowLimit = img.Height, img.Width
	}
	// The lookup uses fixed stack space even on an unusually wide screen.
	var columns [1024]int
	for left := 0; left < w; left += len(columns) {
		strip := columns[:min(w-left, len(columns))]
		for j := range strip {
			p := m.Inverse(Point{X: (float64(left+j) + .5) / scale})
			value := p.X
			if swapped {
				value = p.Y
			}
			index := int(math.Floor(value + .5))
			if index < 0 || index >= colLimit {
				index = -1
			}
			strip[j] = index
		}
		for y := range h {
			if y%16 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			p := m.Inverse(Point{Y: (float64(y) + .5) / scale})
			value := p.Y
			if swapped {
				value = p.X
			}
			index := int(math.Floor(value + .5))
			if index < 0 || index >= rowLimit {
				continue
			}
			base, step := index*img.Width, 1
			if swapped {
				base, step = index, img.Width
			}
			put(y*w+left, base, step, strip)
		}
	}
	return nil
}
