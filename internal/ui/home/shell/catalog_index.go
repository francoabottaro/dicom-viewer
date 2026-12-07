package shell

import (
	"dicomviewer/internal/app/session"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
)

func (a *Desktop) invalidateCatalog() { a.catalogIndex = nil; a.seriesModels = nil }
func (a *Desktop) index() *session.Catalog {
	// The address/length check also supports test harnesses replacing the catalog.
	same := len(a.indexedCatalog) == len(a.catalog)
	if same && len(a.catalog) > 0 {
		same = &a.indexedCatalog[0] == &a.catalog[0]
	}
	if a.catalogIndex == nil || !same {
		a.catalogIndex = session.NewCatalog(a.catalog)
		a.indexedCatalog = a.catalog
		a.seriesModels = browser.BuildSeriesGroups(a.catalogIndex.Groups)
	}
	return a.catalogIndex
}
func (a *Desktop) framePosition(item filesystem.Item) (int, int) { return a.index().Position(item) }
