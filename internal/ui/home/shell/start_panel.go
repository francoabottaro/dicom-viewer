package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

// StartPanel owns the in-session overlay. The caller retains ownership of its content.
type StartPanel struct {
	*widget.PopUp
	preferred fyne.Size
	layer     fyne.CanvasObject
}

func newStartPanel(content fyne.CanvasObject, canvas fyne.Canvas, preferred fyne.Size) *StartPanel {
	// The launcher may have hidden the shared view during the transition.
	content.Show()
	popup := widget.NewPopUp(content, canvas)
	popup.Hide()
	return &StartPanel{PopUp: popup, preferred: preferred}
}

func (p *StartPanel) Show() {
	first := !p.Visible()
	available := p.Canvas.Size()
	p.Resize(fyne.NewSize(min(p.preferred.Width, available.Width-40), min(p.preferred.Height, available.Height-60)))
	p.PopUp.Show()
	if first {
		p.layer = p.Canvas.Overlays().Top()
	}
}

func (p *StartPanel) Hide() {
	p.PopUp.Hide()
	p.layer = nil
}

// IsFront prevents Home shortcuts from stealing focus from a dialog above it.
func (p *StartPanel) IsFront() bool {
	return p.Visible() && p.layer != nil && p.Canvas.Overlays().Top() == p.layer
}
