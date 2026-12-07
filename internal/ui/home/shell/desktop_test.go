package shell

import (
	"image/color"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

func TestDesktop(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.LowPower = true
	a := New(app, prefs)
	defer a.Close()
	if len(a.toolbar.Objects) != 7 || len(a.menu().Items) < 3 { // REQ-060: four groups and three separators.
		t.Fatal("navigation")
	}
	// REQ-009 / UI-014: initial sidebar width remains usable before resizing.
	if width := a.split.Leading.Size().Width; width < 260 || width > 280 {
		t.Fatal("initial sidebar width", width)
	}
	a.win.Resize(fyne.NewSize(1024, 768))
	a.win.Show()
	for j := 0; j < 100; j++ {
		a.layout(2, 2)
		a.activate(3)
		a.expand()
		a.expand()
		a.layout(1, 1)
	}
	// REQ-009,010,016,036. The edge control remains usable when collapsed.
	for _, menu := range a.menu().Items {
		if menu.Label == "Ver" {
			for _, item := range menu.Items {
				if item.Label == "Panel de estudios" {
					t.Fatal("obsolete sidebar menu entry")
				}
			}
		}
	}
	a.split.SetOffset(.33)
	offset := a.split.Offset
	openWidth := a.area.Size().Width
	checkEdge := func() {
		t.Helper()
		pos := app.Driver().AbsolutePositionForObject(a.sidebarToggle)
		center := app.Driver().AbsolutePositionForObject(a.center)
		actual := pos.Y + a.sidebarToggle.Size().Height/2
		want := center.Y + a.center.Size().Height/2
		if actual < want-1 || actual > want+1 {
			t.Fatalf("sidebar control is not vertically centered: %v, want %v", actual, want)
		}
	}
	checkEdge()
	test.Tap(a.sidebarToggle)
	if a.sidebar.Visible() || a.sidebarToggle.Icon != theme.NavigateNextIcon() || a.sidebarToggle.Text != "" || a.sidebarToggle.AccessibilityLabel() != "Mostrar" || a.area.Size().Width <= openWidth {
		t.Fatal("collapsed sidebar did not release space or preserve the opening arrow")
	}
	checkEdge()
	a.win.Resize(fyne.NewSize(1280, 800))
	checkEdge()
	test.Tap(a.sidebarToggle)
	if !a.sidebar.Visible() || a.split.Offset != offset || a.sidebarToggle.Icon != theme.NavigateBackIcon() || a.sidebarToggle.Text != "" || a.sidebarToggle.AccessibilityLabel() != "Ocultar" {
		t.Fatal("sidebar did not restore its width and closing arrow")
	}
	checkEdge()
	th := app.Settings().Theme()
	for _, name := range []fyne.ThemeColorName{theme.ColorNameBackground, theme.ColorNameDisabled, theme.ColorNameShadow} {
		if dark := th.Color(name, theme.VariantDark); dark == color.Transparent || th.Color(name, theme.VariantLight) != dark {
			t.Fatal("viewer theme must ignore the system variant", name, dark)
		}
	}
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.Key2})
	if a.cols != 2 {
		t.Fatal("shortcut")
	}
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyZ})
	if a.tool != "Zoom" || a.toolButtons["Zoom"] != nil || a.toolButtons["Mover"].Active {
		t.Fatal(a.tool)
	}
	local := filesystem.Item{Local: true}
	local.Patient = "Fantoma"
	local.Study = "A"
	external := filesystem.Item{}
	external.Study = "B"
	a.catalog = []filesystem.Item{local, external}
	a.filter()
	if len(a.items) != 2 || a.items[0].Local == a.items[1].Local {
		t.Fatal(a.items)
	}
	a.query = "ausente"
	a.filter()
	if len(a.items) != 0 {
		t.Fatal("search")
	}
	a.search.SetText("fantoma")
	if len(a.items) != 1 || !a.items[0].Local {
		t.Fatal("library series should remain searchable")
	}
	a.message("Archivo DICOM incompleto o inválido")
	if a.state.Text == "" {
		t.Fatal("status")
	}
}
