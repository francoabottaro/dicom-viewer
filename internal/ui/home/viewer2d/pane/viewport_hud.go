package pane

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2/driver/desktop"

	"dicomviewer/internal/ui/home/viewer2d/hud"
)

func (p *Pane) updateHUD() {
	if p.Img == nil || p.Item == nil {
		return
	}
	p.Pixel = p.cursorReadout()
	index, total := p.framePosition()
	data := viewer.MetadataFor(p.Item.Info, p.Img, p.View, p.Mapping(), float64(p.host.Win.Canvas().Scale()), index, total, p.Pixel)
	data.Corners[2][2] = fmt.Sprintf("Window/Level: %g/%g", p.Window.Width, p.Window.Center)
	if label := viewer.VOILabel(p.Display, p.Img, p.Manual); label != "" {
		data.Corners[2][2] = label
	}
	p.Hud.SetMetadata(data)
	p.Hud.Show()
}

func (p *Pane) framePosition() (index, total int) {
	return p.host.FramePosition(*p.Item)
}

func (p *Pane) RefreshFrameCounter() {
	if p.Img != nil && p.Item != nil {
		index, total := p.framePosition()
		p.Hud.SetField(2, 0, fmt.Sprintf("Frame: [1] %d / %d", index, total))
	}
}

var _ desktop.Hoverable = (*Pane)(nil)

func (p *Pane) MouseIn(e *desktop.MouseEvent) { p.MouseMoved(e) }
func (p *Pane) MouseMoved(e *desktop.MouseEvent) {
	p.cursor, p.cursorInside = e.Position, true
	if p.Img == nil || p.Item == nil {
		return
	}
	value := p.cursorReadout()
	p.Pixel = value
	p.Hud.SetPixel(value)
}
func (p *Pane) MouseOut() { p.cursorInside = false; p.Pixel = "Pixel: —"; p.Hud.SetPixel(p.Pixel) }
func (p *Pane) cursorReadout() string {
	if !p.cursorInside || p.Img == nil || p.Item == nil {
		return "Pixel: —"
	}
	pt, ok := p.imagePoint(p.cursor)
	if !ok {
		return "Pixel: —"
	}
	return viewer.PixelReadout(p.Item.Info, p.Img, int(math.Floor(pt.X+.5)), int(math.Floor(pt.Y+.5)))
}
