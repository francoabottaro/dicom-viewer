package shell

import (
	"context"

	"fyne.io/fyne/v2/widget"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/library"
)

func (a *Desktop) initLibrary() {
	a.library = library.New(library.Host{
		Window: a.win, Prefs: a.prefs, Images: a.images, Sources: a.sources,
		ActiveItem: func() *filesystem.Item { return a.panes[a.active].Item },
		Catalog:    func() []filesystem.Item { return a.catalog },
		InMPR:      func() bool { return a.activeMPR != nil },
		Closed:     func() bool { return a.closed },
		Choose:     a.choose, Open: a.Open, ShowHome: a.showHome,
		SubmitBackground: func(key string, front bool, run func(context.Context)) { a.submitBackground(key, front, run) },
		ActivityText:     a.activityText, Message: a.message, Notice: a.Notice, Text: a.tr,
		Label: a.newLabel, Button: func(text string, action func()) *widget.Button { return a.newButton(text, action) },
		RefreshLibrary: a.RefreshLibrary, CloseStudy: a.closeStudy, Location: a.location,
		LibraryChanged: func() {
			a.replaceLibrary(map[string]bool{})
			a.RefreshLibrary()
		},
	})
}
func (a *Desktop) forget() {
	if a.activeMPR != nil {
		a.closeMPR(a.activeMPR)
		return
	}
	p := a.panes[a.active]
	if p.Item == nil {
		return
	}
	key := usecase.StudyKey(*p.Item)
	a.closeStudy()
	keep := a.catalog[:0]
	for _, i := range a.catalog {
		if usecase.StudyKey(i) == key {
			delete(a.known, i.RecordKey())
		} else {
			keep = append(keep, i)
		}
	}
	clear(a.catalog[len(keep):])
	a.catalog = keep
	a.invalidateCatalog()
	a.filter()
	a.message("Referencia quitada de esta sesión")
}
