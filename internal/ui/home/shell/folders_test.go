package shell

import (
	"archive/zip"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	libraryui "dicomviewer/internal/ui/home/library"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/shared/picker"
)

// REQ-004,007,009,011,014,028,036. Exercise the explorer, picker and both layouts
// through their UI actions, with real files and different decoded pixels.
func TestFolderNavigationAndLayouts(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	exe := filepath.Join(t.TempDir(), "visor")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	library := prefs.LibraryPath()
	write := func(name, fixture string) {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "dicom", fixture))
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(library, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("Sala Ñ/Serie A/1", "NATIVE8")
	write("Sala Ñ/Serie A/2", "NATIVE16")
	write("Sala Ñ/Serie B/1", "NATIVE16")
	write("Sala Ñ/Serie B/.invisible", "NATIVE8")
	write("Sala Ñ/.reserva/1", "NATIVE8")
	write(".oculto", "NATIVE8")
	write("index/1", "NATIVE8")
	write("Sala Ñ/INDEX/1", "NATIVE8")
	write("a", "NATIVE8")
	raw, err := os.ReadFile(filepath.Join(library, "a"))
	if err != nil {
		t.Fatal(err)
	}
	f, err := os.Create(filepath.Join(library, "Sala Ñ", "Serie C.zip"))
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for _, name := range []string{"lote/instancia", "lote/.oculta", ".reserva/extra"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write(raw); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}

	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	wait := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
	a.RefreshLibrary()
	wait()
	if len(a.items) != 5 {
		t.Fatalf("expected five visible images, found %d", len(a.items))
	}
	choices := a.browser.Folders
	zipFolder := filepath.Join(filepath.Base(library), "Sala Ñ", "Serie C.zip", "lote")
	folderB := filepath.Join(filepath.Base(library), "Sala Ñ", "Serie B")
	if !choices.Visible() || !slices.Contains(choices.Options, zipFolder) || !slices.Contains(choices.Options, folderB) {
		t.Fatalf("missing local or ZIP subfolder: %v", choices.Options)
	}
	choices.SetSelected(folderB)
	if len(a.browser.Visible) != 1 || len(a.browser.Visible[0].Items) != 4 || len(a.items) != 5 {
		t.Fatal("folder selection should narrow the cards and keep the whole series")
	}
	a.selectSeries(a.browser.Visible[0])
	wait()
	if item := a.panes[a.active].Item; item == nil || item.Name != filepath.FromSlash("Sala Ñ/Serie B/1") {
		t.Fatal("series in two folders opened outside the selected folder")
	}
	choices.SetSelected(zipFolder)
	if len(a.browser.Visible) != 1 {
		t.Fatal("nested ZIP folder did not expose its series")
	}
	a.selectSeries(a.browser.Visible[0])
	wait()
	if item := a.panes[a.active].Item; item == nil || item.Member != "lote/instancia" {
		t.Fatal("ZIP folder did not open its member")
	}
	choices.SetSelected("Todas las carpetas")
	if len(a.browser.Visible) != 2 {
		t.Fatal("clearing the folder filter did not restore all series")
	}
	// UI-037 exposes REQ-036 in View → Compare folders, alongside the layout menu.
	var comparisonMenu *fyne.Menu
	for _, menu := range a.menu().Items {
		if menu.Label != "Ver" {
			continue
		}
		for _, item := range menu.Items {
			if item.Label == "Comparar carpetas" {
				comparisonMenu = item.ChildMenu
			}
		}
	}
	if comparisonMenu == nil {
		t.Fatal("View is missing the folder comparison submenu")
	}
	folder := func(parent, label string) string {
		t.Helper()
		for _, id := range a.nodes.Children[parent] {
			if a.nodes.Folders[id].Name == label {
				menuAction(t, comparisonMenu, "Elegir carpeta para comparar…")()
				var choice *widget.Select
				for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
					if value, ok := obj.(*widget.Select); ok {
						choice = value
					}
				}
				if choice == nil {
					t.Fatal("comparison folder selector missing")
				}
				_, ids := a.nodes.ComparisonFolderChoices()
				for label, folderID := range ids {
					if folderID == id {
						choice.SetSelected(label)
						break
					}
				}
				test.Tap(dialogButton(t, a, "Usar carpeta"))
				if a.selection != id {
					t.Fatal("comparison folder selection lost")
				}
				return id
			}
		}
		t.Fatalf("missing folder %q", label)
		return ""
	}
	sala := folder(libraryui.CatalogRoot, "Sala Ñ")
	if len(a.nodes.Children[sala]) != 3 {
		t.Fatal("wrong visible subfolders")
	}
	comparison := func(label string) {
		t.Helper()
		menuAction(t, comparisonMenu, label)()
		wait()
	}
	assertPane := func(index int, name, member string, bits int) {
		t.Helper()
		p := a.panes[index]
		if p.Item == nil || p.Item.Name != filepath.FromSlash(name) || p.Item.Member != member ||
			p.Img == nil || p.Img.Allocated != bits || p.Picture.Image == nil || !p.Heading.Visible() {
			t.Fatalf("unexpected source, pixels or heading in viewport %d", index+1)
		}
	}
	comparison("Comparar subcarpetas")
	if a.cols != 2 || a.rows != 2 || a.panes[3].Item != nil {
		t.Fatal("three groups need three filled panes and one empty pane")
	}
	assertPane(0, "Sala Ñ/Serie A/1", "", 8)
	assertPane(1, "Sala Ñ/Serie B/1", "", 16)
	assertPane(2, "Sala Ñ/Serie C.zip", "lote/instancia", 8)
	a.navigate(1)
	wait()
	assertPane(0, "Sala Ñ/Serie A/2", "", 16)
	a.navigate(1)
	assertPane(0, "Sala Ñ/Serie A/2", "", 16)
	assertPane(1, "Sala Ñ/Serie B/1", "", 16)
	folder(sala, "Serie A")
	a.layout(1, 2)
	comparison("Comparar imágenes de la carpeta")
	if a.cols != 1 || a.rows != 2 {
		t.Fatal("lost vertical layout")
	}
	assertPane(0, "Sala Ñ/Serie A/1", "", 8)
	assertPane(1, "Sala Ñ/Serie A/2", "", 16)
	a.activate(1)
	a.navigate(-1)
	wait()
	if a.panes[0].Img != a.panes[1].Img {
		t.Fatal("panes showing the same original should share its pixels")
	}
	folder(sala, "Serie B")
	comparison("Comparar imágenes de la carpeta")
	if a.cols != 1 || a.rows != 2 || a.panes[1].Item.Name != filepath.FromSlash("Sala Ñ/Serie A/1") {
		t.Fatal("insufficient images replaced a comparison")
	}
	lote := folder(folder(sala, "Serie C.zip"), "lote")
	leaves := a.nodes.Children[lote]
	if len(leaves) != 1 {
		t.Fatal("unexpected ZIP content")
	}
	tapSeriesForRecord(t, a, leaves[0])
	wait()
	if a.panes[1].Item.Member != "lote/instancia" || a.panes[1].Heading.Visible() || a.panes[1].Img == nil {
		t.Fatal("manual assignment did not open the ZIP member")
	}
	a.query = "sintetico"
	a.filter()
	if len(a.items) != 5 || len(a.browser.Visible) == 0 {
		t.Fatal("search did not expose nested series")
	}
	a.query = ""
	a.filter()
	if len(a.nodes.Folders) == 0 {
		t.Fatal("search lost comparison folder scopes")
	}

	a.picker(false)
	wait()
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
		t.Fatal("missing file picker controls")
	}
	entry.OnSubmitted(library)
	wait()
	pickerRows := func(want ...string) {
		t.Helper()
		var got []string
		for i := 0; i < list.Length(); i++ {
			obj := list.CreateItem()
			list.UpdateItem(i, obj)
			got = append(got, obj.(*picker.Row).Name())
		}
		if !slices.Equal(got, want) {
			t.Fatalf("picker displayed %q, want %q", got, want)
		}
	}
	pickerRows("Sala Ñ", "a")
	list.Select(0)
	wait()
	pickerRows("Sala Ñ", "a") // REQ-059: selection never navigates.
	enter := func(i int) {
		obj := list.CreateItem()
		list.UpdateItem(i, obj)
		test.DoubleTap(obj.(*picker.Row))
		wait()
	}
	enter(0)
	pickerRows("Serie A", "Serie B", "Serie C.zip")
	enter(1)
	pickerRows("1")
	test.Tap(dialogButton(t, a, "Subir"))
	wait()
	list.Select(0)
	list.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	wait()
	pickerRows("1", "2")
	list.Select(1)
	test.Tap(dialogButton(t, a, "Abrir"))
	wait()
	var external []filesystem.Item
	for _, item := range a.items {
		if !item.Local {
			external = append(external, item)
		}
	}
	if len(external) != 1 || external[0].Instance != 2 {
		t.Fatal("nested external selection was lost")
	}
	// Refresh a larger library and check the four-pane limit and clinical ordering.
	write("Sala Ñ/Serie A/3", "NATIVE8")
	write("Sala Ñ/Serie A/4", "NATIVE16")
	write("Sala Ñ/Serie A/5", "NATIVE16")
	write("Sala Ñ/Serie D/1", "NATIVE16")
	write("Sala Ñ/Serie E/1", "NATIVE8")
	a.RefreshLibrary()
	wait()
	libraryFolder := libraryui.CatalogRoot
	if a.nodes.Folders[libraryFolder].Path != library {
		libraryFolder = folder(libraryFolder, filepath.Base(library))
	}
	folder(libraryFolder, "Sala Ñ")
	comparison("Comparar subcarpetas")
	if a.cols != 2 || a.rows != 2 {
		t.Fatal("five subfolders should fill a 2 × 2 layout")
	}
	assertPane(3, "Sala Ñ/Serie D/1", "", 16)
	folder(sala, "Serie A")
	comparison("Comparar imágenes de la carpeta")
	// Clinical order places the two NATIVE8 instances before NATIVE16.
	for i, name := range []string{"1", "3", "2", "4"} {
		p := a.panes[i]
		if p.Item == nil || p.Item.Name != filepath.Join("Sala Ñ", "Serie A", name) || p.Img == nil {
			t.Fatalf("wrong four-image comparison in pane %d", i)
		}
	}
	a.activate(3)
	a.navigate(1)
	wait()
	assertPane(3, "Sala Ñ/Serie A/5", "", 16)

	choices.SetSelected(folderB)
	a.Open([]string{filepath.Join(library, "Sala Ñ")})
	wait()
	nested := filepath.Join("Sala Ñ", "Serie E")
	if choices.Selected != "Todas las carpetas" || !slices.Contains(choices.Options, nested) {
		t.Fatalf("opening the parent should clear the folder filter and expose its subfolders: %q, %v", choices.Selected, choices.Options)
	}
}

// REQ-004,011. Equal folder names in independent external roots stay distinct.
func TestSeparateFolderRoots(t *testing.T) {
	base := t.TempDir()
	var items []filesystem.Item
	for _, volume := range []string{"disco A", "disco B"} {
		items = append(items, filesystem.Item{
			Root: filepath.Join(base, volume, "estudios"),
			Name: filepath.Join("serie", "imagen"),
		})
	}
	tree := libraryui.BuildCatalogTree(items, false)
	roots := tree.Children[libraryui.CatalogRoot]
	if len(roots) != 2 {
		t.Fatalf("found %d source folders", len(roots))
	}
	for i, id := range roots {
		children := tree.Children[id]
		if tree.Folders[id].Name != items[i].Root || len(children) != 1 || tree.Folders[children[0]].Name != "serie" ||
			!slices.Equal(tree.Children[children[0]], []string{items[i].RecordKey()}) {
			t.Fatal("ambiguous source folder", i)
		}
	}
}
