package shell

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
)

// REQ-011,013–017,028. A slow disk and a burst of wheel events must not expose
// blank/partial frames, reset presentation or publish an obsolete destination.
func TestContinuousWheelNavigation(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 1024)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.LowPower = true // No lookahead may mask the slow foreground read.
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	dir := t.TempDir()
	for _, name := range []string{"NATIVE8", "NATIVE16"} {
		raw, err := os.ReadFile(filepath.Join("../../../../testdata/dicom", name))
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	a.scan([]string{dir}, true)
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	if len(a.items) != 2 {
		t.Fatal("missing local series")
	}
	a.selectRecord(a.items[0].RecordKey())
	app.driver.waitIdle(t, a.worker)
	p := a.panes[0]
	p.View.Zoom = 2.25
	p.View.PanX = 7
	p.Manual, p.Invert = true, true
	p.Window.Width, p.Window.Center = 300, 100
	p.Draw()
	app.driver.waitIdle(t, a.worker)
	view, window, original, frame := p.View, p.Window, p.Img, p.Picture.Image
	recents := slices.Clone(prefs.Recents)
	if frame == nil || original == nil || original.Allocated != 8 {
		t.Fatal("missing first frame")
	}
	if a.cached(a.items[1].ImageKey()) != nil {
		t.Fatal("low power mode prepared an extra slice")
	}
	preset := a.toolButtons["Ventana y nivel"]
	if len(a.imageControls.PresetOptions()) == 0 || a.zoomSlider.Disabled() {
		t.Fatal("missing ready presentation controls")
	}
	for _, obj := range test.LaidOutObjects(a.sidebar) {
		if filter, ok := obj.(*widget.Select); ok && filter.Visible() {
			t.Fatal("the explorer should hide the folder selector for a single folder")
		}
	}
	counters := &repaintCounter{watched: make(map[fyne.CanvasObject]int)}
	for _, obj := range test.WidgetRenderer(preset).Objects() {
		counters.watched[obj] = 0
	}
	for _, control := range []fyne.Widget{a.zoomSlider, a.filmstrip.Up, a.filmstrip.Down} {
		for _, obj := range test.WidgetRenderer(control).Objects() {
			counters.watched[obj] = 0
		}
	}
	for _, thumb := range a.filmstrip.ResidentThumbs() {
		for _, obj := range test.WidgetRenderer(thumb).Objects() {
			for _, child := range obj.(*fyne.Container).Objects {
				if _, ok := child.(*canvas.Image); ok {
					counters.watched[child] = 0
				}
			}
		}
	}
	fyne.SetCurrentApp(repaintTestApp{app, repaintTestDriver{app.driver, counters}})
	defer fyne.SetCurrentApp(app)
	selected, scale, percent := a.imageControls.SelectedPreset(), a.zoomSlider.Value, a.zoomLabel.Text
	ready, release := make(chan struct{}), make(chan struct{})
	a.worker.Submit("slow-disk", true, func(context.Context) { close(ready); <-release })
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("worker did not start")
	}
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	wheel := func(dy float32) { p.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: dy}}) }
	for i := 0; i < 20; i++ {
		wheel(-1)
		wheel(1)
	}
	wheel(-1)
	if p.Picture.Image != frame || p.Img != nil || p.Item.Instance != 2 || p.View != view || !p.Manual || !p.Invert || p.Window != window {
		t.Fatal("wheel exposed blank pixels or reset presentation while loading")
	}
	if !slices.Equal(recents, prefs.Recents) {
		t.Fatal("wheel rewrote recent accesses")
	}
	if len(a.imageControls.PresetOptions()) == 0 || a.imageControls.SelectedPreset() != selected || a.zoomSlider.Disabled() || a.zoomSlider.Value != scale || a.zoomLabel.Text != percent {
		t.Fatal("pending cut changed the selector or zoom while the previous image remained on screen")
	}
	for obj, count := range counters.watched {
		if count != 0 {
			t.Errorf("pending cuts repainted a stable %T %d times", obj, count)
		}
	}
	close(release)
	released = true
	app.driver.waitIdle(t, a.worker)
	if p.Img == nil || p.Img == original || p.Img.Allocated != 16 || p.Picture.Image == nil || p.Picture.Image == frame || p.View != view || p.Window != window || !p.Invert {
		t.Fatal("latest complete frame was not committed with its presentation")
	}
	// A failed target must not be presented as the retained previous frame.
	a.resetCache()
	if err := os.Remove(filepath.Join(dir, "NATIVE8")); err != nil {
		t.Fatal(err)
	}
	wheel(1)
	app.driver.waitIdle(t, a.worker)
	if p.Picture.Image != nil || p.Img != nil || a.lastMessage == "" {
		t.Fatal("failed read left a misleading previous frame")
	}
	if len(a.imageControls.PresetOptions()) != 0 || !a.zoomSlider.Disabled() {
		t.Fatal("a failed read should clear the controls for the discarded frame")
	}
	a.closeStudy()
	if p.Picture.Image != nil || a.images.Stats().Active != 0 {
		t.Fatal("closing retained a frame")
	}
}
