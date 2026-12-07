package shell

import (
	"fmt"
	"image"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/viewer2d"
)

type repaintCounter struct {
	fyne.Canvas
	refreshes int
	dirties   int
	watched   map[fyne.CanvasObject]int
}

func (c *repaintCounter) Refresh(obj fyne.CanvasObject) {
	c.refreshes++
	if count, ok := c.watched[obj]; ok {
		c.watched[obj] = count + 1
	}
	c.Canvas.Refresh(obj)
}

func (c *repaintCounter) SetDirty() {
	c.dirties++
	if driverCanvas, ok := c.Canvas.(interface{ SetDirty() }); ok {
		driverCanvas.SetDirty()
	}
}

type repaintTestDriver struct {
	*eventDriver
	counter *repaintCounter
}

func (d repaintTestDriver) CanvasForObject(obj fyne.CanvasObject) fyne.Canvas {
	if target := d.Driver.CanvasForObject(obj); target != nil {
		d.counter.Canvas = target
		return d.counter
	}
	return nil
}

type repaintTestApp struct {
	fyne.App
	driver repaintTestDriver
}

func (a repaintTestApp) Driver() fyne.Driver { return a.driver }

func countRepaints(t *testing.T) *repaintCounter {
	t.Helper()
	base := fyne.CurrentApp().(eventApp)
	counter := &repaintCounter{}
	fyne.SetCurrentApp(repaintTestApp{base, repaintTestDriver{base.driver, counter}})
	t.Cleanup(func() { fyne.SetCurrentApp(base) })
	return counter
}

func optimizationDesktop(t *testing.T) (*Desktop, func()) {
	t.Helper()
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	prefs, _ := config.Open("")
	prefs.LowPower = true
	a := New(app, prefs)
	a.mprCacheRoot = t.TempDir()
	a.win.Show()
	t.Cleanup(func() { a.Close(); a.Wait(); fyne.SetCurrentApp(native); app.Quit() })
	idle := func() {
		for range 3 {
			app.driver.waitIdle(t, a.scanner)
			app.driver.waitIdle(t, a.worker)
		}
	}
	dir := t.TempDir()
	writeMPRStack(t, dir)
	a.Open([]string{dir})
	idle()
	return a, idle
}

// REQ-014/017/050: surrounding UI updates never replace an unchanged raster.
func TestStableRasterAndCatalogFiltering(t *testing.T) {
	a, idle := optimizationDesktop(t)
	p := a.panes[0]
	image, raster, generation := p.Img, p.Picture.Image, p.Version
	index := a.index()
	for range 5 {
		p.Draw()
		a.filter()
		a.status()
	}
	idle()
	if p.Picture.Image != raster || p.Img != image || p.Version != generation || a.index() != index {
		t.Fatal("unchanged UI reloaded the image/index")
	}
	p.Manual = true
	p.Display.Preset = "Manual"
	p.Window.Center++
	p.Draw()
	idle()
	if p.Img != image || p.Picture.Image == raster {
		t.Fatal("presentation decoded original or failed to render")
	}
}

// REQ-014/017/020/024/040/042 / UI-047.
func TestStableStatusDoesNotInvalidateCanvas(t *testing.T) {
	a, _ := optimizationDesktop(t)
	counter := countRepaints(t)

	p := a.panes[0]
	p.Marks = []measurement.Mark{{ID: 1, Kind: "Distancia", Confirmed: true, Points: []viewport.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}}}
	p.OverlayMarks()
	a.status()
	raster, generation := p.Picture.Image, p.Version
	if raster == nil || len(p.Overlay.Objects) == 0 {
		t.Fatal("expected a rendered synthetic frame with a mark")
	}
	counter.refreshes, counter.dirties = 0, 0
	a.status()
	a.status()
	a.refreshTools()
	p.OverlayMarks()
	p.Draw()
	if p.Picture.Image != raster || p.Version != generation {
		t.Fatal("stable frame was rendered again")
	}
	t.Logf("stable operations: %d refresh calls, %d dirty requests", counter.refreshes, counter.dirties)
	if counter.refreshes != 0 || counter.dirties != 0 {
		t.Fatal("stable operations invalidated the canvas")
	}
	canvas.Refresh(p.Picture)
	if counter.refreshes == 0 {
		t.Fatal("the counter did not observe a deliberate refresh")
	}
}

// REQ-017/019: virtualize widgets as well as decoded thumbnails, retain selection.
func TestFilmstripBoundsResidentCells(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	f := viewer2d.NewVerticalFilmstrip(func(filesystem.Item) {}, func() {})
	win := app.NewWindow("virtual")
	win.SetContent(f.View)
	win.Resize(fyne.NewSize(90, 450))
	win.Show()
	defer win.Close()
	items := make([]filesystem.Item, 10000)
	for i := range items {
		items[i] = filesystem.Item{Root: "/synthetic", Name: fmt.Sprint(i), Info: dicom.Info{Instance: i + 1}}
	}
	f.SetItems(items, items[0].RecordKey())
	if n := len(f.ResidentThumbs()); n == 0 || n > 20 {
		t.Fatal("unbounded cells", n)
	}
	f.SetItems(items, items[len(items)-1].RecordKey())
	if n := len(f.ResidentThumbs()); n == 0 || n > 20 {
		t.Fatal("unbounded cells after scroll", n)
	}
	found := false
	for _, thumb := range f.VisibleThumbs() {
		found = found || thumb.Selected && thumb.Item.Instance == 10000
	}
	if !found || f.Thumbs[0] != nil {
		t.Fatal("lost selected slice/offscreen cells retained")
	}
}

