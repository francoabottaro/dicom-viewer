package viewer

import (
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
)

// REQ-009,013,015: four anchored blocks and physical scales remain separate
// across comparison sizes, anisotropic spacing, rotations and original scale.
func TestClinicalHUDGeometry(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	info := dicom.Info{Patient: "FANTOMA^PRUEBA", BirthDate: "19540216", Date: "20260724", Sex: "F", Institution: "CENTRO", Orientation: "1\\0\\0\\0\\1\\0"}
	img := &imaging.Image{Format: imaging.Format{Width: 512, Height: 512, ColSpacing: .5, RowSpacing: 1, Unit: "mm (calibrados)"}}
	o := NewViewportOverlay()
	w := app.NewWindow("HUD")
	w.SetContent(o)
	for _, size := range []fyne.Size{fyne.NewSize(1100, 800), fyne.NewSize(600, 480), fyne.NewSize(260, 190), fyne.NewSize(180, 100)} {
		for _, v := range []viewport.View{{Zoom: 1}, {Zoom: 2.5, Turns: 1, FlipX: true}, {Zoom: .25, Original: true}} {
			m := v.Map(512, 512, .5, 1, float64(size.Width), float64(size.Height))
			d := MetadataFor(info, img, v, m, 1, 1, 361, "")
			o.Resize(size)
			o.SetMetadata(d)
			if d.Corners[0][0] != "FANTOMA, PRUEBA" || d.Corners[0][4] != "72 Years" || !strings.HasSuffix(d.Corners[2][4], "AXIAL") {
				t.Fatal("clinical metadata", d)
			}
			// One physical millimetre must have the same screen length on either
			// axis even with non-square pixels and a quarter-turn.
			a, b := m.Forward(viewport.Point{}), m.Forward(viewport.Point{Y: 1})
			if math.Abs(math.Hypot(b.X-a.X, b.Y-a.Y)/img.RowSpacing-d.PixelsPerMM) > 1e-8 {
				t.Fatal("ruler ignored anisotropy/rotation")
			}
			for i, block := range o.blocks {
				p, s := block.box.Position(), block.box.Size()
				if p.X < 11 || p.Y < 11 || p.X+s.Width > size.Width-11 || p.Y+s.Height > size.Height-11 {
					t.Fatal("unanchored corner", i, p, s, size)
				}
			}
			if o.vertical.Visible() {
				y := o.vertical.Position().Y
				bottom := y + o.vertical.Size().Height
				if y < o.blocks[0].box.Position().Y+o.blocks[0].box.Size().Height || bottom > o.blocks[2].box.Position().Y {
					t.Fatal("vertical ruler overlaps text")
				}
			}
			if o.horizontal.Visible() {
				x := o.horizontal.Position().X
				right := x + o.horizontal.Size().Width
				if x < o.blocks[2].box.Position().X+o.blocks[2].box.Size().Width || right > o.blocks[3].box.Position().X {
					t.Fatal("horizontal ruler overlaps text")
				}
			}
		}
	}
	img.Unit = "px"
	d := MetadataFor(info, img, viewport.View{Zoom: 1}, viewport.View{Zoom: 1}.Map(512, 512, 1, 1, 600, 480), 1, 1, 1, "")
	o.SetMetadata(d)
	if o.vertical.Visible() || o.horizontal.Visible() {
		t.Fatal("invented physical calibration")
	}
	if PixelReadout(dicom.Info{RescaleType: ""}, &imaging.Image{Format: imaging.Format{Width: 1, Height: 1, Allocated: 8, Stored: 8, High: 7, Slope: 1}, Data: []byte{7}}, 0, 0) != "Pixel: 7 - (0,0)" {
		t.Fatal("invented HU")
	}
}

// REQ-017/019: the canvas can lay out the HUD again during a paint. With the
// same metadata and size it must keep the existing ruler objects.
func TestHUDReusesUnchangedLayout(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	o := NewViewportOverlay()
	o.SetMetadata(DicomMetadata{PixelsPerMM: 2, Calibration: "mm (calibrados)"})
	l := &viewportHUDLayout{overlay: o}
	size := fyne.NewSize(900, 700)
	l.Layout(nil, size)
	vertical := o.vertical.Objects[0]
	horizontal := o.horizontal.Objects[0]
	l.Layout(nil, size)
	if o.vertical.Objects[0] != vertical || o.horizontal.Objects[0] != horizontal {
		t.Fatal("unchanged layout recreated the rulers")
	}
	l.Layout(nil, fyne.NewSize(930, 730))
	if o.vertical.Objects[0] == vertical || o.horizontal.Objects[0] == horizontal {
		t.Fatal("changing the size did not update the ruler layout")
	}
	o.SetMetadata(DicomMetadata{})
	l.Layout(nil, fyne.NewSize(930, 730))
	if o.vertical.Visible() || o.horizontal.Visible() {
		t.Fatal("removing calibration left a ruler visible")
	}
}
