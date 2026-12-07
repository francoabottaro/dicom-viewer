package browser

import (
	"fmt"
	"image"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/filesystem"
)

func TestOnlyVisibleSeriesRenderers(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	selected := ""
	s := NewSeriesSidebar(func(item SeriesItem) { selected = item.ID }, func() {})
	win := app.NewWindow("series")
	defer win.Close()
	win.SetContent(s.View)
	win.Resize(fyne.NewSize(280, 640))
	win.Show()
	items := make([]filesystem.Item, 1000)
	for i := range items {
		items[i].Local = true
		items[i].Root = "model"
		items[i].Name = fmt.Sprint(i)
		items[i].Study = fmt.Sprintf("2.25.%d", i+1)
		items[i].Series = items[i].Study
		items[i].Patient = "SINTETICO"
		items[i].Description = "SERIE"
	}
	s.Rebuild(items, "")
	visible := s.VisibleCards()
	count := func() int {
		n := 0
		for _, c := range s.Cards {
			if c.picture != nil {
				n++
			}
		}
		return n
	}
	if len(visible) == 0 || len(visible) >= len(items) || count() != len(visible) {
		t.Fatal("constructed offscreen renderers", len(visible), count())
	}
	last := s.Cards[s.Visible[len(s.Visible)-1].ID]
	if last.picture != nil {
		t.Fatal("last row materialized before scrolling")
	}
	s.Scroll.ScrollToBottom()
	bottom := s.VisibleCards()
	if last.picture == nil || count() > len(visible)+len(bottom) {
		t.Fatal("scroll did not materialize a bounded set", count())
	}
	location := app.Driver().AbsolutePositionForObject(last)
	test.TapCanvas(win.Canvas(), location.AddXY(last.Size().Width/2, seriesPreviewSize/2))
	if selected != last.Item.ID {
		t.Fatal("virtual row changed selection identity")
	}
}

// UI-050 / REQ-009,017. Large previews stay selectable throughout the scroll range.
func TestSeriesCardsScrollInExplorer(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var selected string
	s := NewSeriesSidebar(func(item SeriesItem) { selected = item.Name }, func() {})
	win := app.NewWindow("series")
	defer win.Close()
	win.SetContent(s.View)
	win.Resize(fyne.NewSize(250, 530))
	win.Show()

	items := make([]filesystem.Item, 9)
	for i := range items {
		item := &items[i]
		item.Local, item.Root, item.Study, item.Date = true, "model", "study", "20200101"
		item.Name, item.Series, item.SeriesNumber = fmt.Sprint(i), fmt.Sprintf("2.25.%d", i+1), i+1
		item.Description = fmt.Sprintf("ANGIO SAGITAL SERIE %d", i+1)
	}
	s.Rebuild(items, "")
	cards := s.VisibleCards()
	if len(s.Visible) != len(items) || len(cards) == 0 || len(cards) >= len(items) {
		t.Fatalf("expected all nine series with only visible cards attached, got %d visible", len(cards))
	}
	first := cards[0]
	content := test.WidgetRenderer(first).Objects()[0].(*fyne.Container)
	picture, badge, title := content.Objects[0], content.Objects[1], content.Objects[2]
	if picture.Size() != fyne.NewSquareSize(seriesPreviewSize) ||
		title.Position().Y < picture.Position().Y+picture.Size().Height ||
		badge.Position().X < picture.Position().X || badge.Position().Y+badge.Size().Height > picture.Position().Y+picture.Size().Height {
		t.Fatal("expected a square thumbnail with a count inside and a title underneath")
	}
	lastModel := s.Visible[len(items)-1]
	if s.slots[lastModel.ID].attached {
		t.Fatal("offscreen preview was attached")
	}
	s.Scroll.ScrollToBottom()
	cards = s.VisibleCards()
	last := cards[len(cards)-1]
	if last.Item.ID != lastModel.ID {
		t.Fatal("scroll did not reach the last series")
	}
	test.Tap(last)
	if selected != "ANGIO SAGITAL SERIE 9" {
		t.Fatal("the last series was not selectable")
	}
	s.Rebuild(items, "serie 9")
	single := s.VisibleCards()
	if len(single) != 1 || single[0] != last || single[0].MinSize().Height != seriesCardHeight {
		t.Fatal("search should preserve the same card and preview size")
	}
}

