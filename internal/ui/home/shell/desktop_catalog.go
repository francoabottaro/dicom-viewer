package shell

import (
	"path/filepath"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/library"
)

func (a *Desktop) filter() {
	if a.closed || a.browser == nil {
		return
	}
	a.index()
	models := a.seriesModels
	if a.studyScope != "" {
		var scoped []browser.SeriesItem
		for _, model := range models {
			if model.StudyID == a.studyScope {
				scoped = append(scoped, model)
			}
		}
		if len(scoped) > 0 {
			models = scoped
		} else {
			a.studyScope = ""
		}
	}
	a.items = a.browser.RebuildModels(models, a.query)
	a.nodes = library.BuildCatalogTree(a.items, false)
	_, image := a.nodes.Images[a.selection]
	_, folder := a.nodes.Folders[a.selection]
	if !image && !folder {
		a.selection = ""
	}
	a.refreshSeriesActive()
	a.syncPatientTabs()
	a.syncFilmstrip()
	a.refreshWindowTitle()
	for _, p := range a.panes {
		if p != nil {
			p.RefreshFrameCounter()
		}
	}
}

func (a *Desktop) refreshSeriesActive() {
	if a.browser != nil {
		a.browser.SetActive(a.panes[a.active].Item)
	}
}

func (a *Desktop) selectSeries(series browser.SeriesItem) {
	p := a.panes[a.active]
	var first *filesystem.Item
	for _, item := range series.Items {
		if !a.browser.IncludesFolder(item) {
			continue
		}
		if p.Item != nil && item.RecordKey() == p.Item.RecordKey() {
			a.selectRecord(item.RecordKey())
			return
		}
		if first == nil || first.Opaque && !item.Opaque {
			first = &item
		}
	}
	if first != nil {
		a.selectRecord(first.RecordKey())
	}
}

func (a *Desktop) selectRecord(key string) {
	a.loadRecord(key, true)
}

func (a *Desktop) loadRecord(key string, remember bool) {
	if a.activeMPR != nil {
		a.show2D()
	}
	if item, ok := a.index().Lookup(key); ok {
		if study := usecase.StudyKey(item); a.studyScope != "" && study != a.studyScope {
			a.studyScope = study
			a.filter()
			a.refreshStudyExplorer()
		}
		a.selection = key
		p := a.panes[a.active]
		p.SelectItem(item)
		if item.Local && remember && !a.prefs.IsTemporary(item.Root) {
			kind := "dicom"
			if item.Member != "" {
				kind = "zip"
			}
			a.prefs.Remember(filepath.Join(item.Root, item.Name), kind, a.prefs.Recursive)
			a.welcome.ChangedRecents()
		}
		a.win.Canvas().Focus(p)
		a.status()
		return
	}
}

func (a *Desktop) updateRecord(i filesystem.Item) {
	opposite := i
	opposite.Local = !i.Local
	key, version := i.RecordKey(), i.ImageKey()
	previous, exists := a.known[key]
	other, openedTwice := a.known[opposite.RecordKey()]
	if !exists {
		a.catalog = append(a.catalog, i)
		a.invalidateCatalog()
	}
	a.known[key] = version
	if (!exists || previous == version) && (!openedTwice || other == version) {
		return
	}
	a.annotationStore.Forget(i.Key())
	for _, m := range a.mprTabs {
		for _, source := range m.Sources {
			if source.Key() == i.Key() && source.ImageKey() != version {
				a.closeMPRView(m, false)
				a.message("La serie cambió: vuelva a abrir MPR para reconstruirla")
				break
			}
		}
	}
	for n, old := range a.catalog {
		if old.Key() != i.Key() || old.ImageKey() == version {
			continue
		}
		updated := i
		a.releaseSource(old)
		updated.Local = old.Local
		updated.Root, updated.Name = old.Root, old.Name
		a.catalog[n] = updated
		a.invalidateCatalog()
		a.known[old.RecordKey()] = version
		a.worker.Cancel("thumb" + old.ImageKey())
		delete(a.pending, old.ImageKey())
		delete(a.thumbs, old.ImageKey())
		delete(a.thumbFailed, old.ImageKey())
		for _, p := range a.panes {
			if p.Item != nil && p.Item.RecordKey() == old.RecordKey() {
				p.ShowItem(updated, p.Navigation)
			}
		}
	}
}

func (a *Desktop) replaceLibrary(seen map[string]bool) {
	keep := a.catalog[:0]
	for _, i := range a.catalog {
		if !i.Local || seen[i.Key()] {
			keep = append(keep, i)
		} else {
			delete(a.known, i.RecordKey())
			a.releaseSource(i)
			delete(a.thumbs, i.ImageKey())
			delete(a.thumbFailed, i.ImageKey())
			a.worker.Cancel("thumb" + i.ImageKey())
			delete(a.pending, i.ImageKey())
			for _, p := range a.panes {
				if p.Item != nil && p.Item.RecordKey() == i.RecordKey() {
					p.Clear()
				}
			}
		}
	}
	clear(a.catalog[len(keep):])
	a.catalog = keep
	a.invalidateCatalog()
	a.filter()
}
