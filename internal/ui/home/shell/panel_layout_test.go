package shell

import (
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/shared/components"
)

type panelBounds struct{ x, y, w, h float32 }

func boundsOf(a *Desktop, o fyne.CanvasObject) panelBounds {
	p := a.fyne.Driver().AbsolutePositionForObject(o)
	s := o.Size()
	return panelBounds{p.X, p.Y, s.Width, s.Height}
}
func overlaps(a, b panelBounds) bool {
	return a.x < b.x+b.w-.5 && b.x < a.x+a.w-.5 && a.y < b.y+b.h-.5 && b.y < a.y+a.h-.5
}

// REQ-011 / UI-036–037. The layout picker previews five shapes and opens three independent 2D views.
func TestStackedRightLayout(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	a.win.Resize(fyne.NewSize(960, 640))
	idle := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
	dir := t.TempDir()
	writeMPRStack(t, dir)
	a.Open([]string{dir})
	idle()
	if len(a.catalog) != 4 {
		t.Fatal("test series did not load")
	}
	a.layout(2, 2)
	var keys [4]string
	for i, item := range a.catalog {
		keys[i] = item.RecordKey()
		a.activate(i)
		a.loadRecord(keys[i], false)
	}
	idle()

	a.toolButtons["Paneles"].OnTapped()
	var stackedButton *components.PillButton
	diagrams := make(map[string]bool)
	for _, object := range test.LaidOutObjects(a.helpMenu.panels[0].rows) {
		button, ok := object.(*components.PillButton)
		if !ok {
			continue
		}
		switch button.Text {
		case "3 paneles (1 + 2)":
			stackedButton = button
			fallthrough
		case "1 × 1", "2 × 1", "1 × 2", "2 × 2":
			if button.Icon == nil || diagrams[string(button.Icon.Content())] {
				t.Fatal("layout diagram missing or repeated", button.Text)
			}
			diagrams[string(button.Icon.Content())] = true
		default:
			t.Fatal("unexpected option in the 2D layout popup", button.Text)
		}
	}
	if len(diagrams) != 5 || stackedButton == nil {
		t.Fatal("missing layout options or diagrams")
	}
	test.Tap(stackedButton)
	if a.active != 0 {
		t.Fatal("the hidden fourth panel is still active")
	}
	checkLayout := func() {
		t.Helper()
		left, upper, lower := boundsOf(a, a.panes[0].Panel), boundsOf(a, a.panes[1].Panel), boundsOf(a, a.panes[2].Panel)
		if left.w <= 0 || left.h <= 0 || left.x+left.w > upper.x+.5 ||
			upper.x != lower.x || upper.y+upper.h > lower.y+.5 ||
			upper.y != left.y || lower.y+lower.h != left.y+left.h || upper.h != lower.h {
			t.Fatalf("invalid left / stacked-right position: %v, %v, %v", left, upper, lower)
		}
		for i := range 3 {
			p := a.panes[i]
			if !p.Visible() || p.Item == nil || p.Item.RecordKey() != keys[i] {
				t.Fatalf("panel %d lost its original", i)
			}
		}
		if a.panes[3].Visible() {
			t.Fatal("fourth panel is visible")
		}
	}
	checkLayout()
	a.panes[2].DoubleTapped(&fyne.PointEvent{})
	if !a.expanded || !a.panes[2].Visible() || a.panes[0].Visible() || a.panes[1].Visible() {
		t.Fatal("double click did not expand the lower-right panel")
	}
	a.panes[2].DoubleTapped(&fyne.PointEvent{})
	a.win.Resize(fyne.NewSize(1200, 760))
	checkLayout()
	a.layout(2, 2)
	if !a.panes[3].Visible() || a.panes[3].Item.RecordKey() != keys[3] {
		t.Fatal("fourth panel lost its original when returning to the grid")
	}
}

