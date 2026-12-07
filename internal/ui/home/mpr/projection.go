package mprview

import (
	"context"
	"image"
	"image/color"
	"math"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
)

// PlaneTexture holds the displayed samples of a patient-space slice. A nil
// image hides that plane.
type PlaneTexture struct {
	Image *imaging.Image
	RGBA  []byte
}

type projectedPlane struct {
	PlaneTexture
	col, row, normal, sign int
	position               float64
	outline                color.RGBA
}

// ProjectOrthogonal renders three intersecting, opaque planes from a fixed
// isometric camera. Each pixel takes the nearest intersection in patient space.
func ProjectOrthogonal(ctx context.Context, geometry mpr.Geometry, crosshair [3]int, textures [3]PlaneTexture) (*image.RGBA, error) {
	const size = 384
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	result := image.NewRGBA(image.Rect(0, 0, size, size))
	var bounds [3]float64
	for axis, n := range geometry.Dimensions {
		bounds[axis] = float64(n) * geometry.Spacing[axis] / 2
	}
	// Camera, screen horizontal and screen vertical form an orthonormal basis.
	camera := [3]float64{1 / math.Sqrt(3), -1 / math.Sqrt(3), 1 / math.Sqrt(3)}
	horizontal := [3]float64{1 / math.Sqrt2, 1 / math.Sqrt2, 0}
	vertical := [3]float64{1 / math.Sqrt(6), -1 / math.Sqrt(6), -2 / math.Sqrt(6)}
	step := 2 * math.Hypot(math.Hypot(bounds[0], bounds[1]), bounds[2]) / (size - 24)
	outlines := [3]color.RGBA{{R: 92, G: 167, B: 255, A: 255}, {R: 255, G: 128, B: 110, A: 255}, {R: 105, G: 210, B: 153, A: 255}}
	var planes []projectedPlane
	for i, texture := range textures {
		if texture.Image == nil {
			continue
		}
		col, row, normal, sign := mpr.Plane(i).Axes()
		position := (float64(crosshair[normal])+.5)*geometry.Spacing[normal] - bounds[normal]
		planes = append(planes, projectedPlane{texture, col, row, normal, sign, position, outlines[i]})
	}
	for y := 0; y < size && len(planes) > 0; y++ {
		if y%8 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		v := (float64(y) + .5 - size/2) * step
		for x := 0; x < size; x++ {
			u := (float64(x) + .5 - size/2) * step
			origin := [3]float64{u*horizontal[0] + v*vertical[0], u*horizontal[1] + v*vertical[1], v * vertical[2]}
			depth := math.Inf(-1)
			var pixel color.RGBA
			for _, plane := range planes {
				d := (plane.position - origin[plane.normal]) / camera[plane.normal]
				if d <= depth {
					continue
				}
				c := origin[plane.col] + d*camera[plane.col]
				r := origin[plane.row] + d*camera[plane.row]
				colBound, rowBound := bounds[plane.col], bounds[plane.row]
				if math.Abs(c) >= colBound || math.Abs(r) >= rowBound {
					continue
				}
				depth = d
				if colBound-math.Abs(c) < step || rowBound-math.Abs(r) < step {
					pixel = plane.outline
					continue
				}
				col := min(plane.Image.Width-1, int((c+colBound)/geometry.Spacing[plane.col]))
				row := min(plane.Image.Height-1, int((float64(plane.sign)*r+rowBound)/geometry.Spacing[plane.row]))
				index := 4 * int(plane.Image.Word(row*plane.Image.Width+col))
				pixel = color.RGBA{R: plane.RGBA[index], G: plane.RGBA[index+1], B: plane.RGBA[index+2], A: 255}
			}
			if pixel.A != 0 {
				result.SetRGBA(x, y, pixel)
			}
		}
	}
	return result, nil
}
