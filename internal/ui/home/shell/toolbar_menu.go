package shell

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/shared/i18n"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

var toolbarMenuLabels = map[string]string{
	"LUT": "Paleta LUT", "VOI LUT Function": "Función VOI LUT",
	"3 paneles · 1 izq. / 2 der.": "3 paneles (1 + 2)",
}

var toolbarMenuIcons = map[string]string{
	"LUT": "palette", "VOI LUT Function": "contrast", "Opciones avanzadas": "settings",
	"LINEAR": "voi-linear", "LINEAR_EXACT": "voi-linear-exact", "SIGMOID": "voi-sigmoid",
	"Invertir índice LUT": "lut-reverse", "Ver rampa LUT…": "lut-preview",
	"Distancia": "ruler", "Ángulo": "angle", "Flecha": "arrow-amber", "Texto": "text",
	measurement.Rectangle: "rectangle-area",
	"Borrar marcas":       "trash", "Rango dinámico completo": "curve", "Manual": "sliders",
}

var ctPresetIcons = map[string]string{
	"CT · Cerebro":    "ct-brain",
	"CT · Abdomen":    "ct-abdomen",
	"CT · Mediastino": "ct-mediastinum",
	"CT · Hueso":      "ct-bone",
	"CT · Pulmón":     "ct-lungs",
	"CT · MIP":        "ct-mip",
}

func toolbarDropdownLabel(menu string, item *fyne.MenuItem, tr func(string) string) string {
	switch {
	case menu == "LUT" && item.ChildMenu == nil:
		return i18n.LUTPaletteLabel(item.Label, tr)
	case menu == "VOI LUT Function":
		return i18n.VOIFunctionLabel(item.Label, tr)
	}
	if label := toolbarMenuLabels[item.Label]; label != "" {
		return tr(label)
	}
	return tr(item.Label)
}

// The standard swatches match the toolbar design. Custom palettes use their
// own lookup tables. Neither determines the colors applied to the viewport.
var standardSwatches = map[string][]string{
	"Default":  {"#000000", "#ffffff"},
	"Gray":     {"#000000", "#ffffff"},
	"Hot Iron": {"#000000", "#360856", "#b81c39", "#f78015", "#ffd73d"},
	"Fire":     {"#470000", "#da3b04", "#ffb118", "#fff28a", "#ffffff"},
	"Ice":      {"#032143", "#0079ae", "#60edfb", "#ffffff"},
	"Rainbow":  {"#fa2921", "#ffd82d", "#39de24", "#16e4e4", "#2339f4", "#ba23df", "#fc2d81"},
}

func (m *menuCascade) paletteSwatch(name string) fyne.Resource {
	colors := standardSwatches[name]
	if len(colors) == 0 {
		palette, err := m.app.prefs.Catalog.Palette(name)
		if err != nil {
			return nil
		}
		for index := 0; index <= 255; index += 17 {
			c := imaging.ColorAt(palette, byte(index), false)
			colors = append(colors, fmt.Sprintf("#%02x%02x%02x", c.R, c.G, c.B))
		}
	}
	var svg strings.Builder
	svg.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><defs><linearGradient id="colors">`)
	for i, color := range colors {
		fmt.Fprintf(&svg, `<stop offset="%.4f" stop-color="%s"/>`, float64(i)/float64(len(colors)-1), color)
	}
	svg.WriteString(`</linearGradient></defs><rect y="7" width="24" height="10" rx="4" ry="4" fill="url(#colors)"/></svg>`)
	return fyne.NewStaticResource("palette-"+name+".svg", []byte(svg.String()))
}

func (m *menuCascade) toolbarRowIcon(palette bool, key string, icon fyne.Resource) (fyne.Resource, bool) {
	if palette && icon == nil {
		if swatch := m.paletteSwatch(key); swatch != nil {
			return swatch, true
		}
	}
	if icon != nil {
		return icon, false
	}
	if asset := toolbarMenuIcons[key]; asset != "" {
		return actionIcon(asset), false
	}
	switch {
	case strings.HasPrefix(key, "DICOM"):
		return actionIcon("contrast"), false
	case strings.HasPrefix(key, "CT ·"):
		if icon := ctPresetIcons[m.app.canonical(key)]; icon != "" {
			return actionIcon(icon), false
		}
		return actionIcon("anatomy"), false
	case key == m.app.tr("Contraste automático"):
		return actionIcon("contrast-white"), false
	}
	return nil, false
}

type toolbarDropdownTheme struct {
	contextMenuTheme
	checked, destructive, swatch bool
}

func (t toolbarDropdownTheme) Color(name fyne.ThemeColorName, variant fyne.ThemeVariant) color.Color {
	switch name {
	case theme.ColorNameButton, theme.ColorNameInputBorder:
		if t.checked && name == theme.ColorNameButton {
			return color.NRGBA{R: 37, G: 99, B: 235, A: 56}
		}
		return color.Transparent
	case theme.ColorNameHover:
		if t.destructive {
			return color.NRGBA{R: 239, G: 68, B: 68, A: 30}
		}
		return color.NRGBA{R: 255, G: 255, B: 255, A: 15}
	case theme.ColorNameForeground:
		if t.destructive {
			return uitheme.RGB(0xf87171)
		}
	}
	return t.contextMenuTheme.Color(name, variant)
}

func (t toolbarDropdownTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInlineIcon && t.swatch {
		return 24
	}
	return t.contextMenuTheme.Size(name)
}
