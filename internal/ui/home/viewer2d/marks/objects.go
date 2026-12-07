package marks

import (
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
)

func Objects(m viewport.Mapping, mark measurement.Mark, selected bool, col, row float64, unit string) []fyne.CanvasObject {
	var objects []fyne.CanvasObject
	add := func(object fyne.CanvasObject) { objects = append(objects, object) }
	ink := Ink(mark)
	line := func(a, b viewport.Point) {
		l := canvas.NewLine(ink)
		l.StrokeWidth = 1.5
		l.Position1 = fyne.NewPos(float32(a.X), float32(a.Y))
		l.Position2 = fyne.NewPos(float32(b.X), float32(b.Y))
		add(l)
	}

	if selected && len(mark.Points) > 0 {
		q := m.Forward(mark.Points[0])
		box := canvas.NewRectangle(color.Transparent)
		box.StrokeColor = ink
		box.StrokeWidth = 1
		box.Move(fyne.NewPos(float32(q.X)-5, float32(q.Y)-5))
		box.Resize(fyne.NewSize(10, 10))
		add(box)
	}
	var prev, at viewport.Point
	for j, q := range mark.Outline() {
		at = m.Forward(q)
		if j > 0 {
			line(prev, at)
			if mark.Kind == "Flecha" {
				a := math.Atan2(prev.Y-at.Y, prev.X-at.X)
				for _, d := range []float64{-.48, .48} {
					line(at, viewport.Point{X: at.X + 10*math.Cos(a+d), Y: at.Y + 10*math.Sin(a+d)})
				}
			}
		} else {
			line(viewport.Point{X: at.X - 2, Y: at.Y}, viewport.Point{X: at.X + 2, Y: at.Y})
		}
		prev = at
	}
	if unit == "px" && mark.Kind == "Distancia" {
		col = 1
		row = 1
	}
	if label := mark.Label(col, row, unit); label != "" {
		if mark.Kind == measurement.Rectangle {
			at = m.Forward(mark.Points[1])
		}
		t := canvas.NewText(label, ink)
		t.Move(fyne.NewPos(float32(at.X+4), float32(at.Y)))
		if mark.Kind == "Texto" {
			t.Color = Ink(mark)
			pos, size := TextBounds(m, mark)
			box := canvas.NewRectangle(mark.Background)
			box.StrokeColor = t.Color
			box.StrokeWidth = 1
			box.Move(pos)
			box.Resize(size)
			add(box)
		}
		add(t)
	}
	return objects
}
