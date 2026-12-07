package welcome

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

func (a *Screen) welcomeMenu() {
	menu := fyne.NewMenu(a.opts.Text("Acciones"), fyne.NewMenuItem(a.opts.Text("Abrir archivo DICOM…"), func() { a.opts.Choose(a.opts.Text("Abrir DICOM"), false, a.opts.Open) }), fyne.NewMenuItem(a.opts.Text("Abrir DICOMDIR…"), func() { a.opts.Choose(a.opts.Text("Abrir DICOMDIR"), false, a.opts.Open) }))
	widget.ShowPopUpMenuAtPosition(menu, a.opts.Window.Canvas(), fyne.NewPos(24, 100))
}
