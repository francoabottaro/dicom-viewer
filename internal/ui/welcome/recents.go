package welcome

import (
	"context"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/welcome/recents"
)

func (a *Screen) activateHomeRow(id int) {
	if id < 0 || id >= len(a.recentRows) {
		return
	}
	r := a.recentRows[id]
	if r.recent < 0 {
		a.recentCollapsed[r.group] = !r.collapsed
		a.refreshRows()
		return
	}
	a.OpenRecent(a.homeRecents[r.recent])
}

func (a *Screen) toggleRecentFavorite(r config.Recent) {
	for i := range a.opts.Prefs.Recents {
		if a.opts.Prefs.Recents[i].Path == r.Path {
			a.opts.Prefs.Recents[i].Favorite = !r.Favorite
			break
		}
	}
	a.ChangedRecents()
}

func (a *Screen) recentMenu(r config.Recent, positions ...fyne.Position) {
	menu := fyne.NewMenu("Estudio", fyne.NewMenuItem("Abrir estudio", func() { a.OpenRecent(r) }), fyne.NewMenuItem("Cambiar nombre visible", func() { a.EditRecent(r) }), fyne.NewMenuItem("Nombre del paciente en Welcome…", func() { a.EditPatient(a.PatientKey(r)) }), fyne.NewMenuItem("Añadir o quitar favorito", func() { a.toggleRecentFavorite(r) }), fyne.NewMenuItem("Abrir ubicación", func() {
		path := a.opts.Prefs.RecentPath(r)
		if r.Kind != "folder" {
			path = filepath.Dir(path)
		}
		if e := a.opts.App.OpenURL(recents.FileLocationURL(path, runtime.GOOS == "windows")); e != nil {
			a.opts.Notice("Ubicación no disponible")
		}
	}), fyne.NewMenuItem("Comparar con otro estudio", func() {
		a.opts.Choose("Comparar con otro estudio", false, func(paths []string) { a.opts.Compare(append([]string{a.opts.Prefs.RecentPath(r)}, paths...)) })
	}), fyne.NewMenuItem("Localizar origen…", func() {
		a.opts.Choose("Localizar origen", r.Kind == "folder", func(paths []string) {
			if len(paths) == 1 {
				a.RelocateRecent(r, paths[0])
			}
		})
	}))
	menu.Label = a.opts.Text(menu.Label)
	for _, item := range menu.Items {
		item.Label = a.opts.Text(item.Label)
	}
	pos := fyne.NewPos(200, 140)
	if len(positions) > 0 {
		pos = positions[0]
	}
	widget.ShowPopUpMenuAtPosition(menu, a.opts.Window.Canvas(), pos)
}

func (a *Screen) Refresh() {
	if a.List == nil {
		return
	}
	a.homeRecents = nil
	retained := make(map[string]bool, len(a.opts.Prefs.Recents))
	for _, recent := range a.opts.Prefs.Recents {
		retained[recent.Path] = true
	}
	for key := range a.recentPreviews {
		if !retained[key] {
			a.opts.Cancel("recent-preview:" + key)
			delete(a.recentPreviews, key)
		}
	}
	query := strings.Fields(strings.ToLower(a.Search.Text))
	for _, r := range a.opts.Prefs.Recents {
		if !recents.Show(r) {
			continue
		}
		a.requestPreview(r, false)
		if (!a.Favorites.Checked || r.Favorite) && a.matchesRecent(r, query) {
			a.homeRecents = append(a.homeRecents, r)
		}
	}
	a.sortRecents()
	a.refreshRows()
	a.refreshCounter()
	a.Empty.Hide()
	if len(a.homeRecents) == 0 {
		key := "Todavía no hay recientes"
		if len(query) > 0 {
			key = "No hay resultados"
		} else if a.Favorites.Checked {
			key = "Todavía no hay favoritos"
		}
		a.Empty.SetText(a.opts.Text(key))
		a.Empty.Show()
	}
}

func (a *Screen) OpenRecent(r config.Recent) {
	a.opts.OpenPaths([]string{a.opts.Prefs.RecentPath(r)}, r.Recursive)
}

func (a *Screen) ChangedRecents() {
	a.opts.RecentsChanged()
	a.Refresh()
	snapshot := slices.Clone(a.opts.Prefs.Recents)
	a.opts.Submit("save-recents", false, func(context.Context) {
		err := a.opts.Prefs.SaveRecents(snapshot)
		if err != nil {
			fyne.Do(func() {
				if !a.opts.Closed() {
					a.opts.Notice("Recientes temporales en memoria")
				}
			})
		}
	})
}

func (a *Screen) EditRecent(r config.Recent) {
	origin := r
	origin.Alias = ""
	a.editAccess("Editar estudio", "DICOM original", a.opts.Text(recents.Label(origin)), "Alias", r.Alias, "Eliminar estudio",
		"Se quitará este estudio de recientes.", components.ModalFolderIcon, recents.ValidateAlias, func(alias string) {
			for i := range a.opts.Prefs.Recents {
				if a.opts.Prefs.Recents[i].Path == r.Path {
					a.opts.Prefs.Recents[i].Alias = alias
				}
			}
			a.ChangedRecents()
		}, nil, func() {
			a.opts.Prefs.Recents = slices.DeleteFunc(a.opts.Prefs.Recents, func(item config.Recent) bool { return item.Path == r.Path })
			a.ChangedRecents()
		})
}

func (a *Screen) RelocateRecent(r config.Recent, path string) {
	ref := path
	if base := a.opts.Prefs.BaseDir(); base != "" {
		if rel, e := filepath.Rel(base, path); e == nil {
			ref = filepath.ToSlash(rel)
		}
	}
	for _, v := range a.opts.Prefs.Recents {
		if v.Path != r.Path && filepath.Clean(a.opts.Prefs.RecentPath(v)) == filepath.Clean(path) {
			a.opts.Notice("Ese origen ya está en recientes")
			return
		}
	}
	for i := range a.opts.Prefs.Recents {
		if a.opts.Prefs.Recents[i].Path == r.Path {
			a.opts.Prefs.Recents[i].Path = ref
		}
	}
	a.opts.Cancel("recent-preview:" + r.Path)
	delete(a.recentPreviews, r.Path)
	a.ChangedRecents()
}

func RecentLabel(r config.Recent) string { return recents.Label(r) }
