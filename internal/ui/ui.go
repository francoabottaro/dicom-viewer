// Package ui exposes the desktop entry points. Components live in subpackages;
// the public entry owns startup and the workspace shell coordinates its views.
package ui

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/home/shell"
)

// Desktop is the application window and its session coordinator.
type Desktop = shell.Desktop

// New creates the viewer immediately, preserving the desktop entry point.
func New(app fyne.App, prefs *config.Store) *Desktop { return shell.New(app, prefs) }

// NewLauncher builds the welcome screen and creates clinical views on demand.
func NewLauncher(app fyne.App, prefs *config.Store) *Desktop { return shell.NewLauncher(app, prefs) }

// Run starts in Bienvenida without paths, or directly in the workspace with paths.
func Run(prefs *config.Store, paths []string, warning error) {
	application := app.NewWithID("org.dicomviewer.desktop")
	var window *Desktop
	if len(paths) == 0 {
		window = NewLauncher(application, prefs)
	} else {
		window = New(application, prefs)
	}
	if warning != nil {
		window.Notice(warning.Error())
	}
	application.Lifecycle().SetOnStarted(func() {
		fyne.Do(func() { window.Start(paths) })
	})
	window.Window().ShowAndRun()
	window.Close()
	window.Wait()
}
