package shell

import (
	"context"
	"fmt"
	"os"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
)

func (a *Desktop) RefreshLibrary() {
	clear(a.thumbFailed)
	a.resetCache()
	a.scan(a.prefs.LibraryRoots(), true)
}

func (a *Desktop) Open(paths []string) {
	a.recentCompare = nil
	a.openPaths(paths, a.prefs.Recursive)
}

func (a *Desktop) openPaths(paths []string, recursive bool) {
	if len(paths) > 0 && !a.closed {
		a.welcome.CancelPreviews()
		a.show2D()
		clear(a.dismissedPatients)
		clear(a.thumbFailed)
		if !a.viewerReady {
			a.continueToViewer()
		}
		wasScoped := a.studyScope != ""
		hadFolder := a.browser.ResetFolder()
		a.studyScope = ""
		if (wasScoped || hadFolder) && a.search.Text == "" {
			a.filter()
		}
		a.search.SetText("")
		if wasScoped {
			a.refreshStudyExplorer()
		}
		a.scanSources(paths, false, recursive)
	}
}

func (a *Desktop) scan(paths []string, local bool) {
	a.scanSources(paths, local, local || a.prefs.Recursive)
}

func (a *Desktop) scanSources(paths []string, local, recursive bool) {
	if len(paths) == 0 || a.closed {
		return
	}
	key := "scan"
	counter := &a.scanID
	if local {
		key = "library"
		counter = &a.libraryID
	}
	*counter++
	id := *counter
	limits := a.prefs.ZIP
	seen := map[string]bool{}
	a.message("Buscando estudios…")
	a.submitBackground(key, false, func(ctx context.Context) {
		if local {
			if paths[0] == "" {
				fyne.Do(func() {
					if !a.closed && *counter == id {
						a.message("Seleccione la carpeta de biblioteca en Archivo")
					}
				})
				return
			}
			if _, e := os.Stat(paths[0]); os.IsNotExist(e) {
				fyne.Do(func() {
					if !a.closed && *counter == id {
						a.replaceLibrary(seen)
						a.message("Biblioteca vacía")
					}
				})
				return
			}
		}
		var last filesystem.Progress
		var err error
		var recentSources []config.Recent
		published := 0
		totalVisited, totalSkipped := 0, 0
		for _, source := range paths {
			found, zipped := false, false
			err = a.sources.Scan(ctx, []string{source}, recursive, limits, func(p filesystem.Progress) {
				found = found || len(p.Items) > 0
				for _, item := range p.Items {
					zipped = zipped || item.Member != ""
				}
				p.Visited += totalVisited
				p.Skipped += totalSkipped
				if p.LastError == nil {
					p.LastError = last.LastError
				}
				last = p
				fyne.DoAndWait(func() {
					if a.closed || *counter != id {
						return
					}
					for _, i := range p.Items {
						i.Local = local

						seen[i.Key()] = true
						a.updateRecord(i)
					}
					if len(p.Items) > 0 {
						if published == 0 || len(a.catalog) >= max(32, published*2) {
							a.filter()
							published = len(a.catalog)
						}
						if !local && a.activeMPR == nil && a.panes[a.active].Item == nil {
							for _, item := range p.Items {
								if !a.dismissedPatients[browser.OriginID(item)] {
									a.selectRecord(item.RecordKey())
									break
								}
							}
						}
					}
					progress := fmt.Sprintf("Leyendo estudios · Revisados %d · Omitidos %d", p.Visited, p.Skipped)
					a.activityText(key, progress)
					a.message(progress)
				})
			})
			totalVisited, totalSkipped = last.Visited, last.Skipped
			if err != nil {
				break
			}
			if found && !local {
				if st, statErr := os.Stat(source); statErr == nil {
					kind := "dicom"
					if st.IsDir() {
						kind = "folder"
					} else if zipped {
						kind = "zip"
					}
					recentSources = append(recentSources, config.Recent{Path: source, Kind: kind, Recursive: recursive})
				}
			}
		}
		fyne.Do(func() {
			if a.closed || *counter != id || err != nil {
				return
			}
			if local {
				a.replaceLibrary(seen)
			}
			for _, source := range recentSources {
				a.prefs.Remember(source.Path, source.Kind, source.Recursive)
				for _, r := range a.prefs.Recents {
					if a.prefs.RecentPath(r) == source.Path {
						a.welcome.InvalidatePreview(r.Path)
					}
				}
			}
			if len(recentSources) > 0 {
				a.welcome.ChangedRecents()
			} else if !local {
				a.message("No se encontraron objetos DICOM. Compruebe la ubicación y los permisos")
				return
			}
			filesystem.Sort(a.catalog)
			a.invalidateCatalog()
			a.filter()
			if !local && len(a.recentCompare) > 0 {
				a.finishWelcomeComparison(seen)
			}
			if !local && a.home.Visible() {
				for _, item := range a.items {
					if item.Local == local && seen[item.Key()] {
						a.refreshSeriesActive()
						a.selectRecord(item.RecordKey())
						break
					}
				}
			}
			summary := fmt.Sprintf("%d imágenes  ·  %d omitidos", len(seen), last.Skipped)
			if last.LastError != nil {
				summary += "  ·  " + last.LastError.Error()
			}
			a.message(summary)
		})
	})
}
