package viewer2d

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/viewer2d/hud"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

// SliceThumb is a tappable view only; thumbnail decoding belongs to the worker.
type SliceThumb struct {
	widget.BaseWidget
	Item       filesystem.Item
	Selected   bool
	OnSelected func(filesystem.Item)
	Thumbnail  image.Image
	picture    *canvas.Image
	border     *canvas.Rectangle
}

var _ fyne.Tappable = (*SliceThumb)(nil)

func newSliceThumb(item filesystem.Item, selected func(filesystem.Item)) *SliceThumb {
	t := &SliceThumb{Item: item, OnSelected: selected}
	t.ExtendBaseWidget(t)
	return t
}
func (t *SliceThumb) MinSize() fyne.Size { return fyne.NewSize(68, 68) }
func (t *SliceThumb) Tapped(*fyne.PointEvent) {
	if t.OnSelected != nil {
		t.OnSelected(t.Item)
	}
}
func (t *SliceThumb) CreateRenderer() fyne.WidgetRenderer {
	bg := canvas.NewRectangle(color.Black)
	bg.CornerRadius = 6
	t.picture = canvas.NewImageFromImage(t.Thumbnail)
	t.picture.FillMode = canvas.ImageFillContain
	t.picture.CornerRadius = 6
	t.border = canvas.NewRectangle(color.Transparent)
	t.border.StrokeWidth = 2
	t.border.CornerRadius = 6
	label := canvas.NewText(fmt.Sprintf("S%d #%d", t.Item.SeriesNumber, t.Item.Instance), viewer.ClinicalInk)
	label.TextSize = 9
	label.Alignment = fyne.TextAlignCenter
	badge := canvas.NewRectangle(color.NRGBA{20, 20, 20, 210})
	content := container.New(&sliceThumbLayout{}, bg, t.picture, badge, label, t.border)
	r := &sliceThumbRenderer{WidgetRenderer: widget.NewSimpleRenderer(content), thumb: t}
	r.Refresh()
	return r
}
func (t *SliceThumb) SetThumbnail(im image.Image) {
	if im == nil && t.Thumbnail == nil {
		return
	}
	t.Thumbnail = im
	if t.picture != nil {
		t.picture.Image = im
		t.picture.Resource = nil
		t.picture.Refresh()
	}
}

// Release an evicted cell without uploading an empty texture for a widget
// that is about to leave the canvas tree.
func (t *SliceThumb) retire() {
	t.OnSelected = nil
	t.Thumbnail = nil
	if t.picture != nil {
		t.picture.Image = nil
		t.picture.Resource = nil
	}
}

func (t *SliceThumb) SetSelected(selected bool) {
	if selected != t.Selected {
		t.Selected = selected
		if t.border != nil {
			t.updateBorder()
		}
	}
}

func (t *SliceThumb) updateBorder() {
	stroke := color.NRGBA{42, 42, 42, 255}
	if t.Selected {
		stroke = uitheme.Accent
	}
	if t.border.StrokeColor != stroke {
		t.border.StrokeColor = stroke
		t.border.Refresh()
	}
}

type sliceThumbRenderer struct {
	fyne.WidgetRenderer
	thumb *SliceThumb
}

func (r *sliceThumbRenderer) Refresh() {
	r.thumb.updateBorder()
	r.WidgetRenderer.Refresh()
}

type sliceThumbLayout struct{}

func (*sliceThumbLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(68, 68) }
func (*sliceThumbLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	for _, i := range []int{0, 1, 4} {
		o[i].Move(fyne.NewPos(0, 0))
		o[i].Resize(s)
	}
	for _, i := range []int{2, 3} {
		o[i].Move(fyne.NewPos(2, s.Height-17))
		o[i].Resize(fyne.NewSize(s.Width-4, 15))
	}
}

