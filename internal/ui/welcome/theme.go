package welcome

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

const welcomeActiveText fyne.ThemeColorName = "welcome-active-text"
const (
	welcomeMetaText  fyne.ThemeSizeName = "welcome-meta-text"
	welcomeTitleText fyne.ThemeSizeName = "welcome-title-text"
	welcomeGroupText fyne.ThemeSizeName = "welcome-group-text"
)

type welcomeTheme struct {
	fyne.Theme
	role string
}

func newWelcomeTheme(role string) *welcomeTheme {
	return &welcomeTheme{Theme: uitheme.DarkBase(), role: role}
}

func (t *welcomeTheme) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameBackground:
		if t.role == "badge" {
			return uitheme.RGB(0x191a1e)
		}
		if t.role == "control" {
			return uitheme.RGB(0x202025)
		}
		if t.role == "screen" {
			return uitheme.RGB(0x121215)
		}
		if t.role == "panel" || t.role == "band" || t.role == "row" {
			return uitheme.RGB(0x1b1b1e)
		}
		return uitheme.RGB(0x18181c)
	case theme.ColorNameInputBackground, theme.ColorNameButton:
		if t.role == "action" || t.role == "search" {
			return color.Transparent
		}
		return uitheme.RGB(0x202025)
	case theme.ColorNameOverlayBackground:
		return uitheme.RGB(0x18181c)
	case theme.ColorNameInputBorder:
		if t.role == "search" {
			return color.Transparent
		}
		return uitheme.RGB(0x26262c)
	case theme.ColorNameSeparator:
		return uitheme.RGB(0x26262c)
	case welcomeActiveText:
		return uitheme.RGB(0x77aaff)
	case theme.ColorNamePrimary:
		return uitheme.RGB(0x2563eb)
	case theme.ColorNameForegroundOnPrimary:
		return color.White
	case theme.ColorNameForeground:
		return uitheme.RGB(0xf1f3f6)
	case theme.ColorNamePlaceHolder, theme.ColorNameDisabled:
		return uitheme.RGB(0x9aa4b3)
	case theme.ColorNameHover, theme.ColorNameSelection:
		if t.role == "filter" {
			return uitheme.RGB(0x1e293b)
		}
		if t.role == "list" {
			return color.Transparent
		}
		if t.role == "row" {
			return uitheme.RGB(0x222226)
		}
		return uitheme.RGB(0x242835)
	}
	return t.Theme.Color(name, theme.VariantDark)
}

func (t *welcomeTheme) Size(name fyne.ThemeSizeName) float32 {
	switch name {
	case theme.SizeNamePadding:
		if t.role == "list" {
			return 0
		}
		return 4
	case theme.SizeNameInnerPadding:
		if t.role == "badge" {
			return 1
		}
		if t.role == "row" || t.role == "action" {
			return 2
		}
		if t.role == "panel" {
			return 6
		}
		return 4
	case theme.SizeNameInlineIcon:
		return 14
	case welcomeMetaText:
		return 11
	case welcomeTitleText:
		return 16
	case welcomeGroupText:
		return 12
	case theme.SizeNameText:
		if t.role == "panel" {
			return 14
		}
		if t.role == "row" {
			return 13
		}
		return 12
	case theme.SizeNameButtonRadius, theme.SizeNameInputRadius:
		if t.role == "badge" {
			return 3
		}
		return 6
	case theme.SizeNameInputBorder, theme.SizeNameSeparatorThickness:
		return 1
	}
	return t.Theme.Size(name)
}
