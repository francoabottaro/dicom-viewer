package marks

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
)

var AnnotationColors = []struct {
	Name string
	Ink  color.NRGBA
}{
	{"Amarillo", color.NRGBA{255, 230, 0, 255}},
	{"Blanco", color.NRGBA{255, 255, 255, 255}},
	{"Rojo", color.NRGBA{255, 64, 64, 255}},
	{"Verde", color.NRGBA{64, 255, 64, 255}},
	{"Cian", color.NRGBA{0, 255, 255, 255}},
	{"Azul", color.NRGBA{96, 144, 255, 255}},
	{"Magenta", color.NRGBA{255, 64, 255, 255}},
	{"Negro", color.NRGBA{0, 0, 0, 255}},
}

func Ink(mark measurement.Mark) color.NRGBA {
	if mark.Color.A == 0 {
		return AnnotationColors[0].Ink
	}
	return mark.Color
}

// The label stays legible in screen units while its anchor follows the original
// image through rotation, zoom, flips and resize. Hit testing uses the same box.
func TextBounds(mapping viewport.Mapping, mark measurement.Mark) (fyne.Position, fyne.Size) {
	at := mapping.Forward(mark.Points[0])
	text := canvas.NewText(mark.Text, Ink(mark))
	return fyne.NewPos(float32(at.X)+2, float32(at.Y)-2), text.MinSize().Add(fyne.NewSize(4, 4))
}
