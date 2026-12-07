package shell

import (
	"dicomviewer/internal/infra/filesystem"
)

func (a *Desktop) navigate(step int) {
	if a.activeMPR != nil {
		a.activeMPR.Scroll(step)
		return
	}
	p := a.panes[a.active]
	p.Direction = step
	if p.Navigation.Path != "" && p.Item != nil {
		a.navigateFolder(p, step)
		return
	}
	if p.Item == nil {
		if len(a.browser.Visible) > 0 {
			a.selectSeries(a.browser.Visible[0])
		}
		return
	}
	if next, ok := a.nextSeriesItem(*p.Item, step); ok {
		a.loadRecord(next.RecordKey(), false)
	}
}

func (a *Desktop) nextSeriesItem(current filesystem.Item, step int) (filesystem.Item, bool) {
	if step != -1 && step != 1 {
		return filesystem.Item{}, false
	}
	return a.index().Next(current, step)
}
