package viewer

import (
	"fmt"
	"image/color"
	"math"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

var ClinicalInk = color.NRGBA{204, 204, 204, 255}
var OrientationInk = color.NRGBA{200, 138, 138, 255}

type hudBlock struct {
	box    *fyne.Container
	texts  []*canvas.Text
	values []string
}

func newHUDBlock(count int, right, bold bool) *hudBlock {
	b := &hudBlock{box: container.NewWithoutLayout()}
	for i := 0; i < count; i++ {
		t := canvas.NewText("", ClinicalInk)
		t.TextSize = 11
		if right {
			t.Alignment = fyne.TextAlignTrailing
		}
		if bold && i == 0 {
			t.Color = color.White
			t.TextStyle.Bold = true
		}
		b.texts = append(b.texts, t)
		b.box.Add(t)
	}
	return b
}
func TruncateHUD(raw string, width, size float32, bold bool) string {
	style := fyne.TextStyle{Bold: bold}
	if fyne.MeasureText(raw, size, style).Width <= width {
		return raw
	}
	r := []rune(raw)
	for len(r) > 0 {
		r = r[:len(r)-1]
		if fyne.MeasureText(string(r)+"…", size, style).Width <= width {
			return string(r) + "…"
		}
	}
	return ""
}
func (b *hudBlock) width(limit float32) float32 {
	var w float32
	for i, s := range b.values {
		w = max(w, fyne.MeasureText(s, 11, b.texts[i].TextStyle).Width)
	}
	return min(w, limit)
}
func (b *hudBlock) place(at fyne.Position, width, height float32) {
	b.box.Move(at)
	b.box.Resize(fyne.NewSize(width, height))
	for i, t := range b.texts {
		if i >= len(b.values) || float32(i+1)*16 > height {
			if t.Visible() {
				t.Hide()
			}
			continue
		}
		t.Move(fyne.NewPos(0, float32(i)*16))
		t.Resize(fyne.NewSize(width, 16))
		setHUDText(t, TruncateHUD(b.values[i], width, 11, t.TextStyle.Bold))
		showHUDText(t)
	}
}

// ViewportOverlay owns four anchored text blocks, orientation and physical rulers.
// Its minimum is independent of metadata length; small comparisons never expand.
type ViewportOverlay struct {
	widget.BaseWidget
	Data                 DicomMetadata
	layoutRevision       uint64
	blocks               [4]*hudBlock
	edges                [4]*canvas.Text
	vertical, horizontal *fyne.Container
	layout               viewportHUDLayout
}

func NewViewportOverlay() *ViewportOverlay {
	o := &ViewportOverlay{}
	for i, n := range []int{5, 6, 5, 4} {
		o.blocks[i] = newHUDBlock(n, i%2 == 1, i == 0)
	}
	for i := range o.edges {
		o.edges[i] = canvas.NewText("", OrientationInk)
		o.edges[i].TextSize = 12
	}
	o.vertical = container.NewWithoutLayout()
	o.horizontal = container.NewWithoutLayout()
	o.vertical.Hide()
	o.horizontal.Hide()
	o.layout.overlay = o
	o.ExtendBaseWidget(o)
	return o
}
func (o *ViewportOverlay) CreateRenderer() fyne.WidgetRenderer {
	var objects []fyne.CanvasObject
	for _, b := range o.blocks {
		objects = append(objects, b.box)
	}
	for _, t := range o.edges {
		objects = append(objects, t)
	}
	objects = append(objects, o.vertical, o.horizontal)
	return widget.NewSimpleRenderer(container.New(&o.layout, objects...))
}
func (o *ViewportOverlay) SetMetadata(d DicomMetadata) {
	same := o.Data.Edges == d.Edges && o.Data.PixelsPerMM == d.PixelsPerMM && o.Data.Calibration == d.Calibration
	for i := range d.Corners {
		same = same && slices.Equal(o.Data.Corners[i], d.Corners[i])
	}
	if same {
		return
	}
	o.Data = d
	o.layoutRevision++
	for i, b := range o.blocks {
		b.values = d.Corners[i]
	}
	for i, t := range o.edges {
		setHUDText(t, d.Edges[i])
	}
	if !o.Size().IsZero() {
		o.layout.Layout(nil, o.Size())
	}
}
func (o *ViewportOverlay) SetPixel(value string) {
	o.SetField(2, 3, value)
}
func (o *ViewportOverlay) SetField(corner, row int, value string) {
	if corner < 0 || corner >= len(o.blocks) || row < 0 || len(o.blocks[corner].values) <= row || o.blocks[corner].values[row] == value {
		return
	}
	o.blocks[corner].values[row] = value
	o.Data.Corners[corner][row] = value
	o.layoutRevision++
	t := o.blocks[corner].texts[row]
	setHUDText(t, TruncateHUD(value, t.Size().Width, t.TextSize, t.TextStyle.Bold))
}

func setHUDText(t *canvas.Text, value string) {
	if t.Text != value {
		t.Text = value
		t.Refresh()
	}
}

func showHUDText(t *canvas.Text) {
	if !t.Visible() {
		t.Show()
		t.Refresh()
	}
}

type viewportHUDLayout struct {
	overlay     *ViewportOverlay
	size        fyne.Size
	revision    uint64
	initialized bool
	rulers      [2]rulerInput
}

type rulerInput struct {
	at          fyne.Position
	available   float32
	ppm         float64
	calibration string
}

func (*viewportHUDLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(0, 0) }
func (l *viewportHUDLayout) Layout(_ []fyne.CanvasObject, s fyne.Size) {
	o := l.overlay
	if l.initialized && l.size == s && l.revision == o.layoutRevision {
		return
	}
	// Creating rulers while Fyne checks minimum sizes dirties the canvas.
	// Repeat the layout only after the viewport geometry or labels change.
	l.size, l.revision, l.initialized = s, o.layoutRevision, true
	pad := float32(12)
	limit := max(0, (s.Width-3*pad)/2)
	maxH := max(0, (s.Height-3*pad)/2)
	var widths, heights [4]float32
	for i, b := range o.blocks {
		widths[i] = b.width(limit)
		if i == 2 {
			widths[i] = min(limit, max(widths[i], fyne.MeasureText("Pixel: -32768 HU - (9999,9999)", 11, fyne.TextStyle{}).Width))
		}
		heights[i] = min(float32(len(b.values))*16, maxH)
		x, y := pad, pad
		if i%2 == 1 {
			x = s.Width - pad - widths[i]
		}
		if i >= 2 {
			y = s.Height - pad - heights[i]
		}
		b.place(fyne.NewPos(x, y), widths[i], heights[i])
	}
	for i, t := range o.edges {
		if t.Text == "" || i == 2 {
			if t.Visible() {
				t.Hide()
			}
			continue
		}
		sz := t.MinSize()
		x, y := (s.Width-sz.Width)/2, (s.Height-sz.Height)/2
		switch i {
		case 0:
			y = pad
		case 1:
			x = s.Width - pad - sz.Width
		case 3:
			x = pad
		}
		t.Move(fyne.NewPos(max(0, x), max(0, y)))
		t.Resize(sz)
		showHUDText(t)
	}
	// Rulers occupy only the free gaps between corner blocks. The edge marker
	// sits outside the vertical ruler and above the horizontal ruler.
	top := pad + heights[0] + 12
	bottom := s.Height - pad - heights[2] - 12
	left := pad + widths[2] + 12
	right := s.Width - pad - widths[3] - 12
	l.ruler(0, o.vertical, true, 100, rulerInput{fyne.NewPos(pad+24, top), bottom - top, o.Data.PixelsPerMM, o.Data.Calibration})
	l.ruler(1, o.horizontal, false, 200, rulerInput{fyne.NewPos(left, s.Height-pad-14), right - left, o.Data.PixelsPerMM, o.Data.Calibration})
}
func (l *viewportHUDLayout) ruler(index int, box *fyne.Container, vertical bool, nominal float64, input rulerInput) {
	if input.ppm <= 0 || math.IsInf(input.ppm, 0) || math.IsNaN(input.ppm) || input.available < 60 {
		input = rulerInput{}
	}
	if l.rulers[index] == input {
		return
	}
	l.rulers[index] = input
	at, available, ppm, calibration := input.at, input.available, input.ppm, input.calibration
	if ppm == 0 {
		hideRuler(box)
		return
	}
	length := float64(0)
	for _, n := range []float64{200, 100, 50, 20, 10, 5, 2, 1} {
		if n <= nominal && n*ppm <= float64(available)-24 && n*ppm >= 16 {
			length = n
			break
		}
	}
	if length == 0 {
		hideRuler(box)
		return
	}
	span := float32(length * ppm)
	offset := (available - span) / 2
	objects := make([]fyne.CanvasObject, 0, 13)
	line := func(x1, y1, x2, y2 float32) {
		v := canvas.NewLine(uitheme.HUDInk)
		v.StrokeWidth = 1
		v.Position1 = fyne.NewPos(x1, y1)
		v.Position2 = fyne.NewPos(x2, y2)
		objects = append(objects, v)
	}
	label := fmt.Sprintf("%g cm", length/10)
	if calibration == "mm (detector)" {
		label += " · det."
	} else if calibration == "mm (calibración sin confirmar)" {
		label += " · sin confirmar"
	}
	t := canvas.NewText(label, uitheme.HUDInk)
	t.TextSize = 10
	sz := t.MinSize()
	if vertical {
		box.Move(fyne.NewPos(at.X, at.Y+offset))
		box.Resize(fyne.NewSize(sz.Width+14, span))
		line(0, 0, 0, span)
		for i := 0; i <= 10; i++ {
			n := float32(i) * span / 10
			tick := float32(4)
			if i%5 == 0 {
				tick = 8
			}
			line(0, n, tick, n)
		}
		t.Move(fyne.NewPos(12, (span-sz.Height)/2))
	} else {
		if sz.Width > available {
			hideRuler(box)
			return
		}
		box.Move(fyne.NewPos(at.X+offset, at.Y))
		box.Resize(fyne.NewSize(span, 14))
		line(0, 0, span, 0)
		for i := 0; i <= 10; i++ {
			n := float32(i) * span / 10
			tick := float32(4)
			if i%5 == 0 {
				tick = 8
			}
			line(n, 0, n, -tick)
		}
		t.Move(fyne.NewPos((span-sz.Width)/2, -24))
	}
	box.Objects = append(objects, t)
	box.Show()
	canvas.Refresh(box)
}

func hideRuler(box *fyne.Container) {
	if box.Visible() {
		box.Hide()
	}
	box.Objects = nil
}
