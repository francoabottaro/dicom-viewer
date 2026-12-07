package mpr

import "testing"

// REQ-042/MPR-006: mode transitions preserve the active scale, single-plane
// gestures leave the other planes and clinical reference/presentation intact.
func TestZoomScope(t *testing.T) {
	s := State{Zoom: 2, Point: [3]int{4, 5, 6}, Pan: [3]float64{1, 2, 3}, Invert: true}
	initial := s
	s.SetSingleZoom(true, Axial)
	s.MagnifyPlane(Coronal, 1.5)
	if s.ZoomFor(Axial) != 2 || s.ZoomFor(Coronal) != 3 || s.ZoomFor(Sagittal) != 2 {
		t.Fatal("single gesture changed another plane", s)
	}
	s.SetSingleZoom(true, Axial) // Selecting an already active mode is a no-op.
	if s.ZoomFor(Coronal) != 3 {
		t.Fatal("reselecting mode discarded independent zoom")
	}
	s.SetSingleZoom(false, Coronal)
	s.MagnifyPlane(Sagittal, 2)
	for p := Axial; p <= Sagittal; p++ {
		if s.ZoomFor(p) != 6 {
			t.Fatal("multiple mode did not follow the active scale", p, s)
		}
	}
	s.SetSingleZoom(true, Sagittal)
	s.MagnifyPlane(Axial, 1e10)
	s.MagnifyPlane(Coronal, 1e-10)
	if s.ZoomFor(Axial) != 64 || s.ZoomFor(Coronal) != .025 || s.ZoomFor(Sagittal) != 6 {
		t.Fatal("zoom bounds or isolation failed", s)
	}
	if s.Point != initial.Point || s.Pan != initial.Pan || s.Invert != initial.Invert || s.Window != initial.Window {
		t.Fatal("zoom modified reference or intensity", s)
	}
}
