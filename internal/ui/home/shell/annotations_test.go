package shell

import (
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/home/viewer2d/marks"
	"dicomviewer/internal/ui/shared/components"
)

// REQ-010,014–016. Enter through the toolbar popup, then reproduce the native
// driver's rapid MouseDown/MouseUp/DoubleTapped sequence and a dragged measure.
func TestMeasurementMouseAndTextEditing(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	exe := filepath.Join(t.TempDir(), "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	a.Open([]string{"../../../../testdata/dicom/NATIVE16"})
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	p := a.panes[0]
	if p.Img == nil {
		t.Fatal("missing fixture image")
	}
	original := append([]byte(nil), p.Img.Data...)
	selectTool := func(index int) {
		t.Helper()
		test.Tap(a.toolButtons["Mediciones"])
		var rows []*components.PillButton
		for _, obj := range test.LaidOutObjects(a.helpMenu.panels[0].rows) {
			if b, ok := obj.(*components.PillButton); ok {
				rows = append(rows, b)
			}
		}
		if index >= len(rows) {
			t.Fatal("Mediciones toolbar did not open its menu")
		}
		test.Tap(rows[index])
		if a.tool != "Mediciones" || !a.toolButtons["Mediciones"].Active || a.win.Canvas().Overlays().Top() != nil {
			t.Fatal("measurement menu did not activate and close")
		}
	}
	pos := func(x, y float64) fyne.Position {
		pt := p.Mapping().Forward(viewport.Point{X: x, Y: y})
		return fyne.NewPos(float32(pt.X), float32(pt.Y))
	}
	click := func(at fyne.Position) {
		ev := &desktop.MouseEvent{Button: desktop.MouseButtonPrimary, PointEvent: fyne.PointEvent{Position: at}}
		p.MouseDown(ev)
		// The desktop driver resolves focus after MouseDown. Opening a modal
		// there would lose its input focus before the click is dispatched.
		if a.win.Canvas().Focused() != p {
			a.win.Canvas().Unfocus()
		}
		p.MouseUp(ev)
	}
	selectTool(0) // Distancia
	first, second := pos(0, 0), pos(2, 1)
	click(first)
	click(second)
	p.DoubleTapped(&fyne.PointEvent{Position: first})
	if a.expanded || len(p.Marks) != 1 || len(p.Points) != 0 || p.Marks[0].Kind != "Distancia" {
		t.Fatal("quick clicks lost the measurement or expanded the viewport", p.Marks)
	}
	selectTool(1) // Ángulo, with the first two clicks merged by the driver.
	click(first)
	click(second)
	p.DoubleTapped(&fyne.PointEvent{Position: first})
	third := pos(3, 0)
	click(third)
	p.Tapped(&fyne.PointEvent{Position: third})
	if len(p.Marks) != 2 || len(p.Marks[1].Points) != 3 {
		t.Fatal("angle did not keep all three clicks")
	}
	selectTool(2) // Flecha by drag
	click(first)
	p.Dragged(&fyne.DragEvent{PointEvent: fyne.PointEvent{Position: second}, Dragged: fyne.NewDelta(second.X-first.X, second.Y-first.Y)})
	if p.Preview == nil {
		t.Fatal("no drag preview")
	}
	p.DragEnd()
	if len(p.Marks) != 3 || p.Preview != nil || len(p.Points) != 0 {
		t.Fatal("drag did not finish the arrow")
	}
	selectTool(3) // Texto
	click(first)
	p.Tapped(&fyne.PointEvent{Position: first})
	editForm := func(value, ink, background string) {
		t.Helper()
		var entry *widget.Entry
		for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
			switch w := obj.(type) {
			case *widget.Entry:
				entry = w
				w.SetText(value)
			case *widget.Select:
				if len(w.Options) == len(marks.AnnotationColors) {
					w.SetSelected(ink)
				} else {
					w.SetSelected(background)
				}
			}
		}
		if entry == nil {
			t.Fatal("text editor missing")
		}
		if a.win.Canvas().Focused() != entry {
			t.Fatal("deferred viewport tap stole focus from text input")
		}
		test.Tap(dialogButton(t, a, "Guardar"))
	}
	editForm("Referencia", "Cian", "Negro")
	if len(p.Marks) != 4 || p.Marks[3].Text != "Referencia" || p.Marks[3].Color != (color.NRGBA{0, 255, 255, 255}) {
		t.Fatal("text or color not saved", p.Marks)
	}
	anchor := p.Marks[3].Points[0]
	a.rotate()
	app.driver.waitIdle(t, a.worker)
	a.win.Resize(fyne.NewSize(1100, 750))
	app.driver.waitIdle(t, a.worker)
	box, size := p.TextBounds(p.Marks[3])
	hit := box.Add(fyne.NewPos(size.Width/2, size.Height/2))
	if p.TextAt(hit) != 3 || p.Marks[3].Points[0] != anchor {
		t.Fatal("transformed text lost its hit target or original coordinate")
	}
	foundBox := false
	for _, obj := range p.Overlay.Objects {
		if r, ok := obj.(*canvas.Rectangle); ok && r.Position() == box && r.Size() == size && r.StrokeWidth == 1 && r.StrokeColor == p.Marks[3].Color && r.FillColor == p.Marks[3].Background {
			foundBox = true
		}
	}
	if !foundBox {
		t.Fatal("text missing thin colored frame and chosen background")
	}
	a.setTool("Mover")
	p.Tapped(&fyne.PointEvent{Position: hit})
	editForm("Corregido", "Magenta", "Transparente")
	if len(p.Marks) != 4 || p.Marks[3].Text != "Corregido" || p.Marks[3].Background.A != 0 {
		t.Fatal("editing appended or failed to update the text")
	}
	p.Tapped(&fyne.PointEvent{Position: hit})
	test.Tap(dialogButton(t, a, "Eliminar texto"))
	if len(p.Marks) != 3 || p.Marks[0].Kind != "Distancia" || a.win.Canvas().Overlays().Top() != nil {
		t.Fatal("individual text deletion affected other measures or left dialog open")
	}
	for i, pixel := range original {
		if p.Img.Data[i] != pixel {
			t.Fatal("annotation editing altered original pixels")
		}
	}
	// Toolbar and menu must both advertise the return operation.
	test.Tap(a.fullButton)
	if !a.win.FullScreen() || a.fullButton.AccessibilityLabel() != "Modo ventana" {
		t.Fatal("fullscreen control did not offer window mode")
	}
	menuAction(t, a.menu().Items[2], "Modo ventana")()
	if a.win.FullScreen() || a.fullButton.AccessibilityLabel() != "Pantalla completa" {
		t.Fatal("window mode did not restore labels")
	}
	app.driver.waitIdle(t, a.worker)
}
