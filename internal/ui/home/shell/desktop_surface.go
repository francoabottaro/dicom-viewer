package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

// A themed background applies the palette assigned to each panel.
type desktopSurface struct {
	widget.BaseWidget
	content    fyne.CanvasObject
	background *canvas.Rectangle
}

func surface(content fyne.CanvasObject, role string) fyne.CanvasObject {
	s := &desktopSurface{content: content}
	s.ExtendBaseWidget(s)
	return container.NewThemeOverride(s, uitheme.NewSurface(role))
}

type surfaceRenderer struct {
	fyne.WidgetRenderer
	surface *desktopSurface
}

func desktopRule(role string) fyne.CanvasObject {
	line := canvas.NewRectangle(color.Transparent)
	line.SetMinSize(fyne.NewSize(1, 1))
	return surface(line, role)
}

func (s *desktopSurface) CreateRenderer() fyne.WidgetRenderer {
	s.background = canvas.NewRectangle(s.Theme().Color(theme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant()))
	return &surfaceRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(s.background, s.content)), surface: s}
}

func (r *surfaceRenderer) Refresh() {
	r.surface.background.FillColor = r.surface.Theme().Color(theme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant())
	r.WidgetRenderer.Refresh()
}
