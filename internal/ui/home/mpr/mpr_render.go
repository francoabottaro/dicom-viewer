package mprview

import (
	"context"
	"fmt"
	"image"
	"math"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
)

type mprRasterRequest struct {
	pixels        *imaging.Image
	mapping       viewport.Mapping
	transform     imaging.Transform
	palette       *imaging.Palette
	reverse       bool
	width, height int
	scale         float64
}

type mprFrame struct {
	Volume  *mpr.Volume
	request mprRasterRequest
	info    dicom.Info
	img     *imaging.Image
	Raster  image.Image
	mapping viewport.Mapping
	view    viewport.View
	ppm     float64
}

func (m *MprTab) Render() {
	a := m.App
	if m.Closed || !m.Ready || a.Closed() || !a.IsActive(m) {
		return
	}
	m.Mu.Lock()
	v, state := m.Volume, m.State
	m.Mu.Unlock()
	if v == nil {
		return
	}
	var sizes [3]fyne.Size
	var previous [3]mprFrame
	ppm := math.Inf(1)
	scale := float64(a.Win.Canvas().Scale())
	if scale <= 0 {
		scale = 1
	}
	for i, p := range m.Panes {
		if m.Mode == Mpr3D {
			break
		}
		sizes[i] = p.Size()
		previous[i] = p.Cached
		if sizes[i].Width < 2 || sizes[i].Height < 2 {
			return
		}
		c, r, _, _ := mpr.Plane(i).Axes()
		w, h := float64(v.Geometry.Dimensions[c])*v.Geometry.Spacing[c], float64(v.Geometry.Dimensions[r])*v.Geometry.Spacing[r]
		if state.Turns%2 != 0 {
			w, h = h, w
		}
		ppm = math.Min(ppm, math.Min(float64(sizes[i].Width)/w, float64(sizes[i].Height)/h))
	}
	if state.Original {
		ppm = 1 / (v.Format.ColSpacing * scale)
	}
	var shown [3]bool
	var previousProjection projectionFrame
	if m.Projection != nil {
		previous = m.Projection.samples
		previousProjection = m.Projection.Frame
		for i, check := range m.Projection.Shown {
			shown[i] = check.Checked
		}
	}
	m.generation++
	generation := m.generation
	a.Worker.Submit(m.Key+"-render", true, func(ctx context.Context) {
		if (state.Display.Preset == "auto" || state.Display.Preset == "range") && !state.Manual {
			stats, err := v.Statistics(ctx)
			if err != nil {
				m.renderError(generation, err)
				return
			}
			state.Window = stats.Auto
			if state.Display.Preset == "range" {
				state.Window = stats.Full
			}
			state.Manual = true
			state.Display.Function = "LINEAR"
		}
		palette, err := a.Prefs.Catalog.Palette(state.Display.Palette)
		if err != nil {
			m.renderError(generation, err)
			return
		}
		var frames [3]mprFrame
		for i := range frames {
			p := mpr.Plane(i)
			_, _, axis, _ := p.Axes()
			cached := previous[i]
			info, img := cached.info, cached.img
			if cached.Volume != v || img == nil || info.Instance != state.Point[axis]+1 {
				info, img, err = v.Slice(ctx, p, state.Point[axis])
				if err != nil {
					m.renderError(generation, err)
					return
				}
			}
			transform, err := state.Display.Prepare(ctx, img, state.Window, state.Manual, state.Invert)
			if err != nil {
				m.renderError(generation, err)
				return
			}
			state.Window = transform.Window
			if m.Mode == Mpr3D {
				frames[i] = mprFrame{Volume: v, info: info, img: img, request: mprRasterRequest{transform: transform, palette: palette}}
				continue
			}
			planePPM := ppm * state.ZoomFor(p)
			view := state.View(v.Geometry, p, planePPM)
			mapping := view.Map(img.Width, img.Height, img.ColSpacing, img.RowSpacing, float64(sizes[i].Width), float64(sizes[i].Height))
			request := mprRasterRequest{img, mapping, transform, palette, state.Display.ReversePalette, int(math.Round(float64(sizes[i].Width) * scale)), int(math.Round(float64(sizes[i].Height) * scale)), scale}
			raster := cached.Raster
			if raster == nil || request != cached.request {
				raster, err = viewport.RenderDisplay(ctx, a.Engine, img, mapping, transform, palette, request.reverse, request.width, request.height, scale)
				if err != nil {
					m.renderError(generation, err)
					return
				}
			}
			frames[i] = mprFrame{Volume: v, request: request, info: info, img: img, Raster: raster, mapping: mapping, view: view, ppm: planePPM}
		}
		var projection projectionFrame
		if m.Mode == Mpr3D {
			projection, err = buildProjection(ctx, a.Engine, v.Geometry, state, frames, shown, previousProjection)
			if err != nil {
				m.renderError(generation, err)
				return
			}
		}
		if ctx.Err() != nil {
			return
		}
		fyne.Do(func() {
			if m.Closed || a.Closed() || m.generation != generation || !a.IsActive(m) {
				return
			}
			m.Mu.Lock()
			m.State.Window = state.Window
			m.State.Manual = state.Manual
			m.State.Display = state.Display
			m.Mu.Unlock()
			if m.Projection != nil {
				m.Projection.samples = frames
				m.Projection.publish(projection, state.Point)
			} else {
				for i, result := range frames {
					p := m.Panes[i]
					p.Cached = result
					p.Img = result.img
					p.Info = result.info
					p.Mapping = result.mapping
					p.View = result.view
					p.Ppm = result.ppm
					if p.Image.Image != result.Raster {
						p.Image.Image = result.Raster
						p.Image.Refresh()
					}
					p.publishHUD(state, v.Geometry, scale)
					p.referencesFor(state, v.Geometry)
					p.setActive(i == m.Active)
				}
			}
			plane := mpr.Plane(m.Active)
			_, _, axis, _ := plane.Axes()
			a.Message(fmt.Sprintf("%s · %s · %d / %d", m.Mode, plane, state.Point[axis]+1, v.Geometry.Dimensions[axis]))
			a.RefreshImageControls()
			a.RefreshFooter()
		})
	})
}
func (m *MprTab) renderError(generation uint64, err error) {
	if err == context.Canceled {
		return
	}
	fyne.Do(func() {
		if !m.Closed && !m.App.Closed() && m.generation == generation {
			m.App.Message("MPR: " + err.Error())
		}
	})
}
func (m *MprTab) Scroll(step int) {
	m.Mu.Lock()
	if m.Volume != nil {
		m.State.Scroll(m.Volume.Geometry, mpr.Plane(m.Active), step)
	}
	m.Mu.Unlock()
	m.Render()
}
func (m *MprTab) Reset() {
	m.Mu.Lock()
	if m.Volume != nil {
		m.State = mpr.NewState(m.Volume)
	}
	m.Mu.Unlock()
	m.refreshZoomControls()
	m.Render()
}
