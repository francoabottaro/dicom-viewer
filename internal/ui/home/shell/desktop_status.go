package shell

import (
	"fmt"
	"path/filepath"

	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/ui/shared/components"
)

func setLabelText(label *widget.Label, text string) {
	if label.Text != text {
		label.SetText(text)
	}
}

func (a *Desktop) message(s string) {
	a.lastMessage = s
	a.refreshActivity()
}

func (a *Desktop) Notice(s string) { a.warning = s; a.message("") }

func (a *Desktop) status() {
	a.refreshWindowTitle()
	a.refreshFooter()
	a.refreshImageControls()
	if a.activeMPR != nil {
		return
	}
	a.refreshSeriesActive()
	a.syncPatientTabs()
	a.syncFilmstrip()
	p := a.panes[a.active]
	setLabelText(a.technical, p.Caption())
	a.updateFrameStatus()
}

func (a *Desktop) refreshWindowTitle() {
	title := "DICOM Viewer"
	var info *dicom.Info
	if a.activeMPR != nil {
		info = &a.activeMPR.InitialInfo
	} else if p := a.panes[a.active]; p != nil && p.Item != nil {
		info = &p.Item.Info
	}
	if info != nil {
		patient := components.PatientName(info.Patient)
		if patient == "—" {
			patient = a.tr("Paciente sin identificar")
		}
		study := components.ClinicalText(info.StudyDescription)
		if study == "—" {
			study = a.tr("Estudio")
		}
		title = patient + " - " + study
	}
	if a.win.Title() != title {
		a.win.SetTitle(title)
	}
}

func (a *Desktop) updateFrameStatus() {
	p := a.panes[a.active]
	if p.Item != nil {
		n, count := a.framePosition(*p.Item)
		if p.Navigation.Path != "" {
			n, count = 0, 0
			for _, item := range a.catalog {
				matches := item.Local == p.Item.Local && !item.Opaque && p.Navigation.Contains(item)
				if matches {
					count++
					if item.Key() == p.Item.Key() {
						n = count
					}
				}
			}
		}
		a.message(fmt.Sprintf("%s   ·   Imagen %d de %d", a.tool, n, count))
	}
}

func (a *Desktop) location() {
	p := a.panes[a.active]
	if p.Item != nil {
		a.library.Detail("Ubicación", filepath.Join(p.Item.Root, p.Item.Name)+" "+p.Item.Member)
	}
}
