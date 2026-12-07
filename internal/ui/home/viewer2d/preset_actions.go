package viewer2d

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2/dialog"

	"dicomviewer/internal/domain/imaging"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *ImageControls) ChoosePreset(id string) {
	v := a.host.Current()
	if v.Image == nil {
		return
	}
	for _, p := range a.host.Catalog().Items(v.Image, v.Modality) {
		if p.ID != id {
			continue
		}
		v.Display.Preset = id
		v.Display.Function = p.Function
		v.Display.VOI = p.VOI
		v.Manual = true
		if id == "auto" || id == "range" || strings.HasPrefix(id, "voi:") {
			v.Manual = false
		} else if id != "Manual" {
			v.Window = p.Window
		}
		a.host.Commit(v, viewpane.ChangePreset)
		return
	}
}

func (a *ImageControls) ChoosePalette(name string) {
	v := a.host.Current()
	v.Display.Palette = name
	a.host.Commit(v, viewpane.ChangeLUT)
}

func (a *ImageControls) ChooseFunction(fn string) {
	v := a.host.Current()
	if v.Image == nil {
		return
	}
	if !imaging.ValidWindow(v.Window, fn) {
		dialog.ShowError(fmt.Errorf("La ventana no es válida para %s", fn), a.host.Window)
		return
	}
	v.Manual = true
	v.Display.Preset = "Manual"
	v.Display.Function = fn
	a.host.Commit(v, viewpane.ChangePreset)
}

func (a *ImageControls) OriginalPresentation() {
	v := a.host.Current()
	v.Manual = false
	v.Invert = false
	v.Display = imaging.Display{}
	a.host.Commit(v, viewpane.ChangeAll)
}
