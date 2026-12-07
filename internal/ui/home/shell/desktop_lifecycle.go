package shell

import (
	"log/slog"
	"maps"
	"slices"

	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/library"
)

func (a *Desktop) cancel() {
	if a.activeMPR != nil {
		a.closeMPR(a.activeMPR)
		return
	}
	a.scanID++
	a.cancelBackground("scan")
	a.libraryID++
	a.cancelBackground("library")
	p := a.panes[a.active]
	p.Version++
	p.RenderValid = false
	a.cancelBackground(p.Key())
	a.worker.Cancel(p.Key() + "-prefetch")
	p.Points = nil
	p.Preview = nil
	p.OverlayMarks()
	a.message("Operación cancelada")
}

func (a *Desktop) closeStudy() {
	if a.activeMPR != nil {
		a.closeMPR(a.activeMPR)
		return
	}
	p := a.panes[a.active]
	if p.Item != nil {
		a.closePatient(browser.OriginID(*p.Item))
	}
}

func (a *Desktop) Close() {
	if a.closed {
		return
	}
	a.recentSnapshot = slices.Clone(a.prefs.Recents)
	a.patientAliasSnapshot = maps.Clone(a.prefs.PatientAliases)
	a.closed = true
	if a.imageControls != nil {
		a.imageControls.Reset()
	}
	a.annotationStore.Clear()
	if a.unsubscribeLanguage != nil {
		a.unsubscribeLanguage()
	}
	if a.helpDelay != nil {
		a.helpDelay.Close()
	}
	if a.helpMenu != nil {
		a.helpMenu.Hide()
	}
	if a.tutorial != nil {
		a.tutorial.close(false)
	}
	for _, m := range a.mprTabs {
		a.closeMPR(m)
	}
	a.home.Hide()
	clear(a.activities)
	setActivityRunning(a.spinner, false)
	setActivityRunning(a.welcome.Spinner, false)
	a.scanner.Close()
	a.worker.Close()
	for _, p := range a.panes {
		if p != nil {
			p.Clear()
		}
	}
	if a.browser != nil {
		a.browser.Clear()
	}
	if a.filmstrip != nil {
		a.filmstrip.Clear()
	}
	a.items = nil
	a.nodes = library.CatalogTree{}
	a.catalog = nil
	a.invalidateCatalog()
	a.indexedCatalog = nil
	clear(a.known)
	clear(a.thumbs)
	if a.viewerReady {
		a.resetCache()
	}
}

func (a *Desktop) Wait() {
	a.scanner.Wait()
	a.worker.Wait()
	if err := a.sources.Close(); err != nil {
		slog.Warn("No se pudo completar la limpieza de la caché temporal")
	}
	if a.recentsDirty {
		_ = a.prefs.SaveRecents(a.recentSnapshot)
	}
	if a.patientAliasesDirty {
		_ = a.prefs.SavePatientAliases(a.patientAliasSnapshot)
	}
	if err := a.prefs.Close(); err != nil {
		slog.Warn("No se pudo limpiar el almacenamiento temporal de la sesión")
	}
}