// REQ071: tutorial is a bottom layout region, never a floating overlay.
func TestBottomTutorialPanelSeparation(t *testing.T) {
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
	writeMPRStack(t, dir)
	a.mprCacheRoot = t.TempDir()
	a.Open([]string{dir})
	idle()
	original := a.panes[0].Img
	for _, size := range []fyne.Size{fyne.NewSize(960, 640), fyne.NewSize(1200, 760), fyne.NewSize(1440, 900)} {
		a.win.Resize(size)
		for _, lang := range []i18n.Language{i18n.ES, i18n.EN} {
			a.locale.SetLanguage(lang)
			idle()
			a.layout(2, 2)
			idle()
			a.openTutorial(1)
			idle()
			if a.win.Canvas().Overlays().Top() != nil {
				t.Fatal("tutorial still uses overlay")
			}
			dock, footer := boundsOf(a, a.tutorial.panel), boundsOf(a, a.footer)
			if dock.y < boundsOf(a, a.area).y+a.area.Size().Height-.5 || dock.y+dock.h > footer.y+.5 {
				t.Fatal("tutorial is not between viewer and footer", size, lang, dock, footer)
			}
			objects := []fyne.CanvasObject{a.sidebar, a.area, a.filmstrip.View, a.patientBar, a.footer}
			for _, object := range objects {
				if overlaps(dock, boundsOf(a, object)) {
					t.Fatal("tutorial overlaps panel", size, lang, object)
				}
			}
			for i := 0; i < 4; i++ {
				for j := i + 1; j < 4; j++ {
					if overlaps(boundsOf(a, a.panes[i]), boundsOf(a, a.panes[j])) {
						t.Fatal("comparison panes overlap", size, i, j)
					}
				}
			}
			for _, button := range []fyne.CanvasObject{a.tutorial.skip, a.tutorial.previous, a.tutorial.next} {
				b := boundsOf(a, button)
				if b.y < dock.y || b.y+b.h > dock.y+dock.h+.5 {
					t.Fatal("tutorial action clipped", b, dock)
				}
			}
			a.showHelpMenu(a.measurements(), fyne.NewPos(size.Width-30, size.Height-5))
			menu := boundsOf(a, a.helpMenu.panels[0].view)
			if menu.y < 0 || menu.y+menu.h > dock.y {
				t.Fatal("menu is above the canvas or overlaps the tutorial", size, menu, dock)
			}
			a.helpMenu.Hide()
			tutorial := a.tutorial
			a.tutorial.next.OnTapped()
			a.locale.SetLanguage(i18n.ES)
			idle()
			if a.tutorial != tutorial || tutorial.step != 1 || a.panes[0].Img != original {
				t.Fatal("step/language rebuilt view")
			}
			a.tutorial.skip.OnTapped()
			idle()
			if a.tutorial != nil || a.tutorialHost.Visible() {
				t.Fatal("skip did not release bottom region")
			}
		}
	}
	a.layout(1, 1)
	a.openMPR()
	idle()
	m := a.activeMPR
	if m == nil || !m.Ready {
		t.Fatal("MPR not ready")
	}
	volume := m.Volume
	for _, size := range []fyne.Size{fyne.NewSize(960, 640), fyne.NewSize(1200, 760), fyne.NewSize(1440, 900)} {
		a.win.Resize(size)
		a.openTutorial(0)
		idle()
		dock := boundsOf(a, a.tutorial.panel)
		for _, p := range m.Panes {
			if overlaps(dock, boundsOf(a, p)) {
				t.Fatal("tutorial overlaps MPR")
			}
		}
		for i := 0; i < 3; i++ {
			for j := i + 1; j < 3; j++ {
				if overlaps(boundsOf(a, m.Panes[i]), boundsOf(a, m.Panes[j])) {
					t.Fatal("MPR panels overlap")
				}
			}
		}
		if a.patientTabs.MinSize().Height < a.patientTabs.row.MinSize().Height {
			t.Fatal("MPR accessories clipped by tab height")
		}

		a.tutorial.skip.OnTapped()
		idle()
	}
	a.openTutorial(0)
	idle()
	a.tutorial.skip.OnTapped()
	idle()
	if m.Volume != volume || !m.Ready {
		t.Fatal("closing tutorial rebuilt MPR")
	}
}
