package library

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/app/session"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// Host contains the workspace operations used by the library dialogs.
type Host struct {
	Window                                               fyne.Window
	Prefs                                                *config.Store
	Images                                               *session.Images
	Sources                                              *filesystem.Manager
	ActiveItem                                           func() *filesystem.Item
	Catalog                                              func() []filesystem.Item
	InMPR, Closed                                        func() bool
	Choose                                               func(string, bool, func([]string))
	Open                                                 func([]string)
	ShowHome                                             func()
	SubmitBackground                                     func(string, bool, func(context.Context))
	ActivityText                                         func(string, string)
	Message, Notice                                      func(string)
	Text                                                 func(string) string
	Label                                                func(string) *widget.Label
	Button                                               func(string, func()) *widget.Button
	RefreshLibrary, CloseStudy, Location, LibraryChanged func()
}

type Controller struct {
	host Host
	busy bool
}

func New(host Host) *Controller { return &Controller{host: host} }

func (a *Controller) Scope(scope string, selected map[string]bool) []filesystem.Item {
	return usecase.Scope(a.host.Catalog(), a.host.ActiveItem(), scope, selected)
}
