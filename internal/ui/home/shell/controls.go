package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/ui/home/mpr"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
	"dicomviewer/internal/ui/shared/components"
)

func (a *Desktop) setTool(s string) {
	if a.activeMPR != nil {
		if a.activeMPR.Mode == mprview.Mpr3D && (s == "Mover" || s == "Zoom" || s == "Ventana y nivel") {
			return
		}
		if s == "Mediciones" {
			a.message("Las mediciones están disponibles en la pestaña 2D")
			return
		}
		a.activeMPR.Tool = s
		a.refreshTools()
		a.message(s + " · MPR")
		return
	}
	a.tool = s
	a.panes[a.active].Points = nil
	a.panes[a.active].Preview = nil
	a.panes[a.active].SuppressTap = false
	a.panes[a.active].OverlayMarks()
	if a.panes[a.active].Item == nil {
		a.message(s)
	} else {
		a.updateFrameStatus()
	}
	a.refreshTools()
}
func (a *Desktop) fullLabel() string {
	if a.win.FullScreen() {
		return "Modo ventana"
	}
	return "Pantalla completa"
}
func (a *Desktop) full() {
	a.win.SetFullScreen(!a.win.FullScreen())
	a.fullButton.AccessibleName = a.tr(a.fullLabel())
	a.refreshHelp()
	a.refreshTools()
}
func (a *Desktop) invert() {
	v := a.currentPresentation()
	v.Invert = !v.Invert
	a.commitPresentation(v, viewpane.ChangeInvert)
}

func (a *Desktop) rotate() {
	if a.activeMPR != nil && a.activeMPR.Mode == mprview.Mpr3D {
		return
	}
	if a.mprPresentation(func(s *mpr.State) { s.Turns = (s.Turns + 1) % 4 }) {
		return
	}
	p := a.panes[a.active]
	p.View.Turns = (p.View.Turns + 1) % 4
	p.Draw()
}
func (a *Desktop) restoreCurrent() {
	if a.activeMPR != nil {
		a.activeMPR.Reset()
		return
	}
	a.panes[a.active].Restore()
}
func (a *Desktop) tools() *fyne.Container {
	a.toolButtons = make(map[string]*components.PillButton)
	group1 := container.New(layout.NewCustomPaddedHBoxLayout(8), a.toolbarButton("Abrir", func() { a.picker(false) }), a.studySelector())
	group2 := container.New(layout.NewCustomPaddedHBoxLayout(8),
		a.toolbarButton("Ventana y nivel", nil),
		a.toolbarButton("LUT", nil), a.toolbarButton("Presentación", a.imageControls.OriginalPresentation),
		a.toolbarButton("Invertir", a.invert), a.toolbarButton("Rotación", a.rotate), a.toolbarButton("Restaurar", a.restoreCurrent))
	group3 := container.New(layout.NewCustomPaddedHBoxLayout(8), a.toolbarButton("Mediciones", nil),
		a.toolbarButton(string(mprview.Mpr2D), a.openMPR), a.toolbarButton(string(mprview.Mpr3D), func() { a.openMPRMode(mprview.Mpr3D) }))
	group4 := container.New(layout.NewCustomPaddedHBoxLayout(8),
		a.toolbarButton("Paneles", nil), a.toolbarButton("Pantalla completa", a.full))
	bar := container.New(layout.NewCustomPaddedHBoxLayout(8), group1, toolbarDivider(), group2, toolbarDivider(), group3, toolbarDivider(), group4)
	a.refreshTools()
	return bar
}
func (a *Desktop) toolbarButton(name string, action func()) fyne.CanvasObject {
	b := components.NewPillButton("", toolbarIcon(name), action)
	a.toolButtons[name] = b
	var caret *widget.Icon
	if action == nil {
		caret = widget.NewIcon(theme.MenuDropDownIcon())
		b.Alignment = widget.ButtonAlignLeading
		b.OnTapped = func() {
			menu := a.layouts()
			switch name {
			case "Ventana y nivel":
				a.setTool("Ventana y nivel")
				menu = a.presetMenu()
			case "Mediciones":
				menu = a.measurements()
			case "LUT":
				menu = a.imageControls.LUTMenu()
			}
			at := a.fyne.Driver().AbsolutePositionForObject(b).AddXY(0, b.Size().Height)
			if popup := a.showToolbarMenu(menu, at); popup != nil {
				caret.SetResource(theme.MenuDropUpIcon())
				popup.onClosed = func() { caret.SetResource(theme.MenuDropDownIcon()) }
			}
		}
	}
	switch name {
	case "Pantalla completa":
		a.fullButton = b
		b.AccessibleName = a.tr(a.fullLabel())
	case "Presentación":
		a.bindAccessibleName(b, "Presentación DICOM original")
	default:
		a.bindAccessibleName(b, name)
	}
	a.bindHelp(b, name)
	if caret != nil {
		return toolbarMenuPill(b, caret)
	}
	return toolbarPill(b)
}

