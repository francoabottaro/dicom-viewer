package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/ui/home/mpr"
)

func (a *Desktop) setMedicalView(content fyne.CanvasObject, right fyne.CanvasObject) {
	replacement := container.NewBorder(a.patientBar, nil, nil, right, content)
	a.medical.Objects = replacement.Objects
	a.medical.Layout = replacement.Layout
	a.medical.Refresh()
}

func (a *Desktop) showMPR(m *mprview.MprTab) {
	if m.Closed {
		return
	}
	a.activeMPR = m
	a.refreshWindowTitle()
	a.area.Hide()
	a.filmstrip.View.Hide()
	for _, other := range a.mprTabs {
		if other != m {
			other.Root.Hide()
		}
	}
	m.Root.Show()
	a.setMedicalView(m.Root, nil)
	a.refreshTools()
	a.refreshImageControls()
	a.refreshFooter()
	a.requestSeriesThumbnails()
	m.Render()
}

func (a *Desktop) show2D() {
	if a.activeMPR == nil {
		return
	}
	a.activeMPR.Root.Hide()
	a.activeMPR = nil
	a.refreshWindowTitle()
	a.area.Show()
	a.filmstrip.View.Show()
	a.setMedicalView(a.area, a.filmstrip.View)
	a.refreshTools()
	a.syncFilmstrip()
	a.refreshImageControls()
	a.refreshFooter()
}

func (a *Desktop) closeMPR(m *mprview.MprTab) { a.closeMPRView(m, true) }

func (a *Desktop) closeMPRView(m *mprview.MprTab, release bool) {
	if m == nil || m.Closed {
		return
	}
	wasActive := a.activeMPR == m
	m.Release()
	delete(a.mprTabs, m.Tab)
	a.syncingPatients = true
	a.patientTabs.Remove(m.Tab)
	a.syncingPatients = false
	m.Root.Hide()
	if wasActive && !a.closed {
		a.show2D()
		if tab := a.patientTabs.Selected(); tab != nil {
			a.selectViewTab(tab)
		}
	} else if wasActive {
		a.activeMPR = nil
	}
	m.Sources = nil
	if release && !a.closed {
		a.finishViewClose()
	}
}

func (a *Desktop) selectViewTab(tab *container.TabItem) {
	if m := a.mprTabs[tab]; m != nil {
		a.showMPR(m)
		return
	}
	a.show2D()
	for _, p := range a.openPatients {
		if p.Tab == tab {
			current := a.panes[a.active]
			if current.Item == nil || current.Item.RecordKey() != p.Item.RecordKey() {
				a.loadRecord(p.Item.RecordKey(), false)
			} else {
				a.status()
			}
			return
		}
	}
}

func (a *Desktop) mprPresentation(change func(*mpr.State)) bool {
	if m := a.activeMPR; m != nil {
		m.Mu.Lock()
		change(&m.State)
		m.Mu.Unlock()
		m.Render()
		return true
	}
	return false
}
