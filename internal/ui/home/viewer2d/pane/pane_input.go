package pane

import (
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
)

// Activate before a subsequent click on the series list. Fyne defers Tapped
// while distinguishing a single click from a double click on this widget.
func (p *Pane) MouseDown(ev *desktop.MouseEvent) {
	if ev.Button == desktop.MouseButtonPrimary {
		p.host.Win.Canvas().Focus(p)
		p.host.Activate(p.Id)
		if p.host.Tool() == "Mediciones" && p.Img != nil && p.host.Measure() != "Texto" && p.TextAt(ev.Position) < 0 {
			// Capture every point before Fyne merges quick clicks into DoubleTapped.
			p.SuppressTap = true
			p.MeasureAt(ev.Position)
		}
	}
}

func (p *Pane) MouseUp(*desktop.MouseEvent) {}

func (p *Pane) Tapped(ev *fyne.PointEvent) {
	if p.SuppressTap {
		p.SuppressTap = false
		return
	}
	p.host.Win.Canvas().Focus(p)
	p.host.Activate(p.Id)
	if p.Img == nil {
		return
	}
	if index := p.markAt(ev.Position); p.host.Tool() != "Mediciones" && index >= 0 {
		p.SelectedMark = index
		if p.Marks[index].Kind == "Texto" {
			p.editText(index, viewport.Point{})
		}
		p.OverlayMarks()
		return
	}
	if p.host.Tool() == "Mediciones" {
		p.MeasureAt(ev.Position)
	} else if p.host.Tool() == "Mover" {
		if index := p.TextAt(ev.Position); index >= 0 {
			p.editText(index, viewport.Point{})
		}
	}
}

func (p *Pane) imagePoint(pos fyne.Position) (viewport.Point, bool) {
	pt := p.Mapping().Inverse(viewport.Point{X: float64(pos.X), Y: float64(pos.Y)})
	return pt, pt.X >= -.5 && pt.Y >= -.5 && pt.X < float64(p.Img.Width)-.5 && pt.Y < float64(p.Img.Height)-.5
}

func (p *Pane) DoubleTapped(ev *fyne.PointEvent) {
	if p.host.Tool() == "Mediciones" {
		// MouseDown already captured both points. A touch driver can send this
		// without MouseDown, so use its tap position without expanding the view.
		p.Tapped(ev)
		return
	}
	p.host.Activate(p.Id)
	p.host.Expand()
}

func (p *Pane) TappedSecondary(e *fyne.PointEvent) {
	p.host.Activate(p.Id)
	menu := p.host.Actions()
	if p.Img != nil {
		if index := p.TextAt(e.Position); index >= 0 {
			menu = fyne.NewMenu("Texto",
				fyne.NewMenuItem("Editar texto…", func() { p.editText(index, viewport.Point{}) }),
				fyne.NewMenuItem("Eliminar texto", func() { p.deleteText(index); p.OverlayMarks() }))
		}
	}
	if p.Img != nil {
		if index := p.markAt(e.Position); index >= 0 {
			p.SelectedMark = index
			menu = p.MeasurementMenu(index)
		}
	}
	p.host.ShowHelpMenu(menu, e.AbsolutePosition)
}

func (p *Pane) Dragged(e *fyne.DragEvent) {
	p.host.Activate(p.Id)
	if p.Img == nil {
		return
	}
	dx, dy := float64(e.Dragged.DX), float64(e.Dragged.DY)
	switch p.host.Tool() {
	case "Mediciones":
		if len(p.Points) == 0 || p.host.Measure() == "Texto" {
			return
		}
		if pt, valid := p.imagePoint(e.Position); valid {
			p.Preview = &pt
			p.OverlayMarks()
		}
		return
	case "Mover":
		p.View.PanX += dx
		p.View.PanY += dy
		p.host.SyncGeometry(p, false, true)
	case "Zoom":
		p.View.Magnify(math.Exp(-dy * .012))
		p.host.SyncGeometry(p, true, false)
	case "Ventana y nivel":
		p.Manual = true
		p.Display.Preset = "Manual"
		if p.Display.Function == "" {
			p.Display.Function = p.Img.Function
			if p.Display.Function == "" {
				p.Display.Function = "LINEAR"
			}
		}
		f := max(1, p.Img.Default.Width/300)
		p.Window.Width = max(imaging.MinimumWindow(p.Display.Function), p.Window.Width+dx*f)
		p.Window.Center += dy * f * float64(p.host.Prefs.Display.LevelDirection)
		p.host.SyncPresentation(p, ChangeWindow)
	default:
		return
	}
	p.Draw()
}

func (p *Pane) DragEnd() {
	if p.Preview == nil {
		return
	}
	pt := *p.Preview
	p.Preview = nil
	p.SuppressTap = false
	if p.host.Tool() == "Mediciones" {
		pos := p.Mapping().Forward(pt)
		p.MeasureAt(fyne.NewPos(float32(pos.X), float32(pos.Y)))
	}
}

func (p *Pane) Scrolled(e *fyne.ScrollEvent) {
	p.host.Activate(p.Id)
	if e.Scrolled.DY == 0 {
		return
	}
	d, ok := p.host.Driver.(desktop.Driver)
	if ok && d.CurrentKeyModifiers()&fyne.KeyModifierShortcutDefault != 0 {
		if e.Scrolled.DY > 0 {
			p.View.Magnify(1.15)
		} else {
			p.View.Magnify(1 / 1.15)
		}
		p.Draw()
		p.host.SyncGeometry(p, true, false)
	} else {
		step := 1
		if e.Scrolled.DY > 0 {
			step = -1
		}
		p.host.Navigate(step)
	}
}

// Capturing Tab inside the viewport leaves ordinary text-field navigation intact.
func (p *Pane) FocusGained() { p.host.Activate(p.Id) }

func (p *Pane) FocusLost() {}

func (p *Pane) AcceptsTab() bool { return true }

func (p *Pane) TypedRune(rune) {}

func (p *Pane) TypedKey(e *fyne.KeyEvent) {
	if f := p.host.Win.Canvas().OnTypedKey(); f != nil {
		f(e)
	}
}
