package shell

import (
	"dicomviewer/internal/ui/home/viewer2d"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *Desktop) currentPresentation() viewer2d.Presentation {
	if m := a.activeMPR; m != nil {
		m.Mu.Lock()
		defer m.Mu.Unlock()
		return viewer2d.Presentation{Owner: m.Key, Image: m.PanesImage(), Modality: m.InitialInfo.Modality, Window: m.State.Window, Manual: m.State.Manual, Invert: m.State.Invert, Display: m.State.Display}
	}
	p := a.panes[a.active]
	if p == nil {
		return viewer2d.Presentation{}
	}
	mod := ""
	owner := ""
	if p.Item != nil {
		mod = p.Item.Modality
		owner = p.Key() + "\x00" + p.Item.ImageKey()
	}
	return viewer2d.Presentation{Owner: owner, Image: p.Img, Modality: mod, Window: p.Window, Manual: p.Manual, Invert: p.Invert, Display: p.Display}
}

func (a *Desktop) commitPresentation(v viewer2d.Presentation, change viewpane.DisplayChange) {
	if v.Image == nil {
		return
	}
	if current := a.currentPresentation(); current.Owner != v.Owner || current.Owner == "" {
		a.message("La imagen cambió; vuelva a ajustar su presentación")
		return
	}
	if m := a.activeMPR; m != nil {
		m.Mu.Lock()
		m.State.Window = v.Window
		m.State.Manual = v.Manual
		m.State.Invert = v.Invert
		m.State.Display = v.Display
		m.Mu.Unlock()
		m.Render()
	} else {
		p := a.panes[a.active]
		p.Window, p.Manual, p.Invert, p.Display = v.Window, v.Manual, v.Invert, v.Display
		p.Draw()
		a.syncPresentation(p, change)
	}
	a.refreshImageControls()
}
