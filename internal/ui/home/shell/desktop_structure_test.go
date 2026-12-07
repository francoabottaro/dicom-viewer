package shell

import (
	"context"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

func TestFooterZoomMath(t *testing.T) {
	for _, z := range []float64{.025, .1, 1, 1.1302, 2, 64} {
		if got := zoomFromPosition(zoomPosition(z)); math.Abs(got-z) > 1e-10 {
			t.Fatal(z, got)
		}
	}
	for _, z := range []float64{math.NaN(), math.Inf(1), 0, -1} {
		if got := zoomFromPosition(zoomPosition(z)); got != 1 {
			t.Fatal("nonfinite zoom", got)
		}
	}
}
func TestGroupedToolbarAndFooter(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	if len(a.toolbar.Objects) != 7 || a.toolButtons["Zoom"] != nil || a.toolButtons["Ajustes"] != nil || a.toolButtons["LUT"] == nil || a.toolButtons["Presentación"] == nil || a.footer == nil {
		t.Fatal("toolbar/footer structure")
	}
	want := map[string]string{
		"Abrir": "folder-open", "Ventana y nivel": "contrast", "LUT": "palette",
		"Presentación": "file-info", "Invertir": "invert-colors", "Rotación": "rotate-cw",
		"Restaurar": "rest", "Mediciones": "ruler", "MPR 2D": "mpr-orthogonal-slices",
		"MPR 3D": "mpr-volume-slices", "Paneles": "panel-left", "Pantalla completa": "maximize",
	}
	groups := [][]string{
		{"Abrir"},
		{"Ventana y nivel", "LUT", "Presentación", "Invertir", "Rotación", "Restaurar"},
		{"Mediciones", "MPR 2D", "MPR 3D"},
		{"Paneles", "Pantalla completa"},
	}
	checkPill := func(b *components.PillButton, icon string) {
		t.Helper()
		if b.Text != "" || b.Icon == nil || b.Icon.Name() != icon+".svg" || b.AccessibilityLabel() == "" {
			t.Fatalf("missing icon-only action or accessibility name for %q", b.HelpKey)
		}
		iconSize := float32(20)
		if icon == "rest" {
			iconSize = 28
		}
		width := float32(40)
		switch b.HelpKey {
		case "Ventana y nivel", "LUT", "Mediciones", "Paneles":
			width = 52
		}
		if b.Size() != fyne.NewSize(width, 32) || b.Theme().Size(theme.SizeNameInlineIcon) != iconSize {
			t.Fatalf("unexpected icon geometry for %q: %v", b.HelpKey, b.Size())
		}
	}
	for i, keys := range groups {
		var j int
		for _, object := range test.LaidOutObjects(a.toolbar.Objects[2*i]) {
			if b, ok := object.(*components.PillButton); ok {
				if i == 0 && b.HelpKey == studyMenuKey {
					if b.Text != studyMenuKey || b.Icon == nil {
						t.Fatal("missing patient/study selector")
					}
					continue
				}
				if j >= len(keys) || b.HelpKey != keys[j] {
					t.Fatalf("unexpected action in toolbar group %d: %q", i+1, b.HelpKey)
				}
				checkPill(b, want[b.HelpKey])
				j++
			}
		}
		if j != len(keys) {
			t.Fatalf("incomplete toolbar group %d", i+1)
		}
	}
	footerIcons := map[string]string{"Mover": "hand", "Alejar": "zoom-out", "Acercar": "zoom-in"}
	seen := 0
	for _, object := range test.LaidOutObjects(a.footer) {
		if b, ok := object.(*components.PillButton); ok {
			checkPill(b, footerIcons[b.HelpKey])
			seen++
		}
	}
	if seen != len(footerIcons) {
		t.Fatal("incomplete footer")
	}
	if a.zoomSlider.Theme().Color(theme.ColorNameForeground, theme.VariantDark) != uitheme.Accent {
		t.Fatal("zoom slider is not blue")
	}
	layoutLabels := map[string]bool{
		"1 × 1": true, "2 × 1": true, "1 × 2": true, "2 × 2": true,
		a.tr("3 paneles (1 + 2)"): true,
	}
	nativeDiagrams := make(map[string]bool)
	var checkMenuIcons func(*fyne.Menu)
	checkMenuIcons = func(menu *fyne.Menu) {
		for _, item := range menu.Items {
			isLayoutMenu := menu.Label == a.tr("Paneles")
			wantIcon := isLayoutMenu && layoutLabels[item.Label]
			if isLayoutMenu && !wantIcon {
				t.Fatalf("unexpected option in the 2D layout menu: %q", item.Label)
			}
			if (item.Icon != nil) != (wantIcon || item.Label == a.tr("Información del paciente")) {
				t.Fatalf("menu %q, item %q: want diagram %t", menu.Label, item.Label, wantIcon)
			}
			if wantIcon {
				nativeDiagrams[item.Label] = true
			}
			if item.ChildMenu != nil {
				checkMenuIcons(item.ChildMenu)
			}
		}
	}
	for _, menu := range a.menu().Items {
		checkMenuIcons(menu)
	}
	if len(nativeDiagrams) != len(layoutLabels) {
		t.Fatalf("missing native layout diagrams: %v", nativeDiagrams)
	}
	checkMenuIcons(a.measurements())
	file := clinicalFixture(t, t.TempDir(), 1, "PACIENTE SINTETICO")
	a.Open([]string{file})
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	p := a.panes[0]
	before, percent, ok := a.footerZoom()
	if !ok {
		t.Fatal("no zoom state")
	}
	oldWL := p.Window
	p.View.PanX = 12
	p.View.PanY = -4
	a.zoomSlider.SetValue(zoomPosition(before * 2))
	app.driver.waitIdle(t, a.worker)
	factor, actual, _ := a.footerZoom()
	if math.Abs(factor-before*2) > 1e-8 || math.Abs(actual-percent*2) > 1e-6 || p.View.PanX != 12 || p.View.PanY != -4 || p.Window != oldWL {
		t.Fatal("zoom changed pan/intensity or wrong scale", factor, actual)
	}
	if a.zoomLabel.Text != strings.TrimPrefix(p.Hud.Data.Corners[2][1], "Zoom: ") {
		t.Fatal("footer differs from HUD", a.zoomLabel.Text, p.Hud.Data.Corners[2][1])
	}
	a.toolButtons["Mover"].OnTapped()
	if a.tool != "Ventana y nivel" || !a.toolButtons["Ventana y nivel"].Active {
		t.Fatal("pan mode did not toggle off")
	}
	a.toolButtons["Mover"].OnTapped()
	if a.tool != "Mover" || !a.toolButtons["Mover"].Active {
		t.Fatal("pan mode did not activate")
	}
}

// REQ-064 supersedes unloading under REQ-062: tabs close, session sources remain.
func TestLastStudyViewLifetime(t *testing.T) {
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
	idle := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
	a.Open([]string{dir})
	idle()
	origin := browser.OriginID(*a.panes[0].Item)
	a.openMPR()
	idle()
	m := a.activeMPR
	if m == nil || !m.Ready {
		t.Fatal("MPR not ready")
	}
	volume := m.Volume
	a.locale.SetLanguage(i18n.EN)
	idle()
	if a.activeMPR != m || m.Volume != volume || !m.Ready || len(a.patientTabs.Items) != 2 {
		t.Fatal("language rebuilt MPR")
	}
	a.locale.SetLanguage(i18n.ES)
	idle()
	m.SetSingleZoom(true)
	idle()
	m.Panes[1].Activate()
	m.Mu.Lock()
	old := m.State
	oldZoom := old.ZoomFor(mpr.Coronal)
	m.Mu.Unlock()
	a.setFooterZoom(oldZoom * 2)
	idle()
	m.Mu.Lock()
	now := m.State
	m.Mu.Unlock()
	if now.ZoomFor(mpr.Coronal) != oldZoom*2 || now.ZoomFor(mpr.Axial) != old.ZoomFor(mpr.Axial) || now.ZoomFor(mpr.Sagittal) != old.ZoomFor(mpr.Sagittal) || now.Window != old.Window {
		t.Fatal("MPR slider ignored single-plane state")
	}
	a.images.Prefetch("prior-version", a.panes[0].Img, a.images.Stats().Generation)
	a.patientTabs.CloseIntercept(a.openPatients[origin].Tab)
	idle()
	if len(a.openPatients) != 0 || len(a.patientTabs.Items) != 1 || a.activeMPR != m || m.Volume == nil || m.Ctx.Err() != nil || len(a.catalog) == 0 {
		t.Fatal("2D close discarded surviving MPR")
	}
	a.select2DTab()
	idle()
	if a.activeMPR != nil || a.openPatients[origin] == nil || a.panes[0].Img == nil || m.Volume == nil {
		t.Fatal("explicit return to2D lost the source")
	}
	a.closePatient(origin)
	idle()
	a.patientTabs.CloseIntercept(m.Tab)
	idle()
	if len(a.catalog) != 4 || len(a.known) != 4 || len(a.patientTabs.Items) != 0 || a.images.Stats().Active != 0 || a.images.Stats().Used == 0 || a.home.Visible() || m.Volume != nil || m.Sources != nil || m.Ctx.Err() != context.Canceled {
		t.Fatal("last view discarded session or retained viewport resources")
	}
	for n := 0; n < 4; n++ {
		if _, e := os.Stat(filepath.Join(dir, fmt.Sprintf("IM%d", n))); e != nil {
			t.Fatal("original removed", e)
		}
	}
	// A queued build is canceled when its last view closes and cannot publish later.
	a.Open([]string{dir})
	idle()
	origin = browser.OriginID(*a.panes[0].Item)
	ready, release := make(chan struct{}), make(chan struct{})
	a.scanner.Submit("hold-build", true, func(context.Context) { close(ready); <-release })
	select {
	case <-ready:
	case <-time.After(5 * time.Second):
		t.Fatal("worker not ready")
	}
	a.openMPR()
	pending := a.activeMPR
	a.closePatient(origin)
	a.closeMPR(pending)
	close(release)
	idle()
	if pending.Ready || pending.Volume != nil || pending.Ctx.Err() != context.Canceled || len(a.patientTabs.Items) != 0 || len(a.catalog) != 4 {
		t.Fatal("canceled last build resurrected study")
	}
	// Local inventory survives closure, while the actual view/pixels are released.
	a.scan([]string{dir}, true)
	idle()
	if len(a.catalog) == 0 {
		t.Fatal("library inventory missing")
	}
	local := a.catalog[0]
	a.selectRecord(local.RecordKey())
	idle()
	a.closePatient(browser.OriginID(local))
	idle()
	if len(a.catalog) != 8 || len(a.openPatients) != 0 || a.images.Stats().Active != 0 || a.images.Stats().Used == 0 {
		t.Fatal("library inventory or pixel release", len(a.catalog), a.images.Stats().Used)
	}
	localCount := 0
	for _, item := range a.catalog {
		if item.Local {
			localCount++
		}
	}
	if localCount != 4 {
		t.Fatal("library inventory changed")
	}

}
