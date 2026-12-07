package welcome

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// Options connects user actions and existing bounded workers to this screen.
// Callbacks that change controls run on the Fyne thread.
type Options struct {
	App         fyne.App
	Window      fyne.Window
	Prefs       *config.Store
	Sources     *filesystem.Manager
	Engine      *imaging.Engine
	Text        func(string) string
	Language    func() string
	SetLanguage func(string)

	NewLabel        func(string) *widget.Label
	NewButton       func(string, func()) *widget.Button
	Submit          func(string, bool, func(context.Context))
	SubmitAliases   func(string, bool, func(context.Context))
	Cancel          func(string)
	Closed, Visible func() bool
	Open            func([]string)
	OpenPaths       func([]string, bool)
	Choose          func(string, bool, func([]string))
	Compare         func([]string)
	Notice          func(string)
	SaveDisplay     func()
	RecentsChanged  func()
	AliasesChanged  func()
}

// LauncherActions connect the native launcher window to the owning application.
type LauncherActions struct {
	Pick  func(folder bool)
	Close func()
	Open  func([]string)
}