// REQ-017/019. Filtering out a card must not render an unused SVG placeholder.
func TestFilteredSeriesCardReleasesDrawable(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	s := NewSeriesSidebar(func(SeriesItem) {}, func() {})
	win := app.NewWindow("series")
	defer win.Close()
	win.SetContent(s.View)
	win.Resize(fyne.NewSize(280, 640))
	win.Show()
	items := []filesystem.Item{{Local: true, Root: "model", Name: "image", Patient: "SINTETICO"}}
	s.Rebuild(items, "")
	if s.count.Text != "Series encontradas: 1" {
		t.Fatal("sidebar did not show the current series count", s.count.Text)
	}
	card := s.VisibleCards()[0]
	card.SetThumbnail(image.NewGray(image.Rect(0, 0, 8, 8)))
	s.Rebuild(items, "sin coincidencias")
	if s.count.Text != "Series encontradas: 0" {
		t.Fatal("series count did not follow the filter", s.count.Text)
	}
	if card.HasThumbnail() || card.OnSelected != nil || card.picture.Image != nil || card.picture.Resource != nil {
		t.Fatal("discarded card retained or rebuilt a drawable")
	}
}

// REQ-017/019: selection and filtering keep the existing thumbnail and
// a cleared card stays empty while the next real image is prepared.
func TestSeriesCardKeepsThumbnailOnStyleChange(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	s := NewSeriesSidebar(func(SeriesItem) {}, func() {})
	win := app.NewWindow("series")
	defer win.Close()
	win.SetContent(s.View)
	win.Resize(fyne.NewSize(280, 640))
	win.Show()
	items := []filesystem.Item{{Local: true, Root: "model", Name: "image", Patient: "SINTETICO"}}
	s.Rebuild(items, "")
	card := s.VisibleCards()[0]
	thumbnail := image.NewGray(image.Rect(0, 0, 4, 4))
	card.SetThumbnail(thumbnail)
	card.SetSelected(true)
	s.Rebuild(items, "sintetico")
	if card.picture.Image != thumbnail || card.picture.Resource != nil {
		t.Fatal("unchanged thumbnail was replaced")
	}
	card.SetThumbnail(nil)
	if card.picture.Image != nil || card.picture.Resource != nil {
		t.Fatal("cleared card displayed a placeholder")
	}
}

func BenchmarkSeriesSearch(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	s := NewSeriesSidebar(func(SeriesItem) {}, func() {})
	win := app.NewWindow("series")
	defer win.Close()
	win.SetContent(s.View)
	win.Resize(fyne.NewSize(280, 640))
	win.Show()
	items := make([]filesystem.Item, 4)
	for i := range items {
		items[i] = filesystem.Item{Local: true, Root: "model", Name: fmt.Sprint(i), Patient: fmt.Sprintf("PATIENT%d", i), Description: "SERIE"}
	}
	models := BuildSeriesItems(items)
	s.onVisible = func() { s.VisibleCards() }
	s.RebuildModels(models, "patient")
	if len(s.Visible) != 4 {
		b.Fatal("expected four series")
	}
	for b.Loop() {
		s.RebuildModels(models, "patient")
		s.RebuildModels(models, "patient1")
	}
}

func TestSeriesChoiceIdentityAndBounds(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	choice := newSeriesChoices("same", "same · 3")
	if choice("same") != "same · 2" || choice("same") != "same · 4" {
		t.Fatal("selector aliases collided")
	}
	seen := map[string]bool{}
	for range 1000 {
		label := choice("Biblioteca · PACIENTE SINTETICO · estudios")
		if seen[label] {
			t.Fatal("patient identity lost")
		}
		seen[label] = true
	}
	long := strings.Repeat("Paciente con nombre largo 漢字 ", 10000)
	label := choice(long)
	if len([]rune(label)) > 257 || !strings.HasSuffix(label, "…") {
		t.Fatal("unbounded metadata display")
	}
}

// REQ-046: distinct patients can share the same display name and origin.
func BenchmarkSeriesChoices(b *testing.B) {
	app := test.NewApp()
	defer app.Quit()
	for b.Loop() {
		used := make(map[string]bool)
		choice := newSeriesChoices()
		for range 1000 {
			label := choice("Biblioteca · PACIENTE SINTETICO · estudios")
			used[label] = true
		}
		if len(used) != 1000 {
			b.Fatal("lost selector identities")
		}
	}
}
