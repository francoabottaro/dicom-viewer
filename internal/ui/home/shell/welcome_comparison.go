package shell

import (
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
	"dicomviewer/internal/ui/welcome/recents"
)

func (a *Desktop) finishWelcomeComparison(seen map[string]bool) {
	a.recentCompare = nil
	choices := recents.Comparison(a.catalog, seen)
	if len(choices) < 2 {
		a.Notice("Seleccione al menos dos imágenes o series para comparar")
		return
	}
	rows := 1
	if len(choices) > 2 {
		rows = 2
	}
	a.layout(2, rows)
	for i, item := range choices {
		a.panes[i].ShowItem(item, viewpane.FolderNavigation{})
	}
	a.refreshWindowTitle()
	a.home.Hide()
}
