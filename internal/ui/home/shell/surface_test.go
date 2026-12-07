package shell

import (
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/test"

	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

// Compare presentation of an already computed frame through Fyne's software test painter.
func BenchmarkFyneSurface(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	frame := image.NewGray(image.Rect(0, 0, 960, 640))
	for j := range frame.Pix {
		frame.Pix[j] = byte(j)
	}
	for _, name := range []string{"Image", "Raster", "WidgetImage"} {
		b.Run(name, func(b *testing.B) {
			w := app.NewWindow("Superficie")
			defer w.Close()
			var view fyne.CanvasObject = canvas.NewImageFromImage(frame)
			switch name {
			case "Raster":
				view = canvas.NewRaster(func(int, int) image.Image { return frame })
			case "WidgetImage":
				p := viewpane.NewPane(nil, 0)
				p.Picture.Image = frame
				view = p
			}
			w.SetPadded(false)
			w.SetContent(container.NewStack(view))
			w.Resize(fyne.NewSize(960, 640))
			for b.Loop() {
				view.Refresh()
				if w.Canvas().Capture() == nil {
					b.Fatal("no presentation")
				}
			}
		})
	}
}
