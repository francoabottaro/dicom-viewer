package shell

import (
	"math"
	"reflect"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/home/browser"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

// Deliberately conservative: never infer the same patient from an empty ID,
// synchronize across modalities, or equate HU with another physical unit.
func presentationCompatible(p, q *viewpane.Pane) bool {
	if !metadataCompatible(p, q) || p.Img == nil || q.Img == nil {
		return false
	}
	if p.Item.RescaleType == "" && p.Item.ModalityUnits == "" && !reflect.DeepEqual(p.Img.Modality, q.Img.Modality) {
		return false
	}
	return true
}
func metadataCompatible(p, q *viewpane.Pane) bool {
	if p == nil || q == nil || p.Item == nil || q.Item == nil {
		return false
	}
	a, b := p.Item, q.Item
	if a.RescaleType == "" && a.ModalityUnits == "" && (a.Format.Slope != b.Format.Slope || a.Format.Intercept != b.Format.Intercept) {
		return false
	}
	return a.PatientID != "" && a.Study != "" && a.Study == b.Study && a.PatientKey() == b.PatientKey() && a.Patient == b.Patient && a.Modality != "" && a.Modality == b.Modality && a.RescaleType == b.RescaleType && a.ModalityUnits == b.ModalityUnits
}
func geometryCompatible(p, q *viewpane.Pane) bool {
	if !presentationCompatible(p, q) {
		return false
	}
	a, b := p.Item, q.Item
	registered := a.UID == b.UID || a.FrameOfReference != "" && a.FrameOfReference == b.FrameOfReference && a.ImageOrientation != "" && a.ImageOrientation == b.ImageOrientation
	return registered && p.Img.Unit == q.Img.Unit && p.Img.Width == q.Img.Width && p.Img.Height == q.Img.Height && p.Img.ColSpacing == q.Img.ColSpacing && p.Img.RowSpacing == q.Img.RowSpacing
}
func samePreset(p, q *viewpane.Pane) bool {
	s := p.Display.Preset
	if strings.HasPrefix(s, "dicom:") {
		return reflect.DeepEqual(p.Img.Windows, q.Img.Windows)
	}
	if strings.HasPrefix(s, "voi:") {
		return reflect.DeepEqual(p.Img.VOIs, q.Img.VOIs)
	}
	return true
}
func (a *Desktop) syncPresentation(p *viewpane.Pane, change viewpane.DisplayChange) {
	if a.activeMPR != nil || p.Id != a.active {
		return
	}
	s := a.prefs.Display.Sync
	for _, q := range a.panes {
		if q == p || !presentationCompatible(p, q) {
			continue
		}
		oldD, oldW, oldM, oldI := q.Display, q.Window, q.Manual, q.Invert
		if change&(viewpane.ChangeWindow|viewpane.ChangePreset) != 0 && (s.Width || s.Center) {
			if s.Width {
				q.Window.Width = p.Window.Width
			}
			if s.Center {
				q.Window.Center = p.Window.Center
			}
			q.Manual = true
			q.Display.Preset = "Manual"
			q.Display.Function = p.Display.Function
		}
		if change&viewpane.ChangePreset != 0 && s.Preset && samePreset(p, q) {
			q.Display.Preset = p.Display.Preset
			q.Display.Function = p.Display.Function
			q.Display.VOI = p.Display.VOI
			q.Window = p.Window
			q.Manual = p.Manual
		}
		if change&viewpane.ChangeLUT != 0 && s.LUT {
			q.Display.Palette = p.Display.Palette
			q.Display.ReversePalette = p.Display.ReversePalette
		}
		if change&viewpane.ChangeInvert != 0 && s.Invert {
			q.Invert = p.Invert
		}
		if q.Display != oldD || q.Window != oldW || q.Manual != oldM || q.Invert != oldI {
			q.Draw()
		}
	}
}
func (a *Desktop) syncGeometry(p *viewpane.Pane, zoom, position bool) {
	if a.activeMPR != nil || p.Id != a.active || p.Img == nil {
		return
	}
	s := a.prefs.Display.Sync
	zoom = zoom && s.Zoom
	position = position && s.Position
	if !zoom && !position {
		return
	}
	m := p.Mapping()
	scale := float64(a.win.Canvas().Scale())
	x, y := m.Forward(viewport.Point{}), m.Forward(viewport.Point{X: 1})
	focus := m.Inverse(viewport.Point{X: float64(p.Size().Width) / 2, Y: float64(p.Size().Height) / 2})
	for _, q := range a.panes {
		if q == p || !geometryCompatible(p, q) {
			continue
		}
		if zoom {
			q.View.Zoom = math.Hypot(y.X-x.X, y.Y-x.Y) * scale
			q.View.Original = true
		}
		if position {
			q.View.PanX, q.View.PanY = 0, 0
			at := q.Mapping().Forward(focus)
			q.View.PanX = float64(q.Size().Width)/2 - at.X
			q.View.PanY = float64(q.Size().Height)/2 - at.Y
		}
		q.Draw()
	}
}
func (a *Desktop) syncNavigation(p *viewpane.Pane) {
	if !a.prefs.Display.Sync.Navigation || a.activeMPR != nil || p.Item == nil || p.Id != a.active {
		return
	}
	for _, q := range a.panes {
		if q == p || !metadataCompatible(p, q) || p.Item.Series != q.Item.Series || q.Item.UID == p.Item.UID {
			continue
		}
		for _, item := range a.catalog {
			if browser.OriginID(item) == browser.OriginID(*q.Item) && item.Series == q.Item.Series && item.UID == p.Item.UID {
				q.ShowItem(item, q.Navigation)
				break
			}
		}
	}
}
func (a *Desktop) syncDialog() {
	value := a.prefs.Display.Sync
	var items []*widget.FormItem
	for _, field := range []struct {
		name  string
		value *bool
	}{{"Window Width", &value.Width}, {"Window Center", &value.Center}, {"Preset", &value.Preset}, {"LUT / índice", &value.LUT}, {"Inversión manual", &value.Invert}, {"Zoom", &value.Zoom}, {"Posición", &value.Position}, {"Corte (misma serie)", &value.Navigation}} {
		check := widget.NewCheck("", func(on bool) { *field.value = on })
		check.SetChecked(*field.value)
		items = append(items, widget.NewFormItem(field.name, check))
	}
	d := dialog.NewForm(a.tr("Sincronizar vistas compatibles"), a.tr("Guardar"), a.tr("Cerrar"), items, func(ok bool) {
		if ok {
			a.prefs.Display.Sync = value
			a.saveDisplayPreferences()
		}
	}, a.win)
	d.Resize(fyne.NewSize(420, 390))
	d.Show()
}
