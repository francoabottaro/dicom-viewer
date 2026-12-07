package shell

import (
	"math"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
)

// REQ-041. Launching must build only welcome controls until an explicit choice.
func TestStandaloneLauncher(t *testing.T) {
	for _, recent := range []bool{false, true} {
		name := "open-file"
		if recent {
			name = "open-recent"
		}
		t.Run(name, func(t *testing.T) {
			native := test.NewApp()
			app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
			fyne.SetCurrentApp(app)
			defer fyne.SetCurrentApp(native)
			defer app.Quit()
			prefs, _ := config.Open("")
			windowsBefore := len(app.Driver().AllWindows())
			a := NewLauncher(app, prefs)
			defer func() { a.Close(); a.Wait() }()
			a.win.Show()
			a.Start(nil)
			idle := func() { app.driver.waitIdle(t, a.scanner); app.driver.waitIdle(t, a.worker) }
			idle()
			window, launcher := a.win, a.home
			if a.viewerReady || a.area != nil || a.images != nil || a.panes[0] != nil || a.libraryID != 0 ||
				len(app.Driver().AllWindows()) != windowsBefore+1 || a.win.MainMenu() != nil || a.win.Canvas().Overlays().Top() != nil || !a.home.Visible() {
				t.Fatal("desktop was created behind the launcher")
			}
			for _, obj := range test.LaidOutObjects(a.home) {
				if button, ok := obj.(*widget.Button); ok && button.Text == "Continuar al visor" {
					t.Fatal("removed continuation button is still present")
				}
			}
			emptyPos := app.Driver().AbsolutePositionForObject(a.welcome.Empty)
			listPos := app.Driver().AbsolutePositionForObject(a.welcome.List)
			emptyCenter := emptyPos.Add(fyne.NewPos(a.welcome.Empty.Size().Width/2, a.welcome.Empty.Size().Height/2))
			listCenter := listPos.Add(fyne.NewPos(a.welcome.List.Size().Width/2, a.welcome.List.Size().Height/2))
			if math.Abs(float64(emptyCenter.X-listCenter.X)) > 1 || math.Abs(float64(emptyCenter.Y-listCenter.Y)) > 1 {
				t.Fatal("empty recent message is not centered in the recent area", emptyCenter, listCenter)
			}
			raw, err := os.ReadFile("../../../../testdata/dicom/NATIVE8")
			if err != nil {
				t.Fatal(err)
			}
			file := filepath.Join(t.TempDir(), "imagen.dcm")
			if err := os.WriteFile(file, raw, 0600); err != nil {
				t.Fatal(err)
			}
			if recent {
				prefs.Remember(file, "dicom", true)
				a.welcome.Refresh()
				a.welcome.List.Select(0)
				a.welcome.List.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
			} else {
				a.Open([]string{file})
			}
			idle()
			if !a.viewerReady || a.win != window || a.panes[0] == nil || a.home.Visible() || a.libraryID != 1 ||
				len(a.toolbar.Objects) != 7 || len(app.Driver().AllWindows()) != windowsBefore+1 { // REQ-060.
				t.Fatalf("transition state: ready=%v sameWindow=%v pane=%v welcome=%v library=%d tools=%d windows=%d", a.viewerReady, a.win == window, a.panes[0] != nil, a.home.Visible(), a.libraryID, len(a.toolbar.Objects), len(app.Driver().AllWindows()))
			}
			if a.panes[0].Img == nil {
				t.Fatal("selected file did not reach the viewer")
			}
			a.welcome.Search.SetText("imagen")
			a.showHome()
			panel, ok := a.home.(*StartPanel)
			if !ok || panel.Content != launcher || !panel.IsFront() || a.welcome.Search.Text != "imagen" {
				t.Fatal("Home did not present the existing Welcome view and search")
			}
			modal := widget.NewModalPopUp(widget.NewLabel("test dialog"), a.win.Canvas())
			modal.Show()
			if panel.IsFront() {
				t.Fatal("Home remained eligible for focus behind a dialog")
			}
			modal.Hide()
		})
	}
}

