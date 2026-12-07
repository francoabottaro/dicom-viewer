package welcome

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"dicomviewer/internal/ui/shared/components"
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	classic "dicomviewer/internal/ui/shared/theme"
	"dicomviewer/internal/ui/welcome/recents"
)

// REQ-057: qualified identities, incompatible demographics and ambiguity.
func TestWelcomePatientGroups(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	prefs, _ := config.Open("")
	win := app.NewWindow("welcome")
	defer win.Close()
	a := New(Options{App: app, Window: win, Prefs: prefs, Text: func(s string) string { return s },
		NewLabel: widget.NewLabel, NewButton: widget.NewButton,
		SaveDisplay: func() {}, Visible: func() bool { return true }, Closed: func() bool { return false },
		Cancel: func(string) {}})
	win.SetContent(a.Build())
	a.GroupPatients.Tapped(&fyne.PointEvent{Position: fyne.NewPos(2, 2)})
	if !a.GroupPatients.Checked {
		t.Fatal("group filter ignored click")
	}
	base := filesystem.Item{Info: dicom.Info{PatientID: "42", Issuer: "HOSPITAL", Patient: "SINTETICO", BirthDate: "20000101", Sex: "F", Study: "1"}}
	for i, key := range []string{"a", "b", "c", "d", "e", "f"} {
		a.homeRecents = append(a.homeRecents, config.Recent{Path: key, OpenedAt: time.Now().Add(-time.Duration(i) * time.Hour)})
		v := base
		v.Study = key
		a.recentPreviews[key] = &recents.Preview{Ready: true, Item: v}
	}
	a.recentPreviews["c"].Item.Issuer = "OTHER"
	a.recentPreviews["d"].Item.Issuer = ""
	a.recentPreviews["e"].Ambiguous = true
	a.recentPreviews["f"].Item.PatientID = ""
	a.buildHomeRows()
	groups := 0
	accesses := map[int]bool{}
	for _, row := range a.recentRows {
		if row.recent < 0 {
			groups++
		} else {
			if accesses[row.recent] {
				t.Fatal("duplicated study")
			}
			accesses[row.recent] = true
		}
	}
	if groups != 4 || len(accesses) != 3 {
		t.Fatal("unsafe/missing group", groups, len(accesses))
	}
	a.recentCollapsed[patientGroup(a.recentPreviews["a"])] = true
	a.buildHomeRows()
	if len(a.recentRows) != 5 {
		t.Fatal("collapse")
	}
	a.recentPreviews["b"].Item.BirthDate = "19990101"
	a.buildHomeRows()
	for _, row := range a.recentRows {
		if row.group == patientGroup(a.recentPreviews["a"]) {
			t.Fatal("incompatible demographics merged")
		}
	}
	app.Settings().SetTheme(classic.New())
	if svg := string(recents.ZIPIcon.Content()); strings.Contains(svg, "currentColor") || !strings.Contains(svg, "#e5e7eb") {
		t.Fatal("ZIP icon stroke was not resolved to the theme foreground")
	}
	th := newWelcomeTheme("screen")
	if dark := th.Color(theme.ColorNameBackground, theme.VariantDark); th.Color(theme.ColorNameBackground, theme.VariantLight) != dark {
		t.Fatal("Welcome did not ignore the system color scheme")
	}
}

func TestWelcomeLocationURLs(t *testing.T) {
	for _, tc := range []struct {
		path    string
		windows bool
		want    string
	}{{"/media/Estudios Ñ", false, "file:///media/Estudios%20%C3%91"}, {`C:\Estudios Ñ`, true, "file:///C:/Estudios%20%C3%91"}, {`\\equipo\disco\Estudios Ñ`, true, "file://equipo/disco/Estudios%20%C3%91"}} {
		if actual := recents.FileLocationURL(tc.path, tc.windows).String(); actual != tc.want {
			t.Fatalf("location URL: %q want %q", actual, tc.want)
		}
	}
}

