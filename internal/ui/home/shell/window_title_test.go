package shell

import (
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// UI-071/081 / REQ-001,005,007,009,042,063. Titles follow the active view.
func TestStudyWindowTitle(t *testing.T) {
	a, idle := optimizationDesktop(t)
	check := func(want string) {
		t.Helper()
		if got := a.win.Title(); got != want {
			t.Fatalf("title = %q, want %q", got, want)
		}
	}
	checkNoNotice := func() {
		t.Helper()
		for _, obj := range test.LaidOutObjects(a.win.Canvas().Content()) {
			if label, ok := obj.(*widget.Label); ok && label.Visible() &&
				(label.Text == "Sin validación para diagnóstico clínico" || label.Text == "Not validated for clinical diagnosis") {
				t.Fatal("the clinical notice belongs in the license")
			}
		}
	}
	mprTitle := a.win.Title()
	a.openMPR()
	idle()
	m := a.activeMPR
	if m == nil {
		t.Fatal("MPR did not open")
	}
	check(mprTitle)
	a.select2DTab()

	file := clinicalFixture(t, t.TempDir(), 1, "FANTOMA^ANA")
	a.Open([]string{file})
	idle()
	a.layout(2, 1)
	a.activate(1)
	for _, item := range a.catalog {
		if item.Patient == "FANTOMA^ANA" {
			a.selectRecord(item.RecordKey())
			break
		}
	}
	idle()
	check("FANTOMA, ANA - ESTUDIO DE PRUEBA")
	a.activate(0)
	check(mprTitle)
	a.activate(1)
	a.patientTabs.Select(m.Tab)
	check(mprTitle)
	a.show2D()
	check("FANTOMA, ANA - ESTUDIO DE PRUEBA")

	// Missing metadata is translated without reusing the previous title.
	p := a.panes[1]
	p.Item.Patient, p.Item.StudyDescription = "", ""
	a.status()
	check("Paciente sin identificar - Estudio")
	checkNoNotice()
	test.Tap(a.welcome.Languages[1])
	idle()
	check("Unidentified patient - Study")
	checkNoNotice()
	a.closeMPR(m)
	for id := range a.openPatients {
		a.closePatient(id)
	}
	check("DICOM Viewer")
}
