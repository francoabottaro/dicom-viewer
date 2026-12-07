package shell

import (
	"strings"

	"fyne.io/fyne/v2"
)

func (a *Desktop) presetMenu() *fyne.Menu {
	menu := fyne.NewMenu("Presets")
	if a.currentPresentation().Image == nil {
		return menu
	}
	a.imageControls.Refresh()
	lastGroup := 0
	for _, option := range a.imageControls.PresetOptions() {
		group := 0
		switch {
		case strings.HasPrefix(option.ID, "extra:"):
			group = 1
		case option.ID == "Manual":
			group = 2
		}
		if len(menu.Items) > 0 && group != lastGroup {
			menu.Items = append(menu.Items, fyne.NewMenuItemSeparator())
		}
		lastGroup = group
		item := fyne.NewMenuItem(option.Label, func() {
			if a.activeMPR == nil && a.tool != "Ventana y nivel" {
				a.setTool("Ventana y nivel")
			}
			a.imageControls.ChoosePreset(option.ID)
		})
		item.Checked = option.Checked
		menu.Items = append(menu.Items, item)
	}
	return menu
}
