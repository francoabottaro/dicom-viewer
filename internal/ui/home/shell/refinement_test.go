package shell

import (
	"dicomviewer/internal/ui/home/mpr"
	"dicomviewer/internal/ui/home/viewer2d/marks"
)

import ()

import (
	"archive/zip"
	"bytes"
	"fmt"
	"image/color"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/shared/components"
)

// REQ-065/069 / UI-045. The tooltip stays within the content layer and
// can use the space beside a menu that is drawn above that layer.
func TestHelpTooltipPlacementAndLowPower(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	h := newHelpLayer()
	h.Resize(fyne.NewSize(420, 220))
	anchor := helpBounds{pos: fyne.NewPos(170, 185), size: fyne.NewSize(50, 30)}
	long := strings.Repeat("Texto largo de ayuda. ", 5)
	h.setText(long, anchor, helpBounds{}, false)
	twoLines := h.card.Size()
	if !h.card.Visible() || twoLines.Width > helpTooltipWidth || h.card.Position().Y+twoLines.Height > anchor.pos.Y {
		t.Fatal("tooltip should fit above a control near the bottom")
	}
	h.setText(long, anchor, helpBounds{}, true)
	at, size := h.card.Position(), h.card.Size()
	if !strings.HasSuffix(h.lines[0].Text, "…") || h.lines[1].Visible() || size.Height >= twoLines.Height {
		t.Fatal("low-power tooltip should use one static line with ellipsis")
	}
	h.place()
	if h.card.Position() != at || h.card.Size() != size {
		t.Fatal("static tooltip moved without an input or layout change")
	}
	room := fyne.NewSize(420, 220)
	menu := helpBounds{pos: fyne.NewPos(110, 24), size: fyne.NewSize(185, 184)}
	row := helpBounds{pos: fyne.NewPos(111, 45), size: fyne.NewSize(182, 25)}
	pos, ok := helpPosition(row, menu, fyne.NewSize(110, 35), room)
	if !ok || pos.X < menu.pos.X+menu.size.Width {
		t.Fatal("tooltip for a popup row should remain visible beside the popup")
	}
	side, ok := helpPosition(
		helpBounds{pos: fyne.NewPos(40, 15), size: fyne.NewSize(40, 62)},
		helpBounds{}, fyne.NewSize(80, 36), fyne.NewSize(190, 95),
	)
	if !ok || side.X <= 80 {
		t.Fatal("when neither vertical placement fits, place the tooltip beside the control")
	}
	h.setText("", anchor, helpBounds{}, false)
	if h.card.Visible() {
		t.Fatal("empty tooltip should be hidden")
	}
}

// REQ-065/069 / UI-046. The footer buttons anchor help without blocking the canvas.
func TestFooterHelpTooltip(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	events := fyne.CurrentApp().(eventApp).driver.events
	waitForHelp := func(key string) {
		t.Helper()
		deadline := time.NewTimer(time.Second)
		defer deadline.Stop()
		for a.helpKey != key {
			select {
			case event := <-events:
				event()
			case <-deadline.C:
				t.Fatalf("expected help for %q, found %q", key, a.helpKey)
			}
		}
	}
	buttons := map[string]*components.PillButton{}
	for _, obj := range test.LaidOutObjects(a.footer) {
		if button, ok := obj.(*components.PillButton); ok {
			buttons[button.HelpKey] = button
		}
	}
	for _, key := range []string{"Acercar", "Alejar"} {
		if buttons[key] == nil {
			t.Fatal("missing footer help for", key)
		}
		if buttons[key].AccessibilityLabel() != key {
			t.Fatal("missing Spanish accessibility name for", key)
		}
	}
	medical, raster, version := a.medical.Size(), a.panes[0].Picture.Image, a.panes[0].Version
	plus := buttons["Acercar"]
	plus.MouseIn(&desktop.MouseEvent{})
	if a.helpView.card.Visible() {
		t.Fatal("entering the footer should respect the hover delay")
	}
	a.win.Canvas().Focus(plus)
	waitForHelp("Acercar")
	if !a.helpView.card.Visible() || a.helpView.text != "Acercar" {
		t.Fatal("focus should immediately display the Spanish help", a.helpView.text)
	}
	a.locale.SetLanguage(i18n.EN)
	idle()
	if plus.Text != "" || buttons["Alejar"].Text != "" || plus.Icon.Name() != "zoom-in.svg" || buttons["Alejar"].Icon.Name() != "zoom-out.svg" ||
		plus.AccessibilityLabel() != "Zoom in" || buttons["Alejar"].AccessibilityLabel() != "Zoom out" {
		t.Fatal("zoom buttons should use symbols and localized accessible names")
	}
	if a.helpView.text != "Zoom in" {
		t.Fatal("visible footer help did not switch to English", a.helpView.text)
	}
	a.win.Canvas().Focus(buttons["Alejar"])
	waitForHelp("Alejar")
	at, size := a.helpView.card.Position(), a.helpView.card.Size()
	anchor := a.helpBounds(buttons["Alejar"]).pos
	if !a.helpView.card.Visible() || a.helpView.text != "Zoom out" ||
		at.X < 0 || at.Y < 0 || at.X+size.Width > a.helpView.Size().Width || at.Y+size.Height > anchor.Y {
		t.Fatal("footer help should fit above its focused control", at, size, anchor, a.helpView.text)
	}
	if a.win.Canvas().Overlays().Top() != nil || a.win.Canvas().Focused() != buttons["Alejar"] ||
		a.medical.Size() != medical || a.panes[0].Picture.Image != raster || a.panes[0].Version != version {
		t.Fatal("footer help changed focus, overlays or viewport")
	}
	start, _, _ := a.footerZoom()
	test.Tap(plus)
	idle()
	increased, _, _ := a.footerZoom()
	test.Tap(buttons["Alejar"])
	idle()
	restored, _, _ := a.footerZoom()
	if increased <= start || math.Abs(restored-start) > 1e-6 {
		t.Fatal("zoom buttons should increase and decrease magnification", start, increased, restored)
	}
}

