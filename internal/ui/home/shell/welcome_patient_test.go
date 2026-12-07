package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
)

// REQ-059: the user's name affects Welcome only, survives restart and resets;
// the original DICOM and clinical viewport keep the original identity.
func TestWelcomePatientNameOnly(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	os.WriteFile(exe, nil, 0700)
	file := clinicalFixture(t, root, 1, "PACIENTE^ORIGINAL")
	before, _ := os.ReadFile(file)
	prefs, _ := config.Open(exe)
	prefs.Remember(file, "dicom", false)
	a := NewLauncher(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	app.driver.waitIdle(t, a.worker)
	r := prefs.Recents[0]
	key := a.welcome.PatientKey(r)
	if key == "" {
		t.Fatal("patient not read from study")
	}
	original := a.welcome.Preview(r.Path).OriginalPatient()
	a.welcome.GroupPatients.SetChecked(true)
	a.welcome.EditPatient(key)
	for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
		if e, ok := obj.(*widget.Entry); ok {
			e.SetText("Nombre sólo Welcome")
		}
	}
	test.Tap(dialogButton(t, a, "Guardar"))
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	found := false
	for _, row := range a.welcome.Rows() {
		if row.Recent < 0 && strings.Contains(row.Label, "Nombre sólo Welcome") {
			found = true
		}
	}
	if !found || a.welcome.Preview(r.Path).Item.Patient != "PACIENTE^ORIGINAL" {
		t.Fatal("alias missing or original identity changed")
	}
	reloaded, err := config.Open(exe)
	if err != nil || reloaded.PatientAliases[config.PatientAliasKey(key)] != "Nombre sólo Welcome" {
		t.Fatal("alias not portable", err)
	}
	a.welcome.OpenRecent(r)
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	if a.panes[0].Item == nil || a.panes[0].Item.Patient != "PACIENTE^ORIGINAL" {
		t.Fatal("clinical identity changed")
	}
	after, _ := os.ReadFile(file)
	if string(before) != string(after) {
		t.Fatal("DICOM modified")
	}
	a.showHome()
	app.driver.waitIdle(t, a.worker)
	key = a.welcome.PatientKey(prefs.Recents[0])
	a.welcome.SetPatientAlias(key, original, "")
	app.driver.waitIdle(t, a.scanner)
	reset, err := config.Open(exe)
	if err != nil || len(reset.PatientAliases) != 0 {
		t.Fatal("reset did not restore DICOM name", err)
	}
}
