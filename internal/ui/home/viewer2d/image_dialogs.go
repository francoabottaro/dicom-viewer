package viewer2d

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/shared/components"
)

func (a *ImageControls) paletteRamp() {
	v := a.host.Current()
	palette, err := a.host.Catalog().Palette(v.Display.Palette)
	if err != nil {
		dialog.ShowError(err, a.host.Window)
		return
	}
	tr := a.host.Text
	ramp := components.ModalPreview(newLUTRamp(palette, v.Display.ReversePalette))
	tick := func(text string) fyne.CanvasObject {
		return components.ModalCaption(widget.NewLabelWithStyle(text, fyne.TextAlignLeading, fyne.TextStyle{Monospace: true}))
	}
	scale := container.NewStack(container.NewCenter(tick("128")), container.NewBorder(nil, nil, tick(tr("0 (Mín)")), tick(tr("255 (Máx)"))))
	index := tr("Normal")
	if v.Display.ReversePalette {
		index = tr("Invertido")
	}
	curveLabel := widget.NewLabel(fmt.Sprintf(tr("Curva: %s"), i18n.VOIFunctionLabel(v.voiFunction(), tr)))
	curveBadge := components.ModalPillWithIcon(curveLabel, components.ActionIcon("voi-sigmoid"))
	indexBadge := components.ModalPill(widget.NewLabel(fmt.Sprintf(tr("Índice: %s"), index)))
	body := container.New(layout.NewCustomPaddedVBoxLayout(7), ramp, scale, container.NewHBox(curveBadge, indexBadge))

	title := fmt.Sprintf(tr("Rampa LUT · %s"), i18n.LUTPaletteLabel(v.Display.Palette, tr))
	var modal *components.Modal
	close := widget.NewButton(tr("Cerrar"), func() { modal.Hide() })
	modal = components.NewModalWithIcon(a.host.Window, title, tr("Cerrar"), components.ActionIcon("palette"), body, nil, close, nil)
	modal.Show(fyne.NewSize(455, 264))
}

func newLUTRamp(palette *imaging.Palette, reversed bool) *canvas.Raster {
	var colors [256]color.NRGBA
	for i := range colors {
		c := imaging.ColorAt(palette, byte(i), reversed)
		colors[i] = color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
	}
	ramp := canvas.NewRasterWithPixels(func(x, y, w, h int) color.Color {
		radius := min(5, w/2, h/2)
		dx := max(0, radius-x, x-(w-1-radius))
		dy := max(0, radius-y, y-(h-1-radius))
		if dx*dx+dy*dy > radius*radius {
			return color.NRGBA{}
		}
		last := max(1, w-1)
		return colors[(x*255+last/2)/last]
	})
	ramp.SetMinSize(fyne.NewSize(180, 44))
	return ramp
}
