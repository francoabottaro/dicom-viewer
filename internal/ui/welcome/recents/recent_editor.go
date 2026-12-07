package recents

import (
	"errors"
	"strings"
	"unicode/utf8"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
)

func ValidateAlias(value string) error {
	if len(value) > 256 || !utf8.ValidString(value) || strings.ContainsAny(value, "\r\n\x00") {
		return errors.New("Use un alias de una línea y hasta 256 bytes")
	}
	return nil
}

// Editor builds the recent and patient alias form with the current Welcome style.
type Editor struct {
	Window    fyne.Window
	Text      func(string) string
	NewLabel  func(string) *widget.Label
	NewButton func(string, func()) *widget.Button
}

func (a Editor) EditAccess(title, originalLabel, original, field, value, removeText, confirmation string, icon fyne.Resource,
	validate func(string) error, onSave func(string), canRemove func() bool, onRemove func()) {
	entry := widget.NewEntry()
	entry.SetPlaceHolder(a.Text(field))
	entry.SetText(value)
	entry.AlwaysShowValidationError = true
	entry.Validator = func(raw string) error {
		if err := validate(strings.TrimSpace(raw)); err != nil {
			return errors.New(a.Text(err.Error()))
		}
		return nil
	}
	var modal *components.Modal
	save := a.NewButton("Guardar", func() {
		if entry.Validate() == nil {
			onSave(strings.TrimSpace(entry.Text))
			modal.Hide()
		}
	})
	save.SetIcon(theme.DocumentSaveIcon())
	save.Importance = widget.HighImportance
	entry.SetOnValidationChanged(func(err error) {
		if err != nil {
			save.Disable()
		} else {
			save.Enable()
		}
	})
	entry.OnSubmitted = func(string) { save.OnTapped() }
	remove := components.NewModalDanger(a.Text(removeText), func() {
		if canRemove != nil && !canRemove() {
			dialog.ShowInformation(a.Text(removeText), a.Text("Espere a que terminen de leerse los recientes."), a.Window)
			return
		}
		dialog.NewCustomConfirm(a.Text(removeText), a.Text("Eliminar"), a.Text("Cancelar"),
			a.NewLabel(confirmation), func(yes bool) {
				if yes {
					onRemove()
					modal.Hide()
				}
			}, a.Window).Show()
	})
	form := container.New(layout.NewFormLayout(), components.ModalCaption(a.NewLabel(originalLabel)),
		components.ModalBadge(original, icon), components.ModalCaption(a.NewLabel(field)), entry)
	cancel := a.NewButton("Cancelar", func() { modal.Hide() })
	modal = components.NewModal(a.Window, a.Text(title), a.Text("Cerrar"), form, remove, container.NewHBox(cancel, save), nil)
	modal.Show(fyne.NewSize(510, 0))
	a.Window.Canvas().Focus(entry)
}
