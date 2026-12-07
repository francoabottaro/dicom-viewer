package shell

import (
	"archive/zip"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/shared/picker"
	"dicomviewer/internal/ui/welcome"
)

// REQ-041. Use real DICOM files through Open, the recent row and the alias dialog.
func TestHomeRecentsAndFavorites(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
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
	a.Start(nil)
	wait := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
	wait()
	if !a.home.Visible() || a.win.Canvas().Overlays().Top() == nil || len(a.area.Objects) != 1 || len(a.welcome.Recents()) != 0 {
		t.Fatal("missing startup screen")
	}
	for _, name := range []string{"Abrir ZIP", "Abrir carpeta"} {
		found := false
		for _, obj := range test.LaidOutObjects(a.home) {
			if b, ok := obj.(*widget.Button); ok && b.Text == name {
				found = true
			}
		}
		if !found {
			t.Fatal("missing startup button", name)
		}
	}
	test.Tap(a.win.Canvas().Overlays().Top().(fyne.Tappable))
	if a.home.Visible() || a.win.Canvas().Overlays().Top() != nil || !a.sidebar.Visible() {
		t.Fatal("dismissing welcome did not reveal the classic viewer")
	}
	a.showHome()
	openZIPPicker := func() {
		t.Helper()
		for _, obj := range test.LaidOutObjects(a.home) {
			if button, ok := obj.(*widget.Button); ok && button.Text == "Abrir ZIP" {
				test.Tap(button)
				wait()
				return
			}
		}
		t.Fatal("missing Abrir ZIP button")
	}
	openZIPPicker()
	test.Tap(dialogButton(t, a, "Cancelar"))
	if !a.home.Visible() || a.spinner.Visible() {
		t.Fatal("canceling the picker lost welcome or left activity running")
	}
	raw, err := os.ReadFile("../../../../testdata/dicom/NATIVE8")
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(root, "12345.dcm")
	if err := os.WriteFile(file, raw, 0600); err != nil {
		t.Fatal(err)
	}
	a.Open([]string{file})
	wait()
	if a.home.Visible() || len(prefs.Recents) != 1 || a.panes[0].Img == nil {
		t.Fatal("opening a file did not record it or show the viewer")
	}
	a.showHome()
	obj := a.welcome.List.CreateItem()
	a.welcome.List.UpdateItem(0, obj)
	row := obj.(*welcome.RecentRow)
	star, pencil := row.Star, row.Edit
	if star.Icon != nil || star.Text != "Favorito" || pencil.Icon != nil || pencil.Text != "Editar" || star.Importance != widget.LowImportance || pencil.Importance != widget.LowImportance {
		t.Fatal("recent actions are not text buttons")
	}
	test.Tap(star)
	wait()
	if !prefs.Recents[0].Favorite {
		t.Fatal("favorite button failed")
	}
	a.welcome.List.UpdateItem(0, obj)
	if star.Icon != nil || star.Text != "Quitar favorito" {
		t.Fatal("favorite action did not update its label")
	}
	a.welcome.EditRecent(prefs.Recents[0])
	for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
		if entry, ok := obj.(*widget.Entry); ok {
			entry.SetText("Mi control")
		}
	}
	test.Tap(dialogButton(t, a, "Guardar"))
	wait()
	label := welcome.RecentLabel(prefs.Recents[0])
	if !strings.Contains(label, "Mi control") || !strings.Contains(label, "12345.dcm") || !strings.HasPrefix(label, ".dcm") {
		t.Fatal("alias hid the original name or extension", label)
	}
	// REQ-041 / UI-012: the header X discards edits; invalid aliases cannot save.
	a.welcome.EditRecent(prefs.Recents[0])
	var alias *widget.Entry
	var close *components.CloseButton
	var cancel *widget.Button
	var removeAction *components.ModalDangerButton
	for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
		if en, ok := obj.(*widget.Entry); ok {
			alias = en
		}
		if b, ok := obj.(*widget.Button); ok && b.Text == "Cancelar" {
			cancel = b
		}
		if b, ok := obj.(*components.ModalDangerButton); ok && b.Text == "Eliminar estudio" {
			removeAction = b
		}
		if b, ok := obj.(*components.CloseButton); ok && b.Icon == nil && b.Text == "×" && b.AccessibilityLabel() == "Cerrar" {
			close = b
		}
	}
	if alias == nil || close == nil || cancel == nil || removeAction == nil {
		t.Fatal("missing alias or header close control")
	}
	saveAction := dialogButton(t, a, "Guardar")
	position := a.fyne.Driver().AbsolutePositionForObject
	if position(removeAction).X >= position(cancel).X || position(cancel).X >= position(saveAction).X ||
		position(removeAction).Y != position(saveAction).Y || position(cancel).Y != position(saveAction).Y ||
		removeAction.Icon == nil || saveAction.Icon == nil {
		t.Fatal("editor actions should share one row with the destructive action on the left")
	}
	alias.SetText(strings.Repeat("a", 257))
	if !dialogButton(t, a, "Guardar").Disabled() {
		t.Fatal("invalid alias can be saved")
	}
	alias.SetText("Sin guardar")
	if dialogButton(t, a, "Guardar").Disabled() {
		t.Fatal("valid alias is disabled")
	}
	test.Tap(close)
	if prefs.Recents[0].Alias != "Mi control" || a.win.Canvas().Overlays().Top() == nil || !a.home.Visible() {
		t.Fatal("closing saved an edit or dismissed welcome")
	}
	a.welcome.Favorites.SetChecked(true)
	if len(a.welcome.Recents()) != 1 {
		t.Fatal("missing favorite")
	}
	previous := prefs.Recents[0].OpenedAt
	a.welcome.List.Select(0)
	a.welcome.List.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	wait()
	if a.home.Visible() || len(prefs.Recents) != 1 || prefs.Recents[0].OpenedAt.Before(previous) {
		t.Fatal("reopening a recent access failed")
	}
	a.showHome()
	a.Open([]string{filepath.Join(root, "missing.dcm")})
	wait()
	if !a.home.Visible() || len(prefs.Recents) != 1 {
		t.Fatal("failed source changed history or dismissed startup screen")
	}
	actual, err := os.ReadFile(file)
	if err != nil || string(actual) != string(raw) {
		t.Fatal("alias or favorite modified the original", err)
	}
	folder := filepath.Join(root, "Sala Ñ")
	if err := os.Mkdir(folder, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(folder, "sin-extension"), raw, 0600); err != nil {
		t.Fatal(err)
	}
	archive := filepath.Join(root, "Estudio.zip")
	zf, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(zf)
	member, err := zw.Create("subcarpeta/IM01")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := member.Write(raw); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := zf.Close(); err != nil {
		t.Fatal(err)
	}
	for _, source := range []string{folder, archive} {
		a.showHome()
		if source == archive {
			// UI-055 / REQ-004,036. Open a real ZIP through the shared modal.
			openZIPPicker()
			var entry *widget.Entry
			var list *components.ActivationList
			for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
				switch w := obj.(type) {
				case *widget.Entry:
					entry = w
				case *components.ActivationList:
					list = w
				}
			}
			if entry == nil || list == nil {
				t.Fatal("missing ZIP picker controls")
			}
			entry.OnSubmitted(root)
			wait()
			for i := 0; i < list.Length(); i++ {
				row := list.CreateItem()
				list.UpdateItem(i, row)
				if row.(*picker.Row).Name() == filepath.Base(archive) {
					list.Select(i)
					break
				}
			}
			test.Tap(dialogButton(t, a, "Abrir"))
			// ZIP validation queues the scan only after its UI callback.
			wait()
		} else {
			a.Open([]string{source})
		}
		wait()
		if a.home.Visible() || a.panes[0].Img == nil {
			t.Fatal("folder or ZIP did not enter the viewer", source)
		}
	}
	if len(prefs.Recents) != 3 || prefs.Recents[0].Kind != "zip" || prefs.Recents[1].Kind != "folder" ||
		!strings.HasPrefix(welcome.RecentLabel(prefs.Recents[0]), ".zip") ||
		!strings.HasPrefix(welcome.RecentLabel(prefs.Recents[1]), "Carpeta") ||
		prefs.Recents[0].OpenedAt.Before(prefs.Recents[1].OpenedAt) {
		t.Fatal("wrong source types or chronological order", prefs.Recents)
	}
	a.showHome()
	a.welcome.Favorites.SetChecked(false)
	a.welcome.EditRecent(prefs.Recents[0])
	remove := dialogButton(t, a, "Eliminar estudio")
	if remove.Importance != widget.DangerImportance {
		t.Fatal("delete action must be marked destructive")
	}
	test.Tap(remove)
	test.Tap(dialogButton(t, a, "Cancelar"))
	if len(prefs.Recents) != 3 {
		t.Fatal("cancel removed a study")
	}
	test.Tap(remove)
	test.Tap(dialogButton(t, a, "Eliminar"))
	wait()
	if len(prefs.Recents) != 2 {
		t.Fatal("Quitar did not remove just one recent")
	}
	if _, err := os.Stat(archive); err != nil {
		t.Fatal("removing recent modified the original ZIP", err)
	}
	a.welcome.EditRecent(prefs.Recents[0])
	test.Tap(dialogButton(t, a, "Eliminar estudio"))
	test.Tap(dialogButton(t, a, "Eliminar"))
	wait()
	if len(prefs.Recents) != 1 || !prefs.Recents[0].Favorite {
		t.Fatal("removing another study removed a favorite")
	}
	a.Close()
	a.Wait()
	loaded, err := config.Open(exe)
	if err != nil || len(loaded.Recents) != 1 || loaded.Recents[0].Alias != "Mi control" || !loaded.Recents[0].Favorite {
		t.Fatal("history did not survive restart", err)
	}
}
