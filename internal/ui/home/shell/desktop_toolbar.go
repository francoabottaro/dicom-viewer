package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/home/mpr"
)

func (a *Desktop) refreshTools() {
	for name, b := range a.toolButtons {
		tool := a.tool
		if a.activeMPR != nil {
			tool = a.activeMPR.Tool
		}
		active := name == tool
		if name == string(mprview.Mpr2D) || name == string(mprview.Mpr3D) {
			active = a.activeMPR != nil && name == string(a.activeMPR.Mode)
		}
		switch name {
		case "Mover", "Ventana y nivel", "Rotación":
			if a.activeMPR != nil && a.activeMPR.Mode == mprview.Mpr3D {
				b.Disable()
				active = false
			} else {
				b.Enable()
			}
		}
		if name == "Paneles" {
			active = a.activeMPR != nil || a.paneCount() > 1 || a.expanded
		}
		if name == "Invertir" {
			active = a.currentPresentation().Invert
		}
		if name == "Pantalla completa" {
			active = a.win.FullScreen()
		}
		primary := name == "Abrir" || active
		changed := b.Primary != primary || b.Active != active
		if b.Primary != primary {
			b.Primary = primary
			if primary {
				b.Importance = widget.HighImportance
			} else {
				b.Importance = widget.MediumImportance
			}
		}
		b.Active = active
		if changed {
			b.Refresh()
		}
	}
}

func (a *Desktop) sizeSidebar(width float32) {
	available := a.split.Size().Width - 1
	if available > 0 {
		a.split.SetOffset(float64(max(0, min(1, width/available))))
	}
}

func toolbarPanel(bar *fyne.Container, onScroll func()) fyne.CanvasObject {
	scroll := container.NewHScroll(bar)
	scroll.OnScrolled = func(fyne.Position) { onScroll() }
	padding := container.New(layout.NewCustomPaddedLayout(8, 8, 12, 12), scroll)
	return surface(container.New(layout.NewCustomPaddedVBoxLayout(0), desktopRule("menuline"), padding, desktopRule("line")), "tools")
}

func toolbarDivider() fyne.CanvasObject {
	r := canvas.NewRectangle(color.Transparent)
	r.SetMinSize(fyne.NewSize(1, 28))
	return surface(r, "tooldivider")
}
