package viewport

import (
	"context"
	"image"
	"math"

	"dicomviewer/internal/domain/imaging"
)

// RenderColor uses the same sampling geometry with an allocated-word RGBA table.
// Outside-image pixels remain transparent over the viewport's black background.
func RenderColor(ctx context.Context, img *imaging.Image, m Mapping, table []byte, w, h int, scale float64) (*image.RGBA, error) {
	if w < 1 || h < 1 || w > (32<<20)/h || scale <= 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, ErrSurface
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	out := image.NewRGBA(image.Rect(0, 0, w, h))
	err := sampleRows(ctx, img, m, w, h, scale, func(start, base, step int, strip []int) {
		row := out.Pix[4*start : 4*(start+len(strip))]
		for j, col := range strip {
			if col >= 0 {
				raw := int(img.Word(base + col*step))
				copy(row[4*j:4*j+4], table[4*raw:4*raw+4])
			}
		}
	})
	return out, err
}

// RenderDisplay keeps the default grayscale surface at one byte per pixel.
func RenderDisplay(ctx context.Context, engine *imaging.Engine, img *imaging.Image, m Mapping, t imaging.Transform, palette *imaging.Palette, reverse bool, w, h int, scale float64) (image.Image, error) {
	if palette == nil && !reverse {
		table, err := engine.Table(ctx, img, t)
		if err != nil {
			return nil, err
		}
		return Render(ctx, img, m, table, w, h, scale)
	}
	table, err := engine.ColorTable(ctx, img, t, palette, reverse)
	if err != nil {
		return nil, err
	}
	return RenderColor(ctx, img, m, table, w, h, scale)
}