func TestDisplayMenuAndHelpTooltip(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	prefs.Display.Advanced = false
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	if len(a.toolbar.Objects) != 7 {
		t.Fatal("four groups/three dividers", len(a.toolbar.Objects))
	}
	for _, i := range []int{1, 3, 5} {
		if a.toolbar.Objects[i].MinSize().Width != 1 {
			t.Fatal("divider", i)
		}
	}
	items := a.imageControls.Options()
	labels := []string{"LUT", "VOI LUT Function", "Opciones avanzadas", "", "Sincronización…", "Atajos y gesto de nivel…"}
	if len(items) != len(labels) {
		t.Fatal("menu groups", len(items))
	}
	for n, item := range items {
		if item.IsSeparator != (labels[n] == "") || !item.IsSeparator && item.Label != labels[n] {
			t.Fatal(n, item.Label)
		}
	}
	if len(items[0].ChildMenu.Items) != 6 || len(items[2].ChildMenu.Items) != 2 {
		t.Fatal("LUT and advanced not separated")
	}
	menu := a.actions()
	tail := menu.Items[len(menu.Items)-len(labels):]
	for i, entry := range tail {
		if entry.Label != labels[i] {
			t.Fatalf("Imagen option %d: got %q want %q", i, entry.Label, labels[i])
		}
	}
	for _, entry := range menu.Items {
		if entry.Label == "Valores WW / WC…" || entry.Label == "Presentación DICOM original" {
			t.Fatal("removed or duplicate Imagen option", entry.Label)
		}
	}
	if a.toolButtons["Ajustes"] != nil || a.toolButtons["LUT"] == nil ||
		a.toolButtons["Presentación"].Text != "" ||
		a.toolButtons["Presentación"].AccessibilityLabel() != "Presentación DICOM original" {
		t.Fatal("incorrect toolbar tools or accessible labels")
	}
	a.localizeMenu(menu)
	for _, entry := range menu.Items {
		if !entry.IsSeparator && entry.Icon != nil {
			t.Fatal("unexpected row icon", entry.Label)
		}
	}
	a.win.Resize(fyne.NewSize(960, 640))
	var tools *container.Scroll
	for _, object := range test.LaidOutObjects(a.win.Content()) {
		if scroll, ok := object.(*container.Scroll); ok && scroll.Content == a.toolbar {
			tools = scroll
			break
		}
	}
	if tools == nil {
		t.Fatal("missing horizontally scrollable toolbar")
	}
	position := a.fyne.Driver().AbsolutePositionForObject
	toolPos := position(tools)
	if tools.Size().Width < a.helpView.Size().Width-30 {
		t.Fatal("the toolbar still reserves space for the old help sign")
	}
	a.Open([]string{clinicalFixture(t, t.TempDir(), 1, "SINTETICO")})
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	pane := a.panes[0]
	version, raster, view := pane.Version, pane.Picture.Image, pane.View
	if raster == nil {
		t.Fatal("missing image for help redraw check")
	}
	before, medicalPos := a.medical.Size(), position(a.medical)
	toolSize := tools.Size()
	a.pendingHelpAnchor = a.helpBounds(a.toolButtons["Ventana y nivel"])
	a.renderHelp("Ventana y nivel")
	if !a.helpView.card.Visible() || a.medical.Size() != before || position(a.medical) != medicalPos ||
		tools.Size() != toolSize || a.win.Canvas().Overlays().Top() != nil {
		t.Fatal("help changed framing/focus")
	}
	a.renderHelp("")
	app.driver.waitIdle(t, a.worker)
	if a.medical.Size() != before || tools.Size() != toolSize ||
		position(a.medical) != medicalPos || pane.Version != version || pane.Picture.Image != raster || pane.View != view {
		t.Fatal("showing or hiding help changed the viewport or re-rendered its image")
	}
	measurements := a.toolButtons["Mediciones"]
	test.TapCanvas(a.win.Canvas(), position(measurements).AddXY(measurements.Size().Width/2, measurements.Size().Height/2))
	if a.helpMenu == nil || !a.helpMenu.Visible() {
		t.Fatal("measurements menu did not open from the toolbar")
	}
	measurementsMenu := a.helpMenu.panels[0]
	if gap := position(measurementsMenu.view).Y - position(measurements).Y - measurements.Size().Height; math.Abs(float64(gap)) > .01 {
		t.Fatal("measurements menu must touch the bottom of its trigger", gap)
	}
	firstMeasure := measurementsMenu.buttons[0]
	if firstMeasure.HelpKey != "Distancia" || firstMeasure.Icon == nil {
		t.Fatal("Distance should be the first row under the trigger")
	}
	a.helpMenu.Hide()
	app.driver.waitIdle(t, a.worker)
	if pane.Version != version || pane.Picture.Image != raster || a.medical.Size() != before {
		t.Fatal("measurements menu changed the viewport or raster")
	}
	fullscreen := a.toolButtons["Pantalla completa"]
	tools.ScrollToOffset(fyne.NewPos(a.toolbar.MinSize().Width-tools.Size().Width, 0))
	if x := position(fullscreen).X; x < toolPos.X || x+fullscreen.Size().Width > toolPos.X+toolSize.Width+.1 {
		t.Fatal("fullscreen should be reachable in the toolbar")
	}
	tools.ScrollToTop()
	// Ventana y nivel opens its preset menu from the toolbar button.
	preset := a.toolButtons["Ventana y nivel"]
	// This fixture can be empty or still scanning. Verify real preset activation
	// in TestToolbarDropdownHelpAndPresets when a slice is available.
	a.showToolbarMenu(fyne.NewMenu("Presets", fyne.NewMenuItem("Preset de prueba", nil)),
		position(preset).AddXY(0, preset.Size().Height))
	if a.helpMenu == nil {
		t.Fatal("preset menu did not open")
	}
	menuY := position(a.helpMenu.panels[0].view).Y
	if dy := menuY - position(preset).Y - preset.Size().Height; dy < 0 || dy > 8 {
		t.Fatal("menu must begin directly below the preset selector", dy)
	}
	if menuY >= position(a.patientBar).Y+a.patientBar.Size().Height {
		t.Fatal("the menu still leaves a gap for the tabs")
	}
	a.helpMenu.Hide()
	a.locale.SetLanguage(i18n.EN)
	app.driver.waitIdle(t, a.worker)
	if a.toolButtons["Presentación"].Text != "" ||
		a.toolButtons["Presentación"].AccessibilityLabel() != "Original DICOM presentation" {
		t.Fatal("toolbar did not localize the visible and accessible labels")
	}
	a.pendingHelpAnchor, a.pendingHelpIcon = a.helpBounds(preset), false
	a.renderHelp(string(mprview.Mpr2D))
	if a.helpView.text != "Reconstruct axial, coronal and sagittal planes from the current series." {
		t.Fatal("tooltip language")
	}
	a.renderHelp(string(mprview.Mpr3D))
	if a.helpView.text != "Open the isometric projection and move its three planes with their sliders." {
		t.Fatal("3D tooltip language")
	}
	for _, window := range []fyne.Size{fyne.NewSize(960, 640), fyne.NewSize(1400, 820)} {
		pos := menuAnchor(fyne.NewPos(1320, 40), fyne.NewSize(340, 400), window)
		if pos.Y != 40 || pos.X < 0 || pos.X+340 > window.Width || pos.Y+400 > window.Height {
			t.Fatal("menu moved away from trigger or outside canvas", pos)
		}
	}
}

