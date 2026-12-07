package mprview

import (
	"fmt"
	"image/color"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/home/viewer2d/hud"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

type MprPane struct {
	widget.BaseWidget
	owner      *MprTab
	plane      mpr.Plane
	Image      *canvas.Image
	Hud        *viewer.ViewportOverlay
	border     *canvas.Rectangle
	References *fyne.Container
	Img        *imaging.Image
	Cached     mprFrame
	Info       dicom.Info
	View       viewport.View
	Mapping    viewport.Mapping
	Ppm        float64
	cursor     fyne.Position
	inside     bool
	reference  referenceGeometry
}

func newMPRPane(owner *MprTab, plane mpr.Plane) *MprPane {
	p := &MprPane{owner: owner, plane: plane, Image: canvas.NewImageFromImage(nil), Hud: viewer.NewViewportOverlay(), border: canvas.NewRectangle(color.Transparent), References: container.NewWithoutLayout()}
	p.Image.FillMode = canvas.ImageFillContain
	p.Image.ScaleMode = canvas.ImageScalePixels
	p.border.StrokeWidth = 1
	p.Hud.Hide()
	p.ExtendBaseWidget(p)
	return p
}
func (p *MprPane) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(canvas.NewRectangle(color.Black), p.Image, p.References, p.Hud, p.border))
}
func (p *MprPane) MinSize() fyne.Size { return fyne.NewSize(160, 150) }
func (p *MprPane) Resize(s fyne.Size) {
	changed := p.Size() != s
	p.BaseWidget.Resize(s)
	if changed {
		p.owner.Render()
	}
}
func (p *MprPane) setActive(active bool) {
	stroke := color.NRGBA{42, 42, 42, 255}
	if active {
		stroke = uitheme.Accent
	}
	if p.border.StrokeColor != stroke {
		p.border.StrokeColor = stroke
		p.border.Refresh()
	}
}
func (p *MprPane) Activate() {
	p.owner.Active = int(p.plane)
	p.owner.App.RefreshFooter()
	for i, pane := range p.owner.Panes {
		if pane != nil {
			pane.setActive(i == int(p.plane))
		}
	}
}
func (p *MprPane) publishHUD(state mpr.State, g mpr.Geometry, scale float64) {
	_, _, axis, _ := p.plane.Axes()
	d := viewer.MetadataFor(p.Info, p.Img, p.View, p.Mapping, scale, state.Point[axis]+1, g.Dimensions[axis], p.pixel())
	d.Corners[2][2] = fmt.Sprintf("Window/Level: %g/%g", state.Window.Width, state.Window.Center)
	if label := viewer.VOILabel(state.Display, p.Img, state.Manual); label != "" {
		d.Corners[2][2] = label
	}
	d.Corners[3][1] = p.plane.String() + " · " + p.Info.Description
	p.Hud.SetMetadata(d)
	p.Hud.Show()
}
func (p *MprPane) pixel() string {
	if !p.inside || p.Img == nil {
		return "Pixel: —"
	}
	at := p.Mapping.Inverse(viewport.Point{X: float64(p.cursor.X), Y: float64(p.cursor.Y)})
	return viewer.PixelReadout(p.Info, p.Img, int(math.Floor(at.X+.5)), int(math.Floor(at.Y+.5)))
}
func (p *MprPane) MouseIn(e *desktop.MouseEvent) { p.MouseMoved(e) }
func (p *MprPane) MouseOut()                     { p.inside = false; p.Hud.SetPixel("Pixel: —") }
func (p *MprPane) MouseMoved(e *desktop.MouseEvent) {
	p.inside = true
	p.cursor = e.Position
	p.Hud.SetPixel(p.pixel())
}
func (p *MprPane) MouseDown(e *desktop.MouseEvent) {
	if e.Button == desktop.MouseButtonPrimary {
		p.owner.App.Win.Canvas().Focus(p)
		p.Activate()
	}
}
func (p *MprPane) MouseUp(*desktop.MouseEvent) {}
func (p *MprPane) Tapped(e *fyne.PointEvent) {
	p.owner.App.Win.Canvas().Focus(p)
	p.Activate()
	if p.Img == nil {
		return
	}
	at := p.Mapping.Inverse(viewport.Point{X: float64(e.Position.X), Y: float64(e.Position.Y)})
	if at.X < -.5 || at.Y < -.5 || at.X >= float64(p.Img.Width)-.5 || at.Y >= float64(p.Img.Height)-.5 {
		return
	}
	m := p.owner
	m.Mu.Lock()
	if m.Volume != nil {
		point := m.State.Point
		_, _, axis, _ := p.plane.Axes()
		point[axis] = p.Info.Instance - 1
		m.State.Point = m.Volume.Geometry.Pick(p.plane, int(math.Floor(at.X+.5)), int(math.Floor(at.Y+.5)), point)
	}
	m.Mu.Unlock()
	m.Render()
}
func (p *MprPane) Dragged(e *fyne.DragEvent) {
	p.Activate()
	m := p.owner
	m.Mu.Lock()
	if m.Volume == nil {
		m.Mu.Unlock()
		return
	}
	dx, dy := float64(e.Dragged.DX), float64(e.Dragged.DY)
	switch m.Tool {
	case "Zoom":
		m.State.MagnifyPlane(p.plane, math.Exp(-dy*.012))
	case "Ventana y nivel":
		m.State.Manual = true
		m.State.Display.Preset = "Manual"
		if m.State.Display.Function == "" {
			m.State.Display.Function = p.Img.Function
			if m.State.Display.Function == "" {
				m.State.Display.Function = "LINEAR"
			}
		}
		f := math.Max(1, m.Volume.Default.Width/300)
		m.State.Window.Width = math.Max(imaging.MinimumWindow(m.State.Display.Function), m.State.Window.Width+dx*f)
		m.State.Window.Center += dy * f * float64(m.App.Prefs.Display.LevelDirection)
	default:
		m.State.Move(m.Volume.Geometry, p.plane, dx, dy, p.Ppm)
	}
	m.Mu.Unlock()
	m.Render()
}
func (p *MprPane) DragEnd()       {}
func (p *MprPane) FocusGained()   { p.Activate() }
func (p *MprPane) FocusLost()     {}
func (p *MprPane) TypedRune(rune) {}
func (p *MprPane) TypedKey(e *fyne.KeyEvent) {
	if f := p.owner.App.Win.Canvas().OnTypedKey(); f != nil {
		f(e)
	}
}
func (p *MprPane) AcceptsTab() bool { return true }
func (p *MprPane) Scrolled(e *fyne.ScrollEvent) {
	if e.Scrolled.DY == 0 {
		return
	}
	p.Activate()
	if d, ok := p.owner.App.Driver.(desktop.Driver); ok && d.CurrentKeyModifiers()&fyne.KeyModifierShortcutDefault != 0 {
		factor := 1.15
		if e.Scrolled.DY < 0 {
			factor = 1 / factor
		}
		p.owner.App.Present(func(s *mpr.State) { s.MagnifyPlane(p.plane, factor) })
		return
	}
	step := 1
	if e.Scrolled.DY > 0 {
		step = -1
	}
	p.owner.Scroll(step)
}
func (p *MprPane) referencesFor(state mpr.State, g mpr.Geometry) {
	x, y := g.Crosshair(p.plane, state.Point)
	next := referenceGeometry{x, y, p.Img.Width, p.Img.Height, p.Mapping, p.Size()}
	if p.reference != next {
		p.reference = next
		drawReferences(p.References, next)
	}
}
