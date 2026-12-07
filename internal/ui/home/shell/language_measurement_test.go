package shell

import (
	"image/color"
	"reflect"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/viewer2d/marks"
	"dicomviewer/internal/ui/shared/components"
)

// REQ063–067: language affects presentation only; session and anatomical anchors survive.
func TestLiveLanguageMeasurementsAndSession(t *testing.T) {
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
	file := clinicalFixture(t, t.TempDir(), 1, "SYNTHETIC PATIENT")
	a.Open([]string{file})
	idle()
	p := a.panes[0]
	key := p.Item.RecordKey()
	pixels := p.Img
	scanID := a.scanID
	a.measure = "Distancia"
	a.setTool("Mediciones")
	pos := func(pt viewport.Point) fyne.Position {
		v := p.Mapping().Forward(pt)
		return fyne.NewPos(float32(v.X), float32(v.Y))
	}
	p.MeasureAt(pos(viewport.Point{X: 1, Y: 1}))
	p.MeasureAt(pos(viewport.Point{X: 3, Y: 0}))
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if len(p.Marks) != 1 || !p.Marks[0].Confirmed {
		t.Fatal("Enter did not confirm")
	}
	points := append([]viewport.Point(nil), p.Marks[0].Points...)
	p.Marks = append(p.Marks, measurement.Mark{Kind: "Distancia", Points: []viewport.Point{{X: 0, Y: 0}, {X: 2, Y: 1}}, Confirmed: true})
	menu := p.MeasurementMenu(0)
	menu.Items[0].ChildMenu.Items[2].Action()
	if p.Marks[0].Color != marks.AnnotationColors[2].Ink || p.Marks[1].Color == (color.NRGBA{255, 64, 64, 255}) {
		t.Fatal("individual color")
	}
	p.View.Zoom = 2
	p.View.PanX = 21
	p.View.PanY = -9
	p.Resize(fyne.NewSize(700, 500))
	p.Draw()
	idle()
	if !reflect.DeepEqual(points, p.Marks[0].Points) {
		t.Fatal("anchor changed")
	}
	test.Tap(a.welcome.Languages[1])
	idle()
	if a.locale.Language() != i18n.EN || a.menu().Items[0].Label != "File" || a.toolButtons["Mover"].AccessibilityLabel() != "Pan" || a.browser.Search.PlaceHolder != "Search patient, date or study" || p.Img != pixels || len(p.Marks) != 2 || !reflect.DeepEqual(points, p.Marks[0].Points) {
		t.Fatal("hot language lost state")
	}
	if app.Preferences().String(languagePreference) != "EN" {
		t.Fatal("language not persisted")
	}
	if a.toolButtons["Paneles"].AccessibilityLabel() != "Layout" {
		t.Fatal("panel selector did not switch to English")
	}
	if a.filmstrip.Up.AccessibilityLabel() != "Up" || a.filmstrip.Down.AccessibilityLabel() != "Down" ||
		a.filmstrip.Up.Text != "" || a.filmstrip.Down.Text != "" {
		t.Fatal("filmstrip arrow accessibility did not switch to English")
	}
	if a.imageControls.PresetOptions()[0].Label != "DICOM · Window 1" {
		t.Fatal("preset translation", a.imageControls.PresetOptions())
	}
	a.openTutorial(1)
	a.tutorial.next.OnTapped()
	test.Tap(a.welcome.Languages[0])
	idle()
	if a.tutorial.step != 1 || a.tutorial.skip.Text != "Omitir" {
		t.Fatal("tutorial hot switch")
	}
	if a.toolButtons["Paneles"].AccessibilityLabel() != "Paneles" {
		t.Fatal("panel selector did not switch back to Spanish")
	}
	a.tutorial.skip.OnTapped()
	if a.tutorial != nil || !app.Preferences().Bool("viewer.tutorial.1.dismissed") {
		t.Fatal("skip")
	}
	a.win.Canvas().Focus(a.search)
	p.SelectedMark = 0
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(p.Marks) != 2 {
		t.Fatal("Delete intercepted typing")
	}
	a.win.Canvas().Focus(p)
	p.Points = []viewport.Point{{X: 1, Y: 1}, {X: 2, Y: 2}}
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if len(p.Points) != 1 || p.Points[0].X != 2 {
		t.Fatal("Escape did not remove first point")
	}
	p.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDelete})
	if len(p.Points) != 0 || len(p.Marks) != 0 || len(p.Overlay.Objects) != 0 {
		t.Fatal("Delete did not clear every measurement and the draft from the image")
	}
	catalogCount := len(a.catalog)
	origin := browser.OriginID(*p.Item)
	a.closePatient(origin)
	idle()
	if len(a.catalog) != catalogCount || len(a.patientTabs.Items) != 0 || p.Item != nil || a.home.Visible() || len(a.browser.Visible) == 0 {
		t.Fatal("closing last tab removed session/explorer")
	}
	// Indexer is not used to reopen; cached image and metadata remain available.
	a.selectRecord(key)
	idle()
	if p.Img != pixels || a.scanID != scanID || len(a.patientTabs.Items) != 1 {
		t.Fatal("reopen reloaded/indexed")
	}
	test.Tap(a.welcome.Languages[1])
	idle()
	other := NewLauncher(app, prefs)
	if other.locale.Language() != i18n.EN {
		t.Fatal("new window did not restore language")
	}
	other.Close()
	other.Wait()
}
func TestHelpDelayUIAndKeyboardFocus(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	a.Open([]string{clinicalFixture(t, t.TempDir(), 1, "SINTETICO")})
	app.driver.waitIdle(t, a.scanner)
	app.driver.waitIdle(t, a.worker)
	a.ConfigureHelpDelay(15 * time.Millisecond)
	wantHelp := func(key string) {
		t.Helper()
		deadline := time.After(time.Second)
		for a.helpKey != key {
			select {
			case f := <-app.driver.events:
				f()
			case <-deadline:
				t.Fatalf("current help key is %q, want %q", a.helpKey, key)
			}
		}
	}
	mouse := &desktop.MouseEvent{}
	a.toolButtons["Abrir"].MouseIn(mouse)
	a.toolButtons["Abrir"].MouseOut()
	a.toolButtons["Invertir"].MouseIn(mouse)
	if a.helpView.card.Visible() {
		t.Fatal("hover bypassed its delay")
	}
	focused := a.win.Canvas().Focused()
	wantHelp("Invertir")
	anchor := a.helpBounds(a.toolButtons["Invertir"])
	at, size := a.helpView.card.Position(), a.helpView.card.Size()
	room := a.helpView.Size()
	if !a.helpView.card.Visible() || at.Y != anchor.pos.Y+anchor.size.Height+helpGap ||
		at.X < 0 || at.Y < 0 || at.X+size.Width > room.Width || at.Y+size.Height > room.Height {
		t.Fatal("tooltip is not below its control and inside the canvas")
	}
	if a.win.Canvas().Overlays().Top() != nil || a.win.Canvas().Focused() != focused {
		t.Fatal("help steals overlay/keyboard")
	}
	for _, object := range test.LaidOutObjects(a.helpView) {
		switch object.(type) {
		case fyne.Focusable, fyne.Tappable, desktop.Hoverable:
			t.Fatal("tooltip contains an interactive object")
		}
	}
	a.toolButtons["Invertir"].MouseOut()
	wantHelp("")
	if a.helpView.card.Visible() {
		t.Fatal("tooltip remained visible after leaving the control")
	}
	a.win.Canvas().Focus(a.toolButtons["Invertir"])
	wantHelp("Invertir")
	var studySelector *components.PillButton
	var zoom *descriptiveSlider
	for _, o := range test.LaidOutObjects(a.win.Content()) {
		switch w := o.(type) {
		case *components.PillButton:
			if w.HelpKey == studyMenuKey {
				studySelector = w
			}
		case *descriptiveSlider:
			zoom = w
		}
	}
	if studySelector == nil || zoom == nil {
		t.Fatal("missing concrete help controls")
	}
	studySelector.MouseIn(mouse)
	wantHelp(studyMenuKey)
	a.win.Canvas().Focus(zoom)
	wantHelp("Zoom")
	a.win.Canvas().Focus(a.toolButtons["Invertir"])
	wantHelp("Invertir")
	if a.helpView.text != "Invertir" || !a.helpView.card.Visible() {
		t.Fatal("Spanish tooltip missing")
	}
	a.locale.SetLanguage(i18n.EN)
	app.driver.waitIdle(t, a.worker)
	if !a.helpView.card.Visible() || a.helpView.text != "Invert" {
		t.Fatal(a.helpView.text)
	}
	// Help menus expose every actionable submenu through focusable text rows.
	a.showHelpMenu(a.measurements(), fyne.NewPos(20, 80))
	menuOverlay := a.win.Canvas().Overlays().Top()
	rows := 0
	var distance, rectangle *components.PillButton
	for _, o := range test.LaidOutObjects(a.helpMenu.panels[0].rows) {
		if b, ok := o.(*components.PillButton); ok {
			rows++
			if b.Icon != nil {
				t.Fatal("unexpected menu icon")
			}
			if b.HelpKey == "Distancia" {
				distance = b
			}
			if b.HelpKey == measurement.Rectangle {
				rectangle = b
			}
		}
	}
	if rows != 6 || distance == nil || rectangle == nil || rectangle.Text != "Rectangle area" {
		t.Fatal(rows)
	}
	distance.MouseIn(mouse)
	wantHelp("Distancia")
	if !a.helpView.card.Visible() || a.win.Canvas().Overlays().Top() != menuOverlay {
		t.Fatal("row tooltip is missing or added an overlay over the menu")
	}
	distance.MouseOut()
	wantHelp("")
	a.win.Canvas().Focus(distance)
	wantHelp("Distancia")
	a.renderHelp("Sin descripción")
	if a.helpView.text != "Select an option to apply it to the active view." {
		t.Fatal("missing localized fallback for unknown rows")
	}
	test.Tap(distance)
	wantHelp("Distancia")
	if a.helpMenu.Visible() || a.measure != "Distancia" {
		t.Fatal("row help displaced the measurement action")
	}
	a.openTutorial(0)
	for i := 0; i < 4; i++ {
		if a.tutorial.skip.Text != "Skip" {
			t.Fatal("skip not visible")
		}
		a.tutorial.next.OnTapped()
	}
	if a.tutorial != nil {
		t.Fatal("tutorial not finished")
	}
}
