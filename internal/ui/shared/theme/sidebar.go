package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

type SeriesSidebar struct{ fyne.Theme }

func (t *SeriesSidebar) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground, theme.ColorNameOverlayBackground:
		return color.NRGBA{R: 20, G: 20, B: 20, A: 255}
	case theme.ColorNameButton, theme.ColorNameInputBackground:
		return color.NRGBA{R: 30, G: 30, B: 30, A: 255}
	case theme.ColorNameInputBorder:
		return color.NRGBA{R: 51, G: 51, B: 51, A: 255}
	case theme.ColorNameForeground:
		return color.NRGBA{R: 229, G: 231, B: 235, A: 255}
	case theme.ColorNamePlaceHolder:
		return color.NRGBA{R: 138, G: 138, B: 138, A: 255}
	case theme.ColorNamePrimary:
		return color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func (t *SeriesSidebar) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameText {
		return 12
	}
	if name == theme.SizeNameInnerPadding {
		return 6
	}
	if name == theme.SizeNamePadding {
		return 8
	}
	if name == theme.SizeNameInputBorder {
		return 1
	}
	if name == theme.SizeNameInputRadius {
		return 6
	}
	return t.Theme.Size(name)
}
