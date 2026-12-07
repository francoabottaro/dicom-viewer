package pane

import "dicomviewer/internal/domain/measurement"

// All pane edits are made on the UI thread; Store additionally guards snapshots
// so background consumers cannot observe a partially edited annotation.
func (p *Pane) loadMarks() {
	if p.Item == nil {
		return
	}
	p.Marks = p.host.Annotations.Load(p.Item.Key(), p.Item.ImageKey())
	p.SelectedMark = -1
	p.DraftMark = -1
}

func (p *Pane) confirmDraft() bool {
	if p.DraftMark < 0 || p.DraftMark >= len(p.Marks) {
		return false
	}
	measurement.Confirm(&p.Marks[p.DraftMark])
	p.DraftMark = -1
	return true
}

func (p *Pane) ResetMeasurements() {
	p.Marks = nil
	p.SelectedMark = -1
	p.DraftMark = -1
	p.Points = nil
	p.Preview = nil
	p.OverlayMarks()
}

func (p *Pane) CommitMarks() {
	if p.Item == nil || p.Item.ImageKey() == "" {
		return
	}
	confirmed := make([]measurement.Mark, 0, len(p.Marks))
	for _, mark := range p.Marks {
		if mark.Confirmed {
			confirmed = append(confirmed, mark)
		}
	}
	saved, err := p.host.Annotations.Save(p.Item.Key(), p.Item.ImageKey(), confirmed)
	if err != nil {
		p.loadMarks()
		p.host.Message(p.host.Tr(err.Error()))
		return
	}
	n := 0
	for i := range p.Marks {
		if p.Marks[i].Confirmed {
			p.Marks[i] = saved[n]
			n++
		}
	}
	p.host.MarksChanged(p)
}

// RestoreMarks applies a confirmed snapshot while retaining this pane’s draft and selection.
func (p *Pane) RestoreMarks(confirmed []measurement.Mark) {
	selected := uint64(0)
	if p.SelectedMark >= 0 && p.SelectedMark < len(p.Marks) {
		selected = p.Marks[p.SelectedMark].ID
	}
	provisional := make([]measurement.Mark, 0, 1)
	for _, m := range p.Marks {
		if !m.Confirmed {
			provisional = append(provisional, m)
		}
	}
	p.Marks = confirmed
	p.SelectedMark = -1
	p.DraftMark = -1
	for i, m := range p.Marks {
		if selected != 0 && m.ID == selected {
			p.SelectedMark = i
		}
	}
	for _, m := range provisional {
		p.Marks = append(p.Marks, m)
		p.DraftMark = len(p.Marks) - 1
	}
	p.OverlayMarks()
}
