// Package measurement computes lengths, angles and areas in image coordinates.
package measurement

import (
	"fmt"
	"image/color"
	"math"
	"strings"

	"dicomviewer/internal/domain/viewport"
)

const Rectangle = "Área rectangular"

type Mark struct {
	ID                uint64
	Kind, Text        string
	Confirmed         bool
	Points            []viewport.Point
	Color, Background color.NRGBA
}

func (m Mark) Label(col, row float64, unit string) string {
	if col <= 0 || row <= 0 {
		col = 1
		row = 1
		unit = "px"
	}
	if m.Kind == Rectangle && unit == "px" {
		col, row = 1, 1
	}
	if m.Kind == "Texto" {
		return m.Text
	}
	if len(m.Points) < 2 {
		return ""
	}
	a, b := m.Points[0], m.Points[1]
	x, y := (a.X-b.X)*col, (a.Y-b.Y)*row
	if m.Kind == "Distancia" {
		return fmt.Sprintf("%.2f %s", math.Hypot(x, y), unit)
	}
	if m.Kind == Rectangle && x != 0 && y != 0 {
		lengthUnit, qualifier, found := strings.Cut(unit, " ")
		areaUnit := lengthUnit + "²"
		if found {
			areaUnit += " " + qualifier
		}
		return fmt.Sprintf("%.2f %s", math.Abs(x*y), areaUnit)
	}
	if m.Kind == "Ángulo" && len(m.Points) == 3 {
		c := m.Points[2]
		u, v := (c.X-b.X)*col, (c.Y-b.Y)*row
		if math.Hypot(x, y)*math.Hypot(u, v) == 0 {
			return "Indefinido"
		}
		return fmt.Sprintf("%.1f°", math.Atan2(math.Abs(x*v-y*u), x*u+y*v)*180/math.Pi)
	}
	return ""
}

// Outline closes a rectangle defined by two opposite corners in image coordinates.
// Other marks use their original points in drawing order.
func (m Mark) Outline() []viewport.Point {
	if m.Kind != Rectangle || len(m.Points) != 2 {
		return m.Points
	}
	a, b := m.Points[0], m.Points[1]
	return []viewport.Point{a, {X: a.X, Y: b.Y}, b, {X: b.X, Y: a.Y}, a}
}

// Confirm keeps immutable image-space points; presentation transforms never edit them.
func Confirm(m *Mark) bool {
	need := 2
	if m.Kind == "Ángulo" {
		need = 3
	}
	if m.Kind == "Texto" {
		need = 1
	}
	if len(m.Points) != need {
		return false
	}
	m.Confirmed = true
	return true
}
func RemoveFirst(points []viewport.Point) []viewport.Point {
	if len(points) == 0 {
		return nil
	}
	return append([]viewport.Point(nil), points[1:]...)
}
func SetColor(m *Mark, c color.NRGBA) { m.Color = c }