// REQ-041. Editing a favorite and closing welcome must preserve it without
// constructing the image cache or overwriting the desktop's remembered size.
func TestLauncherCloseSavesRecents(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	a := NewLauncher(app, prefs)
	prefs.Remember(filepath.Join(root, "imagen.dcm"), "dicom", true)
	prefs.Recents[0].Alias = "Control"
	prefs.Recents[0].Favorite = true
	a.welcome.ChangedRecents()
	a.Close()
	a.Wait()
	loaded, err := config.Open(exe)
	if err != nil || len(loaded.Recents) != 1 || loaded.Recents[0].Alias != "Control" ||
		!loaded.Recents[0].Favorite || loaded.Width != config.Default().Width || a.viewerReady || a.images != nil {
		t.Fatal("closing welcome lost settings or initialized the viewer", err)
	}
}

// REQ-072: all recent rows share the bounded list and the filters live in Welcome.
func TestWelcomeScrollAndActionLayout(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	for range 28 {
		prefs.Remember(filepath.Join(t.TempDir(), "missing.dcm"), "dicom", true)
	}
	prefs.Recents[0].Favorite = true
	a := NewLauncher(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	size := a.win.Canvas().Size()
	if len(a.welcome.Recents()) != 28 || a.welcome.List.Size().Height > 340 {
		t.Fatal("recents were paginated or grew the window", a.welcome.List.Size())
	}
	a.welcome.List.ScrollToBottom()
	if a.welcome.List.GetScrollOffset() <= 0 || a.win.Canvas().Size() != size {
		t.Fatal("list did not scroll inside the window")
	}
	a.welcome.Favorites.SetChecked(true)
	if len(a.welcome.Recents()) != 1 {
		t.Fatal("favorite filter")
	}
	a.welcome.Favorites.SetChecked(false)
	a.welcome.Search.SetText("sin resultados")
	if len(a.welcome.Recents()) != 0 || a.welcome.Empty.Text != "No hay resultados" {
		t.Fatal("search filter and empty state")
	}
	var actions []*widget.Button
	for _, obj := range test.LaidOutObjects(a.home) {
		if b, ok := obj.(*widget.Button); ok {
			switch b.Text {
			case "Vaciar recientes", "Comparar":
				t.Fatal("obsolete action found", b.Text)
			case "Abrir carpeta", "Abrir ZIP":
				actions = append(actions, b)
			}
		}
	}
	if len(actions) != 2 || actions[0].Text != "Abrir carpeta" || actions[0].Importance != widget.HighImportance {
		t.Fatal("main actions")
	}
	listY := app.Driver().AbsolutePositionForObject(a.welcome.List).Y
	for _, button := range actions {
		if app.Driver().AbsolutePositionForObject(button).Y >= listY {
			t.Fatal("actions not above recents")
		}
	}
}

// REQ-072: language and theme controls apply globally from Welcome and persist.
func TestWelcomePreferences(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	exe := filepath.Join(t.TempDir(), "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	a := NewLauncher(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	button := func(label string) fyne.Tappable {
		t.Helper()
		for _, object := range test.LaidOutObjects(a.home) {
			if control, ok := object.(fyne.Accessible); ok && control.AccessibilityLabel() == label {
				if b, ok := object.(fyne.Tappable); ok {
					return b
				}
			}
		}
		t.Fatalf("button %q is missing", label)
		return nil
	}
	a.welcome.Order.SetSelectedIndex(2)
	test.Tap(a.welcome.Languages[1])
	app.driver.waitIdle(t, a.worker)
	if a.win.Title() != "DICOM Viewer · Welcome" || a.welcome.Order.Selected != "Name A–Z" ||
		a.welcome.Search.PlaceHolder != "Search patient, study, modality…" ||
		a.welcome.Counter.Text != "0 patients · 0 studies" ||
		app.Preferences().String(languagePreference) != "EN" {
		t.Fatal("Welcome did not refresh and persist language")
	}
	button("Open folder")
	for _, object := range test.LaidOutObjects(a.home) {
		if control, ok := object.(fyne.Accessible); ok {
			switch control.AccessibilityLabel() {
			case "Light theme", "Dark theme":
				t.Fatal("obsolete theme switch on Welcome")
			}
		}
	}
	th := app.Settings().Theme()
	if dark := th.Color(theme.ColorNameBackground, theme.VariantDark); th.Color(theme.ColorNameBackground, theme.VariantLight) != dark {
		t.Fatal("Welcome follows the system color scheme")
	}
}
