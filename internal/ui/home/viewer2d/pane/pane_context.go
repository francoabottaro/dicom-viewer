package pane

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/app/session"
	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// paneHost provides view resources and explicit events. A pane never reads
// Desktop's fields or mutates another pane; the desktop coordinates those events.
// Services are shared; getters read current UI state instead of capturing it.
type PaneHost struct {
	Win              fyne.Window
	Driver           fyne.Driver
	Prefs            *config.Store
	Images           *session.Images
	Sources          *filesystem.Manager
	Engine           *imaging.Engine
	Annotations      *measurement.Store
	Worker           *worker.Worker
	Closed           func() bool
	Tool, Measure    func() string
	Active           func() int
	Catalog          func() []filesystem.Item
	FramePosition    func(filesystem.Item) (int, int)
	Rendered         func(*Pane)
	Known            func(string) string
	HideHome         func()
	Activate         func(int)
	Expand           func()
	Navigate         func(int)
	NextSeriesItem   func(filesystem.Item, int) (filesystem.Item, bool)
	OpenPatient      func(filesystem.Item)
	SyncNavigation   func(*Pane)
	SyncGeometry     func(*Pane, bool, bool)
	SyncPresentation func(*Pane, DisplayChange)
	MarksChanged     func(*Pane)
	TrackWork        func(string, bool, string, func(context.Context))
	CancelBackground func(string)
	ActivityText     func(string, string)
	Status           func()
	Message          func(string)
	Tr, Canonical    func(string) string
	NewButton        func(string, func()) *widget.Button
	Actions          func() *fyne.Menu
	ShowHelpMenu     func(*fyne.Menu, fyne.Position)
}
