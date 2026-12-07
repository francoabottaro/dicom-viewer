package theme

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/ui/shared/components"
)

func RGB(value uint32) color.Color {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

type Desktop struct {
	fyne.Theme
	role         string
	Tool         *components.PillButton
	ToolIconSize float32
}

func NewSurface(role string) *Desktop {
	return &Desktop{Theme: darkBase(), role: role}
}

func (t *Desktop) Color(name fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	if t.role == "hud" && name == theme.ColorNameForeground {
		return HUDInk
	}
	if name == theme.ColorNameBackground {
		switch t.role {
		case "sidebar", "edge", "menubar":
			return RGB(0x141414)
		case "menuline":
			return RGB(0x262626)
		case "line":
			return RGB(0x2a2a2a)
		case "footer":
			return RGB(0x181818)
		}
		if t.role == "tooldivider" {
			return RGB(0x2e2e2e)
		}
		return RGB(0x1c1c1c)
	}
	if t.role == "preset" && name == theme.ColorNameButton {
		return RGB(0x242424)
	}
	if t.role == "zoom" {
		if name == theme.ColorNameForeground || name == theme.ColorNamePrimary {
			return Accent
		}
		if name == theme.ColorNameInputBackground {
			return RGB(0x333333)
		}
	}
	if t.role == "footer" && name == theme.ColorNamePrimary {
		return Accent
	}
	if t.role == "tool" {
		switch name {
		case theme.ColorNameButton:
			if t.Tool.Active {
				return Accent
			}
			return RGB(0x242424)
		case theme.ColorNamePrimary:
			return Accent
		case theme.ColorNameForegroundOnPrimary:
			return color.White
		case theme.ColorNameInputBorder:
			if t.Tool.Primary {
				return Accent
			}
			if t.Tool.Active {
				return RGB(0x3b82f6)
			}
			return RGB(0x333333)
		case theme.ColorNameHover, theme.ColorNameFocus:
			if t.Tool.Primary {
				return color.NRGBA{A: 32}
			}
			return color.NRGBA{R: 255, G: 255, B: 255, A: 20}
		}
	}
	if t.role == "sidebar" {
		switch name {
		case theme.ColorNameButton, theme.ColorNameInputBackground:
			return RGB(0x1e1e1e)
		case theme.ColorNameSeparator:
			return RGB(0x222222)
		}
	}
	if t.role == "edge" && name == theme.ColorNameButton {
		return RGB(0x242424)
	}
	return fyne.CurrentApp().Settings().Theme().Color(name, theme.VariantDark)
}

func (t *Desktop) Size(name fyne.ThemeSizeName) float32 {
	if t.role == "tutorial" && name == theme.SizeNameText {
		return 12
	}
	if t.role == "preset" {
		if name == theme.SizeNameButtonRadius || name == theme.SizeNameInputRadius {
			return 100
		}
		if name == theme.SizeNameText {
			return 12
		}
	}
	if t.role == "footer" && name == theme.SizeNameText {
		return 11
	}
	if t.role == "tool" {
		switch name {
		case theme.SizeNameButtonRadius:
			return 100
		case theme.SizeNameText:
			return 12
		case theme.SizeNameInnerPadding:
			return 6
		case theme.SizeNamePadding:
			return 6
		case theme.SizeNameInlineIcon:
			if t.ToolIconSize > 0 {
				return t.ToolIconSize
			}
			return 20
		}
	}
	if t.role == "edge" {
		switch name {
		case theme.SizeNameInnerPadding:
			return 3
		case theme.SizeNameInlineIcon:
			return 14
		case theme.SizeNameButtonRadius:
			return 4
		}
	}
	if t.role == "hud" {
		if name == theme.SizeNameText {
			return 11
		}
		if name == theme.SizeNameInnerPadding {
			return 0
		}
	}
	return fyne.CurrentApp().Settings().Theme().Size(name)
}