// REQ070: a mark belongs to an immutable slice, not to a transient pane buffer.
func TestMeasurementsSurviveSliceNavigationAndSession(t *testing.T) {
	for _, kind := range []string{"Distancia", measurement.Rectangle} {
		t.Run(kind, func(t *testing.T) { testMeasurementsSurviveSliceNavigationAndSession(t, kind) })
	}
}

func testMeasurementsSurviveSliceNavigationAndSession(t *testing.T, kind string) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	idle := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
	dir := t.TempDir()
	first := clinicalFixture(t, dir, 1, "SYNTHETIC")
	clinicalFixture(t, dir, 2, "SYNTHETIC")
	original, _ := os.ReadFile(first)
	a.Open([]string{dir})
	idle()
	p := a.panes[0]
	key := p.Item.RecordKey()
	menuAction(t, a.measurements(), kind)()
	point := func(q viewport.Point) fyne.Position {
		v := p.Mapping().Forward(q)
		return fyne.NewPos(float32(v.X), float32(v.Y))
	}
	for _, q := range []viewport.Point{{X: 0, Y: 0}, {X: 2, Y: 1}} {
		p.MeasureAt(point(q))
	}
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(p.Marks) != 1 || !p.Marks[0].Confirmed || p.Marks[0].ID == 0 {
		t.Fatal("confirmation not stored")
	}
	initial := p.Marks[0]
	points := append([]viewport.Point(nil), initial.Points...)
	if kind == measurement.Rectangle {
		outline := initial.Outline()
		for i := 1; i < len(outline); i++ {
			start, end := point(outline[i-1]), point(outline[i])
			found := false
			for _, object := range p.Overlay.Objects {
				if line, ok := object.(*canvas.Line); ok && line.Position1 == start && line.Position2 == end {
					found = true
					break
				}
			}
			if !found {
				t.Fatalf("rectangle is missing side %d", i)
			}
		}
		p.SelectedMark = -1
		side := viewport.Point{X: points[0].X, Y: (points[0].Y + points[1].Y) / 2}
		p.TappedSecondary(&fyne.PointEvent{Position: point(side)})
		if p.SelectedMark != 0 {
			t.Fatal("rectangle side did not open its measurement menu")
		}
		a.helpMenu.Hide()
	}
	p.MeasurementMenu(0).Items[0].ChildMenu.Items[2].Action()
	if p.Marks[0].Color != marks.AnnotationColors[2].Ink {
		t.Fatal("color")
	}
	a.navigate(1)
	idle()
	if p.Item.RecordKey() == key || len(p.Marks) != 0 {
		t.Fatal("mark projected onto another slice")
	}
	// A completed measurement stays with its own slice even when the wheel
	// leaves that slice before Enter is pressed.
	secondKey := p.Item.RecordKey()
	for _, q := range []viewport.Point{{X: 1, Y: 0}, {X: 3, Y: 1}} {
		p.MeasureAt(point(q))
	}
	if len(p.Marks) != 1 || p.Marks[0].Confirmed {
		t.Fatal("expected a complete measurement awaiting confirmation")
	}
	secondPoints := append([]viewport.Point(nil), p.Marks[0].Points...)
	p.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: 1}})
	idle()
	if len(p.Marks) != 1 || p.Marks[0].ID != initial.ID || !reflect.DeepEqual(p.Marks[0].Points, points) || p.Marks[0].Color != marks.AnnotationColors[2].Ink {
		t.Fatal("navigation lost measurement")
	}
	p.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -1}})
	idle()
	if p.Item.RecordKey() != secondKey || len(p.Marks) != 1 || !p.Marks[0].Confirmed ||
		p.Marks[0].ID == 0 || p.Marks[0].ID == initial.ID || !reflect.DeepEqual(p.Marks[0].Points, secondPoints) {
		t.Fatal("completed measurement did not survive leaving its slice")
	}
	p.MeasureAt(point(viewport.Point{X: 0, Y: 0}))
	a.navigate(-1)
	idle()
	a.navigate(1)
	idle()
	if len(p.Points) != 0 || len(p.Marks) != 1 || !reflect.DeepEqual(p.Marks[0].Points, secondPoints) {
		t.Fatal("incomplete measurement was carried to another slice or stored")
	}
	a.navigate(-1)
	idle()
	p.View.Zoom = 2
	p.View.PanX = 23
	p.View.PanY = -7
	p.Window.Width += 150
	p.Manual = true
	p.Resize(fyne.NewSize(800, 500))
	p.Draw()
	idle()
	if !reflect.DeepEqual(p.Marks[0].Points, points) {
		t.Fatal("transform changed anchors")
	}
	mapped := p.Mapping().Forward(points[0])
	round := p.Mapping().Inverse(mapped)
	if math.Hypot(round.X-points[0].X, round.Y-points[0].Y) > 1e-8 {
		t.Fatal("mapping")
	}
	a.layout(2, 1)
	idle()
	a.panes[1].SelectItem(*p.Item)
	idle()
	q := a.panes[1]
	if len(q.Marks) != 1 || q.Marks[0].ID != p.Marks[0].ID {
		t.Fatal("second view lost annotation")
	}
	p.MeasurementMenu(0).Items[0].ChildMenu.Items[3].Action()
	if q.Marks[0].Color != (color.NRGBA{64, 255, 64, 255}) {
		t.Fatal("shared slice color stale")
	}
	// Both panes showing this image lose their marks and in-progress points.
	q.Points = []viewport.Point{{X: 1, Y: 0}}
	q.OverlayMarks()
	a.activate(0)
	a.win.Canvas().Focus(p)
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(p.Marks) != 0 || len(q.Marks) != 0 || len(q.Points) != 0 || len(q.Overlay.Objects) != 0 {
		t.Fatal("Delete did not clear the matching views")
	}
	a.navigate(1)
	idle()
	if p.Item.RecordKey() != secondKey || len(p.Marks) != 1 || !reflect.DeepEqual(p.Marks[0].Points, secondPoints) {
		t.Fatal("Delete changed a measurement on a different image")
	}
	a.navigate(-1)
	idle()
	if p.Item.RecordKey() != key || len(p.Marks) != 0 {
		t.Fatal("Delete did not persist when returning to the image")
	}
	a.activate(0)
	for _, pt := range []viewport.Point{{X: 0, Y: 0}, {X: 3, Y: 1}} {
		p.MeasureAt(point(pt))
	}
	p.MeasurementKey(fyne.KeyReturn)
	saved := p.Marks[0]
	origin := browser.OriginID(*p.Item)
	a.closePatient(origin)
	idle()
	a.selectRecord(key)
	idle()
	if len(p.Marks) != 1 || p.Marks[0].ID != saved.ID {
		t.Fatal("close/reopen lost annotations")
	}
	// A replacement at the same path must never inherit old anatomical marks.
	if err := os.WriteFile(first, append(original, 0), 0600); err != nil {
		t.Fatal(err)
	}
	a.Open([]string{first})
	idle()
	if len(p.Marks) != 0 {
		t.Fatal("replaced original inherited annotations")
	}
	after, _ := os.ReadFile(first)
	if !reflect.DeepEqual(after, append(original, 0)) {
		t.Fatal("viewer changed original")
	}
}

