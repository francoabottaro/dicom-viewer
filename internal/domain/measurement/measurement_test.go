package measurement

import (
	"testing"

	"dicomviewer/internal/domain/viewport"
)

func TestRectangleArea(t *testing.T) {
	a, b := viewport.Point{X: 5, Y: 2}, viewport.Point{X: 1, Y: 8}
	m := Mark{Kind: Rectangle, Points: []viewport.Point{a, b}}
	for _, tc := range []struct{ unit, want string }{
		{"px", "24.00 px²"},
		{"mm (detector)", "36.00 mm² (detector)"},
		{"mm (calibración sin confirmar)", "36.00 mm² (calibración sin confirmar)"},
	} {
		if got := m.Label(.5, 3, tc.unit); got != tc.want {
			t.Errorf("area in %s = %q, want %q", tc.unit, got, tc.want)
		}
	}
	path := m.Outline()
	if len(path) != 5 || path[0] != a || path[2] != b || path[4] != a {
		t.Fatalf("open or misplaced rectangle: %v", path)
	}
	store := NewStore(4096)
	if !Confirm(&m) {
		t.Fatal("rectangle did not confirm")
	}
	if _, err := store.Save("image", "v1", []Mark{m}); err != nil {
		t.Fatal(err)
	}
	if got := store.Load("image", "v1"); len(got) != 1 || got[0].Points[1] != b {
		t.Fatalf("rectangle did not survive a snapshot: %v", got)
	}
}

func TestMeasurements(t *testing.T) {
	p := []viewport.Point{{X: 0, Y: 0}, {X: 3, Y: 4}, {X: 6, Y: 0}}
	for _, v := range []struct {
		m          Mark
		col, row   float64
		unit, want string
	}{{Mark{Kind: "Distancia", Points: p}, 0, 0, "", "5.00 px"}, {Mark{Kind: "Distancia", Points: p}, 2, 1, "mm (detector)", "7.21 mm (detector)"}, {Mark{Kind: "Ángulo", Points: p}, 2, 1, "", "112.6°"}, {Mark{Kind: "Ángulo", Points: []viewport.Point{{}, {}, {X: 1}}}, 1, 1, "", "Indefinido"}, {Mark{Kind: "Texto", Text: "prueba"}, 1, 1, "", "prueba"}, {Mark{Kind: "Flecha", Points: p}, 1, 1, "", ""}, {Mark{}, 1, 1, "", ""}} {
		if got := v.m.Label(v.col, v.row, v.unit); got != v.want {
			t.Fatal(got, v.want)
		}
	}
}
