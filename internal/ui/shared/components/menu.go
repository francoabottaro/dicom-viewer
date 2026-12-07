package components

import "fyne.io/fyne/v2"

func Submenu(m *fyne.Menu) *fyne.MenuItem {
	i := fyne.NewMenuItem(m.Label, nil)
	i.ChildMenu = m
	return i
}
