package measurement

import (
	"image/color"
	"testing"

	"dicomviewer/internal/domain/viewport"
)

func TestConfirmFirstPointAndIndividualColor(t *testing.T) {
	m := Mark{Kind: "Distancia", Points: []viewport.Point{{X: 1, Y: 2}, {X: 5, Y: 8}}}
	other := Mark{Kind: "Distancia", Points: append([]viewport.Point(nil), m.Points...)}
	if !Confirm(&m) || !m.Confirmed {
		t.Fatal("confirm")
	}
	c := color.NRGBA{255, 0, 0, 255}
	SetColor(&m, c)
	if m.Color != c || other.Color == c || m.Points[0] != other.Points[0] {
		t.Fatal("color touched other mark/anchor")
	}
	remaining := RemoveFirst(m.Points)
	if len(remaining) != 1 || remaining[0] != m.Points[1] || len(m.Points) != 2 {
		t.Fatal("first point")
	}
	if Confirm(&Mark{Kind: "Ángulo", Points: remaining}) {
		t.Fatal("incomplete accepted")
	}
}
