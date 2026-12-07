package welcome

import (
	"fmt"
	"maps"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/welcome/patient"
	"dicomviewer/internal/ui/welcome/recents"
)

func (a *Screen) ageLabel(age patient.StudyAge) string {
	switch age.Unit {
	case 'D':
		return a.countLabel(age.Value, "día", "días")
	case 'W':
		return a.countLabel(age.Value, "semana", "semanas")
	case 'M':
		return a.countLabel(age.Value, "mes", "meses")
	default:
		return a.countLabel(age.Value, "año", "años")
	}
}

func (a *Screen) demographicGroups() map[string]patient.DemographicGroup {
	return patient.DemographicGroups(a.opts.Prefs.Recents, func(path string) (filesystem.Item, bool) {
		r := a.recentPreviews[path]
		if r == nil || !r.Ready || r.Ambiguous {
			return filesystem.Item{}, false
		}
		return r.Item, true
	})
}
func (a *Screen) demographicPaths(key string) map[string]bool {
	paths := make(map[string]bool)
	for path, match := range a.demographicGroups() {
		if match.Key == key {
			paths[path] = true
		}
	}
	return paths
}

func (a *Screen) confirmDemographicRemoval(key, patient string) {
	paths := a.demographicPaths(key)
	changed := func() { a.opts.Notice("La coincidencia cambió. Revise el grupo y vuelva a intentarlo.") }
	if len(paths) == 0 {
		changed()
		return
	}
	title := a.opts.Text("Eliminar paciente")
	name := a.opts.NewLabel(patient)
	name.Truncation = fyne.TextTruncateEllipsis
	body := container.NewVBox(name,
		a.opts.NewLabel(fmt.Sprintf(a.opts.Text("Se quitarán %d accesos de recientes."), len(paths))),
		a.opts.NewLabel("Los archivos DICOM se conservarán."))
	var message fyne.CanvasObject = body
	if !a.textOnly {
		icon := canvas.NewImageFromResource(recents.TrashIcon)
		icon.FillMode = canvas.ImageFillContain
		icon.SetMinSize(fyne.NewSquareSize(22))
		message = container.NewBorder(nil, nil, container.NewPadded(icon), nil, body)
	}
	confirm := dialog.NewCustomConfirm(title, a.opts.Text("Eliminar"), a.opts.Text("Cancelar"), message, func(yes bool) {
		if !yes {
			return
		}
		if !maps.Equal(paths, a.demographicPaths(key)) {
			changed()
			return
		}
		a.opts.Prefs.Recents = slices.DeleteFunc(a.opts.Prefs.Recents, func(recent config.Recent) bool {
			return paths[recent.Path]
		})
		a.ChangedRecents()
	}, a.opts.Window)
	confirm.Resize(fyne.NewSize(min(440, a.opts.Window.Canvas().Size().Width-24), confirm.MinSize().Height))
	confirm.Show()
}
