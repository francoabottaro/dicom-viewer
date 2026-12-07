package shell

import (
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *Desktop) rendered(p *viewpane.Pane) {
	if a.closed || p.Id != a.active || a.activeMPR != nil {
		return
	}
	a.refreshFooter()
	a.refreshImageControls()
	setLabelText(a.technical, p.Caption())
}
