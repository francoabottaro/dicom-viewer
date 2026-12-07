package shell

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/cache/mprcache"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/dicomfile"
	"dicomviewer/internal/infra/filesystem"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

// REQ-048–054: real native Part10s, Fyne controls, independent and synchronized
// views, state reset for another patient and the same engine in MPR.
func TestDisplayControlsAndSynchronization(t *testing.T) {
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
	root := t.TempDir()
	ct := filepath.Join(root, "CT")
	os.Mkdir(ct, 0700)
	writeMPRStack(t, ct)
	for n := 0; n < 4; n++ {
		path := filepath.Join(ct, fmt.Sprintf("IM%d", n))
		f, _ := os.Open(path)
		info, img, err := dicomfile.Decode(t.Context(), f)
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
		img.Windows[0].Name = "Fabricante"
		img.Windows = append(img.Windows, imaging.WindowPreset{Name: "Alternativo", Window: imaging.Window{Center: 40, Width: 800}, Function: "LINEAR"})
		for k, name := range []string{"A", "B"} {
			lut := &imaging.LUT{First: -10, Bits: 8, Values: make([]uint16, 32)}
			for j := range lut.Values {
				lut.Values[j] = uint16(j * 8)
				if k == 1 {
					lut.Values[j] = 255 - lut.Values[j]
				}
			}
			img.VOIs = append(img.VOIs, imaging.VOIPreset{Name: name, LUT: lut})
		}
		img.VOI = img.VOIs[0].LUT
		if err := mprcache.WriteDerived(t.Context(), path+"-new", info, img); err != nil {
			t.Fatal(err)
		}
		if err := os.Rename(path+"-new", path); err != nil {
			t.Fatal(err)
		}
	}
	f, _ := os.Open(filepath.Join(ct, "IM0"))
	info, img, err := dicomfile.Decode(t.Context(), f)
	f.Close()
	if err != nil {
		t.Fatal(err)
	}
	// Deliberately retain the unit label: modality itself must still block sync.
	info.Series, info.UID, info.Modality = "2.25.991", "2.25.992", "MR"
	if err := mprcache.WriteDerived(t.Context(), filepath.Join(root, "MR"), info, img); err != nil {
		t.Fatal(err)
	}
	info.Patient, info.PatientID, info.Study, info.Series, info.UID, info.Modality = "OTRO", "OTHER", "2.25.990", "2.25.993", "2.25.994", "CT"
	if err := mprcache.WriteDerived(t.Context(), filepath.Join(root, "OTHER"), info, img); err != nil {
		t.Fatal(err)
	}
	idle := func() {
		for range 3 {
			app.driver.waitIdle(t, a.scanner)
			app.driver.waitIdle(t, a.worker)
		}
	}
	a.Open([]string{root})
	idle()
	var cts []filesystem.Item
	var mr, other filesystem.Item
	for _, item := range a.catalog {
		if item.PatientID == "OTHER" {
			other = item
		} else if item.Modality == "CT" {
			cts = append(cts, item)
		} else {
			mr = item
		}
	}
	filesystem.Sort(cts)
	if len(cts) != 4 || mr.Modality != "MR" {
		t.Fatal("missing fixtures")
	}
	a.layout(2, 2)
	p, q, r, s := a.panes[0], a.panes[1], a.panes[2], a.panes[3]
	p.SelectItem(cts[0])
	q.SelectItem(cts[0])
	r.SelectItem(mr)
	s.SelectItem(other)
	a.activate(0)
	idle()
	original := sha256.Sum256(p.Img.Data)
	oldQ, oldR := q.Window, r.Window
	tapPreset(t, a, "DICOM VOI · B")
	idle()
	if p.Display.Preset != "voi:1" || p.Hud.Data.Corners[2][2] != "VOI LUT: B" {
		t.Fatal("explicit VOI alternative lost")
	}
	at := p.Mapping().Forward(viewport.Point{})
	if got := color.GrayModel.Convert(p.Picture.Image.At(int(at.X), int(at.Y))).(color.Gray).Y; got != 255 {
		t.Fatal("VOI B did not use its own table", got)
	}
	tapPreset(t, a, "CT · Cerebro")
	idle()
	if p.Window != (imaging.Window{Width: 110, Center: 35}) || q.Window != oldQ || r.Window != oldR {
		t.Fatal("preset selection or default isolation")
	}
	a.imageControls.ChoosePalette("Fire")
	idle()
	if _, ok := p.Picture.Image.(*image.RGBA); !ok {
		t.Fatal("pseudocolor not rendered")
	}
	if q.Display.Palette != "" || sha256.Sum256(p.Img.Data) != original {
		t.Fatal("palette escaped view or changed pixels")
	}
	a.imageControls.ChooseFunction("LINEAR_EXACT")
	v := a.currentPresentation()
	v.Window.Width = .5
	a.commitPresentation(v, viewpane.ChangeWindow)
	idle()
	a.setTool("Ventana y nivel")
	p.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: 1}})
	idle()
	if p.Window.Width != .5 {
		t.Fatal("manual LINEAR_EXACT window was incorrectly clamped to1")
	}
	prefs.Display.Sync = config.SyncSettings{Width: true, Center: true, Preset: true, LUT: true, Invert: true, Zoom: true, Position: true, Navigation: true}
	a.imageControls.ChoosePreset("extra:3")
	a.imageControls.ChoosePalette("Ice")
	test.Tap(a.toolButtons["Invertir"])
	idle()
	if p.Window != q.Window || p.Window.Width != 2000 || q.Display.Palette != "Ice" || !q.Invert || r.Window != oldR || r.Display.Palette != "" || r.Invert || s.Display.Palette != "" || s.Invert {
		t.Fatal("compatible synchronization failed")
	}
	a.setTool("Ventana y nivel")
	p.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DX: 5, DY: 3}})
	idle()
	if p.Display.Preset != "Manual" || a.imageControls.SelectedPreset() != "Manual" || q.Window != p.Window {
		t.Fatal("manual state not synchronized")
	}
	a.setTool("Zoom")
	p.Dragged(&fyne.DragEvent{Dragged: fyne.Delta{DY: -10}})
	idle()
	if q.View.Zoom <= 1 || !q.View.Original {
		t.Fatal("zoom sync missing")
	}
	a.navigate(1)
	idle()
	if p.Item.UID != q.Item.UID {
		t.Fatal("slice navigation not synchronized")
	}
	a.win.Canvas().Focus(a.search)
	oldInvert := p.Invert
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyI})
	if p.Invert != oldInvert {
		t.Fatal("image shortcut intercepted text entry")
	}
	a.win.Canvas().Focus(p)
	oldShortcuts := prefs.Display.Shortcuts
	prefs.Display.Shortcuts = map[string]string{"Invert": "V"}
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyI})
	if p.Invert != oldInvert {
		t.Fatal("old shortcut remained active")
	}
	a.win.Canvas().OnTypedKey()(&fyne.KeyEvent{Name: fyne.KeyV})
	idle()
	if p.Invert == oldInvert {
		t.Fatal("configured shortcut not active")
	}
	prefs.Display.Shortcuts = oldShortcuts
	a.restoreCurrent()
	idle()
	if p.Invert || p.Display.Palette != "" || q.Invert {
		t.Fatal("restore not original")
	}
	a.imageControls.ChoosePalette("Fire")
	stale := a.currentPresentation()
	a.panes[0].SelectItem(other)
	idle()
	if p.Display.Palette != "" || p.Invert {
		t.Fatal("presentation carried to another patient")
	}
	stale.Display.Palette = "Rainbow"
	a.commitPresentation(stale, viewpane.ChangeLUT)
	idle()
	if p.Display.Palette != "" {
		t.Fatal("a stale presentation dialog changed another patient")
	}
	p.SelectItem(mr)
	idle()
	for _, option := range a.imageControls.PresetOptions() {
		if option.Label == "CT · Cerebro" {
			t.Fatal("CT preset leaked to MR")
		}
	}
	p.SelectItem(cts[0])
	idle()
	a.openMPR()
	idle()
	m := a.activeMPR
	if m == nil || !m.Ready {
		t.Fatal("MPR unavailable")
	}
	a.imageControls.ChoosePreset("extra:4")
	a.imageControls.ChoosePalette("Hot Iron")
	idle()
	for _, pane := range m.Panes {
		if _, ok := pane.Image.Image.(*image.RGBA); !ok || pane.Hud.Data.Corners[2][2] != "Window/Level: 1500/-500" {
			t.Fatal("MPR did not share presentation")
		}
	}
	if p.Display.Palette != "" || sha256.Sum256(p.Img.Data) != original {
		t.Fatal("MPR presentation changed source2D")
	}
	a.imageControls.OriginalPresentation()
	idle()
	if m.State.Display.Palette != "" || m.State.Invert {
		t.Fatal("MPR original reset")
	}
}
