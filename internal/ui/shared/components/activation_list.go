package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type ActivationList struct {
	*widget.List
	OnOpen func()
}

func NewActivationList(length func() int, create func() fyne.CanvasObject, update func(widget.ListItemID, fyne.CanvasObject)) *ActivationList {
	l := &ActivationList{List: &widget.List{Length: length, CreateItem: create, UpdateItem: update}}
	l.ExtendBaseWidget(l)
	return l
}

func (l *ActivationList) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter {
		if l.OnOpen != nil {
			l.OnOpen()
		}
		return
	}
	l.List.TypedKey(e)
}
