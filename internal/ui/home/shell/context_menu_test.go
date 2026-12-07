package shell

import (
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
)

// UI-056 / REQ-005,009,010,065,069. Click the real cascade from both sides.
func TestViewerContextCascade(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	c := a.win.Canvas()
	pane := a.panes[0]
	main := []string{"Ajustar a pantalla", "Escala original", "Ventana y nivel", "Transformar", "Mediciones", "Paneles", "Expandir visor", "Exportar selección…", "Más opciones", "Información del paciente"}
	more := []string{"Información del estudio", "Mostrar ubicación", "Paleta LUT", "Función VOI LUT", "Sincronización…", "Opciones avanzadas", "Atajos y gesto de nivel…", "MPR 2D", "MPR 3D", "Pantalla completa"}
	for _, sample := range []struct {
		name  string
		point fyne.Position
	}{
		{"center", fyne.NewPos(300, 190)},
		{"bottom right", fyne.NewPos(953, 630)},
	} {
		t.Run(sample.name, func(t *testing.T) {
			a.activate(0)
			idle()
			raster := pane.Picture.Image
			pane.TappedSecondary(&fyne.PointEvent{AbsolutePosition: sample.point})
			menu := a.helpMenu
			if menu == nil || !menu.Visible() || !menu.context {
				t.Fatal("right click did not use the compact cascade")
			}
			check := func(panel *menuPanel, labels []string) {
				t.Helper()
				got := make([]string, 0, len(panel.buttons))
				for _, b := range panel.buttons {
					got = append(got, b.Text)
					if b.Icon == nil {
						t.Fatal("missing colored icon:", b.Text)
					}
				}
				if !reflect.DeepEqual(got, labels) {
					t.Fatalf("menu = %q, want %q", got, labels)
				}
			}
			tap := func(row *components.PillButton, right bool) {
				b := boundsOf(a, row)
				dx := b.w / 2
				if right {
					dx = b.w - 11 // Click the right-aligned submenu arrow.
				}
				test.TapCanvas(c, fyne.NewPos(b.x+dx, b.y+b.h/2))
			}
			check(menu.panels[0], main)
			if len(menu.panels[0].rows.Objects) != len(main)+2 {
				t.Fatal("expected a separator before Más opciones and before Información del paciente")
			}
			tap(contextButton(t, menu.panels[0], "Más opciones"), true)
			if len(menu.panels) != 2 {
				t.Fatal("submenu arrow did not open Más opciones")
			}
			check(menu.panels[1], more)
			parent, child := boundsOf(a, menu.panels[0].view), boundsOf(a, menu.panels[1].view)
			if overlaps(parent, child) || (sample.name == "bottom right" && child.x >= parent.x) {
				t.Fatal("submenu should open beside the parent", parent, child)
			}
			tap(contextButton(t, menu.panels[1], "LUT"), true)
			if len(menu.panels) != 3 {
				t.Fatal("the existing palette submenu is unreachable")
			}
			_, available := c.InteractiveArea()
			for _, panel := range menu.panels {
				b := boundsOf(a, panel.view)
				if b.x < 0 || b.y < 0 || b.x+b.w > available.Width+.01 || b.y+b.h > available.Height+.01 {
					t.Fatal("panel escaped the canvas", b, available)
				}
			}
			idle()
			if pane.Picture.Image != raster {
				t.Fatal("opening a cascade repainted the raster")
			}
			fire := contextButton(t, menu.panels[2], "Fire")
			if fire.Text != "Fuego" || fire.Icon == nil || !strings.Contains(string(fire.Icon.Content()), "linearGradient") {
				t.Fatal("palette must use the toolbar translation and gradient")
			}
			tap(fire, false)
			idle()
			if menu.Visible() || a.currentPresentation().Display.Palette != "Fire" {
				t.Fatal("the existing LUT action failed")
			}
			pane.TappedSecondary(&fyne.PointEvent{AbsolutePosition: sample.point})
			menu = a.helpMenu
			tap(contextButton(t, menu.panels[0], "Transformar"), true)
			if len(menu.panels) != 2 {
				t.Fatal("Transformar did not open")
			}
			check(menu.panels[1], []string{"Invertir", "Girar 90°", "Voltear horizontal", "Voltear vertical", "Presentación DICOM original", "Restaurar"})
			flip := pane.View.FlipX
			tap(contextButton(t, menu.panels[1], "Voltear horizontal"), false)
			idle()
			if pane.View.FlipX == flip || menu.Visible() {
				t.Fatal("the existing horizontal flip was not executed")
			}
		})
	}
}

func contextButton(t *testing.T, panel *menuPanel, key string) *components.PillButton {
	t.Helper()
	for _, button := range panel.buttons {
		if button.HelpKey == key {
			return button
		}
	}
	t.Fatalf("missing context option %q", key)
	return nil
}

