package shell

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/ui/home/library"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *Desktop) folderComparisonMenu() *fyne.Menu {
	return fyne.NewMenu("Comparar carpetas",
		fyne.NewMenuItem("Elegir carpeta para comparar…", a.chooseComparisonFolder),
		fyne.NewMenuItem("Comparar imágenes de la carpeta", func() { a.compareFolder(false) }),
		fyne.NewMenuItem("Comparar subcarpetas", func() { a.compareFolder(true) }))
}

// Use the catalog so that changing the sidebar's search does not
// redirect one comparison pane into the other pane's folder.
func (a *Desktop) navigateFolder(p *viewpane.Pane, step int) {
	current := p.Item.RecordKey()
	for index, item := range a.catalog {
		if item.RecordKey() != current {
			continue
		}
		for j := index + step; j >= 0 && j < len(a.catalog); j += step {
			next := a.catalog[j]
			if next.Local == item.Local && !next.Opaque && p.Navigation.Contains(next) {
				p.ShowItem(next, p.Navigation)
				a.status()
				return
			}
		}
		return
	}
}

func (a *Desktop) comparisonFolder(subfolders bool) string {
	if _, ok := a.nodes.Folders[a.selection]; ok {
		return a.selection
	}
	id := a.selection
	if id == "" && a.panes[a.active].Item != nil {
		id = a.panes[a.active].Item.RecordKey()
	}
	folder := a.nodes.Parent[id]
	if subfolders && folder != library.CatalogRoot {
		folder = a.nodes.Parent[folder]
	}
	if folder == "" {
		return library.CatalogRoot
	}
	return folder
}

func (a *Desktop) firstImage(id string) (int, bool) {
	if i, ok := a.nodes.Images[id]; ok {
		return i, !a.items[i].Opaque
	}
	for _, child := range a.nodes.Children[id] {
		if index, ok := a.firstImage(child); ok {
			return index, true
		}
	}
	return 0, false
}

func (a *Desktop) compareFolder(subfolders bool) {
	folder := a.comparisonFolder(subfolders)
	type choice struct {
		index int
		scope viewpane.FolderNavigation
	}
	var choices []choice
	for _, child := range a.nodes.Children[folder] {
		group, isFolder := a.nodes.Folders[child]
		if isFolder != subfolders {
			continue
		}
		if !isFolder {
			group = a.nodes.Folders[folder]
		}
		if index, ok := a.firstImage(child); ok {
			choices = append(choices, choice{index, viewpane.FolderNavigation{Path: group.Path, Recursive: subfolders}})
			if len(choices) == len(a.panes) {
				break
			}
		}
	}
	if len(choices) < 2 {
		if subfolders {
			a.message("Seleccione una carpeta con imágenes en al menos dos subcarpetas")
		} else {
			a.message("Seleccione una carpeta con al menos dos imágenes")
		}
		return
	}
	cols, rows := 2, 2
	if len(choices) == 2 {
		rows = 1
		if a.cols == 1 && a.rows == 2 {
			cols, rows = 1, 2
		}
	}
	if _, ok := a.nodes.Images[a.selection]; ok {
		a.selection = ""
		a.refreshSeriesActive()
	}
	a.expanded = false
	a.active = 0
	a.layout(cols, rows)
	for i, p := range a.panes[:cols*rows] {
		if i == len(choices) {
			p.Clear()
			break
		}
		c := choices[i]
		p.ShowItem(a.items[c.index], c.scope)
	}
	a.win.Canvas().Focus(a.panes[0])
	a.status()
}

func (a *Desktop) chooseComparisonFolder() {
	a.library.ChooseComparisonFolder(a.nodes, func() string { return a.comparisonFolder(false) }, func(id string) { a.selection = id })
}
