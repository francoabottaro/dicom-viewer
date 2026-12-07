package shell

import (
	"context"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/cache/mprcache"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/dicomfile"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/home/mpr"
)

// REQ-042 / MPR-013. Use an actual DICOM series with one removed slice.
func TestMPRApproximateConsent(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.mprCacheRoot = t.TempDir()
	a.win.Show()
	dir := t.TempDir()
	writeMPRStack(t, dir)
	if err := os.Remove(filepath.Join(dir, "IM1")); err != nil {
		t.Fatal(err)
	}
	idle := func() {
		app.driver.waitIdle(t, a.scanner)
		app.driver.waitIdle(t, a.worker)
	}
	a.Open([]string{dir})
	idle()
	originalTab := a.patientTabs.Selected()
	assertNoCache := func() {
		t.Helper()
		entries, err := os.ReadDir(a.mprCacheRoot)
		if err != nil || len(entries) != 0 {
			t.Fatalf("approximate preview persisted files: %v, %v", entries, err)
		}
	}
	button := func(tab *mprview.MprTab, label string) *widget.Button {
		t.Helper()
		for _, object := range test.LaidOutObjects(tab.Root) {
			if b, ok := object.(*widget.Button); ok && b.Visible() && b.Text == label {
				return b
			}
		}
		t.Fatalf("missing action %q", label)
		return nil
	}
	assertWarning := func() *mprview.MprTab {
		t.Helper()
		m := a.activeMPR
		if m == nil || !m.AwaitingConsent() || m.Volume != nil || m.Ready || m.LastError != nil {
			t.Fatal("irregular geometry did not wait for consent")
		}
		assertNoCache()
		return m
	}
	a.openMPR()
	idle()
	m := assertWarning()
	test.Tap(button(m, "Cerrar MPR"))
	idle()
	if a.activeMPR != nil || !m.Closed || a.patientTabs.Selected() != originalTab {
		t.Fatal("closing the warning did not return to the original")
	}
	a.openMPR()
	idle()
	m = assertWarning()
	a.locale.SetLanguage(i18n.EN)
	idle()
	_ = button(m, "Continue")
	var localizedWarning bool
	for _, object := range test.LaidOutObjects(m.Root) {
		if label, ok := object.(*widget.Label); ok && strings.HasPrefix(label.Text, "Slice spacing is irregular") {
			localizedWarning = true
		}
	}
	if !localizedWarning {
		t.Fatal("changing language obscured the consent warning")
	}
	a.locale.SetLanguage(i18n.ES)
	idle()
	a.openMPRMode(mprview.Mpr3D)
	if a.activeMPR != m || len(a.mprTabs) != 1 {
		t.Fatal("opening the other mode bypassed the pending consent")
	}
	test.Tap(button(m, "Continuar"))
	idle()
	if !m.Ready || m.Volume == nil || !m.Volume.Geometry.Approximate ||
		m.Volume.Geometry.Dimensions[2] != 3 || m.Volume.Geometry.Spacing[2] != 1.875 ||
		m.Panes[0].Img == nil || m.AwaitingConsent() || m.CacheHit {
		t.Fatal("approximate preview did not use the three existing slices")
	}
	a.openMPRMode(mprview.Mpr3D)
	idle()
	other := a.activeMPR
	if other == nil || other == m || other.Volume != m.Volume || other.Projection == nil {
		t.Fatal("MPR 3D did not share the accepted in-memory preview")
	}
	for _, tab := range []*mprview.MprTab{m, other} {
		found := false
		for _, object := range test.LaidOutObjects(tab.Root) {
			if label, ok := object.(*widget.Label); ok && strings.HasPrefix(label.Text, "MPR aproximado:") {
				found = true
			}
		}
		if !found {
			t.Fatal("approximate warning missing from a reconstructed view")
		}
	}
	assertNoCache()
}