var stackedRightLayoutIcon = components.LineIcon("layout-stacked-right", "M3 3h7v18H3z M14 3h7v7h-7z M14 14h7v7h-7z")

var gridLayouts = []struct {
	label         string
	columns, rows int
	icon          fyne.Resource
}{
	{"1 × 1", 1, 1, components.LineIcon("layout-1x1", "M3 3h18v18H3z")},
	{"2 × 1", 2, 1, components.LineIcon("layout-2x1", "M3 3h7v18H3z M14 3h7v18h-7z")},
	{"1 × 2", 1, 2, components.LineIcon("layout-1x2", "M3 3h18v7H3z M3 14h18v7H3z")},
	{"2 × 2", 2, 2, components.LineIcon("layout-2x2", "M3 3h7v7H3z M14 3h7v7h-7z M3 14h7v7H3z M14 14h7v7h-7z")},
}

func (a *Desktop) layouts() *fyne.Menu {
	if a.activeMPR != nil {
		if a.activeMPR.Mode == mprview.Mpr3D {
			return fyne.NewMenu("Paneles", fyne.NewMenuItem("Volver al visor original", a.select2DTab))
		}
		return fyne.NewMenu("Paneles", fyne.NewMenuItem("AXIAL / CORONAL / SAGITAL", a.activeMPR.Render), fyne.NewMenuItem("Volver al visor original", a.select2DTab))
	}
	m := fyne.NewMenu("Paneles")
	for _, grid := range gridLayouts {
		item := fyne.NewMenuItem(grid.label, func() {
			a.expanded = false
			a.layout(grid.columns, grid.rows)
		})
		item.Icon = grid.icon
		item.Checked = !a.stackedRight && a.cols == grid.columns && a.rows == grid.rows
		m.Items = append(m.Items, item)
	}
	stacked := fyne.NewMenuItem("3 paneles · 1 izq. / 2 der.", a.layoutStackedRight)
	stacked.Icon = stackedRightLayoutIcon
	stacked.Checked = a.stackedRight
	m.Items = append(m.Items, stacked)
	return m
}
func (a *Desktop) measurements() *fyne.Menu {
	if a.activeMPR != nil {
		return fyne.NewMenu("Mediciones", fyne.NewMenuItem("Usar mediciones en la vista 2D", a.select2DTab))
	}
	m := fyne.NewMenu("Mediciones")
	for _, name := range []string{"Distancia", "Ángulo", "Flecha", "Texto", measurement.Rectangle} {
		item := fyne.NewMenuItem(name, func() {
			a.measure = name
			a.setTool("Mediciones")
			a.panes[a.active].SelectedMark = -1
			a.message(name + " · Marque los puntos sobre la imagen")
		})
		item.Checked = a.tool == "Mediciones" && a.measure == name
		m.Items = append(m.Items, item)
	}
	m.Items = append(m.Items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Borrar marcas", a.clearMeasurements))
	return m
}
func (a *Desktop) actions() *fyne.Menu {
	if a.activeMPR != nil {
		m := a.mprActions()
		m.Items = append(m.Items, fyne.NewMenuItemSeparator())
		m.Items = append(m.Items, a.imageControls.Options()...)
		return m
	}
	menu := fyne.NewMenu("Imagen", fyne.NewMenuItem("Ajustar a pantalla", func() {
		p := a.panes[a.active]
		p.View.Zoom = 1
		p.View.PanX = 0
		p.View.PanY = 0
		p.View.Original = false
		p.Draw()
	}), fyne.NewMenuItem("Escala original", func() { p := a.panes[a.active]; p.View.Zoom = 1; p.View.Original = true; p.Draw() }), fyne.NewMenuItem("Invertir", a.invert), fyne.NewMenuItem("Girar 90°", a.rotate), fyne.NewMenuItem("Voltear horizontal", func() { p := a.panes[a.active]; p.View.FlipX = !p.View.FlipX; p.Draw() }), fyne.NewMenuItem("Voltear vertical", func() { p := a.panes[a.active]; p.View.FlipY = !p.View.FlipY; p.Draw() }), components.Submenu(a.measurements()), fyne.NewMenuItem("Expandir visor", a.expand), fyne.NewMenuItem("Información del estudio", a.library.Info), fyne.NewMenuItem("Mostrar ubicación", a.location), fyne.NewMenuItem("Exportar selección…", func() { a.library.ExportDialog(false) }))
	menu.Items = append(menu.Items, fyne.NewMenuItemSeparator())
	menu.Items = append(menu.Items, a.imageControls.Options()...)
	return menu
}
func (a *Desktop) save() {
	if e := a.prefs.Save(); e != nil {
		a.Notice(e.Error())
	}
}
func (a *Desktop) menu() *fyne.MainMenu {
	low := fyne.NewMenuItem("Bajo consumo", nil)
	low.Checked = a.prefs.LowPower
	low.Action = func() {
		a.prefs.LowPower = !a.prefs.LowPower
		a.refreshHelp()
		a.resetCache()
		a.requestSeriesThumbnails()
		a.save()
	}
	view := fyne.NewMenu("Ver",
		fyne.NewMenuItem(string(mprview.Mpr2D), a.openMPR), fyne.NewMenuItem(string(mprview.Mpr3D), func() { a.openMPRMode(mprview.Mpr3D) }),
		components.Submenu(a.layouts()))
	if a.activeMPR == nil {
		view.Items = append(view.Items, components.Submenu(a.folderComparisonMenu()))
	}
	view.Items = append(view.Items, fyne.NewMenuItemSeparator(), low, fyne.NewMenuItem(a.fullLabel(), a.full),
		fyne.NewMenuItemSeparator(),
		fyne.NewMenuItem("Tutorial de navegación", func() { a.openTutorial(0) }),
		fyne.NewMenuItem("Tutorial de mediciones", func() { a.openTutorial(1) }))
	menu := fyne.NewMainMenu(a.library.FileMenu(), a.contextActions(), view)
	for _, m := range menu.Items {
		a.localizeMenu(m)
	}
	return menu
}
func (a *Desktop) shortcuts() {
	c := a.win.Canvas()
	for _, v := range []struct {
		k fyne.KeyName
		m fyne.KeyModifier
		f func()
	}{{fyne.KeyO, fyne.KeyModifierShortcutDefault, func() { a.picker(false) }},
		{fyne.KeyO, fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift, func() { a.picker(true) }},
		{fyne.KeyW, fyne.KeyModifierShortcutDefault, a.closeStudy}} {
		c.AddShortcut(&desktop.CustomShortcut{KeyName: v.k, Modifier: v.m}, func(fyne.Shortcut) {
			if !a.blockingOverlay() {
				v.f()
			}
		})
	}
	c.SetOnTypedKey(func(e *fyne.KeyEvent) {
		if e.Name == fyne.KeyEscape && a.helpMenu != nil && a.helpMenu.Visible() {
			a.helpMenu.back()
			return
		}
		if _, ok := c.Focused().(*widget.Entry); ok || a.blockingOverlay() {
			return
		}
		if a.imageShortcut(e.Name) {
			return
		}
		switch e.Name {
		case fyne.KeyZ:
			a.setTool("Zoom")
		case fyne.KeyP:
			a.setTool("Mover")
		case fyne.KeyM:
			a.setTool("Mediciones")
		case fyne.KeyF:
			a.expand()
		case fyne.KeyF11:
			a.full()
		case fyne.KeyTab:
			a.toggleSidebar()
		case fyne.KeyDelete:
			a.clearMeasurements()
		case fyne.KeyReturn, fyne.KeyEnter, fyne.KeyEscape:
			if a.activeMPR == nil {
				a.panes[a.active].MeasurementKey(e.Name)
			}
		case fyne.KeyLeft, fyne.KeyUp:
			a.navigate(-1)
		case fyne.KeyRight, fyne.KeyDown:
			a.navigate(1)
		case fyne.Key1:
			if a.activeMPR != nil {
				return
			}
			a.expanded = false
			a.layout(1, 1)
		case fyne.Key2:
			if a.activeMPR != nil {
				return
			}
			a.expanded = false
			a.layout(2, 1)
		case fyne.Key4:
			if a.activeMPR != nil {
				return
			}
			a.expanded = false
			a.layout(2, 2)
		}
	})
}
