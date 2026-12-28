package browser

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

type SeriesSidebar struct {
	translate       func(string) string
	View            fyne.CanvasObject
	Container       *fyne.Container
	Search          *widget.Entry
	Folders         *widget.Select
	OnFolderChanged func()
	folder          string
	folderPaths     map[string]string
	count           *widget.Label
	Scroll          *container.Scroll
	Content         *fyne.Container
	Visible         []SeriesItem
	Cards           map[string]*SeriesCard
	slots           map[string]*seriesSlot
	rebuilding      bool
	activeSeries    string
	onSelected      func(SeriesItem)
	onVisible       func()
}

func NewSeriesSidebar(selected func(SeriesItem), visible func()) *SeriesSidebar {
	s := &SeriesSidebar{rebuilding: true, Cards: make(map[string]*SeriesCard), onSelected: selected, onVisible: visible}
	s.Search = widget.NewEntry()
	s.Search.PlaceHolder = "Buscar paciente, fecha o estudio"
	s.Folders = widget.NewSelect(nil, func(label string) {
		if s.rebuilding || s.folder == s.folderPaths[label] {
			return
		}
		s.folder = s.folderPaths[label]
		if s.OnFolderChanged != nil {
			s.OnFolderChanged()
		}
	})
	s.Folders.PlaceHolder = "Carpetas"
	s.Folders.Hide()
	s.count = widget.NewLabel("")
	s.Content = container.New(layout.NewCustomPaddedVBoxLayout(6))
	s.Scroll = container.NewVScroll(s.Content)
	s.Scroll.OnScrolled = func(fyne.Position) {
		if !s.rebuilding && s.onVisible != nil {
			s.onVisible()
		}
	}
	viewport := components.NewScrollViewport(s.Scroll, func() {
		if !s.rebuilding && s.onVisible != nil {
			s.onVisible()
		}
	})
	header := container.New(layout.NewCustomPaddedLayout(10, 6, 10, 10), container.New(layout.NewCustomPaddedVBoxLayout(2), s.Search, s.Folders, s.count))
	body := container.New(layout.NewCustomPaddedLayout(0, 10, 10, 10), viewport)
	s.Container = container.NewBorder(header, nil, nil, nil, body)
	s.View = container.NewThemeOverride(container.NewStack(canvas.NewRectangle(color.NRGBA{R: 20, G: 20, B: 20, A: 255}), s.Container), &uitheme.SeriesSidebar{Theme: uitheme.DarkBase()})
	s.rebuilding = false
	return s
}
func (s *SeriesSidebar) Rebuild(catalog []filesystem.Item, query string) []filesystem.Item {
	return s.RebuildModels(BuildSeriesItems(catalog), query)
}
func (s *SeriesSidebar) RebuildModels(models []SeriesItem, query string) []filesystem.Item {
	s.rebuilding = true
	s.updateFolders(models)
	s.Visible = nil
	var items []filesystem.Item
	for _, model := range models {
		if model.Matches(query) {
			items = append(items, model.Items...)
			if _, belongs := model.folders[s.folder]; s.folder == "" || belongs {
				s.Visible = append(s.Visible, model)
			}
		}
	}
	cards := make(map[string]*SeriesCard)
	var objects []fyne.CanvasObject
	slots := make(map[string]*seriesSlot)
	date := "\x00"
	for _, model := range s.Visible {
		if model.Date != date {
			date = model.Date
			heading := canvas.NewText(s.localizedDate(date), color.NRGBA{R: 138, G: 138, B: 138, A: 255})
			heading.TextSize = 12
			objects = append(objects, container.New(layout.NewCustomPaddedLayout(3, 2, 0, 0), heading))
		}
		card := s.Cards[model.ID]
		slot := s.slots[model.ID]
		if card == nil {
			card = NewSeriesCard(model, s.onSelected)
			card.SetSelected(model.ID == s.activeSeries)
			spacer := canvas.NewRectangle(color.Transparent)
			spacer.SetMinSize(card.MinSize())
			slot = &seriesSlot{cell: container.NewStack(spacer), placeholder: spacer}
		} else {
			card.SetItem(model)
		}
		cards[model.ID] = card
		slots[model.ID] = slot
		objects = append(objects, slot.cell)
	}
	for id, card := range s.Cards {
		if cards[id] == nil {
			card.retire()
		}
	}
	s.Cards = cards
	s.slots = slots
	s.updateCount()
	if len(objects) == 0 {
		empty := widget.NewLabel(s.tr("No hay series para estos filtros"))
		empty.Wrapping = fyne.TextWrapWord
		objects = append(objects, empty)
	}
	s.Content.Objects = objects
	s.Scroll.Refresh()
	s.rebuilding = false
	if s.onVisible != nil {
		s.onVisible()
	}
	filesystem.Sort(items)
	return items
}

func (s *SeriesSidebar) SetActive(item *filesystem.Item) {
	id := ""
	if item != nil {
		id = SeriesID(*item)
	}
	if id == s.activeSeries {
		return
	}
	if card := s.Cards[s.activeSeries]; card != nil {
		card.SetSelected(false)
	}
	s.activeSeries = id
	if card := s.Cards[id]; card != nil {
		card.SetSelected(true)
	}
}

func (s *SeriesSidebar) Clear() {
	for _, card := range s.Cards {
		card.retire()
	}
	s.Visible = nil
	s.activeSeries = ""
	s.updateCount()
	s.Cards = make(map[string]*SeriesCard)
	s.slots = nil
	s.Content.RemoveAll()
	s.rebuilding = true
	s.updateFolders(nil)
	s.rebuilding = false
}

// ResetStudyScroll reuses the series cards but gives the scroller a new content
// tree when a toolbar action switches to a different study.
func (s *SeriesSidebar) ResetStudyScroll() {
	s.Scroll.ScrollToTop()
	s.Content = container.New(s.Content.Layout, s.Content.Objects...)
	s.Scroll.Content = s.Content
	s.Scroll.Refresh()
	if s.onVisible != nil {
		s.onVisible()
	}
}

func (s *SeriesSidebar) updateCount() {
	s.count.SetText(fmt.Sprintf(s.tr("Series encontradas: %d"), len(s.Visible)))
}

func (s *SeriesSidebar) tr(key string) string {
	if s.translate != nil {
		return s.translate(key)
	}
	return key
}

func (s *SeriesSidebar) localizedDate(raw string) string {
	parts := strings.Fields(StudyDate(raw))
	if len(parts) == 3 {
		parts[1] = s.tr(parts[1])
		return strings.Join(parts, " ")
	}
	return s.tr(StudyDate(raw))
}

func (s *SeriesSidebar) SetTranslator(translate func(string) string) { s.translate = translate }
