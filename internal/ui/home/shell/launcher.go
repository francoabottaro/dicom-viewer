package shell

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/welcome"
)

// NewLauncher creates only the welcome controls. The desktop is built on demand
// in the same native window after the user chooses an origin.
func NewLauncher(app fyne.App, prefs *config.Store) *Desktop {
	a := newDesktop(app, prefs)
	a.home = a.welcome.MountLauncher()
	a.welcome.BindLauncher(welcome.LauncherActions{Pick: a.picker, Close: a.Close, Open: a.Open})
	return a
}
