package mpr

import (
	"math"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
)

// State holds the shared patient-space reference and presentation, with optional
// independent magnification per plane. The UI protects it with its tab's mutex.
type State struct {
	Display                  imaging.Display
	Point                    [3]int
	Pan                      [3]float64 // patient millimetres, rather than unrelated screen offsets
	Zoom                     float64
	SingleZoom               bool
	PlaneZoom                [3]float64
	Original, Invert, Manual bool
	Window                   imaging.Window
	Turns                    int
	FlipX, FlipY             bool
}

func NewState(v *Volume) State {
	d := v.Geometry.Dimensions
	return State{Point: [3]int{d[0] / 2, d[1] / 2, d[2] / 2}, Zoom: 1, Window: v.Default}
}
func (s *State) Scroll(g Geometry, p Plane, step int) {
	_, _, axis, _ := p.Axes()
	s.Point[axis] = max(0, min(g.Dimensions[axis]-1, s.Point[axis]+step))
}
func (s *State) Magnify(factor float64) { s.Zoom = math.Max(.025, math.Min(64, s.Zoom*factor)) }

// ZoomFor is the magnification of one plane relative to the common physical fit.
func (s State) ZoomFor(p Plane) float64 {
	if s.SingleZoom {
		return s.PlaneZoom[p]
	}
	return s.Zoom
}

// SetSingleZoom keeps the current view on entry and adopts the active plane's
// magnification when returning to synchronized zoom.
func (s *State) SetSingleZoom(single bool, active Plane) {
	if single == s.SingleZoom {
		return
	}
	if single {
		s.PlaneZoom = [3]float64{s.Zoom, s.Zoom, s.Zoom}
	} else {
		s.Zoom = s.PlaneZoom[active]
	}
	s.SingleZoom = single
}

func (s *State) MagnifyPlane(p Plane, factor float64) {
	if s.SingleZoom {
		s.PlaneZoom[p] = math.Max(.025, math.Min(64, s.PlaneZoom[p]*factor))
		return
	}
	s.Magnify(factor)
}
func rotation(x, y float64, turns int) (float64, float64) {
	switch (turns%4 + 4) % 4 {
	case 1:
		return -y, x
	case 2:
		return -x, -y
	case 3:
		return y, -x
	}
	return x, y
}
func (s State) View(g Geometry, p Plane, ppm float64) viewport.View {
	c, r, _, sign := p.Axes()
	px, py := s.Pan[c]*ppm, s.Pan[r]*float64(sign)*ppm
	if s.FlipX {
		px = -px
	}
	if s.FlipY {
		py = -py
	}
	px, py = rotation(px, py, s.Turns)
	return viewport.View{Original: true, Zoom: ppm * g.Spacing[c], PanX: px, PanY: py, Turns: s.Turns, FlipX: s.FlipX, FlipY: s.FlipY}
}
func (s *State) Move(g Geometry, p Plane, dx, dy, ppm float64) {
	if ppm <= 0 {
		return
	}
	dx, dy = rotation(dx, dy, -s.Turns)
	if s.FlipX {
		dx = -dx
	}
	if s.FlipY {
		dy = -dy
	}
	c, r, _, sign := p.Axes()
	s.Pan[c] += dx / ppm
	s.Pan[r] += dy / ppm * float64(sign)
}
