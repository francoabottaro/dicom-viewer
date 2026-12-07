package shell

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/cache/mprcache"
	"dicomviewer/internal/infra/dicomfile"
	"dicomviewer/internal/ui/shared/components"
)

// UI-061 / REQ-007,009,048,051. Exercise both toolbar controls with
// separate real patients, two studies for one patient, and multiple series.
func TestToolbarPatientStudySelection(t *testing.T) {
	a, idle := optimizationDesktop(t)
	dir := t.TempDir()
	seed := a.catalog[0]
	f, err := os.Open(filepath.Join(seed.Root, seed.Name))
	if err != nil {
		t.Fatal(err)
	}
	info, img, err := dicomfile.Decode(t.Context(), f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	rows := []struct {
		patient, id, study, description string
	}{
		{"ALFA", "A", "2.25.840", "Estudio alfa uno"},
		{"ALFA", "A", "2.25.840", "Estudio alfa uno"},
		{"ALFA", "A", "2.25.841", "Estudio alfa dos"},
		{"BETA", "B", "2.25.842", "Estudio beta"},
	}
	for i, row := range rows {
		info.Patient, info.PatientID, info.Issuer = row.patient, row.id, "QA"
		info.Study, info.StudyDescription, info.Modality = row.study, row.description, "CT"
		info.Series, info.UID = fmt.Sprintf("2.25.%d", 850+i), fmt.Sprintf("2.25.%d", 860+i)
		if err := mprcache.WriteDerived(t.Context(), filepath.Join(dir, fmt.Sprint(i)), info, img); err != nil {
			t.Fatal(err)
		}
	}
	a.Open([]string{dir})
	idle()
	var selector *components.PillButton
	for _, obj := range test.LaidOutObjects(a.toolbar) {
		if b, ok := obj.(*components.PillButton); ok && b.HelpKey == studyMenuKey {
			selector = b
		}
	}
	if selector == nil {
		t.Fatal("missing patient and study selector")
	}
	tapRow := func(panel *menuPanel, text string) {
		t.Helper()
		var labels []string
		for _, b := range panel.buttons {
			labels = append(labels, b.Text)
			if strings.Contains(b.Text, text) {
				test.Tap(b)
				return
			}
		}
		t.Fatal("missing selector entry", text, labels, len(a.catalog), a.lastMessage)
	}
	test.Tap(selector)
	tapRow(a.helpMenu.panels[0], "ALFA")
	if len(a.helpMenu.panels) != 2 || len(a.helpMenu.panels[1].buttons) != 2 {
		t.Fatal("one patient with two studies must be grouped into one submenu")
	}
	tapRow(a.helpMenu.panels[1], "Estudio alfa uno")
	idle()
	if p := a.panes[a.active]; p.Item == nil || p.Item.Study != rows[0].study || p.Img == nil {
		t.Fatal("the selected study did not open")
	}
	models := a.browser.Visible
	if len(models) != 2 || models[0].StudyID != a.studyScope || models[1].StudyID != a.studyScope {
		t.Fatal("the explorer must show both series of the selected study")
	}
	test.Tap(selector)
	tapRow(a.helpMenu.panels[0], "BETA")
	tapRow(a.helpMenu.panels[1], "Estudio beta")
	idle()
	if p := a.panes[a.active]; p.Item == nil || p.Item.Study != rows[3].study || p.Img == nil || len(a.browser.Visible) != 1 {
		t.Fatal("switching patients failed")
	}
	test.Tap(selector)
	tapRow(a.helpMenu.panels[0], "Todos los estudios")
	if a.studyScope != "" || len(a.browser.Visible) < 4 {
		t.Fatal("All Studies did not clear the study filter")
	}
	test.Tap(a.toolButtons["Ventana y nivel"])
	if a.tool != "Ventana y nivel" || !a.helpMenu.Visible() || !a.helpMenu.presets {
		t.Fatal("the window/level button must activate dragging and open its presets")
	}
	tapRow(a.helpMenu.panels[0], "CT · Hueso")
	idle()
	if a.imageControls.SelectedPreset() != "CT · Hueso" {
		t.Fatal("the CT preset did not apply")
	}
}
