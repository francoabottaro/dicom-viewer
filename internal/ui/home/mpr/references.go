// Package mprview contains presentation widgets for orthogonal MPR.
package mprview

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
)

// DrawReferences replaces the clipped crosshair and its central marker.
func DrawReferences(box *fyne.Container, plane mpr.Plane, point [3]int, g mpr.Geometry, mapping viewport.Mapping, width, height int, size fyne.Size) {
	x, y := g.Crosshair(plane, point)
	drawReferences(box, referenceGeometry{x, y, width, height, mapping, size})
}

type referenceGeometry struct {
	x, y, width, height int
	mapping             viewport.Mapping
	size                fyne.Size
}

func drawReferences(box *fyne.Container, g referenceGeometry) {
	x, y, width, height, mapping, size := g.x, g.y, g.width, g.height, g.mapping, g.size
	objects := make([]fyne.CanvasObject, 0, 3)
	add := func(a, b viewport.Point, shade color.Color) {
		a = mapping.Forward(a)
		b = mapping.Forward(b)
		w, h := float64(size.Width), float64(size.Height)
		if math.Abs(a.X-b.X) < 1e-6 {
			if a.X < 0 || a.X > w {
				return
			}
			lo, hi := math.Max(0, math.Min(a.Y, b.Y)), math.Min(h, math.Max(a.Y, b.Y))
			if hi < lo {
				return
			}
			a.Y, b.Y = lo, hi
		} else {
			if a.Y < 0 || a.Y > h {
				return
			}
			lo, hi := math.Max(0, math.Min(a.X, b.X)), math.Min(w, math.Max(a.X, b.X))
			if hi < lo {
				return
			}
			a.X, b.X = lo, hi
		}
		line := canvas.NewLine(shade)
		line.StrokeWidth = 1.5
		line.Position1 = fyne.NewPos(float32(a.X), float32(a.Y))
		line.Position2 = fyne.NewPos(float32(b.X), float32(b.Y))
		objects = append(objects, line)
	}
	add(viewport.Point{X: float64(x), Y: 0}, viewport.Point{X: float64(x), Y: float64(height - 1)}, color.NRGBA{255, 0, 0, 255})
	add(viewport.Point{X: 0, Y: float64(y)}, viewport.Point{X: float64(width - 1), Y: float64(y)}, color.NRGBA{0, 0, 255, 255})
	center := mapping.Forward(viewport.Point{X: float64(x), Y: float64(y)})
	const half = 6
	if center.X >= half && center.Y >= half && center.X+half <= float64(size.Width) && center.Y+half <= float64(size.Height) {
		centerBox := canvas.NewRectangle(color.Transparent)
		centerBox.StrokeColor = color.NRGBA{0, 255, 0, 255}
		centerBox.StrokeWidth = 1.5
		centerBox.Move(fyne.NewPos(float32(center.X-half), float32(center.Y-half)))
		centerBox.Resize(fyne.NewSize(2*half, 2*half))
		objects = append(objects, centerBox)
	}
	if len(objects) == 0 && len(box.Objects) == 0 {
		return
	}
	box.Objects = objects
	canvas.Refresh(box)
}
