package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/viewer2d/hud"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

type patientAccess struct {
	Item filesystem.Item
	Tab  *container.TabItem
}

func (a *Desktop) newPatientTabs() fyne.CanvasObject {
	a.openPatients = make(map[string]*patientAccess)
	a.patientTabs = newPatientTabBar(a.tr)
	a.patientTabs.OnSelected = func(tab *container.TabItem) {
		if a.syncingPatients {
			return
		}
		a.selectViewTab(tab)
	}
	a.patientTabs.CloseIntercept = func(tab *container.TabItem) {
		if m := a.mprTabs[tab]; m != nil {
			a.closeMPR(m)
			return
		}
		for id, p := range a.openPatients {
			if p.Tab == tab {
				a.closePatient(id)
				return
			}
		}
	}
	line := canvas.NewRectangle(color.NRGBA{42, 42, 42, 255})
	line.SetMinSize(fyne.NewSize(1, 1))
	bar := container.NewBorder(nil, line, nil, nil, a.patientTabs)
	return container.NewThemeOverride(container.NewStack(canvas.NewRectangle(color.NRGBA{28, 28, 28, 255}), bar), &patientTabsTheme{Theme: uitheme.DarkBase()})
}

type fixedActivityLayout struct{}

func (*fixedActivityLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(220, 36) }
func (*fixedActivityLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	o[0].Resize(s)
	o[0].Move(fyne.NewPos(0, 0))
}

type patientTabsTheme struct{ fyne.Theme }

func (t *patientTabsTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground, theme.ColorNameButton:
		return color.NRGBA{28, 28, 28, 255}
	case theme.ColorNamePrimary:
		return uitheme.Accent
	case theme.ColorNameForeground:
		return viewer.ClinicalInk
	}
	return t.Theme.Color(n, theme.VariantDark)
}
func (a *Desktop) openPatient(item filesystem.Item) {
	if a.patientTabs == nil || a.closed {
		return
	}
	id := browser.OriginID(item)
	delete(a.dismissedPatients, id)
	if p := a.openPatients[id]; p != nil {
		p.Item = item
		return
	}
	for previous, p := range a.openPatients {
		if p.Item.RecordKey() == item.RecordKey() {
			delete(a.openPatients, previous)
			a.openPatients[id] = p
			p.Item = item
			p.Tab.Text = viewer.TruncateHUD(components.PatientName(item.Patient), 220, 13, false)
			a.patientTabs.Refresh()
			return
		}
	}
	name := viewer.TruncateHUD(components.PatientName(item.Patient), 220, 13, false)
	tab := container.NewTabItem(name, canvas.NewRectangle(color.Transparent))
	a.openPatients[id] = &patientAccess{item, tab}
	a.syncingPatients = true
	a.patientTabs.Append(tab)
	a.syncingPatients = false
}
func (a *Desktop) syncPatientTabs() {
	if a.patientTabs == nil || a.closed {
		return
	}
	a.syncingPatients = true
	defer func() { a.syncingPatients = false }()
	for id, p := range a.openPatients {
		item, found := a.index().Lookup(p.Item.RecordKey())
		if !found {
			item, found = a.index().Origin(id)
		}
		if found {
			p.Item = item
		}
		if !found {
			delete(a.openPatients, id)
			a.patientTabs.Remove(p.Tab)
		} else {
			newID := browser.OriginID(p.Item)
			if newID != id {
				delete(a.openPatients, id)
				a.openPatients[newID] = p
			}
			name := viewer.TruncateHUD(components.PatientName(p.Item.Patient), 220, 13, false)
			if p.Tab.Text != name {
				p.Tab.Text = name
				a.patientTabs.Refresh()
			}
		}
	}
	if p := a.panes[a.active]; a.activeMPR == nil && p != nil && p.Item != nil {
		if tab := a.openPatients[browser.OriginID(*p.Item)]; tab != nil && a.patientTabs.Selected() != tab.Tab {
			a.patientTabs.Select(tab.Tab)
		}
	}
}
func (a *Desktop) closePatient(id string) {
	p := a.openPatients[id]
	if p == nil {
		return
	}
	a.dismissedPatients[id] = true
	a.syncingPatients = true
	delete(a.openPatients, id)
	a.patientTabs.Remove(p.Tab)
	a.syncingPatients = false
	for _, pane := range a.panes {
		if pane.Item != nil && browser.OriginID(*pane.Item) == id {
			pane.Clear()
		}
	}
	a.finishViewClose()
}