// UI-048 / REQ-009,010,017,065,068–069. Hit-test the actual overlay by canvas
// coordinates so stale renderer children cannot pass via direct button calls.
func TestLUTMenuCascade(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	c := a.win.Canvas()
	position := a.fyne.Driver().AbsolutePositionForObject
	tap := func(o fyne.CanvasObject) {
		test.TapCanvas(c, position(o).AddXY(o.Size().Width/2, o.Size().Height/2))
	}
	row := func(panel *menuPanel, key string) *components.PillButton {
		t.Helper()
		for _, button := range panel.buttons {
			if button.HelpKey == key {
				return button
			}
		}
		t.Fatalf("missing menu row %q", key)
		return nil
	}
	lut := a.toolButtons["LUT"]
	pane := a.panes[0]
	open := func() *menuCascade {
		t.Helper()
		raster, version, geometry := pane.Picture.Image, pane.Version, a.medical.Size()
		tap(lut)
		menu := a.helpMenu
		if menu == nil || !menu.Visible() {
			t.Fatal("LUT menu did not open from toolbar")
		}
		parent := menu.panels[0]
		if gap := position(parent.view).Y - position(lut).Y - lut.Size().Height; gap < 0 || gap > 8 {
			t.Fatal("LUT menu is separated from its trigger", gap)
		}
		tap(row(parent, "LUT"))
		if len(menu.panels) != 2 || c.Overlays().Top() != menu.overlay {
			t.Fatal("palettes must open in the same overlay with the parent visible")
		}
		child := boundsOf(a, menu.panels[1].view)
		opener := boundsOf(a, row(parent, "LUT"))
		if child.x < opener.x+opener.w || overlaps(child, opener) {
			t.Fatal("palette submenu should open to the right at 960 × 640", child, opener)
		}
		idle()
		if pane.Picture.Image != raster || pane.Version != version || a.medical.Size() != geometry {
			t.Fatal("opening menus re-rendered or changed viewport geometry")
		}
		return menu
	}

	for _, palette := range []string{"Gray", "Hot Iron", "Fire", "Ice", "Rainbow", "Default"} {
		menu := open()
		child := menu.panels[1]
		area := boundsOf(a, child.scroll)
		if len(child.rows.Objects) != 6 || area.h < child.rows.MinSize().Height {
			t.Fatal("expected six visible palette rows without scrolling")
		}
		for _, button := range child.buttons {
			b := boundsOf(a, button)
			if b.x < area.x-.01 || b.y < area.y-.01 || b.x+b.w > area.x+area.w+.01 ||
				b.y+b.h > area.y+area.h+.01 || button.Icon == nil ||
				!strings.Contains(string(button.Icon.Content()), "linearGradient") ||
				button.Text != i18n.LUTPaletteLabel(button.HelpKey, a.tr) {
				t.Fatal("palette row outside the clickable area, without a swatch or untranslated", b, area)
			}
		}
		tap(row(child, palette))
		idle()
		if a.currentPresentation().Display.Palette != palette || c.Overlays().Top() != nil {
			t.Fatal("canvas click did not apply palette and dismiss cascade", palette, a.currentPresentation().Display.Palette)
		}
	}

	menu := open()
	checked := false
	for _, object := range test.LaidOutObjects(menu.panels[1].rows.Objects[0]) {
		if mark, ok := object.(*canvas.Text); ok && mark.Text == "✓" {
			checked = true
		}
	}
	if !checked || row(menu.panels[1], "Default").Text != "Predeterminado" {
		t.Fatal("the current palette should be checked on reopening")
	}
	pressed := row(menu.panels[1], "Gray")
	c.Focus(pressed)
	pressed.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(menu.panels) != 1 || c.Focused() != row(menu.panels[0], "LUT") {
		t.Fatal("Escape should return focus to the parent row")
	}
	tap(row(menu.panels[0], "VOI LUT Function"))
	if len(menu.panels) != 2 || len(menu.panels[1].rows.Objects) != 3 {
		t.Fatal("another parent row must remain clickable")
	}
	for i, label := range []string{"Lineal", "Lineal exacta", "Sigmoide"} {
		button := menu.panels[1].buttons[i]
		wantIcon := []string{"voi-linear.svg", "voi-linear-exact.svg", "voi-sigmoid.svg"}[i]
		if button.Text != label || button.Icon == nil || button.Icon.Name() != wantIcon {
			t.Fatal("VOI label or icon did not match", button.Text, button.Icon)
		}
	}
	test.TapCanvas(c, fyne.NewPos(12, 490))
	if len(menu.panels) != 1 || !menu.Visible() {
		t.Fatal("clicking outside should return to the parent")
	}
	test.TapCanvas(c, fyne.NewPos(12, 490))
	if menu.Visible() {
		t.Fatal("clicking outside the root should dismiss it")
	}
	tap(lut)
	menu = a.helpMenu
	tap(row(menu.panels[0], "Opciones avanzadas"))
	if len(menu.panels) != 2 {
		t.Fatal("advanced options did not open")
	}
	for i, want := range []string{"lut-reverse.svg", "lut-preview.svg"} {
		icon := menu.panels[1].buttons[i].Icon
		if icon == nil || icon.Name() != want {
			t.Fatal("wrong advanced icon", icon)
		}
	}
	reverse := a.currentPresentation().Display.ReversePalette
	tap(row(menu.panels[1], "Invertir índice LUT"))
	idle()
	if a.currentPresentation().Display.ReversePalette == reverse {
		t.Fatal("the advance menu did not reverse the palette")
	}
	a.showHelpMenu(a.imageControls.LUTMenu(), fyne.NewPos(900, 45))
	menu = a.helpMenu
	tap(row(menu.panels[0], "LUT"))
	parent, child := boundsOf(a, menu.panels[0].view), boundsOf(a, menu.panels[1].view)
	if child.x < 0 || child.x+child.w > parent.x+.01 {
		t.Fatal("cascade should fall back to the left near the right margin", child, parent)
	}
	menu.Hide()
	tap(a.toolButtons["Presentación"])
	idle()
	if a.currentPresentation().Display.Palette != "" || c.Overlays().Top() != nil {
		t.Fatal("direct presentation reset should restore the original display")
	}
}

