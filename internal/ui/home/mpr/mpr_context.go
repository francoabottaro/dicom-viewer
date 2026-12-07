package mprview

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/config"
)

// mprHost connects MPR rendering and controls to the workspace.
type MprHost struct {
	Win                                 fyne.Window
	Driver                              fyne.Driver
	Prefs                               *config.Store
	Engine                              *imaging.Engine
	Worker                              *worker.Worker
	Closed                              func() bool
	IsActive                            func(*MprTab) bool
	SetAccessory                        func(*container.TabItem, fyne.CanvasObject)
	SubmitBackground                    func(string, bool, func(context.Context))
	CancelBackground                    func(string)
	ActivityText                        func(string, string)
	Message                             func(string)
	RefreshImageControls, RefreshFooter func()
	Text                                func(string) string
	NewLabel                            func(string) *widget.Label
	NewButton                           func(string, func()) *widget.Button
	Present                             func(func(*mpr.State)) bool
}
