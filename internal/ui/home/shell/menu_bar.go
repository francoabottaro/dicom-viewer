package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"
)

func (a *Desktop) newMenuBar() fyne.CanvasObject {
	bar := container.New(layout.NewCustomPaddedHBoxLayout(0))
	for index, key := range []string{"Archivo", "Imagen", "Ver"} {
		button := a.newButton(key, nil)
		button.Importance = widget.LowImportance
		button.OnTapped = func() {
			a.helpDelay.Immediate("")
			a.renderHelp("")
			canvas := a.win.Canvas()
			popup := widget.NewPopUpMenu(a.menu().Items[index], canvas)
			popup.OnDismiss = func() {
				popup.Hide()
				canvas.Focus(button)
			}
			popup.ShowAtRelativePosition(fyne.NewPos(0, button.Size().Height), button)
		}
		bar.Add(button)
	}
	// A window menu makes the Fyne desktop driver append a quit command.
	// Mount the bar in the content so Archivo contains only its file actions.
	notice := a.newLabel("Sin validación para diagnóstico clínico")
	notice.Alignment = fyne.TextAlignTrailing
	notice.Truncation = fyne.TextTruncateEllipsis
	return surface(container.NewBorder(nil, nil, bar, nil, notice), "menubar")
}
