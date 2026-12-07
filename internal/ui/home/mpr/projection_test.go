package mprview

import (
	"image/color"
	"math"
	"testing"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
)

func TestOrthogonalProjectionUsesPhysicalSpacingAndCoronalRowDirection(t *testing.T) {
	geometry := mpr.Geometry{Dimensions: [3]int{4, 4, 4}, Spacing: [3]float64{2, 1, 1}}
	coronal := &imaging.Image{
		Format: imaging.Format{Width: 4, Height: 4, Allocated: 8},
		Data:   []byte{1, 1, 1, 1, 2, 2, 2, 2, 3, 3, 3, 3, 4, 4, 4, 4},
	}
	var textures [3]PlaneTexture
	textures[mpr.Coronal] = PlaneTexture{Image: coronal, RGBA: make([]byte, 256*4)}
	for i := 1; i <= 4; i++ {
		textures[mpr.Coronal].RGBA[4*i] = byte(i * 30)
	}
	surface, err := ProjectOrthogonal(t.Context(), geometry, [3]int{1, 1, 1}, textures)
	if err != nil {
		t.Fatal(err)
	}
	// Project the centres of the first and last rows at patient X=-3, Y=-0.5.
	pixelsPerMM := 360 / math.Sqrt(8*8+4*4+4*4)
	for _, sample := range []struct {
		z   float64
		red uint8
	}{{1.5, 30}, {-1.5, 120}} {
		x := int(192 + pixelsPerMM*(-3-.5)/math.Sqrt2)
		y := int(192 + pixelsPerMM*(-3+.5-2*sample.z)/math.Sqrt(6))
		if got, want := surface.RGBAAt(x, y), (color.RGBA{R: sample.red, A: 255}); got != want {
			t.Errorf("patient Z=%v: got %v, want %v", sample.z, got, want)
		}
	}
}
