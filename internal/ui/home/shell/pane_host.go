package shell

import (
	"context"

	"dicomviewer/internal/infra/filesystem"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *Desktop) paneHost() *viewpane.PaneHost {
	return &viewpane.PaneHost{Win: a.win, Driver: a.fyne.Driver(), Prefs: a.prefs, Images: a.images,
		Sources: a.sources, Engine: a.engine, Annotations: a.annotationStore, Worker: a.worker,
		Closed: func() bool { return a.closed }, Tool: func() string { return a.tool }, Measure: func() string { return a.measure }, Active: func() int { return a.active },
		Catalog: func() []filesystem.Item { return a.catalog }, FramePosition: a.framePosition, Rendered: a.rendered, Known: func(key string) string { return a.known[key] },
		HideHome: func() {
			if a.home != nil {
				a.home.Hide()
			}
		}, Activate: a.activate, Expand: a.expand, Navigate: a.navigate,
		NextSeriesItem: a.nextSeriesItem, OpenPatient: a.openPatient, SyncNavigation: a.syncNavigation,
		SyncGeometry: a.syncGeometry, SyncPresentation: a.syncPresentation, MarksChanged: a.syncMarks,
		TrackWork: func(key string, front bool, label string, run func(context.Context)) {
			a.trackWork(a.worker, key, front, label, run)
		},
		CancelBackground: a.cancelBackground, ActivityText: a.activityText, Status: a.status, Message: a.message,
		Tr: a.tr, Canonical: a.canonical, NewButton: a.newButton, Actions: a.contextActions, ShowHelpMenu: a.showContextMenu,
	}
}
