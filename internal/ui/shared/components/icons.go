package components

import (
	"fmt"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

func LineIcon(name, path string) fyne.Resource {
	return &strokeResource{name: name, svg: `<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="` + path + `" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round"/></svg>`}
}

// Fyne's SVG theme adapter replaces fills, but not strokes. Resolve the stroke
// explicitly and include its color in the cache key so different foreground colors remain distinct.
type strokeResource struct{ name, svg string }

func (r *strokeResource) ink() string {
	if r.name == "Abrir" {
		return "#ffffff"
	}
	app := fyne.CurrentApp()
	red, green, blue, _ := app.Settings().Theme().Color(theme.ColorNameForeground, app.Settings().ThemeVariant()).RGBA()
	return fmt.Sprintf("#%02x%02x%02x", red>>8, green>>8, blue>>8)
}

func (r *strokeResource) Name() string { return r.name + "-" + r.ink() + ".svg" }

func (r *strokeResource) Content() []byte {
	return []byte(strings.ReplaceAll(r.svg, "currentColor", r.ink()))
}

func NewStrokeResource(name, svg string) fyne.Resource { return &strokeResource{name: name, svg: svg} }
