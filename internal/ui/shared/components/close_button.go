package components

import (
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

// CloseButton shows a compact cross with a localized accessible label.
type CloseButton struct {
	widget.Button
	label   string
	hovered bool
}

func NewCloseButton(label string, action func()) *CloseButton {
	button := &CloseButton{
		Button: widget.Button{Text: "×", OnTapped: action},
		label:  label,
	}
	button.ExtendBaseWidget(button)
	return button
}

func (b *CloseButton) AccessibilityLabel() string { return b.label }

func (b *CloseButton) MouseIn(e *desktop.MouseEvent) {
	b.hovered = true
	b.Button.MouseIn(e)
}

func (b *CloseButton) MouseOut() {
	b.hovered = false
	b.Button.MouseOut()
}
