package welcome

import (
	"dicomviewer/internal/ui/welcome/recents"
	"fyne.io/fyne/v2"
)

func (a *Screen) editAccess(title, originalLabel, original, field, value, removeText, confirmation string, icon fyne.Resource,
	validate func(string) error, onSave func(string), canRemove func() bool, onRemove func()) {
	editor := recents.Editor{Window: a.opts.Window, Text: a.opts.Text, NewLabel: a.opts.NewLabel, NewButton: a.opts.NewButton}
	editor.EditAccess(title, originalLabel, original, field, value, removeText, confirmation, icon, validate, onSave, canRemove, onRemove)
}