// VerticalFilmstrip follows the active viewport's series and only requests
// thumbnails in the visible scroll range. It shares the sidebar's bounded cache.
type VerticalFilmstrip struct {
	View       fyne.CanvasObject
	Container  *fyne.Container
	Scroll     *container.Scroll
	Content    *fyne.Container
	Items      []filesystem.Item
	Thumbs     []*SliceThumb
	active     string
	positions  map[string]int
	updating   bool
	rebuilding bool
	changed    func()
	selected   func(filesystem.Item)
	Up, Down   *components.PillButton
}

func NewVerticalFilmstrip(selected func(filesystem.Item), changed func()) *VerticalFilmstrip {
	f := &VerticalFilmstrip{selected: selected, changed: changed}
	f.Content = container.New(&virtualFilmstripLayout{f})
	f.Scroll = container.NewVScroll(f.Content)
	f.Scroll.OnScrolled = func(fyne.Position) {
		if !f.rebuilding {
			f.viewportChanged()
		}
	}
	f.Up = components.NewPillButton("", theme.MoveUpIcon(), func() { f.page(-1) })
	f.Up.AccessibleName = "Subir"
	f.Up.Importance = widget.LowImportance
	f.Down = components.NewPillButton("", theme.MoveDownIcon(), func() { f.page(1) })
	f.Down.AccessibleName = "Bajar"
	f.Down.Importance = widget.LowImportance
	v := components.NewScrollViewport(f.Scroll, func() {
		if !f.rebuilding {
			f.viewportChanged()
		}
	})
	// Force the strip to 90 points without inheriting the width of image labels.
	strip := container.NewBorder(f.Up, f.Down, nil, nil, container.New(layout.NewCustomPaddedLayout(4, 4, 6, 6), v))
	line := canvas.NewRectangle(color.NRGBA{42, 42, 42, 255})
	line.SetMinSize(fyne.NewSize(1, 1))
	f.Container = container.NewBorder(nil, nil, line, nil, strip)
	f.View = container.NewThemeOverride(container.NewStack(canvas.NewRectangle(color.NRGBA{20, 20, 20, 255}), container.New(&filmstripWidthLayout{}, f.Container)), &uitheme.SeriesSidebar{Theme: uitheme.DarkBase()})
	return f
}

type filmstripWidthLayout struct{}

func (*filmstripWidthLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(90, 120) }
func (*filmstripWidthLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(s)
}
func (f *VerticalFilmstrip) page(direction int) {
	y := f.Scroll.Offset.Y + float32(direction)*max(sliceRowHeight, f.Scroll.Size().Height-sliceRowHeight)
	if f.moveTo(y) {
		f.viewportChanged()
	}
}

func (f *VerticalFilmstrip) viewportChanged() {
	f.updateVisible()
	f.changed()
}

// Fyne assigns the programmatic offset before testing whether it changed.
// OnScrolled can fire for clamping, but a valid new offset needs our own
// notification. Return whether the final offset differs from the original.
func (f *VerticalFilmstrip) moveTo(y float32) bool {
	before := f.Scroll.Offset
	f.rebuilding = true
	f.Scroll.ScrollToOffset(fyne.NewPos(before.X, y))
	f.rebuilding = false
	return before != f.Scroll.Offset
}

const sliceRowHeight float32 = 76

type virtualFilmstripLayout struct{ strip *VerticalFilmstrip }

