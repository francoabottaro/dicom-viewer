package shell

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/welcome"
)

// REQ-055/058/072: previews use the real reader; one click opens the study.
func TestWelcomePreviewAndDisconnectedOrigin(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	file := clinicalFixture(t, root, 1, "PRUEBA SINTETICA")
	raw, _ := os.ReadFile(file)
	prefs, _ := config.Open(filepath.Join(root, "viewer"))
	prefs.Remember(file, "dicom", false)
	a := NewLauncher(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	a.welcome.List.Refresh()
	a.welcome.RequestPreview(prefs.Recents[0])
	app.driver.waitIdle(t, a.worker)
	// A row requests its thumbnail after metadata is ready. Materialize it
	// explicitly because the test driver does not guarantee a list layout pass.
	obj := a.welcome.List.CreateItem()
	a.welcome.List.UpdateItem(0, obj)
	app.driver.waitIdle(t, a.worker)
	p := a.welcome.Preview(prefs.Recents[0].Path)
	if p == nil || !p.Ready || p.Thumb == nil || p.Item.StudyDescription != "ESTUDIO DE PRUEBA" {
		t.Fatal("preview missing", p)
	}
	row := obj.(*welcome.RecentRow)
	test.Tap(row.Star)
	if a.viewerReady || !prefs.Recents[0].Favorite {
		t.Fatal("star opened viewer")
	}
	test.Tap(row)
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	if !a.viewerReady || a.panes[0].Img == nil {
		t.Fatal("single click did not open study")
	}
	a.showHome()
	missing := config.Recent{Path: filepath.Join(root, "unplugged"), Kind: "folder", OpenedAt: time.Now()}
	prefs.Recents = append(prefs.Recents, missing)
	a.welcome.Refresh()
	a.welcome.RequestPreview(missing)
	app.driver.waitIdle(t, a.worker)
	if len(prefs.Recents) != 2 || a.welcome.Preview(missing.Path).State == "" {
		t.Fatal("disconnected access lost")
	}
	a.openComparison([]string{file, clinicalFixture(t, root, 2, "PRUEBA SINTETICA")})
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	if a.cols != 2 || a.panes[0].Img == nil || a.panes[1].Img == nil {
		t.Fatal("comparison not loaded")
	}
	actual, _ := os.ReadFile(file)
	if string(raw) != string(actual) {
		t.Fatal("source changed")
	}
}
