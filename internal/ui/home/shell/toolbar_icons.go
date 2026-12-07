package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

var toolbarIcons = map[string]string{
	"Abrir": "folder-open", "Ventana y nivel": "contrast", "LUT": "palette",
	"Presentación": "file-info", "Invertir": "invert-colors", "Rotación": "rotate-cw",
	"Restaurar": "rest", "Mediciones": "ruler", "MPR 2D": "mpr-orthogonal-slices",
	"MPR 3D": "mpr-volume-slices", "Paneles": "panel-left", "Pantalla completa": "maximize",
	"Mover": "hand", "Alejar": "zoom-out", "Acercar": "zoom-in",
}

func toolbarIcon(key string) fyne.Resource {
	return actionIcon(toolbarIcons[key])
}

func actionIcon(icon string) fyne.Resource {
	return components.ActionIcon(icon)
}

func toolbarPill(b *components.PillButton) fyne.CanvasObject {
	style := uitheme.NewSurface("tool")
	style.Tool = b
	if b.HelpKey == "Restaurar" {
		style.ToolIconSize = 28
	}
	return container.NewThemeOverride(container.NewGridWrap(fyne.NewSize(40, 32), b), style)
}

func toolbarMenuPill(b *components.PillButton, caret fyne.CanvasObject) fyne.CanvasObject {
	style := uitheme.NewSurface("tool")
	style.Tool = b
	button := container.NewGridWrap(fyne.NewSize(52, 32), b)
	glyph := container.NewGridWrap(fyne.NewSquareSize(12), caret)
	right := container.New(layout.NewCustomPaddedLayout(0, 0, 0, 4), container.NewCenter(glyph))
	return container.NewThemeOverride(container.NewStack(button, container.NewBorder(nil, nil, nil, right)), style)
}
