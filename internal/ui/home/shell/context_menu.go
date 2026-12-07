package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/ui/home/mpr"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

// Reuse the Imagen commands, including the original submenus and their checked state.
func (a *Desktop) contextActions() *fyne.Menu {
	menu := a.actions()
	if a.activeMPR != nil {
		return menu
	}
	items := make(map[string]*fyne.MenuItem, len(menu.Items))
	for _, item := range menu.Items {
		items[item.Label] = item
	}
	pane := a.panes[a.active]
	items["Escala original"].Checked = pane.View.Original
	items["Invertir"].Checked = pane.Invert
	items["Voltear horizontal"].Checked = pane.View.FlipX
	items["Voltear vertical"].Checked = pane.View.FlipY
	items["Expandir visor"].Checked = a.expanded
	items["Información del estudio"].Disabled = pane.Item == nil
	items["Mostrar ubicación"].Disabled = pane.Item == nil
	adjustments := a.presetMenu()
	window := components.Submenu(adjustments)
	window.Label = "Ventana y nivel"
	if len(adjustments.Items) == 0 {
		window.ChildMenu = nil
		window.Disabled = true
	}
	transform := fyne.NewMenu("Transformar", items["Invertir"], items["Girar 90°"], items["Voltear horizontal"], items["Voltear vertical"],
		fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Presentación DICOM original", a.imageControls.OriginalPresentation),
		fyne.NewMenuItem("Restaurar", a.restoreCurrent))
	more := fyne.NewMenu("Más opciones", items["Información del estudio"], items["Mostrar ubicación"], items["LUT"],
		items["VOI LUT Function"], items["Sincronización…"], items["Opciones avanzadas"], items["Atajos y gesto de nivel…"],
		fyne.NewMenuItemSeparator(), fyne.NewMenuItem(string(mprview.Mpr2D), a.openMPR),
		fyne.NewMenuItem(string(mprview.Mpr3D), func() { a.openMPRMode(mprview.Mpr3D) }),
		fyne.NewMenuItem(a.fullLabel(), a.full))
	patient := fyne.NewMenuItem("Información del paciente", a.library.PatientInfo)
	patient.Icon = components.ModalPatientIcon
	patient.Disabled = pane.Item == nil
	return fyne.NewMenu(menu.Label, items["Ajustar a pantalla"], items["Escala original"], window, components.Submenu(transform),
		items["Mediciones"], components.Submenu(a.layouts()), items["Expandir visor"], items["Exportar selección…"],
		fyne.NewMenuItemSeparator(), components.Submenu(more), fyne.NewMenuItemSeparator(), patient)
}

var contextIcons = map[string]string{
	"Ajustar a pantalla": "scan", "Escala original": "ratio", "Transformar": "rotate-cw",
	"Invertir": "invert-colors", "Girar 90°": "rotate-cw", "Voltear horizontal": "flip-horizontal", "Voltear vertical": "flip-vertical",
	"Ventana y nivel": "contrast", "Mediciones": "ruler", "Paneles": "panel-left", "Expandir visor": "maximize",
	"Exportar selección…": "share", "Más opciones": "more-horizontal",
	"Información del estudio": "file-info", "Mostrar ubicación": "folder-pin",
	"Presentación DICOM original": "file-info", "Restaurar": "rest", "Sincronización…": "repeat", "Atajos y gesto de nivel…": "keyboard",
	"MPR 2D": "mpr-orthogonal-slices", "MPR 3D": "mpr-volume-slices", "Pantalla completa": "maximize", "Modo ventana": "maximize",
}

func (a *Desktop) showContextMenu(menu *fyne.Menu, at fyne.Position) {
	pane, owner := a.active, a.currentPresentation().Owner
	if popup := a.openMenuCascade(menu, at, "", true, false); popup != nil {
		popup.targetCurrent = func() bool {
			return a.active == pane && a.currentPresentation().Owner == owner
		}
	}
}

type contextMenuTheme struct {
	fyne.Theme
}

func (t contextMenuTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameButton:
		return uitheme.RGB(0x24262b)
	case theme.ColorNameHover:
		return uitheme.RGB(0x393c44)
	case theme.ColorNameInputBorder:
		return uitheme.RGB(0x24262b)
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func (t contextMenuTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNameInlineIcon:
		return 16
	case theme.SizeNameButtonRadius:
		return 4
	case theme.SizeNameInnerPadding:
		return 5
	}
	return t.Theme.Size(name)
}

func contextStyle(settings fyne.Settings) contextMenuTheme {
	return contextMenuTheme{Theme: settings.Theme()}
}

func menuRow(row *components.PillButton, child, checked bool, rowTheme fyne.Theme) fyne.CanvasObject {
	view := container.NewThemeOverride(row, rowTheme)
	if !child && !checked {
		return view
	}
	mark := canvas.NewText("▸", uitheme.RGB(0xe5e7eb))
	mark.TextSize = 12
	if checked && !child {
		mark.Text, mark.Color, mark.TextSize = "✓", uitheme.RGB(0x60a5fa), 16
	}
	end := container.New(layout.NewCustomPaddedLayout(0, 0, 0, 8), mark)
	return container.NewStack(view, container.NewBorder(nil, nil, nil, end))
}