// REQ-072: filter and sort study metadata, then delete a known patient across
// the complete history, including a favorite and a study hidden by the search.
func TestWelcomeFilteredPatientDeletion(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	exe := filepath.Join(t.TempDir(), "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	win := app.NewWindow("welcome")
	defer win.Close()
	save := func(_ string, _ bool, write func(context.Context)) { write(context.Background()) }
	screen := New(Options{App: app, Window: win, Prefs: prefs, Text: func(s string) string { return s },
		NewLabel: widget.NewLabel, NewButton: widget.NewButton, Submit: save, SubmitAliases: save,
		Visible: func() bool { return true }, Closed: func() bool { return false }, Cancel: func(string) {},
		SaveDisplay: func() {}, RecentsChanged: func() {}, AliasesChanged: func() {}})
	win.SetContent(screen.Build())
	win.Resize(Size)
	now := time.Now()
	prefs.Recents = []config.Recent{
		{Path: "first", Kind: "zip", OpenedAt: now, Favorite: true},
		{Path: "second", Kind: "folder", OpenedAt: now.Add(-time.Hour)},
		{Path: "third", Kind: "folder", OpenedAt: now.Add(-2 * time.Hour)},
	}
	add := func(path string, info dicom.Info) {
		screen.recentPreviews[path] = &recents.Preview{Ready: true, Item: filesystem.Item{Info: info}}
	}
	add("first", dicom.Info{PatientID: "1", Issuer: "test", Patient: "Ana^Ruiz", Study: "1", StudyDescription: "Tórax", Date: "20250101", Modality: "CT"})
	add("second", dicom.Info{PatientID: "1", Issuer: "test", Patient: "Ana^Ruiz", Study: "2", StudyDescription: "Cerebro", Date: "20250301", Modality: "MR"})
	add("third", dicom.Info{PatientID: "2", Issuer: "test", Patient: "José^Paz", Study: "3", StudyDescription: "Abdomen", Date: "20250201", Modality: "CT"})
	identity := screen.PatientKey(prefs.Recents[0])
	screen.SetPatientAlias(identity, "Ana Ruiz", "Control Ana")

	for index, first := range []string{"first", "second", "third", "first"} {
		screen.Order.SetSelectedIndex(index)
		if screen.homeRecents[0].Path != first {
			t.Fatalf("first row in order %d = %s, want %s", index, screen.homeRecents[0].Path, first)
		}
	}
	screen.Search.SetText("paz abdomen ct carpeta")
	if len(screen.homeRecents) != 1 || screen.homeRecents[0].Path != "third" {
		t.Fatalf("search by patient, study, modality and origin: %#v", screen.homeRecents)
	}
	screen.GroupPatients.SetChecked(true)
	screen.Favorites.SetChecked(true)
	screen.Search.SetText("control ct ZIP")
	if len(screen.recentRows) != 2 || screen.Counter.Text != "1 paciente · 1 estudio" {
		t.Fatalf("filtered rows=%v, count=%q", screen.recentRows, screen.Counter.Text)
	}
	tap := func(label string) {
		t.Helper()
		for _, o := range test.LaidOutObjects(win.Canvas().Overlays().Top()) {
			switch button := o.(type) {
			case *widget.Button:
				if button.Text == label {
					test.Tap(button)
					return
				}
			case *components.ModalDangerButton:
				if button.Text == label {
					test.Tap(button)
					return
				}
			}
		}
		t.Fatalf("button %q not found", label)
	}
	screen.EditPatient(identity)
	tap("Eliminar paciente")
	tap("Cancelar")
	if len(prefs.Recents) != 3 {
		t.Fatal("cancel changed saved history")
	}
	tap("Eliminar paciente")
	tap("Eliminar")
	if len(prefs.Recents) != 1 || prefs.Recents[0].Path != "third" || screen.Counter.Text != "0 pacientes · 0 estudios" {
		t.Fatalf("deleted patient not reflected in the active filter: %v, count=%q", prefs.Recents, screen.Counter.Text)
	}
	loaded, err := config.Open(exe)
	if err != nil || len(loaded.Recents) != 1 || loaded.Recents[0].Path != "third" || len(loaded.PatientAliases) != 0 {
		t.Fatalf("deletion was not persisted: %+v, %v", loaded, err)
	}
}
