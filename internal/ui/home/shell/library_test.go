package shell

import (
	"archive/zip"
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/shared/components"
)

func dialogButton(t *testing.T, desk *Desktop, name string) *widget.Button {
	t.Helper()
	overlay := desk.win.Canvas().Overlays().Top()
	if overlay != nil {
		for _, o := range test.LaidOutObjects(overlay) {
			switch b := o.(type) {
			case *widget.Button:
				if b.Text == name {
					return b
				}
			case *components.ModalDangerButton:
				if b.Text == name {
					return &b.Button
				}
			case *components.PillButton:
				if b.AccessibilityLabel() == name {
					return &b.Button
				}
			}
		}
	}
	t.Fatalf("dialog action %q missing", name)
	return nil
}

func TestLibraryDialogs(t *testing.T) {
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
	desk.win.Show()
	idle := func() { app.driver.waitIdle(t, desk.scanner); app.driver.waitIdle(t, desk.worker) }
	desk.RefreshLibrary()
	idle()
	if len(desk.catalog) != 0 {
		t.Fatal("unexpected library")
	}
	// Select an external directory using the actual file picker.
	chosen := ""
	desk.choose("Elegir carpeta", true, func(paths []string) { chosen = paths[0] })
	idle()
	var entry *widget.Entry
	for _, obj := range test.LaidOutObjects(desk.win.Canvas().Overlays().Top()) {
		if en, ok := obj.(*widget.Entry); ok {
			entry = en
			break
		}
	}
	if entry == nil {
		t.Fatal("missing path")
	}
	dir, e := filepath.Abs(filepath.Join("..", "..", "..", "..", "testdata", "dicom"))
	if e != nil {
		t.Fatal(e)
	}
	entry.SetText(dir)
	entry.OnSubmitted(dir)
	idle()
	test.Tap(dialogButton(t, desk, "Abrir carpeta actual"))
	if chosen != dir {
		t.Fatal(chosen, dir)
	}
	desk.library.FindImport([]string{filepath.Join(chosen, "DICOMDIR")})
	idle()
	test.Tap(dialogButton(t, desk, "Copiar"))
	idle()
	idle()
	if len(desk.items) != 2 || !desk.items[0].Local {
		t.Fatal("import did not reach catalog", len(desk.items))
	}
	tapSeriesForRecord(t, desk, desk.items[0].RecordKey())
	idle()
	p := desk.panes[0]
	if p.Img == nil || len(desk.thumbs) == 0 {
		t.Fatal("image or thumbnails missing")
	}
	for _, mode := range []string{"Mover", "Zoom", "Ventana y nivel"} {
		desk.setTool(mode)
		p.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 4, DY: 6}})
		idle()
	}
	if p.View.PanX != 4 || p.View.Zoom == 1 || !p.Manual {
		t.Fatal("missing gesture")
	}
	view := p.View
	p.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -1}})
	idle()
	if p.Item.Instance != 2 {
		t.Fatal("wheel did not navigate")
	}
	// REQ-011/014: navigation refreshes pixels without resetting the viewport.
	if p.View != view || p.Img == nil || p.Img.Allocated != 16 {
		t.Fatal("navigation lost zoom/position or retained the previous image", p.View)
	}
	desk.library.Info()
	test.Tap(dialogButton(t, desk, "Cerrar"))
	desk.location()
	test.Tap(dialogButton(t, desk, "Cerrar"))
	desk.library.ExportDialog(false)
	test.Tap(dialogButton(t, desk, "Exportar"))
	idle()
	z, e := zip.OpenReader(filepath.Join(root, "exports", "Estudios.zip"))
	if e != nil {
		t.Fatal(e)
	}
	if len(z.File) != 2 {
		t.Fatal("selection lost")
	}
	z.Close()

	// A second, external study has independent UIDs and must be the only
	// object in a multi-study selection that marks just its checkbox.
	raw, e := os.ReadFile(filepath.Join(chosen, "NATIVE16"))
	if e != nil {
		t.Fatal(e)
	}
	raw = bytes.ReplaceAll(raw, []byte("543.901."), []byte("543.902."))
	external := filepath.Join(t.TempDir(), "otro")
	if e = os.WriteFile(external, raw, 0600); e != nil {
		t.Fatal(e)
	}
	desk.Open([]string{external})
	idle()
	desk.library.ExportDialog(false)
	overlay := desk.win.Canvas().Overlays().Top()
	for _, obj := range test.LaidOutObjects(overlay) {
		if sel, ok := obj.(*widget.Select); ok && len(sel.Options) > 0 && sel.Options[0] == "Imagen activa" {
			sel.SetSelected("Estudios seleccionados")
		}
		if en, ok := obj.(*widget.Entry); ok && en.Text == "Estudios.zip" {
			en.SetText("Seleccion.zip")
		}
	}
	marked := false
	for _, obj := range test.LaidOutObjects(overlay) {
		if box, ok := obj.(*widget.Check); ok && strings.HasSuffix(box.Text, "externo") {
			box.SetChecked(true)
			marked = true
			break
		}
	}
	if !marked {
		t.Fatal("external study unavailable in export")
	}
	test.Tap(dialogButton(t, desk, "Exportar"))
	idle()
	sel, e := zip.OpenReader(filepath.Join(root, "exports", "Seleccion.zip"))
	if e != nil {
		t.Fatal(e)
	}
	if len(sel.File) != 1 {
		t.Fatal("export included unselected study")
	}
	rc, e := sel.File[0].Open()
	if e != nil {
		t.Fatal(e)
	}
	saved, e := io.ReadAll(rc)
	rc.Close()
	sel.Close()
	if e != nil || !bytes.Equal(saved, raw) {
		t.Fatal("selection was substituted", e)
	}
	localItems := func() []filesystem.Item {
		var items []filesystem.Item
		for _, item := range desk.items {
			if item.Local {
				items = append(items, item)
			}
		}
		return items
	}
	items := localItems()
	if len(items) != 2 {
		t.Fatal("expected two indexed local instances")
	}
	tapSeriesForRecord(t, desk, items[0].RecordKey())
	idle()
	desk.forget()
	if len(localItems()) != 0 {
		t.Fatal("local reference remained")
	}
	desk.RefreshLibrary()
	idle()
	items = localItems()
	if len(items) != 2 {
		t.Fatal("forget deleted originals")
	}
	tapSeriesForRecord(t, desk, items[0].RecordKey())
	idle()
	desk.library.RemoveLocal()
	test.Tap(dialogButton(t, desk, "Eliminar"))
	idle()
	idle()
	if len(localItems()) != 0 {
		t.Fatal("confirmed local copies retained")
	}
	if _, e = os.Stat(filepath.Join(chosen, "NATIVE8")); e != nil {
		t.Fatal("external original lost", e)
	}
}
