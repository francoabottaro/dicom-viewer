package pane

import (
	"math"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/home/viewer2d/marks"
	"dicomviewer/internal/ui/shared/components"
)

func (p *Pane) MeasurementKey(key fyne.KeyName) {
	switch key {
	case fyne.KeyReturn, fyne.KeyEnter:
		p.confirmDraft()
	case fyne.KeyEscape:
		if len(p.Points) > 0 {
			p.Points = measurement.RemoveFirst(p.Points)
		} else if p.DraftMark >= 0 && p.DraftMark < len(p.Marks) {
			index := p.DraftMark
			p.Points = measurement.RemoveFirst(p.Marks[index].Points)
			p.removeMark(index)
		}
		p.Preview = nil
	}
	p.CommitMarks()
	p.OverlayMarks()
}
func (p *Pane) removeMark(index int) {
	if index < 0 || index >= len(p.Marks) {
		return
	}
	copy(p.Marks[index:], p.Marks[index+1:])
	p.Marks[len(p.Marks)-1] = measurement.Mark{}
	p.Marks = p.Marks[:len(p.Marks)-1]
	if p.DraftMark == index {
		p.DraftMark = -1
	} else if p.DraftMark > index {
		p.DraftMark--
	}
	p.SelectedMark = -1
}
func (p *Pane) markAt(pos fyne.Position) int {
	if p.Img == nil {
		return -1
	}
	if i := p.TextAt(pos); i >= 0 {
		return i
	}
	m := p.Mapping()
	q := viewport.Point{X: float64(pos.X), Y: float64(pos.Y)}
	for i := len(p.Marks) - 1; i >= 0; i-- {
		mark := p.Marks[i]
		outline := mark.Outline()
		for n, point := range outline {
			b := m.Forward(point)
			if math.Hypot(q.X-b.X, q.Y-b.Y) <= 7 {
				return i
			}
			if n > 0 {
				a := m.Forward(outline[n-1])
				dx, dy := b.X-a.X, b.Y-a.Y
				den := dx*dx + dy*dy
				if den > 0 {
					t := max(0, min(1, ((q.X-a.X)*dx+(q.Y-a.Y)*dy)/den))
					if math.Hypot(q.X-a.X-t*dx, q.Y-a.Y-t*dy) <= 7 {
						return i
					}
				}
			}
		}
	}
	return -1
}
func (p *Pane) MeasurementMenu(index int) *fyne.Menu {
	item := p.Item
	valid := func() bool { return p.Item == item && index >= 0 && index < len(p.Marks) }
	colors := fyne.NewMenu("Color de medición")
	for _, c := range marks.AnnotationColors {
		color := c
		entry := fyne.NewMenuItem(c.Name, func() {
			if valid() {
				measurement.SetColor(&p.Marks[index], color.Ink)
				p.CommitMarks()
				p.OverlayMarks()
			}
		})
		colors.Items = append(colors.Items, entry)
	}
	menu := fyne.NewMenu("Mediciones", components.Submenu(colors), fyne.NewMenuItem("Confirmar medición", func() {
		if valid() {
			measurement.Confirm(&p.Marks[index])
			p.DraftMark = -1
			p.CommitMarks()
			p.OverlayMarks()
		}
	}), fyne.NewMenuItem("Eliminar medición", func() {
		if valid() {
			p.removeMark(index)
			p.CommitMarks()
			p.OverlayMarks()
		}
	}))
	if valid() && p.Marks[index].Kind == "Texto" {
		menu.Items = append(menu.Items, fyne.NewMenuItem("Editar texto…", func() {
			if valid() {
				p.editText(index, viewport.Point{})
			}
		}))
	}
	return menu
}
