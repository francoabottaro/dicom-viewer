package welcome

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
)

// MountLauncher displays Welcome as the window content before the viewer exists.
func (a *Screen) MountLauncher() fyne.CanvasObject {
	content := a.Build()
	window := a.opts.Window
	window.SetPadded(false)
	a.UpdateLauncherTitle()
	window.SetContent(content)
	window.Resize(Size)
	window.CenterOnScreen()
	return content
}

func (a *Screen) UpdateLauncherTitle() {
	a.opts.Window.SetTitle("DICOM Viewer · " + a.opts.Text("Bienvenida"))
}

// BindLauncher wires native events while Welcome occupies the window.
func (s *Screen) BindLauncher(actions LauncherActions) {
	window := s.opts.Window
	for _, v := range []struct {
		mod    fyne.KeyModifier
		folder bool
	}{{fyne.KeyModifierShortcutDefault, false}, {fyne.KeyModifierShortcutDefault | fyne.KeyModifierShift, true}} {
		window.Canvas().AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyO, Modifier: v.mod}, func(fyne.Shortcut) { actions.Pick(v.folder) })
	}
	window.SetCloseIntercept(func() {
		actions.Close()
		window.SetCloseIntercept(nil)
		window.Close()
	})
	window.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		var paths []string
		for _, uri := range uris {
			if uri.Scheme() == "file" {
				paths = append(paths, uri.Path())
			}
		}
		actions.Open(paths)
	})
}

// BindSearch keeps the shortcut registered while Welcome is mounted in either role.
func (s *Screen) BindSearch(isFront func() bool) {
	c := s.opts.Window.Canvas()
	c.AddShortcut(&desktop.CustomShortcut{KeyName: fyne.KeyF, Modifier: fyne.KeyModifierShortcutDefault}, func(fyne.Shortcut) {
		if isFront() {
			c.Focus(s.Search)
		}
	})
}
