package theme

import (
	"image/color"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// Use the built-in palette to bypass Fyne's optional system theme file.
var darkBase = sync.OnceValue(theme.DarkTheme)

func DarkBase() fyne.Theme { return darkBase() }

type Classic struct {
	fyne.Theme
}

var colors = map[fyne.ThemeColorName]uint32{
	theme.ColorNameInputBorder:       0x333333,
	theme.ColorNameOverlayBackground: 0x18181c,
	theme.ColorNameBackground:        0x121215,
	theme.ColorNameHeaderBackground:  0x141414,
	theme.ColorNameMenuBackground:    0x141414,
	theme.ColorNameButton:            0x242424,
	theme.ColorNameInputBackground:   0x1e1e1e,
	theme.ColorNamePressed:           0x363636,
	theme.ColorNameHover:             0x303030,
	theme.ColorNameSeparator:         0x26262c,
	theme.ColorNameSelection:         0x263445,
	theme.ColorNamePrimary:           0x2563eb,
	theme.ColorNameForeground:        0xe5e7eb,
	theme.ColorNamePlaceHolder:       0x8a8a8a,
}

func New() *Classic { return &Classic{Theme: darkBase()} }

func (c *Classic) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if value, ok := colors[n]; ok {
		return RGB(value)
	}
	return c.Theme.Color(n, theme.VariantDark)
}

func (c *Classic) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 6
	case theme.SizeNameInputBorder, theme.SizeNameSeparatorThickness, theme.SizeNameSplitThickness:
		return 1
	case theme.SizeNameText:
		return 12
	case theme.SizeNamePadding:
		return 3
	case theme.SizeNameInnerPadding:
		return 6
	}
	return c.Theme.Size(n)
}
