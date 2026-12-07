package shell

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
)

// UI-057 / REQ-005,010,053,063. Exercise capture and read the saved preferences back.
func TestImageShortcutModal(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	exe := filepath.Join(t.TempDir(), "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait(); fyne.SetCurrentApp(native); app.Quit() }()
	a.win.Show()
	a.win.Resize(fyne.NewSize(674, 462))
	var keys []*shortcutKeycap
	var direction *widget.Check
	var close *components.CloseButton
	show := func() {
		t.Helper()
		keys, direction, close = nil, nil, nil
		a.displayPreferencesDialog()
		for _, obj := range test.LaidOutObjects(a.win.Canvas().Overlays().Top()) {
			switch w := obj.(type) {
			case *shortcutKeycap:
				keys = append(keys, w)
			case *widget.Check:
				direction = w
			case *components.CloseButton:
				close = w
			}
		}
		if len(keys) != 4 || direction == nil || close == nil {
			t.Fatal("missing shortcut modal controls")
		}
		for i := 1; i < len(keys); i++ {
			b, previous := boundsOf(a, keys[i]), boundsOf(a, keys[i-1])
			if b.x != previous.x || b.w != 96 || b.y-previous.y-previous.h != 11 {
				t.Fatal("keycaps are not aligned with 11 points of spacing", b, previous)
			}
		}
	}
	key := func(cap *shortcutKeycap, name fyne.KeyName) { cap.TypedKey(&fyne.KeyEvent{Name: name}) }
	enter := func(cap *shortcutKeycap, name fyne.KeyName) {
		test.Tap(cap)
		if !cap.capturing || a.win.Canvas().Focused() != cap {
			t.Fatal("keycap did not enter capture")
		}
		key(cap, name)
	}
	show()
	defaults := config.DefaultDisplay()
	reset := dialogButton(t, a, "Restablecer")
	if !reset.Disabled() {
		t.Fatal("reset should be inactive at defaults")
	}
	enter(keys[0], fyne.KeyR)
	key(keys[0], fyne.KeyF)
	if keys[0].key != "I" || !keys[0].capturing {
		t.Fatal("a duplicate or reserved key was accepted")
	}
	key(keys[0], fyne.KeyEscape)
	if keys[0].capturing || keys[0].key != "I" {
		t.Fatal("Escape should cancel capture")
	}
	for i, name := range []fyne.KeyName{"b", fyne.KeyC, fyne.KeyD, fyne.KeyE} {
		enter(keys[i], name)
		if keys[i].capturing {
			t.Fatal("valid key should finish capture")
		}
	}
	direction.SetChecked(true)
	if reset.Disabled() || !reflect.DeepEqual(prefs.Display, defaults) {
		t.Fatal("draft changes reached stored settings")
	}
	test.Tap(reset)
	for i, want := range []string{"I", "R", "W", "A"} {
		if keys[i].key != want {
			t.Fatal("reset did not restore", want)
		}
	}
	if direction.Checked || !reset.Disabled() {
		t.Fatal("reset did not restore the gesture")
	}
	enter(keys[0], fyne.KeyB)
	test.Tap(close)
	if prefs.Display.Shortcuts["Invert"] != "I" {
		t.Fatal("header close saved the draft")
	}
	show()
	enter(keys[0], fyne.KeyDelete)
	direction.SetChecked(true)
	test.Tap(dialogButton(t, a, "Cancelar"))
	if !reflect.DeepEqual(prefs.Display, defaults) {
		t.Fatal("cancel saved the draft")
	}
	show()
	enter(keys[0], fyne.KeyB)
	enter(keys[1], fyne.KeyDelete)
	direction.SetChecked(true)
	test.Tap(dialogButton(t, a, "Guardar"))
	app.driver.waitIdle(t, a.scanner)
	reopened, err := config.Open(exe)
	if err != nil || reopened.Display.Shortcuts["Invert"] != "B" ||
		reopened.Display.Shortcuts["Restore"] != "" || reopened.Display.LevelDirection != -1 {
		t.Fatalf("persisted shortcuts or gesture are incorrect: %v (%v)", reopened.Display, err)
	}
}
