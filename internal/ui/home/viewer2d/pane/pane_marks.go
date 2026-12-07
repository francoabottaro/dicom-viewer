package pane

import (
	"slices"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	markview "dicomviewer/internal/ui/home/viewer2d/marks"
)

func (p *Pane) MeasureAt(pos fyne.Position) {
	if index := p.TextAt(pos); index >= 0 {
		p.editText(index, viewport.Point{})
		return
	}
	pt, valid := p.imagePoint(pos)
	if !valid {
		return
	}
	kind := p.host.Measure()
	if kind == "Texto" {
		p.editText(-1, pt)
		return
	}
	if kind == measurement.Rectangle && len(p.Points) == 1 {
		first := p.Points[0]
		if first.X == pt.X || first.Y == pt.Y {
			return
		}
	}
	if p.confirmDraft() {
		p.CommitMarks()
	}
	p.Points = append(p.Points, pt)
	need := 2
	if kind == "Ángulo" {
		need = 3
	}
	if len(p.Points) >= need {
		p.Marks = append(p.Marks, measurement.Mark{Kind: kind, Points: append([]viewport.Point(nil), p.Points...)})
		p.SelectedMark = len(p.Marks) - 1
		p.DraftMark = p.SelectedMark
		p.Points = nil
	}
	p.OverlayMarks()
}

type markGeometry struct {
	mapping  viewport.Mapping
	col, row float64
	unit     string
	selected bool
}
type markVisual struct {
	mark     measurement.Mark
	geometry markGeometry
	objects  []fyne.CanvasObject
}

func sameMark(a, b measurement.Mark) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.Text == b.Text && a.Confirmed == b.Confirmed && a.Color == b.Color && a.Background == b.Background && slices.Equal(a.Points, b.Points)
}
func (p *Pane) OverlayMarks() {
	if p.Img == nil {
		if len(p.Overlay.Objects) != 0 {
			p.Overlay.RemoveAll()
			p.Overlay.Refresh()
		}
		p.markVisuals = nil
		return
	}
	p.updateHUD()
	mapping := p.Mapping()
	marks := p.Marks
	if len(p.Points) > 0 {
		points := slices.Clone(p.Points)
		if p.Preview != nil {
			points = append(points, *p.Preview)
		}
		preview := measurement.Mark{Points: points}
		if p.host.Measure() == measurement.Rectangle {
			preview.Kind = measurement.Rectangle
		}
		marks = append(slices.Clone(marks), preview)
	}
	next := make([]markVisual, len(marks))
	var objects []fyne.CanvasObject
	changed := false
	for i, mark := range marks {
		geometry := markGeometry{mapping, p.Img.ColSpacing, p.Img.RowSpacing, p.Img.Unit, i == p.SelectedMark}
		if mark.Kind == measurement.Rectangle {
			geometry.unit = p.host.Tr(geometry.unit)
		}
		if i < len(p.markVisuals) && p.markVisuals[i].geometry == geometry && sameMark(p.markVisuals[i].mark, mark) {
			next[i] = p.markVisuals[i]
		} else {
			changed = true
			snapshot := mark
			snapshot.Points = slices.Clone(mark.Points)
			next[i] = markVisual{snapshot, geometry, markview.Objects(mapping, mark, geometry.selected, geometry.col, geometry.row, geometry.unit)}
		}
		objects = append(objects, next[i].objects...)
	}
	changed = changed || len(objects) != len(p.Overlay.Objects)
	p.markVisuals = next
	if changed {
		p.Overlay.Objects = objects
		p.Overlay.Refresh()
	}
}