// UI-051 / REQ-007,009,014,017. A live catalog may grow while the user pages.
func TestFilmstripRequestsThumbnailsWhenItMoves(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	var f *viewer2d.VerticalFilmstrip
	requests := 0
	decoded := image.NewGray(image.Rect(0, 0, 4, 4))
	f = viewer2d.NewVerticalFilmstrip(func(filesystem.Item) {}, func() {
		if f == nil {
			return
		}
		requests++
		for _, thumb := range f.VisibleThumbs() {
			if thumb.Thumbnail == nil {
				thumb.SetThumbnail(decoded)
			}
		}
	})
	win := app.NewWindow("filmstrip")
	defer win.Close()
	win.SetContent(f.View)
	win.Resize(fyne.NewSize(90, 450))
	win.Show()
	items := make([]filesystem.Item, 100)
	for i := range items {
		items[i] = filesystem.Item{Root: "/synthetic", Name: fmt.Sprint(i), Info: dicom.Info{Instance: i + 1}}
	}
	f.SetItems(items[:40], items[0].RecordKey())
	initialRequests := requests
	first := f.Thumbs[0]
	if first == nil || first.Thumbnail != decoded {
		t.Fatal("first thumbnail was not loaded")
	}
	f.SetItems(items[:40], items[1].RecordKey())
	if requests != initialRequests {
		t.Fatal("selection within the visible range requested thumbnails again")
	}
	f.SetItems(items[:60], items[1].RecordKey())
	if f.Thumbs[0] != first || first.Thumbnail != decoded {
		t.Error("publishing more metadata discarded an unchanged thumbnail")
	}
	initialRequests = requests
	test.Tap(f.Down)
	if f.Scroll.Offset.Y == 0 || requests != initialRequests+1 {
		t.Errorf("moving the strip down must notify once, got %d notifications", requests-initialRequests)
	}
	for _, thumb := range f.VisibleThumbs() {
		if thumb.Thumbnail != decoded {
			t.Error("a newly visible thumbnail was not requested after paging")
			break
		}
	}
	initialRequests = requests
	f.SetItems(items[:60], items[25].RecordKey())
	if requests != initialRequests+1 || f.Thumbs[25].Thumbnail != decoded {
		t.Error("following the active frame must request the newly visible thumbnails")
	}
	f.SetItems(items[:60], items[59].RecordKey())
	initialRequests = requests
	test.Tap(f.Down)
	if requests != initialRequests {
		t.Error("paging beyond the last cut should not reload visible thumbnails")
	}
}

// REQ-042/050: presentation changes reuse native planes, never mutable rasters.
func TestMPRReusesNativePlanes(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.openMPR()
	idle()
	m := a.activeMPR
	if m == nil || !m.Ready {
		t.Fatal("MPR unavailable")
	}
	var originals [3]*imaging.Image
	var rasters [3]any
	for i, p := range m.Panes {
		originals[i] = p.Img
		rasters[i] = p.Image.Image
	}
	counter := countRepaints(t)
	m.Render()
	idle()
	t.Logf("stable MPR: %d refresh calls, %d dirty requests", counter.refreshes, counter.dirties)
	if counter.refreshes != 0 || counter.dirties != 0 {
		t.Fatal("identical MPR invalidated the canvas")
	}
	for i, p := range m.Panes {
		if p.Img != originals[i] || p.Image.Image != rasters[i] {
			t.Fatal("unchanged MPR reloaded plane", i)
		}
	}
	m.Mu.Lock()
	m.State.Manual = true
	m.State.Window.Center++
	m.Mu.Unlock()
	m.Render()
	idle()
	for i, p := range m.Panes {
		if p.Img != originals[i] || p.Image.Image == rasters[i] {
			t.Fatal("window change re-extracted or failed to render", i)
		}
	}
	a.closeMPR(m)
	for _, p := range m.Panes {
		if p.Img != nil || p.Cached.Volume != nil || p.Cached.Raster != nil {
			t.Fatal("closed MPR retained volume")
		}
	}
}

// REQ-070: editing a draft preserves confirmed visual objects and original points.
func TestDraftPreservesConfirmedVisuals(t *testing.T) {
	a, _ := optimizationDesktop(t)
	p := a.panes[0]
	p.Marks = []measurement.Mark{{ID: 1, Kind: "Distancia", Confirmed: true, Points: []viewport.Point{{X: 0, Y: 0}, {X: 1, Y: 1}}}}
	p.OverlayMarks()
	confirmed := append([]fyne.CanvasObject(nil), p.Overlay.Objects...)
	p.Points = []viewport.Point{{X: 0, Y: 0}}
	preview := viewport.Point{X: 1, Y: 0}
	p.Preview = &preview
	p.OverlayMarks()
	preview = viewport.Point{X: 2, Y: 1}
	p.Preview = &preview
	p.OverlayMarks()
	for i, obj := range confirmed {
		if p.Overlay.Objects[i] != obj {
			t.Fatal("draft rebuilt confirmed objects")
		}
	}
	if p.Marks[0].Points[1] != (viewport.Point{X: 1, Y: 1}) {
		t.Fatal("mutated original annotation")
	}
}