// Native DICOM stack, rather than mock images or a fake backend.
func writeMPRStack(t *testing.T, dir string) {
	t.Helper()
	for z := 0; z < 4; z++ {
		f, e := os.Open("../../../../testdata/dicom/NATIVE8")
		if e != nil {
			t.Fatal(e)
		}
		info, img, e := dicomfile.Decode(t.Context(), f)
		f.Close()
		if e != nil {
			t.Fatal(e)
		}
		info.Class = "1.2.840.10008.5.1.4.1.1.7"
		info.Study = "2.25.700"
		info.Series = "2.25.701"
		info.UID = fmt.Sprintf("2.25.%d", 800+z)
		info.FrameOfReference = "2.25.702"
		info.ImageOrientation = "1\\0\\0\\0\\1\\0"
		position := float64(z) * 1.25
		if z == 1 {
			position += .006
		}
		// REQ-042/MPR-008: a small rounding difference in the first gap
		// must not accumulate into a rejection of the rest of the stack.
		info.ImagePosition = fmt.Sprintf("0\\0\\%g", position)
		info.PixelSpacing = "0.6\\0.3"
		info.Thickness = "1.25"
		info.SliceSpacing = "1.25"
		info.ImageType = "ORIGINAL\\PRIMARY"
		info.Description = "FANTOMA 3D"
		info.Modality = "CT"
		info.RescaleType = "HU"
		info.InstanceText = fmt.Sprint(z + 1)
		info.SeriesText = "1"
		for y := 0; y < 2; y++ {
			for x := 0; x < 4; x++ {
				img.Data[y*4+x] = byte(x + 4*y + 8*z)
			}
		}
		if e = mprcache.WriteDerived(t.Context(), filepath.Join(dir, fmt.Sprintf("IM%d", z)), info, img); e != nil {
			t.Fatal(e)
		}
	}
}

// REQ-007/017/042, MPR-009. Hold the GUI event loop after the first published
// slice, then let the real scanner finish and open the full stack.
func TestMPRWaitsForScan(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() {
		app.driver.waitIdle(t, a.scanner)
		a.Close()
		a.Wait()
	}()
	a.mprCacheRoot = t.TempDir()
	a.win.Show()
	dir := t.TempDir()
	writeMPRStack(t, dir)
	a.Open([]string{dir})
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for a.panes[a.active].Item == nil {
		select {
		case callback := <-app.driver.events:
			callback()
		case <-timeout.C:
			t.Fatal("scanner did not publish the first slice")
		}
	}
	if len(a.catalog) != 1 {
		t.Fatalf("expected a partial stack, got %d cuts", len(a.catalog))
	}
	test.Tap(a.toolButtons[string(mprview.Mpr2D)])
	if len(a.mprTabs) != 0 || a.activeMPR != nil {
		t.Error("MPR opened from a partial catalog")
	}
	if got := a.activities["scan"].label; got != "MPR: espere a que termine el escaneo" {
		t.Errorf("missing scan status, got %q", got)
	}
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	// Open 3D directly from View after the scan, with no 2D MPR tab.
	for _, item := range a.menu().Items[2].Items {
		if item.Label == string(mprview.Mpr3D) {
			item.Action()
			break
		}
	}
	app.driver.waitIdle(t, a.scanner)
	for range 3 {
		app.driver.waitIdle(t, a.worker)
	}
	if m := a.activeMPR; m == nil || !m.Ready || len(m.Sources) != 4 || m.Mode != mprview.Mpr3D || m.Projection.Image.Image == nil {
		t.Fatal("3D did not open the complete four-slice stack directly")
	}
}