// A long submenu has its own scroll viewport and can still dispatch its last row.
func TestLUTMenuCascadeScrollsLongLists(t *testing.T) {
	a, _ := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	c := a.win.Canvas()
	position := a.fyne.Driver().AbsolutePositionForObject
	tap := func(o fyne.CanvasObject) {
		test.TapCanvas(c, position(o).AddXY(o.Size().Width/2, o.Size().Height/2))
	}
	chosen := -1
	long := fyne.NewMenu("LUT")
	for i := range 40 {
		long.Items = append(long.Items, fyne.NewMenuItem(fmt.Sprintf("Palette %02d", i+1), func() { chosen = i }))
	}
	a.showHelpMenu(fyne.NewMenu("LUT", components.Submenu(long)), fyne.NewPos(230, 60))
	menu := a.helpMenu
	root := menu.panels[0]
	tap(root.rows.Objects[0])
	if len(menu.panels) != 2 {
		t.Fatal("missing long submenu")
	}
	child := menu.panels[1]
	if child.scroll.Size().Height >= child.rows.MinSize().Height || position(child.view).Y+child.view.Size().Height > position(a.footer).Y+.01 {
		t.Fatal("the child must scroll independently above the footer")
	}
	child.scroll.ScrollToBottom()
	last := child.rows.Objects[len(child.rows.Objects)-1]
	tap(last)
	if chosen != 39 || root.scroll.Offset.Y != 0 || menu.Visible() {
		t.Fatal("could not select the last row after scrolling only the child", chosen)
	}
}

