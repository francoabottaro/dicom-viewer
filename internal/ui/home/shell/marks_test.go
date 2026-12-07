package shell

import (
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
)

func menuAction(t *testing.T, m *fyne.Menu, label string) func() {
	t.Helper()
	for _, v := range m.Items {
		if v.Label == label && v.Action != nil {
			return v.Action
		}
	}
	t.Fatalf("missing action %q", label)
	return nil
}

func TestAnnotationsAndViewActions(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	exe := filepath.Join(root, "visor")
	if e := os.WriteFile(exe, nil, 0700); e != nil {
		t.Fatal(e)
	}
	prefs, e := config.Open(exe)
	if e != nil {
		t.Fatal(e)
	}
	desk := New(app, prefs)
	defer func() { desk.Close(); desk.Wait() }()
	desk.Window().Show()
	desk.Open([]string{filepath.Join("..", "..", "..", "..", "testdata", "dicom", "NATIVE16")})
	app.driver.waitIdle(t, desk.scanner)
	app.driver.waitIdle(t, desk.worker)
	p := desk.panes[0]
	if p.Img == nil {
		t.Fatal("missing original")
	}
	for _, kind := range []string{"Flecha", "Ángulo", "Texto"} {
		menuAction(t, desk.measurements(), kind)()
		points := []viewport.Point{{X: 1, Y: 0}, {X: 2, Y: 1}, {X: 1, Y: 1}}
		for j, pt := range points {
			pos := p.Mapping().Forward(pt)
			p.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(pos.X), float32(pos.Y))})
			if kind == "Texto" {
				var entry *widget.Entry
				for _, o := range test.LaidOutObjects(desk.win.Canvas().Overlays().Top()) {
					if en, ok := o.(*widget.Entry); ok {
						entry = en
						break
					}
				}
				if entry == nil {
					t.Fatal("annotation input missing")
				}
				entry.SetText("Referencia")
				test.Tap(dialogButton(t, desk, "Guardar"))
				break
			}
			if kind == "Flecha" && j == 1 {
				break
			}
		}
	}
	if len(p.Marks) != 3 || p.Marks[2].Text != "Referencia" {
		t.Fatal(p.Marks)
	}
	original := p.Marks[1].Points[1]
	for _, act := range []string{"Escala original", "Voltear horizontal", "Voltear vertical", "Girar 90°", "Invertir", "Ajustar a pantalla"} {
		menuAction(t, desk.actions(), act)()
		app.driver.waitIdle(t, desk.worker)
	}
	if p.View.Original || !p.View.FlipX || !p.View.FlipY || !p.Invert || p.Marks[1].Points[1] != original {
		t.Fatal("transforms broke measurement")
	}
	desk.setTool("Mover")
	p.DoubleTapped(&fyne.PointEvent{})
	if !desk.expanded {
		t.Fatal("expand")
	}
	p.DoubleTapped(&fyne.PointEvent{})
	p.TappedSecondary(&fyne.PointEvent{})
	if pop := desk.win.Canvas().Overlays().Top(); pop != nil {
		desk.helpMenu.Hide()
	} else {
		t.Fatal("context menu")
	}
	menuAction(t, desk.measurements(), "Borrar marcas")()
	if len(p.Marks) != 0 {
		t.Fatal("marks not cleared")
	}
	for _, m := range desk.menu().Items {
		if m.Label != "Ver" {
			continue
		}
		menuAction(t, m, "Bajo consumo")()

	}
	loaded, e := config.Open(exe)
	if e != nil || !loaded.LowPower {
		t.Fatal(loaded, e)
	}
	// A focused search field must consume image shortcuts as ordinary text.
	var search *widget.Entry
	for _, o := range test.LaidOutObjects(desk.sidebar) {
		if en, ok := o.(*widget.Entry); ok {
			search = en
			break
		}
	}
	if search == nil {
		t.Fatal("missing search field")
	}
	desk.win.Canvas().Focus(search)
	if desk.win.Canvas().Focused() != search {
		t.Fatal("search not focused")
	}
	was := p.Invert
	desk.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyI})
	if p.Invert != was {
		t.Fatal("shortcut captured typing")
	}
	app.driver.waitIdle(t, desk.worker)
}