// REQ-042/011/013–017. Open a real series, switch dedicated tabs, synchronize
// patient-space references/presentation and cancel builds without changing 2D.
func TestMPRIntegration(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.mprCacheRoot = t.TempDir()
	a.win.Show()
	dir := t.TempDir()
	writeMPRStack(t, dir)
	a.Open([]string{dir})
	idle := func() {
		app.driver.waitIdle(t, a.scanner)
		for range 3 {
			app.driver.waitIdle(t, a.worker)
		}
	}
	idle()
	p := a.panes[0]
	p.View = viewport.View{Zoom: 1.7, PanX: 12, PanY: -3, Turns: 1}
	p.Manual = true
	p.Window.Width, p.Window.Center = 500, 30
	p.Invert = true
	p.Draw()
	idle()
	originalView, originalWindow, originalImage, originalItem := p.View, p.Window, p.Img, *p.Item
	originalTab := a.patientTabs.Selected()
	originalTool := a.tool
	test.Tap(a.toolButtons[string(mprview.Mpr2D)])
	idle()
	m := a.activeMPR
	if m != nil && m.LastError != nil {
		t.Fatal(m.LastError)
	}
	if m == nil || !m.Ready || m.LastError != nil || len(a.patientTabs.Items) != 2 || !a.toolButtons[string(mprview.Mpr2D)].Active || a.filmstrip.View.Visible() || p.View != originalView || p.Img != originalImage {
		t.Fatal("MPR did not integrate without replacing 2D")
	}
	if m.State.Point[2] != 0 {
		t.Fatal("MPR ignored the selected source slice", m.State.Point)
	}
	menuHas := func(label string) bool {
		for _, item := range a.menu().Items[1].Items {
			if item.Label == label {
				return true
			}
		}
		return false
	}
	if !menuHas("Volver al visor original") {
		t.Fatal("main Image menu still targets2D while MPR is selected")
	}
	for i, pane := range m.Panes {
		if pane.Img == nil || pane.Image.Image == nil || !pane.Hud.Visible() || len(pane.References.Objects) != 3 {
			t.Fatal("missing orthogonal pane/HUD/crosshair", i)
		}
	}
	if m.Panes[0].Img.Width != 4 || m.Panes[0].Img.Height != 2 || m.Panes[1].Img.Width != 4 || m.Panes[1].Img.Height != 4 || m.Panes[2].Img.Width != 2 || m.Panes[2].Img.Height != 4 {
		t.Fatal("wrong orthogonal dimensions")
	}
	m.Panes[0].Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -1}})
	idle()
	if m.State.Point[2] != 1 || m.Panes[0].Info.Instance != 2 || m.Panes[1].Info.Instance != m.State.Point[1]+1 {
		t.Fatal("scroll and crosshair diverged")
	}
	pt := m.Panes[1].Mapping.Forward(viewport.Point{X: 1, Y: 0})
	test.TapAt(m.Panes[1], fyne.NewPos(float32(pt.X), float32(pt.Y)))
	idle()
	if m.State.Point[0] != 1 || m.State.Point[2] != 3 || m.Panes[0].Info.Instance != 4 {
		t.Fatal("coronal reference did not position axial/sagittal", m.State.Point)
	}
	a.setTool("Zoom")
	m.Panes[1].Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: -10}})
	idle()
	a.setTool("Mover")
	m.Panes[1].Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 4, DY: 3}})
	idle()
	a.setTool("Ventana y nivel")
	m.Panes[2].Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 5, DY: 2}})
	a.invert()
	idle()
	for _, pane := range m.Panes {
		if pane.Hud.Data.Corners[2][2] != fmt.Sprintf("Window/Level: %g/%g", m.State.Window.Width, m.State.Window.Center) || math.Abs(pane.View.Zoom/pane.Img.ColSpacing-pane.Ppm) > 1e-8 {
			t.Fatal("presentation not synchronized")
		}
	}
	if m.State.Zoom <= 1 || m.State.Pan == [3]float64{} || !m.State.Manual || m.State.Invert {
		t.Fatal("MPR gestures not applied", m.State)
	}
	// REQ-042/MPR-006: the text switch belongs to this MPR tab only.
	if a.patientTabs.accessories[m.Tab] == nil || a.patientTabs.accessories[originalTab] != nil || m.ZoomButtons[0].Text != "Zoom simple" || m.ZoomButtons[1].Text != "Zoom múltiple" || m.ZoomButtons[0].Icon != nil || m.ZoomButtons[1].Icon != nil || !m.ZoomButtons[1].Active {
		t.Fatal("zoom scope controls escaped MPR or lost their text labels")
	}
	test.Tap(m.ZoomButtons[0])
	idle()
	a.setTool("Zoom")
	before := m.State
	beforeScale := [3]float64{m.Panes[0].Ppm, m.Panes[1].Ppm, m.Panes[2].Ppm}
	m.Panes[1].Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: -20}})
	idle()
	if !m.State.SingleZoom || !m.ZoomButtons[0].Active || m.ZoomButtons[1].Active || m.Panes[1].Ppm <= beforeScale[1] || m.Panes[0].Ppm != beforeScale[0] || m.Panes[2].Ppm != beforeScale[2] {
		t.Fatal("single zoom did not isolate the active coronal pane")
	}
	if m.State.Point != before.Point || m.State.Pan != before.Pan || m.State.Window != before.Window || m.State.Invert != before.Invert {
		t.Fatal("single zoom altered clinical reference/presentation")
	}
	a.patientTabs.Select(originalTab)
	idle()
	if menuHas("Volver al visor original") {
		t.Fatal("MPR menu leaked into the original2D tab")
	}
	if a.activeMPR != nil || !a.filmstrip.View.Visible() || p.View != originalView || p.Window != originalWindow || p.Img != originalImage || p.Item.RecordKey() != originalItem.RecordKey() || !p.Invert || a.tool != originalTool {
		t.Fatal("switching tabs changed original 2D")
	}
	a.patientTabs.Select(m.Tab)
	idle()
	if !m.State.SingleZoom || !m.ZoomButtons[0].Active {
		t.Fatal("switching tabs lost the MPR zoom mode")
	}
	activeScale := m.Panes[1].Ppm
	test.Tap(m.ZoomButtons[1])
	idle()
	for _, pane := range m.Panes {
		if math.Abs(pane.Ppm-activeScale) > 1e-8 {
			t.Fatal("multiple zoom did not adopt the active pane scale")
		}
	}
	m.Panes[0].Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: -10}})
	idle()
	for _, pane := range m.Panes {
		if pane.Ppm <= activeScale || math.Abs(pane.Ppm-m.Panes[0].Ppm) > 1e-8 {
			t.Fatal("multiple zoom gesture did not update all panes")
		}
	}
	m.Reset()
	idle()
	if m.State.SingleZoom || !m.ZoomButtons[1].Active || m.ZoomButtons[0].Active {
		t.Fatal("Restore did not restore shared zoom and switch state")
	}
	tapCheck := func(check *widget.Check) {
		test.TapAt(check, fyne.NewPos(8, check.Size().Height/2))
	}
	if m.Projection != nil {
		t.Fatal("2D instantiated a 3D preview")
	}
	point2D := m.State.Point
	test.Tap(a.toolButtons[string(mprview.Mpr3D)])
	idle()
	projected := a.activeMPR
	if projected == nil || projected == m || projected.Mode != mprview.Mpr3D || projected.Volume != m.Volume || len(a.patientTabs.Items) != 3 ||
		!a.toolButtons[string(mprview.Mpr3D)].Active || a.toolButtons[string(mprview.Mpr2D)].Active || projected.Panes != [3]*mprview.MprPane{} {
		t.Fatal("3D must be a separate tab sharing the reconstructed volume")
	}
	projection := projected.Projection
	frame := projection.Image.Image
	if frame == nil || frame.Bounds().Dx() != 384 || projection.Sliders[mpr.Axial].Value != float64(projected.State.Point[2]+1) {
		t.Fatal("3D projection did not show its current point")
	}
	projection.Sliders[mpr.Axial].SetValue(4)
	idle()
	if projected.State.Point[2] != 3 || projection.Image.Image == frame || m.State.Point != point2D {
		t.Fatal("3D slider did not render independently of the 2D point")
	}
	projected.Scroll(-1)
	idle()
	if projection.Sliders[mpr.Axial].Value != 3 {
		t.Fatal("3D scroll did not update the slider")
	}
	frame = projection.Image.Image
	tapCheck(projection.Shown[mpr.Coronal])
	idle()
	if projection.Image.Image == frame || projection.Frame.Request.Textures[mpr.Coronal] != nil {
		t.Fatal("3D visibility did not selectively hide the coronal plane")
	}
	tapCheck(projection.Shown[mpr.Axial])
	tapCheck(projection.Shown[mpr.Sagittal])
	idle()
	if projection.Image.Image.At(192, 192) != (color.RGBA{}) {
		t.Fatal("3D preview kept a visible plane after all three were hidden")
	}
	test.Tap(a.toolButtons[string(mprview.Mpr2D)])
	idle()
	if a.activeMPR != m || m.State.Point != point2D {
		t.Fatal("2D MPR button did not return to the existing 2D tab")
	}
	a.closeMPR(projected)
	idle()
	if projection.Image.Image != nil || projection.Frame.Raster != nil || m.Volume == nil {
		t.Fatal("closing 3D retained its surface or released the live 2D volume")
	}
	a.closeMPR(m)
	idle()
	if a.activeMPR != nil || !m.Closed || m.Ctx.Err() != context.Canceled || m.Volume != nil || len(a.mprTabs) != 0 || len(a.patientTabs.Items) != 1 {
		t.Fatal("MPR close did not cancel/release")
	}
	if a.patientTabs.accessories[m.Tab] != nil {
		t.Fatal("closing MPR retained its zoom controls")
	}
	a.openMPR()
	idle()
	cached := a.activeMPR
	if cached == nil || !cached.Ready || !cached.CacheHit {
		t.Fatal("derived disk cache was not reused")
	}
	// An actual rescan of a changed source invalidates an open reconstruction.
	sourceFile := filepath.Join(dir, "IM0")
	st, e := os.Stat(sourceFile)
	if e != nil {
		t.Fatal(e)
	}
	changedTime := st.ModTime().Add(2 * time.Second)
	if e = os.Chtimes(sourceFile, changedTime, changedTime); e != nil {
		t.Fatal(e)
	}
	a.Open([]string{dir})
	idle()
	if !cached.Closed || cached.Volume != nil || len(a.mprTabs) != 0 {
		t.Fatal("changed source left a stale MPR tab")
	}
	// Close an MPR tab while its worker is queued. It cannot publish late data.
	ready, release := make(chan struct{}), make(chan struct{})
	a.scanner.Submit("hold-mpr", true, func(context.Context) { close(ready); <-release })
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("scanner did not start")
	}
	a.openMPR()
	pending := a.activeMPR
	a.closeMPR(pending)
	close(release)
	idle()
	if pending.Ready || pending.Volume != nil || len(a.mprTabs) != 0 || a.activeMPR != nil {
		t.Fatal("canceled build resurrected a tab")
	}
	for z := 0; z < 4; z++ {
		if _, e := os.Stat(filepath.Join(dir, fmt.Sprintf("IM%d", z))); e != nil {
			t.Fatal("original was removed", e)
		}
	}
}
