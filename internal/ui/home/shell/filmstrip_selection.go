package shell

import (
	"dicomviewer/internal/infra/filesystem"
)

func (a *Desktop) syncFilmstrip() {
	if a.filmstrip == nil || a.closed || a.activeMPR != nil {
		return
	}
	p := a.panes[a.active]
	var items []filesystem.Item
	key := ""
	if p.Item != nil {
		key = p.Item.RecordKey()
		items = a.index().Series(*p.Item)
	}
	a.filmstrip.SetItems(items, key)
}
