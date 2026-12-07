package shell

import (
	"reflect"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/shared/components"
)

// UI-058 / REQ-048,065,069. Opening a toolbar dropdown discards active and
// queued help; ordinary hover still works after closing it.
func TestToolbarDropdownHelpAndPresets(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	position := a.fyne.Driver().AbsolutePositionForObject
	preset := a.toolButtons["Ventana y nivel"]
	hover := a.toolButtons["Pantalla completa"]
	mouse := &desktop.MouseEvent{}
	checkNoHelp := func(open func()) {
		t.Helper()
		a.pendingHelpAnchor = a.helpBounds(hover)
		a.renderHelp("Pantalla completa")
		if !a.helpView.card.Visible() {
			t.Fatal("expected visible help before opening")
		}
		hover.MouseIn(mouse)
		open()
		if a.helpMenu == nil || !a.helpMenu.Visible() || !a.helpMenu.toolbar || a.helpView.card.Visible() {
			t.Fatal("toolbar popup should hide active help immediately")
		}
		hover.MouseIn(mouse)
		a.win.Canvas().Focus(a.helpMenu.panels[0].buttons[0])
		a.refreshHelp()
		if a.helpView.card.Visible() {
			t.Fatal("toolbar and row help must remain hidden behind an open menu")
		}
	}
	for _, name := range []string{"LUT", "Mediciones", "Paneles"} {
		checkNoHelp(func() { test.Tap(a.toolButtons[name]) })
		menu := a.helpMenu.panels[0]
		if name == "Mediciones" && len(menu.rows.Objects) != 7 {
			t.Fatal("expected the divider before Borrar marcas")
		}
		a.helpMenu.Hide()
	}
	checkNoHelp(func() { test.Tap(preset) })
	menu := a.helpMenu.panels[0]
	sidebarEnd := position(a.sidebar).X + a.sidebar.Size().Width
	if p := position(menu.view); p.X < sidebarEnd || p.Y != position(preset).Y+preset.Size().Height ||
		p.X+menu.view.Size().Width > a.win.Canvas().Size().Width {
		t.Fatal("presets must open below the toolbar and clear the series explorer", p, sidebarEnd)
	}
	var ct []string
	wantIcons := []string{"ct-brain.svg", "ct-abdomen.svg", "ct-mediastinum.svg", "ct-bone.svg", "ct-lungs.svg", "ct-mip.svg"}
	var chosen *components.PillButton
	for _, button := range menu.buttons {
		if len(button.Text) > 2 && button.Text[:2] == "CT" {
			if i := len(ct); i >= len(wantIcons) || button.Icon == nil || button.Icon.Name() != wantIcons[i] {
				t.Fatal("wrong CT preset icon", button.Text, button.Icon)
			}
			ct = append(ct, button.Text)
		}
		if button.Text == "CT · Hueso" {
			chosen = button
		}
	}
	want := []string{"CT · Cerebro", "CT · Abdomen", "CT · Mediastino", "CT · Hueso", "CT · Pulmón", "CT · MIP"}
	if !reflect.DeepEqual(ct, want) || len(menu.rows.Objects) != len(menu.buttons)+2 || chosen == nil {
		t.Fatal("missing grouped CT presets", ct)
	}
	test.Tap(chosen)
	idle()
	if a.imageControls.SelectedPreset() != "CT · Hueso" || a.currentPresentation().Display.Preset == "" || a.helpMenu.Visible() || a.helpView.card.Visible() {
		t.Fatal("choosing a preset must preserve the selection and keep old help cleared")
	}
	a.pendingHelpAnchor = a.helpBounds(hover)
	a.renderHelp("Pantalla completa")
	if !a.helpView.card.Visible() {
		t.Fatal("help did not recover after closing the menu")
	}
	a.locale.SetLanguage(i18n.EN)
	idle()
	test.Tap(preset)
	for _, button := range a.helpMenu.panels[0].buttons {
		if button.Text == "CT · Bone" && button.Icon != nil && button.Icon.Name() == "ct-bone.svg" {
			a.helpMenu.Hide()
			return
		}
	}
	t.Fatal("the preset icon must survive localization")
}

func tapPreset(t *testing.T, a *Desktop, label string) {
	t.Helper()
	test.Tap(a.toolButtons["Ventana y nivel"])
	if a.helpMenu == nil || !a.helpMenu.Visible() {
		t.Fatal("missing preset menu")
	}
	for _, button := range a.helpMenu.panels[0].buttons {
		if button.Text == label {
			test.Tap(button)
			return
		}
	}
	t.Fatalf("missing selectable preset %q", label)
}

// UI-065 / REQ-005,009,010,068. The painted indicator is part of the same
// click target and follows the lifetime of the whole menu cascade.
func TestToolbarDropdownCaret(t *testing.T) {
	a, _ := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	c := a.win.Canvas()
	position := a.fyne.Driver().AbsolutePositionForObject
	down, up := theme.MenuDropDownIcon().Name(), theme.MenuDropUpIcon().Name()
	find := func(button *components.PillButton) *widget.Icon {
		t.Helper()
		for i := 0; i < len(a.toolbar.Objects); i += 2 {
			group := a.toolbar.Objects[i].(*fyne.Container)
			for _, view := range group.Objects {
				owns := false
				var indicator *widget.Icon
				for _, obj := range test.LaidOutObjects(view) {
					if obj == button {
						owns = true
					}
					if icon, ok := obj.(*widget.Icon); ok {
						indicator = icon
					}
				}
				if owns && indicator != nil {
					return indicator
				}
			}
		}
		t.Fatalf("missing arrow on %s", button.HelpKey)
		return nil
	}
	for _, name := range []string{"Ventana y nivel", "LUT", "Mediciones", "Paneles"} {
		caret := find(a.toolButtons[name])
		if caret.Resource.Name() != down {
			t.Fatalf("%s should initially point down", name)
		}
		test.TapCanvas(c, position(caret).AddXY(caret.Size().Width/2, caret.Size().Height/2))
		menu := a.helpMenu
		if menu == nil || !menu.Visible() || caret.Resource.Name() != up {
			t.Fatalf("%s did not open from the arrow", name)
		}
		if name == "LUT" {
			test.Tap(menu.panels[0].buttons[0])
			c.OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyEscape})
			if !menu.Visible() || len(menu.panels) != 1 || caret.Resource.Name() != up {
				t.Fatal("leaving a submenu must leave the toolbar arrow pointing up")
			}
		}
		if name == "Mediciones" {
			test.Tap(menu.panels[0].buttons[0])
		} else {
			test.TapCanvas(c, fyne.NewPos(4, 420))
		}
		if menu.Visible() || caret.Resource.Name() != down {
			t.Fatalf("%s did not return to the closed state", name)
		}
	}
}
