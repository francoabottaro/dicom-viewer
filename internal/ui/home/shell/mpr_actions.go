package shell

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/mpr"
)

func (a *Desktop) select2DTab() {
	if m := a.activeMPR; m != nil && len(m.Sources) > 0 {
		source := m.Sources[0]
		if access := a.openPatients[browser.OriginID(source)]; access != nil {
			a.patientTabs.Select(access.Tab)
			a.status()
			return
		}
		a.show2D()
		a.loadRecord(source.RecordKey(), false)
		return
	}
	a.show2D()
	if p := a.panes[a.active]; p.Item != nil {
		if access := a.openPatients[browser.OriginID(*p.Item)]; access != nil {
			a.patientTabs.Select(access.Tab)
		}
	}
	a.status()
}
func (a *Desktop) mprActions() *fyne.Menu {
	if a.activeMPR.Mode == mprview.Mpr3D {
		return fyne.NewMenu("Imagen", fyne.NewMenuItem("Invertir", a.invert), fyne.NewMenuItem("Restaurar MPR", a.restoreCurrent), fyne.NewMenuItem("Volver al visor original", a.select2DTab))
	}
	return fyne.NewMenu("Imagen", fyne.NewMenuItem("Ajustar a pantalla", func() {
		a.mprPresentation(func(s *mpr.State) {
			s.Zoom = 1
			s.PlaneZoom = [3]float64{1, 1, 1}
			s.Pan = [3]float64{}
			s.Original = false
		})
	}), fyne.NewMenuItem("Escala original", func() {
		a.mprPresentation(func(s *mpr.State) { s.Zoom = 1; s.PlaneZoom = [3]float64{1, 1, 1}; s.Original = true })
	}), fyne.NewMenuItem("Invertir", a.invert), fyne.NewMenuItem("Girar 90°", a.rotate), fyne.NewMenuItem("Voltear horizontal", func() { a.mprPresentation(func(s *mpr.State) { s.FlipX = !s.FlipX }) }), fyne.NewMenuItem("Voltear vertical", func() { a.mprPresentation(func(s *mpr.State) { s.FlipY = !s.FlipY }) }), fyne.NewMenuItem("Restaurar MPR", a.restoreCurrent), fyne.NewMenuItem("Volver al visor original", a.select2DTab))
}
