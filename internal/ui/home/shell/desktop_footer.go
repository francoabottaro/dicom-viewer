package shell

import (
	"fmt"
	"math"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

func validZoom(z float64) float64 {
	if math.IsNaN(z) || math.IsInf(z, 0) || z <= 0 {
		return 1
	}
	return math.Max(.025, math.Min(64, z))
}
func zoomPosition(z float64) float64 { return math.Log2(validZoom(z)) }
func zoomFromPosition(pos float64) float64 {
	if math.IsNaN(pos) || math.IsInf(pos, 0) {
		return 1
	}
	return validZoom(math.Exp2(pos))
}
func (a *Desktop) makeFooter() fyne.CanvasObject {
	move := a.toolbarButton("Mover", func() {
		tool := a.tool
		if a.activeMPR != nil {
			tool = a.activeMPR.Tool
		}
		if tool == "Mover" {
			a.setTool("Ventana y nivel")
		} else {
			a.setTool("Mover")
		}
	})
	a.zoomLabel = a.newLabel("—")
	a.zoomLabel.Alignment = fyne.TextAlignTrailing
	slider := a.newZoomSlider(math.Log2(.025), math.Log2(64))
	a.zoomSlider = &slider.Slider
	a.zoomSlider.Step = .01
	a.zoomSlider.OnChanged = func(value float64) {
		if !a.refreshingZoom {
			a.setFooterZoom(zoomFromPosition(value))
		}
	}
	minus := a.footerButton("Alejar", func() {
		z, _, ok := a.footerZoom()
		if ok {
			a.setFooterZoom(z / 1.15)
		}
	})
	plus := a.footerButton("Acercar", func() {
		z, _, ok := a.footerZoom()
		if ok {
			a.setFooterZoom(z * 1.15)
		}
	})
	zoom := container.NewBorder(nil, nil, minus, container.NewHBox(plus, a.zoomLabel), container.NewThemeOverride(slider, uitheme.NewSurface("zoom")))
	row := container.New(footerLayout{}, move, zoom, a.spinner)
	a.refreshTools()
	a.refreshFooter()
	return surface(container.New(layout.NewCustomPaddedLayout(3, 3, 12, 12), container.NewBorder(desktopRule("line"), nil, nil, nil, row)), "footer")
}

func (a *Desktop) footerButton(key string, action func()) fyne.CanvasObject {
	b := components.NewPillButton("", toolbarIcon(key), action)
	a.bindAccessibleName(b, key)
	a.bindHelp(b, key)
	return toolbarPill(b)
}

type footerLayout struct{}

func (footerLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(500, 32) }
func (footerLayout) Layout(o []fyne.CanvasObject, s fyne.Size) {
	left := o[0].MinSize().Width
	right := theme.IconInlineSize()
	o[0].Move(fyne.NewPos(0, 0))
	o[0].Resize(fyne.NewSize(left, s.Height))
	o[1].Move(fyne.NewPos(left+12, 0))
	o[1].Resize(fyne.NewSize(max(0, s.Width-left-right-24), s.Height))
	o[2].Move(fyne.NewPos(s.Width-right, 0))
	o[2].Resize(fyne.NewSize(right, s.Height))
}

// The slider expresses magnification relative to each view's fit; the readout
// uses the same physical pixel scale as the HUD (including HiDPI/rotation).
func (a *Desktop) footerZoom() (factor, percent float64, available bool) {
	scale := float64(a.win.Canvas().Scale())
	if scale <= 0 {
		scale = 1
	}
	if m := a.activeMPR; m != nil {
		m.Mu.Lock()
		z := m.State.ZoomFor(mpr.Plane(m.Active))
		ready := m.Ready
		m.Mu.Unlock()
		if !ready {
			return 1, 0, false
		}
		p := m.Panes[m.Active]
		if p == nil || p.Img == nil {
			return z, 0, false
		}
		from, to := p.Mapping.Forward(viewport.Point{}), p.Mapping.Forward(viewport.Point{X: 1})
		return z, 100 * scale * math.Hypot(to.X-from.X, to.Y-from.Y), true
	}
	p := a.panes[a.active]
	if p == nil || p.Item == nil || p.Img == nil {
		return 1, 0, false
	}
	m := p.Mapping()
	from, to := m.Forward(viewport.Point{}), m.Forward(viewport.Point{X: 1})
	return validZoom(p.View.Zoom), 100 * scale * math.Hypot(to.X-from.X, to.Y-from.Y), true
}
func (a *Desktop) setFooterZoom(target float64) {
	current, _, ok := a.footerZoom()
	if !ok {
		return
	}
	target = validZoom(target)
	if m := a.activeMPR; m != nil {
		m.Mu.Lock()
		m.State.MagnifyPlane(mpr.Plane(m.Active), target/validZoom(current))
		m.Mu.Unlock()
		m.Render()
	} else {
		p := a.panes[a.active]
		p.View.Zoom = target
		p.Draw()
		a.syncGeometry(p, true, false)
	}
	a.refreshFooter()
}
func (a *Desktop) refreshFooter() {
	if a.zoomSlider == nil || a.footerPane == a.active && a.waitingForSlice() {
		return
	}
	a.footerPane = a.active
	factor, percent, ok := a.footerZoom()
	if value := zoomPosition(factor); a.zoomSlider.Value != value {
		a.refreshingZoom = true
		a.zoomSlider.SetValue(value)
		a.refreshingZoom = false
	}
	label := "—"
	if ok {
		a.zoomSlider.Enable()
		label = fmt.Sprintf("%.2f%%", percent)
	} else {
		a.zoomSlider.Disable()
	}
	setLabelText(a.zoomLabel, label)
}
