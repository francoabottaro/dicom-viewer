package browser

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
)

type seriesSlot struct {
	cell        *fyne.Container
	placeholder *canvas.Rectangle
	attached    bool
}

func (s *SeriesSidebar) VisibleCards() []*SeriesCard {
	if s.rebuilding || !s.View.Visible() || s.Scroll.Size().Height <= 0 {
		return nil
	}
	var cards []*SeriesCard
	top, bottom := s.Scroll.Offset.Y, s.Scroll.Offset.Y+s.Scroll.Size().Height
	for _, model := range s.Visible {
		card := s.Cards[model.ID]
		slot := s.slots[model.ID]
		y := slot.cell.Position().Y
		visible := y+slot.cell.Size().Height > top && y < bottom
		if visible != slot.attached {
			slot.attached = visible
			slot.cell.Objects = []fyne.CanvasObject{slot.placeholder}
			if visible {
				slot.cell.Objects = append(slot.cell.Objects, card)
			}
			slot.cell.Refresh()
		}
		if visible {
			cards = append(cards, card)
		}
	}
	return cards
}
