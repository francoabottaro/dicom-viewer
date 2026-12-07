package mprview

import (
	"context"
	"image"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
)

type mprProjection struct {
	panel   *fyne.Container
	Image   *canvas.Image
	Sliders [3]*widget.Slider
	Shown   [3]*widget.Check
	syncing bool
	Frame   projectionFrame
	samples [3]mprFrame
}

type projectionRequest struct {
	point      [3]int
	Textures   [3]*imaging.Image
	transforms [3]imaging.Transform
	palette    *imaging.Palette
	reverse    bool
}

type projectionFrame struct {
	Request projectionRequest
	Raster  image.Image
}

func (m *MprTab) newProjection(g mpr.Geometry) *mprProjection {
	p := &mprProjection{Image: canvas.NewImageFromImage(nil)}
	p.Image.FillMode = canvas.ImageFillContain
	p.Image.SetMinSize(fyne.NewSize(160, 96))
	controls := container.NewVBox()
	for i := range p.Sliders {
		plane := mpr.Plane(i)
		_, _, axis, _ := plane.Axes()
		slider := widget.NewSlider(1, float64(max(2, g.Dimensions[axis])))
		slider.Step = 1
		if g.Dimensions[axis] == 1 {
			slider.Disable()
		}
		slider.OnChanged = func(value float64) {
			if p.syncing || !p.panel.Visible() || m.Closed {
				return
			}
			m.Mu.Lock()
			m.State.Point[axis] = int(value) - 1
			m.Mu.Unlock()
			m.Active = i
			m.Render()
		}
		check := widget.NewCheck(plane.String(), func(bool) { m.Render() })
		check.Checked = true
		p.Sliders[i], p.Shown[i] = slider, check
		controls.Add(container.NewBorder(nil, nil, check, nil, slider))
	}
	p.panel = container.NewBorder(nil, controls, nil, nil, container.NewStack(canvas.NewRectangle(color.Black), p.Image))
	return p
}

func (p *mprProjection) clear() {
	p.Frame = projectionFrame{}
	p.samples = [3]mprFrame{}
	p.Image.Image = nil
	p.Image.Refresh()
}

func (p *mprProjection) publish(frame projectionFrame, point [3]int) {
	p.syncing = true
	for i, slider := range p.Sliders {
		_, _, axis, _ := mpr.Plane(i).Axes()
		slider.SetValue(float64(point[axis] + 1))
	}
	p.syncing = false
	p.Frame = frame
	if p.Image.Image != frame.Raster {
		p.Image.Image = frame.Raster
		p.Image.Refresh()
	}
}

func buildProjection(ctx context.Context, engine *imaging.Engine, g mpr.Geometry, state mpr.State, frames [3]mprFrame, shown [3]bool, previous projectionFrame) (projectionFrame, error) {
	request := projectionRequest{point: state.Point, palette: frames[0].request.palette, reverse: state.Display.ReversePalette}
	for i, frame := range frames {
		if shown[i] {
			request.Textures[i] = frame.img
			request.transforms[i] = frame.request.transform
		}
	}
	if previous.Raster != nil && previous.Request == request {
		return previous, nil
	}
	var textures [3]PlaneTexture
	for i, img := range request.Textures {
		if img == nil {
			continue
		}
		table, err := engine.ColorTable(ctx, img, request.transforms[i], request.palette, request.reverse)
		if err != nil {
			return projectionFrame{}, err
		}
		textures[i] = PlaneTexture{Image: img, RGBA: table}
	}
	raster, err := ProjectOrthogonal(ctx, g, request.point, textures)
	return projectionFrame{Request: request, Raster: raster}, err
}
