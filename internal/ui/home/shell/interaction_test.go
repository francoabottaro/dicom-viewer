package shell

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// The stock Fyne test driver executes Do callbacks on the calling goroutine.
// Pump those callbacks on the test thread, as a desktop event loop would.
type eventDriver struct {
	fyne.Driver
	events chan func()
}

func (d *eventDriver) DoFromGoroutine(f func(), wait bool) {
	if !wait {
		d.events <- f
		return
	}
	done := make(chan struct{})
	d.events <- func() { defer close(done); f() }
	<-done
}

type eventApp struct {
	fyne.App
	driver *eventDriver
}

func (a eventApp) Driver() fyne.Driver { return a.driver }

func (d *eventDriver) waitIdle(t *testing.T, w *worker.Worker) {
	t.Helper()
	done := make(chan struct{})
	w.Submit("test-idle", false, func(context.Context) { close(done) })
	deadline := time.NewTimer(10 * time.Second)
	defer deadline.Stop()
	for {
		select {
		case f := <-d.events:
			f()
		case <-done:
			for {
				select {
				case f := <-d.events:
					f()
				default:
					return
				}
			}
		case <-deadline.C:
			t.Fatal("worker did not drain")
		}
	}
}

// REQ-011,014,015,028. Exercise real external files in the test desktop.
func TestStudyInteraction(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.LowPower = true
	desk := New(app, prefs)
	// Even the tiny fixture exceeds this inactive-image budget.
	desk.images.Reset(1)
	defer func() { desk.Close(); desk.Wait() }()
	desk.win.Show()
	desk.Open([]string{filepath.Join("..", "..", "..", "..", "testdata", "dicom", "DICOMDIR")})
	app.driver.waitIdle(t, desk.scanner)
	app.driver.waitIdle(t, desk.worker)
	p := desk.panes[0]
	if len(desk.items) != 2 || p.Img == nil || p.Item.Local {
		t.Fatal("external study did not open")
	}
	first := *p.Item
	shared := p.Img
	desk.layout(2, 1)
	app.driver.waitIdle(t, desk.worker)
	desk.panes[1].MouseDown(&desktop.MouseEvent{Button: desktop.MouseButtonPrimary})
	if desk.active != 1 {
		t.Fatal("series selection would go to the previous viewport")
	}
	desk.panes[desk.active].SelectItem(first)
	app.driver.waitIdle(t, desk.worker)
	if p.Img != shared || desk.panes[1].Img != shared {
		t.Fatal("original image was duplicated")
	}
	desk.rotate()
	app.driver.waitIdle(t, desk.worker)
	desk.invert()
	app.driver.waitIdle(t, desk.worker)
	if p.View.Turns != 0 || desk.panes[1].View.Turns != 1 || p.Invert || !desk.panes[1].Invert {
		t.Fatal("view settings leaked")
	}
	desk.setTool("Mediciones")
	second := desk.panes[1]
	for _, pt := range []viewport.Point{{X: 0, Y: 0}, {X: 2, Y: 1}} {
		pos := second.Mapping().Forward(pt)
		second.Tapped(&fyne.PointEvent{Position: fyne.NewPos(float32(pos.X), float32(pos.Y))})
	}
	if len(second.Marks) != 1 || second.Marks[0].Label(shared.ColSpacing, shared.RowSpacing, shared.Unit) != "0.85 mm (calibrados)" {
		t.Fatal(second.Marks)
	}
	local := first
	local.Local = true
	desk.catalog = append(desk.catalog, local)
	selected := map[string]bool{usecase.StudyKey(local): true}
	if got := desk.library.Scope("Estudios seleccionados", selected); len(got) != 1 || !got[0].Local {
		t.Fatal(got)
	}
	desk.closeStudy()
	if second.Img != nil || p.Img != nil || len(desk.catalog) != 3 {
		t.Fatal("unexpected retained study")
	}
	for n := 0; n < 100; n++ {
		desk.Open([]string{first.Key()})
		app.driver.waitIdle(t, desk.scanner)
		app.driver.waitIdle(t, desk.worker)
		if desk.panes[desk.active].Img == nil {
			t.Fatal("resume failed", n)
		}
		desk.closeStudy()
	}
	if desk.images.Stats().Active != 0 || desk.images.Stats().Used > desk.images.Stats().Limit || len(desk.items) == 0 || len(desk.known) == 0 {
		t.Fatal("session source/cache lost or live viewport retained")
	}
	desk.catalog = []filesystem.Item{local}
	desk.library.ExportDialog(true)
	if desk.win.Canvas().Overlays().Top() == nil {
		t.Fatal("missing package dialog")
	}
}

// REQ-013,027,028. A refreshed original must replace every active view of the
// same path, including a view opened through the other catalog source.
func TestRefreshReplacedOriginal(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.LowPower = true
	desk := New(app, prefs)
	defer func() { desk.Close(); desk.Wait() }()
	desk.win.Show()
	file := filepath.Join(t.TempDir(), "imagen")
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "..", "testdata", "dicom", "NATIVE8"))
	if err != nil {
		t.Fatal(err)
	}
	write := func(sec int64) {
		t.Helper()
		if err := os.WriteFile(file, raw, 0600); err != nil {
			t.Fatal(err)
		}
		stamp := time.Unix(sec, 0)
		if err := os.Chtimes(file, stamp, stamp); err != nil {
			t.Fatal(err)
		}
	}
	wait := func() { app.driver.waitIdle(t, desk.scanner); app.driver.waitIdle(t, desk.worker) }
	write(1700000000)
	desk.Open([]string{file})
	wait()
	first := desk.panes[0]
	old := first.Img
	if old == nil {
		t.Fatal("missing external original")
	}
	desk.layout(2, 1)
	desk.scan([]string{file}, true)
	wait()
	if len(desk.catalog) != 2 {
		t.Fatal(desk.catalog)
	}
	second := desk.panes[1]
	for _, item := range desk.catalog {
		if item.Local {
			second.SelectItem(item)
		}
	}
	wait()
	if second.Img != old {
		t.Fatal("unchanged local and external records used separate frames")
	}
	// REQ-011/014: the same refreshed source keeps two independent geometries.
	first.View = viewport.View{Zoom: 2.5, PanX: 12, PanY: -8, Turns: 1}
	second.View = viewport.View{Zoom: 1.75, PanX: -6, Original: true, FlipX: true}
	firstView, secondView := first.View, second.View
	raw[len(raw)-1] ^= 0xff
	write(1700000100)
	desk.Open([]string{file})
	wait()
	if len(desk.catalog) != 2 || first.Img == nil || first.Img == old || first.Img != second.Img || first.Img.Data[len(first.Img.Data)-1] != raw[len(raw)-1] {
		t.Fatal("a stale frame survived refresh")
	}
	if first.View != firstView || second.View != secondView {
		t.Fatal("source refresh reset independent zoom/position", first.View, second.View)
	}
	// Re-selecting redraws from current pixels, keeping geometry and source sharing.
	generation := second.Version
	second.SelectItem(*second.Item)
	wait()
	if second.Version <= generation || second.View != secondView || second.Img != first.Img {
		t.Fatal("re-selection did not refresh the existing zoomed image")
	}
	second.Restore()
	wait()
	if second.View != (viewport.View{Zoom: 1}) || first.View != firstView {
		t.Fatal("explicit restore did not reset only its viewport")
	}
	second.Clear()
	second.SelectItem(*first.Item)
	wait()
	if second.View != (viewport.View{Zoom: 1}) {
		t.Fatal("empty viewport inherited the previously closed image's zoom")
	}
}
