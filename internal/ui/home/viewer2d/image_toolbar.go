package viewer2d

import (
	"fmt"

	"fyne.io/fyne/v2"

	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
	"dicomviewer/internal/ui/shared/components"
)

func (a *ImageControls) Refresh() {
	v := a.host.Current()
	if a.controlsValid && a.lastControls == v {
		return
	}
	a.controlsValid, a.lastControls = true, v
	a.presetOptions = nil
	if v.Image == nil {
		return
	}
	items := a.host.Catalog().Items(v.Image, v.Modality)
	selected := v.Display.Preset
	if selected == "" {
		if v.Manual {
			selected = "Manual"
		} else if len(items) > 0 {
			selected = items[0].ID
		}
	}
	a.presetOptions = make([]PresetOption, 0, len(items))
	seen := make(map[string]int, len(items))
	for _, p := range items {
		name := a.host.PresetName(p.ID, p.Name)
		seen[name]++
		if seen[name] > 1 {
			name += fmt.Sprintf(" (%d)", seen[name])
		}
		a.presetOptions = append(a.presetOptions, PresetOption{ID: p.ID, Label: name, Checked: p.ID == selected})
	}
	a.host.SetInvertActive(v.Invert)
}

func (a *ImageControls) Options() []*fyne.MenuItem {
	return append(a.LUTMenu().Items, fyne.NewMenuItemSeparator(), fyne.NewMenuItem("Sincronización…", a.host.SyncDialog), fyne.NewMenuItem("Atajos y gesto de nivel…", a.host.PreferencesDialog))
}

func (a *ImageControls) LUTMenu() *fyne.Menu {
	v := a.host.Current()
	luts := fyne.NewMenu("LUT")
	for _, name := range append([]string{"Default"}, a.paletteNames()...) {
		i := fyne.NewMenuItem(name, func() { a.ChoosePalette(name) })
		i.Checked = v.Display.Palette == name || name == "Default" && v.Display.Palette == ""
		luts.Items = append(luts.Items, i)
	}
	reverse := fyne.NewMenuItem("Invertir índice LUT", func() {
		v := a.host.Current()
		v.Display.ReversePalette = !v.Display.ReversePalette
		a.host.Commit(v, viewpane.ChangeLUT)
	})
	reverse.Checked = v.Display.ReversePalette
	advanced := fyne.NewMenu("Opciones avanzadas", reverse, fyne.NewMenuItem("Ver rampa LUT…", a.paletteRamp))
	functions := fyne.NewMenu("VOI LUT Function")
	currentFunction := v.voiFunction()
	for _, fn := range []string{"LINEAR", "LINEAR_EXACT", "SIGMOID"} {
		i := fyne.NewMenuItem(fn, func() { a.ChooseFunction(fn) })
		i.Checked = currentFunction == fn
		functions.Items = append(functions.Items, i)
	}
	return fyne.NewMenu("LUT", components.Submenu(luts), components.Submenu(functions), components.Submenu(advanced))
}
func (a *ImageControls) paletteNames() []string {
	var names []string
	for _, p := range a.host.Catalog().Palettes {
		names = append(names, p.Name)
	}
	return names
}