// UI-054, UI-083 / REQ-004,005,006,036. Keep folder navigation and actions aligned.
func TestFolderModalLayoutAndSelection(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(800, 600))
	root := t.TempDir()
	sub := filepath.Join(root, "Carpeta sintética")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	for _, action := range []string{"cancel", "selected", "current"} {
		t.Run(action, func(t *testing.T) {
			var accepted []string
			a.choose("Abrir carpeta", true, func(paths []string) { accepted = paths })
			idle()
			var entry *widget.Entry
			var list *components.ActivationList
			var count *widget.Label
			var close *components.CloseButton
			var subdirs *widget.Check
			for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
				switch w := obj.(type) {
				case *widget.Entry:
					entry = w
				case *components.ActivationList:
					list = w
				case *components.CloseButton:
					close = w
				case *widget.Check:
					subdirs = w
				case *widget.Label:
					if w.Text == "0 seleccionados" {
						count = w
					}
				}
			}
			if entry == nil || list == nil || count == nil || close == nil || subdirs == nil {
				t.Fatal("incomplete folder modal")
			}
			open, cancel := dialogButton(t, a, "Abrir carpeta actual"), dialogButton(t, a, "Cancelar")
			selected := dialogButton(t, a, "Abrir seleccionada")
			position := a.fyne.Driver().AbsolutePositionForObject
			midpoint := func(o fyne.CanvasObject) float32 { return position(o).Y + o.Size().Height/2 }
			for _, o := range []fyne.CanvasObject{count, subdirs, cancel, selected} {
				if math.Abs(float64(midpoint(o)-midpoint(open))) > 4 {
					t.Fatal("folder actions must fit in the same footer row")
				}
			}
			if open.Icon == nil || position(cancel).X >= position(open).X || position(close).Y >= position(entry).Y {
				t.Fatal("missing primary icon or misaligned actions")
			}
			if !selected.Disabled() || position(selected).X+selected.Size().Width > position(open).X {
				t.Fatal("the child action must be separate and disabled until a folder is selected")
			}
			entry.OnSubmitted(root)
			idle()
			list.Select(0)
			if count.Text != "1 seleccionados" {
				t.Fatal("folder selection did not update the count", count.Text)
			}
			if selected.Disabled() {
				t.Fatal("the selected folder action was not enabled")
			}
			if action == "cancel" {
				test.Tap(cancel)
				if len(accepted) != 0 {
					t.Fatal("Cancel opened a folder")
				}
			} else if action == "selected" {
				test.Tap(selected)
				if !reflect.DeepEqual(accepted, []string{sub}) {
					t.Fatal("the selected folder was not opened")
				}
			} else {
				test.Tap(open)
				if !reflect.DeepEqual(accepted, []string{root}) {
					t.Fatal("the highlighted child replaced the current folder")
				}
			}
			if a.win.Canvas().Overlays().Top() != nil {
				t.Fatal("picker did not close")
			}
		})
	}
}