// UI-066 / REQ-048,051,069. The menu and its actions belong to the clicked
// pane, including when another pane or image becomes active while it is open.
func TestViewerContextUsesClickedPane(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	a.layout(2, 1)
	other := a.catalog[1]
	a.panes[1].SelectItem(other)
	a.activate(1)
	idle()
	a.imageControls.ChoosePalette("Ice")
	a.panes[1].Item.StudyID = "PANEL-QA"
	idle()
	a.activate(0)

	open := func() *menuCascade {
		t.Helper()
		a.panes[1].TappedSecondary(&fyne.PointEvent{AbsolutePosition: fyne.NewPos(510, 155)})
		menu := a.helpMenu
		if a.active != 1 || menu == nil || !menu.Visible() {
			t.Fatal("right click did not focus the selected panel")
		}
		return menu
	}
	tap := func(panel *menuPanel, key string) { test.Tap(contextButton(t, panel, key)) }

	menu := open()
	tap(menu.panels[0], "Ventana y nivel")
	tap(menu.panels[1], "CT · Hueso")
	idle()
	if a.imageControls.SelectedPreset() != "CT · Hueso" || a.panes[0].Display.Preset == a.panes[1].Display.Preset {
		t.Fatal("context preset modified the wrong panel")
	}

	menu = open()
	tap(menu.panels[0], "Paneles")
	if panel := contextButton(t, menu.panels[1], "3 paneles · 1 izq. / 2 der."); panel.Text != "3 paneles (1 + 2)" || panel.Icon == nil {
		t.Fatal("the contextual layout list differs from the toolbar")
	}
	menu.Hide()

	menu = open()
	tap(menu.panels[0], "Más opciones")
	tap(menu.panels[1], "LUT")
	checked := ""
	for i, row := range menu.panels[2].rows.Objects {
		for _, object := range test.LaidOutObjects(row) {
			if mark, ok := object.(*canvas.Text); ok && mark.Text == "✓" {
				checked = menu.panels[2].buttons[i].Text
			}
		}
	}
	if checked != "Hielo" {
		t.Fatal("checked palette came from the wrong panel", checked)
	}
	a.activate(0)
	tap(menu.panels[2], "Fire")
	if menu.Visible() || a.panes[0].Display.Palette == "Fire" || a.panes[1].Display.Palette != "Ice" {
		t.Fatal("an open menu applied a stale action to a different panel")
	}

	menu = open()
	tap(menu.panels[0], "Más opciones")
	tap(menu.panels[1], "Información del estudio")
	for _, o := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
		if label, ok := o.(*widget.Label); ok && strings.Contains(label.Text, "ID del estudio: PANEL-QA") {
			test.Tap(dialogButton(t, a, "Cerrar"))
			return
		}
	}
	t.Fatal("study information did not use the clicked panel")
}

// UI-068 / REQ-005,007,009,036,063: read-only patient detail from the clicked panel.
func TestViewerContextPatientInformation(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	a.layout(2, 1)
	p := a.panes[1]
	p.SelectItem(a.catalog[1])
	a.activate(1)
	idle()
	p.Item.Patient, p.Item.PatientID, p.Item.Issuer = "FANTOMA^PRUEBA", "PAT-QA", ""
	p.Item.BirthDate, p.Item.Sex, p.Item.Age = "19600203", "F", "064Y"
	for _, sample := range []struct {
		title, close, detail string
	}{
		{"Información del paciente", "Cerrar", "Nombre: FANTOMA, PRUEBA\nID del paciente: PAT-QA\nEmisor del ID: —\nFecha de nacimiento: 1960-02-03\nSexo: Femenino\nEdad registrada: 064Y"},
		{"Patient information", "Close", "Name: FANTOMA, PRUEBA\nPatient ID: PAT-QA\nPatient ID issuer: —\nDate of birth: 1960-02-03\nSex: Female\nRecorded age: 064Y"},
	} {
		a.activate(0)
		p.TappedSecondary(&fyne.PointEvent{AbsolutePosition: fyne.NewPos(510, 155)})
		rows := a.helpMenu.panels[0].buttons
		last := rows[len(rows)-1]
		if last.Text != sample.title || last.Icon != components.ModalPatientIcon {
			t.Fatalf("final row = %q, icon = %v", last.Text, last.Icon)
		}
		test.Tap(last)
		var found bool
		for _, o := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
			if label, ok := o.(*widget.Label); ok && label.Text == sample.detail {
				found = true
			}
		}
		if !found {
			t.Fatalf("patient information in %q did not match the clicked panel", sample.title)
		}
		test.Tap(dialogButton(t, a, sample.close))
		if sample.close == "Cerrar" {
			test.Tap(a.welcome.Languages[1])
			idle()
		}
	}
}
