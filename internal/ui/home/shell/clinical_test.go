package shell

import (
	"bytes"
	"dicomviewer/internal/ui/shared/components"
	"encoding/binary"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/config"
)

// Add real native implicit-VR metadata without changing the reference Pixel Data.
func clinicalFixture(t *testing.T, dir string, n int, patient string) string {
	t.Helper()
	raw, err := os.ReadFile("../../../../testdata/dicom/NATIVE8")
	if err != nil {
		t.Fatal(err)
	}
	le := binary.LittleEndian
	end := 144 + int(le.Uint32(raw[140:]))
	elements := map[uint32][]byte{}
	for p := end; p < len(raw); {
		tag := uint32(le.Uint16(raw[p:]))<<16 | uint32(le.Uint16(raw[p+2:]))
		size := int(le.Uint32(raw[p+4:]))
		elements[tag] = raw[p+8 : p+8+size]
		p += 8 + size
	}
	values := map[uint32]string{0x00080080: "CENTRO SINTETICO", 0x00081030: "ESTUDIO DE PRUEBA", 0x0008103e: "VOLUMEN SIMPLE", 0x00100010: patient, 0x00100030: "19540216", 0x00100040: "F", 0x00101010: "072Y", 0x00080022: "20260724", 0x00080032: "110126", 0x00080060: "CT", 0x00180050: "1.25", 0x00200010: "17049", 0x00080050: "275047", 0x00201041: fmt.Sprint(n * 3), 0x00281054: "HU", 0x00200013: fmt.Sprint(n), 0x00200037: "1\\0\\0\\0\\1\\0"}
	for tag, s := range values {
		b := []byte(s)
		if len(b)%2 != 0 {
			b = append(b, ' ')
		}
		elements[tag] = b
	}
	old := []byte("1.2.826.0.1.3680043.10.543.901.1")
	uid := []byte(fmt.Sprintf("1.2.826.0.1.3680043.10.543.901.%d", n))
	if len(uid) != len(old) {
		t.Fatal("fixture UID size")
	}
	var out bytes.Buffer
	out.Write(bytes.ReplaceAll(raw[:end], old, uid))
	elements[0x00080018] = bytes.ReplaceAll(elements[0x00080018], old, uid)
	var tags []uint32
	for tag := range elements {
		tags = append(tags, tag)
	}
	sort.Slice(tags, func(i, j int) bool { return tags[i] < tags[j] })
	for _, tag := range tags {
		binary.Write(&out, le, uint16(tag>>16))
		binary.Write(&out, le, uint16(tag))
		binary.Write(&out, le, uint32(len(elements[tag])))
		out.Write(elements[tag])
	}
	path := filepath.Join(dir, fmt.Sprintf("IM%d", n))
	if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// REQ-009,013–017,020,028,030,038: metadata read from actual DICOM files, cursor,
// wheel and filmstrip agree, tabs close references while originals stay intact.
func TestClinicalViewportAndFilmstrip(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 4096)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	dir := t.TempDir()
	for i := 1; i <= 2; i++ {
		clinicalFixture(t, dir, i, "FANTOMA^UNO")
	}
	other := clinicalFixture(t, dir, 9, "FANTOMA^DOS")
	a.Open([]string{dir})
	wait := func() {
		app.driver.waitIdle(t, a.scanner)
		app.driver.waitIdle(t, a.worker)
		app.driver.waitIdle(t, a.worker)
	}
	wait()
	p := a.panes[0]
	original := p.Img
	for i := 3; i <= 8; i++ {
		clinicalFixture(t, dir, i, "FANTOMA^UNO")
	}
	a.scan([]string{dir}, false)
	wait()
	if p.Img != original || p.Hud.Data.Corners[2][0] != "Frame: [1] 1 / 8" {
		t.Fatal("progressive metadata did not update frame total independently of pixels")
	}
	if p.Img == nil || len(a.patientTabs.Items) != 1 || len(a.filmstrip.Thumbs) != 8 {
		t.Fatal("missing viewport/patient/series", len(a.patientTabs.Items), len(a.filmstrip.Thumbs))
	}
	i := p.Item.Info
	if i.BirthDate != "19540216" || i.Sex != "F" || i.Institution != "CENTRO SINTETICO" || i.Thickness != "1.25" || i.RescaleType != "HU" || i.AcquisitionDate != "20260724" {
		t.Fatal("missing parsed clinical tags", i)
	}
	if i.Orientation != "1\\0\\0\\0\\1\\0" || !strings.HasSuffix(p.Hud.Data.Corners[2][4], "AXIAL") || p.Hud.Data.Edges[0] != "A" {
		t.Fatal("image direction cosines did not take priority", p.Hud.Data)
	}
	// No footer labels are part of the visible scene; action feedback is above.
	for _, obj := range test.LaidOutObjects(a.win.Content()) {
		if obj == a.technical {
			t.Fatal("obsolete bottom status bar")
		}
	}
	p.View.Zoom = 1.5
	p.View.Turns = 1
	p.View.FlipX = true
	p.Draw()
	wait()
	view := p.View
	test.Tap(a.filmstrip.Thumbs[1])
	wait()
	if p.Item.Instance != 2 || !a.filmstrip.Thumbs[1].Selected || p.View != view || p.Hud.Data.Corners[3][3] != "Location: 6 mm" || p.Hud.Data.Corners[2][0] != "Frame: [1] 2 / 8" {
		t.Fatal("filmstrip and HUD diverged", p.Hud.Data)
	}
	pt := p.Mapping().Forward(viewport.Point{X: 2, Y: 1})
	p.MouseMoved(&desktop.MouseEvent{PointEvent: fyne.PointEvent{Position: fyne.NewPos(float32(pt.X), float32(pt.Y))}})
	// NATIVE8 sample[6]=200; its modality transform is 2*x-10, independent of VOI.
	if p.Pixel != "Pixel: 390 HU - (2,1)" {
		t.Fatal("wrong pixel under transformed cursor", p.Pixel)
	}
	p.Scrolled(&fyne.ScrollEvent{Scrolled: fyne.Delta{DY: -1}})
	wait()
	if p.Item.Instance != 3 || !a.filmstrip.Thumbs[2].Selected || p.Hud.Data.Corners[2][0] != "Frame: [1] 3 / 8" {
		t.Fatal("wheel desynchronized filmstrip")
	}
	if p.Hud.Data.Corners[2][3] != "Pixel: 390 HU - (2,1)" {
		t.Fatal("stationary cursor lost readout after wheel")
	}
	if len(a.filmstrip.VisibleThumbs()) == 0 || a.filmstrip.VisibleThumbs()[0].Thumbnail == nil {
		t.Fatal("visible asynchronous slice thumbnail missing")
	}
	up, down := a.filmstrip.Up, a.filmstrip.Down
	if up.Text != "" || down.Text != "" || up.Icon == nil || down.Icon == nil ||
		up.Icon.Name() != theme.MoveUpIcon().Name() || down.Icon.Name() != theme.MoveDownIcon().Name() ||
		up.AccessibilityLabel() != "Subir" || down.AccessibilityLabel() != "Bajar" {
		t.Fatal("the filmstrip must expose icon-only arrows with accessible names")
	}
	test.Tap(a.filmstrip.Down)
	wait()
	if a.filmstrip.Scroll.Offset.Y <= 0 {
		t.Fatal("filmstrip paging did not scroll")
	}
	test.Tap(up)
	wait()
	if a.filmstrip.Scroll.Offset.Y != 0 || p.Item.Instance != 3 {
		t.Fatal("paging up should scroll without changing the selected slice")
	}
	test.Tap(down)
	wait()
	test.Tap(a.filmstrip.Thumbs[7])
	wait()
	visible := false
	for _, thumb := range a.filmstrip.VisibleThumbs() {
		visible = visible || thumb.Selected
	}
	if !visible || p.Item.Instance != 8 || a.filmstrip.Thumbs[0].Selected {
		t.Fatal("active slice and filmstrip selection diverged after scrolling")
	}
	firstTab := a.patientTabs.Selected()
	a.loadRecord(func() string {
		for _, i := range a.catalog {
			if filepath.Join(i.Root, i.Name) == other {
				return i.RecordKey()
			}
		}
		return ""
	}(), false)
	wait()
	if len(a.patientTabs.Items) != 2 {
		t.Fatal("second patient missing")
	}
	a.patientTabs.Select(firstTab)
	wait()
	if p.Item.Patient != "FANTOMA^UNO" || p.Item.Instance != 8 {
		t.Fatal("tab lost its last slice", p.Item)
	}
	var closeButton *components.CloseButton
	for _, obj := range test.LaidOutObjects(a.patientTabs) {
		if b, ok := obj.(*components.CloseButton); ok && b.Icon == nil && b.Text == "×" && b.AccessibilityLabel() == "Cerrar" {
			closeButton = b
			break
		}
	}
	if closeButton == nil {
		t.Fatal("visible patient close button missing")
	}
	test.Tap(closeButton)
	wait()
	if len(a.patientTabs.Items) != 1 || p.Item == nil || p.Item.Patient != "FANTOMA^DOS" {
		t.Fatal("closing tab affected the wrong patient")
	}
	// A delayed discovery callback cannot reopen a dismissed patient. An explicit
	// new Open is allowed to discover that source again.
	a.scan([]string{dir}, false)
	wait()
	if len(a.catalog) != 9 || len(a.patientTabs.Items) != 1 {
		t.Fatal("background discovery changed tabs or lost session catalog")
	}
	a.Open([]string{dir})
	wait()
	if len(a.catalog) != 9 {
		t.Fatal("explicit reopen did not restore the source")
	}
	for n := 1; n <= 9; n++ {
		if _, err := os.Stat(filepath.Join(dir, fmt.Sprintf("IM%d", n))); err != nil {
			t.Fatal("tab removed an original", err)
		}
	}
}
