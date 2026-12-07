package browser

import (
	"image"
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

const ThumbnailSize = 180
const seriesPreviewSize = 132
const seriesTitleGap = 4
const seriesTitleHeight = 36
const seriesCardHeight = seriesPreviewSize + seriesTitleGap + seriesTitleHeight

// SeriesCard owns visual state; it performs no decoding, I/O or background work.
type SeriesCard struct {
	widget.BaseWidget
	Item       SeriesItem
	OnSelected func(SeriesItem)
	Selected   bool
	hovered    bool
	thumbnail  image.Image
	picture    *canvas.Image
	border     *canvas.Rectangle
	label      *widget.Label
	count      *canvas.Text
}

var _ fyne.Tappable = (*SeriesCard)(nil)
var _ desktop.Hoverable = (*SeriesCard)(nil)

func NewSeriesCard(item SeriesItem, selected func(SeriesItem)) *SeriesCard {
	c := &SeriesCard{Item: item, OnSelected: selected}
	c.ExtendBaseWidget(c)
	return c
}
func (c *SeriesCard) CreateRenderer() fyne.WidgetRenderer {
	background := canvas.NewRectangle(color.Black)
	background.CornerRadius = 8
	c.picture = canvas.NewImageFromImage(c.thumbnail)
	c.picture.FillMode = canvas.ImageFillContain
	c.picture.CornerRadius = 8
	c.border = canvas.NewRectangle(color.Transparent)
	c.border.StrokeColor = c.strokeColor()
	c.border.StrokeWidth = 2
	c.border.CornerRadius = 8
	c.count = canvas.NewText(strconv.FormatInt(c.Item.Slices, 10), color.NRGBA{R: 250, G: 204, B: 21, A: 255})
	c.count.TextSize = 11
	c.count.TextStyle.Bold = true
	badgeBackground := canvas.NewRectangle(color.NRGBA{R: 20, G: 20, B: 20, A: 210})
	badgeBackground.CornerRadius = 10
	badge := container.NewStack(badgeBackground, container.New(&badgeTextLayout{}, c.count))
	c.label = widget.NewLabel(c.Item.Name)
	c.label.Alignment = fyne.TextAlignLeading
	c.label.Wrapping = fyne.TextWrapWord
	c.label.Truncation = fyne.TextTruncateEllipsis
	label := container.NewThemeOverride(c.label, &seriesCardTheme{Theme: uitheme.DarkBase(), card: c})
	picture := container.NewStack(background, c.picture, c.border)
	content := container.New(seriesCardLayout{}, picture, badge, label)
	return &seriesCardRenderer{WidgetRenderer: widget.NewSimpleRenderer(content), card: c, content: content, selected: c.Selected}
}

// The card's minimum size is independent of the decoded thumbnail.
func (c *SeriesCard) MinSize() fyne.Size { return seriesCardLayout{}.MinSize(nil) }
func (c *SeriesCard) Refresh() {
	if c.picture != nil {
		c.BaseWidget.Refresh()
	}
}
func (c *SeriesCard) SetItem(item SeriesItem) {
	thumbnailChanged := c.Item.ThumbnailItem().ImageKey() != item.ThumbnailItem().ImageKey()
	changed := c.Item.Name != item.Name || c.Item.Slices != item.Slices || thumbnailChanged
	c.Item = item
	if thumbnailChanged {
		c.SetThumbnail(nil)
	}
	if changed {
		c.Refresh()
	}
}
func (c *SeriesCard) SetThumbnail(im image.Image) {
	if im == nil && c.thumbnail == nil {
		return
	}
	c.thumbnail = im
	if c.picture == nil {
		return
	}
	c.picture.Image = im
	c.picture.Resource = nil
	c.picture.Refresh()
}

// A removed card has no drawable placeholder. Refreshing a discarded image
// would rasterize its SVG again and retain the result in Fyne's cache.
func (c *SeriesCard) retire() {
	c.thumbnail = nil
	c.OnSelected = nil
	if c.picture != nil {
		c.picture.Image = nil
		c.picture.Resource = nil
	}
}

func (c *SeriesCard) SetSelected(selected bool) {
	if c.Selected != selected {
		c.Selected = selected
		c.Refresh()
	}
}
func (c *SeriesCard) Tapped(*fyne.PointEvent) {
	if c.OnSelected != nil {
		c.OnSelected(c.Item)
	}
}
func (c *SeriesCard) MouseIn(*desktop.MouseEvent)    { c.setHovered(true) }
func (c *SeriesCard) MouseMoved(*desktop.MouseEvent) {}
func (c *SeriesCard) MouseOut()                      { c.setHovered(false) }

func (c *SeriesCard) setHovered(hovered bool) {
	if c.hovered == hovered {
		return
	}
	c.hovered = hovered
	if !c.Selected {
		c.Refresh()
	}
}
func (c *SeriesCard) strokeColor() color.NRGBA {
	if c.Selected {
		return color.NRGBA{R: 37, G: 99, B: 235, A: 255}
	}
	if c.hovered {
		return color.NRGBA{R: 74, G: 74, B: 74, A: 255}
	}
	return color.NRGBA{R: 42, G: 42, B: 42, A: 255}
}

type seriesCardRenderer struct {
	fyne.WidgetRenderer
	card     *SeriesCard
	content  *fyne.Container
	selected bool
}

func (r *seriesCardRenderer) Refresh() {
	// Refreshing the entire subtree decodes and rasterizes the SVG placeholder
	// again, even when only the card's border or label color changed.
	c := r.card
	if stroke := c.strokeColor(); c.border.StrokeColor != stroke {
		c.border.StrokeColor = stroke
		c.border.Refresh()
	}
	if c.label.Text != c.Item.Name {
		c.label.SetText(c.Item.Name)
	} else if r.selected != c.Selected {
		c.label.Refresh()
	}
	r.selected = c.Selected
	if count := strconv.FormatInt(c.Item.Slices, 10); c.count.Text != count {
		c.count.Text = count
		// The badge's layout keeps its size tied to the number of digits.
		r.content.Layout.Layout(r.content.Objects, r.content.Size())
		c.count.Refresh()
	}
	canvas.Refresh(c)
}

type seriesCardTheme struct {
	fyne.Theme
	card *SeriesCard
}

func (t *seriesCardTheme) Color(name fyne.ThemeColorName, v fyne.ThemeVariant) color.Color {
	if name == theme.ColorNameForeground {
		if t.card.Selected {
			return color.White
		}
		return color.NRGBA{R: 160, G: 160, B: 160, A: 255}
	}
	return t.Theme.Color(name, theme.VariantDark)
}
func (t *seriesCardTheme) Size(name fyne.ThemeSizeName) float32 {
	if name == theme.SizeNameInnerPadding {
		return 0
	}
	if name == theme.SizeNameText {
		return 12
	}
	return t.Theme.Size(name)
}

type badgeTextLayout struct{}

func (*badgeTextLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	return objects[0].MinSize().Add(fyne.NewSize(16, 6))
}
func (*badgeTextLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	objects[0].Move(fyne.NewPos(8, 3))
	objects[0].Resize(size.Subtract(fyne.NewSize(16, 6)))
}

type seriesCardLayout struct{}

func (seriesCardLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(seriesPreviewSize, seriesCardHeight)
}

func (seriesCardLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	badge := objects[1].MinSize()
	side := min(float32(seriesPreviewSize), size.Width)
	x := (size.Width - side) / 2
	objects[0].Move(fyne.NewPos(x, 0))
	objects[0].Resize(fyne.NewSize(side, side))
	objects[1].Move(fyne.NewPos(x+8, side-badge.Height-8))
	objects[1].Resize(badge)
	objects[2].Move(fyne.NewPos(x, side+seriesTitleGap))
	objects[2].Resize(fyne.NewSize(side, seriesTitleHeight))
}

func (c *SeriesCard) HasThumbnail() bool { return c.thumbnail != nil }
