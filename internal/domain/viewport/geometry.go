// Package viewport maps original pixel centres to and from display coordinates.
package viewport

import "math"

type Point struct{ X, Y float64 }
type View struct {
	Zoom, PanX, PanY       float64
	Turns                  int
	FlipX, FlipY, Original bool
}
type Mapping struct {
	cx, cy, ox, oy, sx, sy float64
	turns                  int
}

func (v View) Map(w, h int, col, row, screenW, screenH float64) Mapping {
	if col <= 0 || row <= 0 {
		col = 1
		row = 1
	}
	aspect := row / col
	dw, dh := float64(w), float64(h)*aspect
	if v.Turns%2 != 0 {
		dw, dh = dh, dw
	}
	scale := min(screenW/dw, screenH/dh)
	if v.Original {
		scale = 1
	}
	z := v.Zoom
	if z <= 0 {
		z = 1
	}
	scale *= z
	m := Mapping{float64(w-1) / 2, float64(h-1) / 2, screenW/2 + v.PanX, screenH/2 + v.PanY, scale, scale * aspect, v.Turns % 4}
	if v.FlipX {
		m.sx = -m.sx
	}
	if v.FlipY {
		m.sy = -m.sy
	}
	return m
}
func rotate(x, y float64, t int) (float64, float64) {
	switch (t + 4) % 4 {
	case 1:
		return -y, x
	case 2:
		return -x, -y
	case 3:
		return y, -x
	}
	return x, y
}
func (m Mapping) Forward(p Point) Point {
	x, y := rotate((p.X-m.cx)*m.sx, (p.Y-m.cy)*m.sy, m.turns)
	return Point{x + m.ox, y + m.oy}
}
func (m Mapping) Inverse(p Point) Point {
	x, y := rotate(p.X-m.ox, p.Y-m.oy, -m.turns)
	return Point{x/m.sx + m.cx, y/m.sy + m.cy}
}
func (v *View) Magnify(factor float64) { v.Zoom = math.Max(.025, math.Min(64, maxZoom(v.Zoom)*factor)) }
func maxZoom(v float64) float64 {
	if v == 0 {
		return 1
	}
	return v
}
