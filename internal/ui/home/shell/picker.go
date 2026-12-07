package shell

import (
	"strings"

	"dicomviewer/internal/ui/shared/picker"
)

// The picker keeps locations and multi-selection in memory.
func (a *Desktop) picker(folder bool) {
	title := "Abrir archivos"
	if folder {
		title = "Abrir carpeta"
	}
	a.choose(title, folder, a.Open)
}
func (a *Desktop) choose(title string, folder bool, accept func([]string)) {
	mode := picker.Files
	if folder {
		mode = picker.Folders
	} else if strings.TrimSuffix(title, "…") == "Abrir ZIP" {
		mode = picker.ZIP
	}
	picker.Show(picker.Options{Window: a.win, Recursive: a.prefs.Recursive, ZIPLimits: a.prefs.ZIP,
		SaveRecursive: func(recursive bool) { a.prefs.Recursive = recursive; a.save() },
		Text:          a.tr, NewButton: a.newButton, Submit: a.submitBackground, Cancel: a.cancelBackground}, title, mode, accept)
}
