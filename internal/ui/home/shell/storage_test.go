package shell

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// REQ-044/046: a blocked library imports to a private session, keeps the
// configured source and removes only its own copies after workers release them.
func TestTemporaryLibraryImport(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	exe := filepath.Join(root, "viewer")
	os.WriteFile(exe, nil, 0700)
	original := filepath.Join(root, "studies")
	os.WriteFile(original, []byte("blocked original"), 0600)
	prefs, _ := config.Open(exe)
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	idle := func() {
		app.driver.waitIdle(t, a.scanner)
		app.driver.waitIdle(t, a.worker)
		app.driver.waitIdle(t, a.scanner)
		app.driver.waitIdle(t, a.worker)
	}
	a.Open([]string{"../../../../testdata/dicom/DICOMDIR"})
	idle()
	var items []filesystem.Item
	for _, item := range a.catalog {
		if !item.Local {
			items = append(items, item)
		}
	}
	if len(items) != 2 {
		t.Fatal("missing originals")
	}
	a.library.ConfirmImport(items, 0)
	test.Tap(dialogButton(t, a, "Copiar"))
	idle()
	var copies []filesystem.Item
	for _, item := range a.catalog {
		if item.Local {
			copies = append(copies, item)
		}
	}
	if len(copies) != 2 || !prefs.IsTemporary(copies[0].Root) || !strings.Contains(a.warning, "temporales") {
		t.Fatal("temporary import not visible", copies, a.warning)
	}
	if prefs.LibraryPath() != original {
		t.Fatal("configured library replaced")
	}
	other := copies[0]
	other.Root = original
	if usecase.StudyKey(other) == usecase.StudyKey(copies[0]) {
		t.Fatal("selection merged temporary and read-only sources")
	}
	a.selectRecord(copies[0].RecordKey())
	idle()
	if a.panes[a.active].Img == nil {
		t.Fatal("temporary copy not viewable")
	}
	for _, recent := range prefs.Recents {
		if prefs.IsTemporary(recent.Path) {
			t.Fatal("ephemeral import persisted in recents")
		}
	}
	sessionRoot := copies[0].Root
	a.Close()
	a.Wait()
	if _, err := os.Stat(sessionRoot); !os.IsNotExist(err) {
		t.Fatal("session library leaked", err)
	}
	if raw, _ := os.ReadFile(original); string(raw) != "blocked original" {
		t.Fatal("original overwritten")
	}
}

// REQ-044: both immediate neighbours when they fit; navigation direction wins
// under a one-frame budget. These are decoded pixels from four actual DICOMs.
func TestBoundedImmediateNeighbours(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.LowPower = true
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	dir := t.TempDir()
	writeMPRStack(t, dir)
	idle := func() {
		for range 3 {
			app.driver.waitIdle(t, a.scanner)
			app.driver.waitIdle(t, a.worker)
		}
	}
	a.Open([]string{dir})
	idle()
	filesystem.Sort(a.catalog)
	items := append([]filesystem.Item(nil), a.catalog...)
	if len(items) != 4 {
		t.Fatal("missing stack")
	}
	a.selectRecord(items[1].RecordKey())
	idle()
	prefs.LowPower = false
	a.resetCache()
	a.panes[0].Draw()
	idle()
	if a.cached(items[0].ImageKey()) == nil || a.cached(items[2].ImageKey()) == nil {
		t.Fatal("did not prepare both immediate neighbours")
	}
	// REQ-050 now accounts for retained preset/LUT arrays as well as pixels.
	budget := a.panes[0].Img.MemoryBytes()
	a.images.Reset(budget)
	a.panes[0].Draw()
	idle()
	if a.images.Stats().Used > budget || a.cached(items[2].ImageKey()) == nil || a.cached(items[0].ImageKey()) != nil {
		t.Fatal("prefetch exceeded budget or discarded preferred neighbour")
	}
}
