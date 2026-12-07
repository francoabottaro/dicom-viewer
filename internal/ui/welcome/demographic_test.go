package welcome

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/welcome/recents"
)

func TestWelcomeDemographicGrouping(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(Options{Prefs: prefs, Text: func(s string) string { return s }})
	a.GroupPatients = newFavoriteToggle(nil, nil)
	a.recentPreviews = make(map[string]*recents.Preview)
	add := func(path string, info dicom.Info) {
		info.Study = path
		prefs.Recents = append(prefs.Recents, config.Recent{Path: path})
		a.recentPreviews[path] = &recents.Preview{Item: filesystem.Item{Info: info}, Ready: true}
	}
	add("a", dicom.Info{Patient: "PRUEBA^ ANA", Age: "035Y", Sex: "F"})
	add("b", dicom.Info{Patient: " prueba  ana ", BirthDate: "19900712", Date: "20260711"})
	add("c", dicom.Info{Patient: "PRUEBA^ANA", Age: "036Y"})
	add("d", dicom.Info{Patient: "PRUEBA^ANA"})
	add("known", dicom.Info{Patient: "PRUEBA^ANA", Age: "035Y", PatientID: "1", Issuer: "HOSPITAL"})
	add("ambiguous", dicom.Info{Patient: "PRUEBA^ANA", Age: "035Y"})
	a.recentPreviews["ambiguous"].Ambiguous = true
	add("another", dicom.Info{Patient: "OTRA^ANA", Age: "035Y"})
	a.homeRecents = prefs.Recents
	a.buildHomeRows()
	for _, row := range a.recentRows {
		if row.recent < 0 {
			t.Fatal("group displayed while disabled")
		}
	}
	a.GroupPatients.Checked = true
	matches := a.demographicGroups()
	if len(matches) != 2 || matches["a"].Key == "" || matches["a"] != matches["b"] {
		t.Fatalf("unexpected matches: %#v", matches)
	}
	if a.PatientKey(prefs.Recents[0]) == a.PatientKey(prefs.Recents[1]) {
		t.Fatal("visual match merged edit identities")
	}
	a.buildHomeRows()
	header := a.recentRows[0]
	if !header.demographic || header.count != "2 estudios" || !strings.Contains(header.summary, "35 años · Posible coincidencia") {
		t.Fatalf("unexpected header: %#v", header)
	}
	found := false
	for _, item := range a.recentRows {
		if item.group == "source:c" && item.recent < 0 {
			found = !item.demographic && strings.Contains(item.summary, "36 años")
		}
	}
	if !found {
		t.Fatal("distinct age missing from separate header")
	}
	row := newRecentRow()
	a.updateRow(0, row)
	if !row.Edit.Visible() || row.Edit.OnTapped == nil || row.Edit.Icon != recents.TrashIcon {
		t.Fatal("visual match does not expose its remove action")
	}
	for i, model := range a.recentRows {
		if model.recent < 0 && model.group == "source:c" {
			a.updateRow(i, row)
			if row.Edit.Icon != recents.PencilIcon || row.Edit.AccessibilityLabel() != "Nombre del paciente en Welcome" {
				t.Fatal("recycled patient row retained its deletion icon or label")
			}
			break
		}
	}
	add("hidden", dicom.Info{Patient: "PRUEBA^ANA", Age: "035Y", Sex: "M"})
	if len(a.demographicGroups()) != 0 {
		t.Fatal("filtering concealed a contradiction")
	}
}
func TestRemoveDemographicMatchFromRecents(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	exe := filepath.Join(t.TempDir(), "viewer")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	win := app.NewWindow("welcome")
	defer win.Close()
	var notice string
	a := New(Options{App: app, Window: win, Prefs: prefs, Text: func(s string) string { return s },
		NewLabel: widget.NewLabel, NewButton: widget.NewButton,
		Submit:  func(_ string, _ bool, work func(context.Context)) { work(context.Background()) },
		Visible: func() bool { return true }, Closed: func() bool { return false }, Cancel: func(string) {},
		SaveDisplay: func() {}, RecentsChanged: func() {}, Notice: func(message string) { notice = message }})
	win.SetContent(a.Build())
	win.Resize(Size)
	for i, path := range []string{"visible", "filtered", "homonym"} {
		age := "035Y"
		if i == 2 {
			age = "037Y"
		}
		prefs.Recents = append(prefs.Recents, config.Recent{Path: path, Kind: "dicom", OpenedAt: time.Now().Add(-time.Duration(i) * time.Hour), Favorite: i == 0})
		a.recentPreviews[path] = &recents.Preview{Ready: true, Item: filesystem.Item{Info: dicom.Info{Patient: "PRUEBA^ANA", Age: age, Study: path}}}
	}
	a.GroupPatients.SetChecked(true)
	a.Favorites.SetChecked(true)
	header := newRecentRow()
	a.updateRow(0, header)
	tap := func(label string) {
		t.Helper()
		for _, object := range test.LaidOutObjects(win.Canvas().Overlays().Top()) {
			if button, ok := object.(*widget.Button); ok && button.Text == label {
				test.Tap(button)
				return
			}
		}
		t.Fatalf("button %q not found", label)
	}
	header.Edit.OnTapped()
	tap("Cancelar")
	if len(prefs.Recents) != 3 {
		t.Fatal("cancel changed recents")
	}
	// A new contradiction while the confirmation is open invalidates its snapshot.
	header.Edit.OnTapped()
	a.recentPreviews["visible"].Item.Sex = "F"
	a.recentPreviews["filtered"].Item.Sex = "M"
	tap("Eliminar")
	if len(prefs.Recents) != 3 || notice == "" {
		t.Fatal("removed a changed match")
	}
	a.recentPreviews["filtered"].Item.Sex = "F"
	header.Edit.OnTapped()
	tap("Eliminar")
	loaded, err := config.Open(exe)
	if err != nil || len(loaded.Recents) != 1 || loaded.Recents[0].Path != "homonym" {
		t.Fatalf("expected only the homonym after reloading, got %v, %v", loaded.Recents, err)
	}
}