// UI-055, UI-063 and UI-078 / REQ-004,005,006,036. File routes share the
// modal chrome, with ZIP filtering applied only to the archive browser.
func TestFileAndZIPModalLayout(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(674, 462))
	dir := t.TempDir()
	files := []string{filepath.Join(dir, "Corte A"), filepath.Join(dir, "Corte Ñ")}
	for _, path := range files {
		if err := os.WriteFile(path, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, variant := range []struct {
		title string
		files bool
	}{{"Abrir ZIP", false}, {"Abrir ZIP…", false}, {"Abrir archivos", true}, {"Abrir archivo…", true}} {
		t.Run(variant.title, func(t *testing.T) {
			var accepted []string
			a.choose(variant.title, false, func(paths []string) { accepted = paths })
			idle()
			var close *components.CloseButton
			var entry *widget.Entry
			var up *components.PillButton
			var count *widget.Label
			var list *components.ActivationList
			for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
				switch w := obj.(type) {
				case *widget.Entry:
					entry = w
				case *components.ActivationList:
					list = w
				case *components.CloseButton:
					close = w
				case *components.PillButton:
					if w.AccessibilityLabel() == "Subir" {
						up = w
					}
				case *widget.Label:
					if w.Text == "0 seleccionados" {
						count = w
					}
				case *widget.Check:
					if w.Visible() {
						t.Fatal("the folder recursion option must be hidden in file pickers")
					}
				}
			}
			if close == nil || entry == nil || up == nil || up.Icon == nil || count == nil || list == nil || !list.HideSeparators {
				t.Fatal("missing shared file picker controls")
			}
			open, cancel := dialogButton(t, a, "Abrir"), dialogButton(t, a, "Cancelar")
			position := a.fyne.Driver().AbsolutePositionForObject
			midY := func(o fyne.CanvasObject) float32 { return position(o).Y + o.Size().Height/2 }
			if open.Icon == nil || position(cancel).X >= position(open).X ||
				math.Abs(float64(position(count).X-position(up).X)) > 20 ||
				math.Abs(float64(midY(count)-midY(open))) > 4 || math.Abs(float64(midY(cancel)-midY(open))) > 4 ||
				math.Abs(float64(midY(up)-midY(entry))) > 4 || position(close).Y >= position(entry).Y {
				t.Fatal("file actions should use the shared navigation and footer rows")
			}
			test.Tap(open)
			if count.Text != "Seleccione al menos un archivo" {
				t.Fatal("missing empty selection validation", count.Text)
			}
			if len(accepted) != 0 {
				t.Fatal("empty selection opened files")
			}
			if variant.files {
				entry.OnSubmitted(dir)
				idle()
				list.Select(1)
				list.Select(0)
				if count.Text != "2 seleccionados" {
					t.Fatal("multiple selection did not update the count", count.Text)
				}
				test.Tap(open)
				if !reflect.DeepEqual(accepted, files) {
					t.Fatal("the selected files were not returned in order", accepted)
				}
			} else {
				root := t.TempDir()
				subdir := filepath.Join(root, "Carpeta.zip")
				if err := os.Mkdir(subdir, 0700); err != nil {
					t.Fatal(err)
				}
				archives := []string{filepath.Join(root, "Estudio.ZIP"), filepath.Join(root, "Otro.zip")}
				var contents bytes.Buffer
				w := zip.NewWriter(&contents)
				if _, err := w.Create("Corte.dcm"); err != nil {
					t.Fatal(err)
				}
				if err := w.Close(); err != nil {
					t.Fatal(err)
				}
				for _, file := range []struct {
					name string
					data []byte
				}{
					{"Estudio.ZIP", contents.Bytes()}, {"Otro.zip", contents.Bytes()},
					{"IM01", nil}, {"Muestra.zip.txt", contents.Bytes()},
					{"Estudio-renombrado.zip", []byte("DICOM renombrado")},
					{"Danado.zip", []byte("PK\x03\x04")},
				} {
					if err := os.WriteFile(filepath.Join(root, file.name), file.data, 0600); err != nil {
						t.Fatal(err)
					}
				}
				entry.OnSubmitted(root)
				idle()
				if list.Length() != 3 {
					t.Fatalf("expected one directory and two ZIPs, got %d entries", list.Length())
				}
				list.Select(0)
				list.OnOpen()
				idle()
				if entry.Text != subdir || list.Length() != 0 {
					t.Fatal("the ZIP picker must allow folder navigation", entry.Text)
				}
				entry.OnSubmitted(root)
				idle()
				list.Select(1)
				if err := os.WriteFile(archives[0], []byte("contenido reemplazado"), 0600); err != nil {
					t.Fatal(err)
				}
				test.Tap(open)
				idle()
				if len(accepted) != 0 || list.Length() != 2 {
					t.Fatal("the picker must reject and hide a selected ZIP that became invalid", accepted)
				}
				if err := os.WriteFile(archives[0], contents.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
				entry.OnSubmitted(root)
				idle()
				list.Select(2)
				list.Select(1)
				test.Tap(open)
				idle()
				if !reflect.DeepEqual(accepted, archives) {
					t.Fatal("the selected ZIPs were not returned in order", accepted)
				}
			}
			if a.win.Canvas().Overlays().Top() != nil {
				t.Fatal("the file picker remained open")
			}
		})
	}
}