func (l *virtualFilmstripLayout) MinSize([]fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(68, max(0, float32(len(l.strip.Items))*sliceRowHeight-8))
}
func (l *virtualFilmstripLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	for _, object := range objects {
		t := object.(*SliceThumb)
		index := l.strip.positions[t.Item.RecordKey()]
		t.Move(fyne.NewPos(0, float32(index)*sliceRowHeight))
		t.Resize(fyne.NewSize(size.Width, 68))
	}
}
func (f *VerticalFilmstrip) updateVisible() {
	if f.updating || f.rebuilding {
		return
	}
	f.updating = true
	defer func() { f.updating = false }()
	top, height := f.Scroll.Offset.Y, f.Scroll.Size().Height
	first := min(len(f.Items), max(0, int(math.Floor(float64(top/sliceRowHeight)))-1))
	last := min(len(f.Items), int(math.Ceil(float64((top+max(height, 68))/sliceRowHeight)))+1)
	if len(f.Items) <= 16 {
		first, last = 0, len(f.Items)
	}
	changed := false
	for _, object := range f.Content.Objects {
		t := object.(*SliceThumb)
		i := f.positions[t.Item.RecordKey()]
		if i < first || i >= last {
			t.retire()
			f.Thumbs[i] = nil
			changed = true
		}
	}
	objects := make([]fyne.CanvasObject, 0, last-first)
	for i := first; i < last; i++ {
		t := f.Thumbs[i]
		if t == nil {
			t = newSliceThumb(f.Items[i], f.selected)
			f.Thumbs[i] = t
			changed = true
		}
		t.SetSelected(t.Item.RecordKey() == f.active)
		objects = append(objects, t)
	}
	if changed {
		f.Content.Objects = objects
		f.Content.Layout.Layout(objects, f.Content.Size())
		canvas.Refresh(f.Content)
	}
}
func (f *VerticalFilmstrip) SetItems(items []filesystem.Item, active string) {
	same := len(items) == len(f.Items)
	if same && len(items) > 0 && &items[0] != &f.Items[0] {
		for i, item := range items {
			if item.ImageKey() != f.Items[i].ImageKey() || item.RecordKey() != f.Items[i].RecordKey() {
				same = false
				break
			}
		}
	}
	if same && active == f.active {
		return
	}
	if !same {
		f.replaceItems(items)
	}
	f.active = active
	moved := false
	if index, ok := f.positions[active]; ok {
		y := float32(index) * sliceRowHeight
		top, bottom := f.Scroll.Offset.Y, f.Scroll.Offset.Y+f.Scroll.Size().Height
		if y < top {
			moved = f.moveTo(y)
		} else if y+68 > bottom {
			moved = f.moveTo(y + 68 - f.Scroll.Size().Height)
		}
	}
	if !same || moved {
		f.viewportChanged()
	} else {
		f.updateVisible()
	}
}

func (f *VerticalFilmstrip) replaceItems(items []filesystem.Item) {
	f.rebuilding = true
	f.Items = items
	f.Thumbs = make([]*SliceThumb, len(items))
	f.positions = make(map[string]int, len(items))
	for i, item := range items {
		f.positions[item.RecordKey()] = i
	}
	// A scan can publish more cuts while this strip is on screen. Reuse
	// resident cells with the same source version and displayed attributes.
	residents := make([]fyne.CanvasObject, 0, len(f.Content.Objects))
	for _, object := range f.Content.Objects {
		t := object.(*SliceThumb)
		if i, ok := f.positions[t.Item.RecordKey()]; ok {
			next := items[i]
			if t.Item.ImageKey() == next.ImageKey() && t.Item.Instance == next.Instance && t.Item.SeriesNumber == next.SeriesNumber {
				t.Item = next
				f.Thumbs[i] = t
				residents = append(residents, t)
				continue
			}
		}
		t.retire()
	}
	f.Content.Objects = residents
	f.Scroll.Refresh()
	f.rebuilding = false
}
func (f *VerticalFilmstrip) ResidentThumbs() []*SliceThumb {
	out := make([]*SliceThumb, 0, len(f.Content.Objects))
	for _, object := range f.Content.Objects {
		out = append(out, object.(*SliceThumb))
	}
	return out
}
func (f *VerticalFilmstrip) VisibleThumbs() []*SliceThumb {
	if f.rebuilding || !f.View.Visible() || f.Scroll.Size().Height <= 0 {
		return nil
	}
	f.updateVisible()
	top, bottom := f.Scroll.Offset.Y, f.Scroll.Offset.Y+f.Scroll.Size().Height
	var out []*SliceThumb
	for _, t := range f.ResidentThumbs() {
		y := t.Position().Y
		if y+t.Size().Height > top && y < bottom {
			out = append(out, t)
		}
	}
	return out
}
func (f *VerticalFilmstrip) Clear() { f.SetItems(nil, "") }
