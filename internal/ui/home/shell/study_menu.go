package shell

import (
	"fmt"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

const studyMenuKey = "Pacientes y estudios"

func (a *Desktop) studySelector() fyne.CanvasObject {
	button := components.NewPillButton(a.tr(studyMenuKey), theme.MenuDropDownIcon(), nil)
	button.Alignment = widget.ButtonAlignLeading
	button.IconPlacement = widget.ButtonIconTrailingText
	button.OnTapped = func() {
		at := a.fyne.Driver().AbsolutePositionForObject(button).AddXY(0, button.Size().Height)
		a.showToolbarMenu(a.studyMenu(), at)
	}
	a.bindButtonText(&button.Button, studyMenuKey)
	a.bindHelp(button, studyMenuKey)
	return container.NewThemeOverride(container.NewGridWrap(fyne.NewSize(158, 32), button), uitheme.NewSurface("preset"))
}

func (a *Desktop) studyMenu() *fyne.Menu {
	a.index()
	menu := fyne.NewMenu(studyMenuKey)
	all := fyne.NewMenuItem("Todos los estudios", func() {
		if a.studyScope == "" {
			return
		}
		a.studyScope = ""
		a.browser.Scroll.ScrollToTop()
		a.filter()
		a.refreshStudyExplorer()
	})
	all.Checked = a.studyScope == ""
	menu.Items = append(menu.Items, all)
	patients := make(map[string]*fyne.Menu)
	studies := make(map[string]bool)
	patientRows := make(map[string][]*fyne.MenuItem)
	patientOrigins := make(map[*fyne.MenuItem]string)
	var patientOrder []*fyne.MenuItem
	for _, series := range a.seriesModels {
		item := series.Representative()
		study := usecase.StudyKey(item)
		if studies[study] {
			continue
		}
		studies[study] = true
		patient := patients[series.OriginID]
		if patient == nil {
			name := components.PatientName(item.Patient)
			if strings.Trim(name, "— ") == "" {
				name = a.tr("Paciente sin identificar")
			}
			patient = fyne.NewMenu(name)
			patients[series.OriginID] = patient
			row := components.Submenu(patient)
			row.Icon = components.ModalPatientIcon
			source := a.tr("Estudios abiertos")
			if item.Local {
				source = a.tr("Mi biblioteca")
			}
			patientOrigins[row] = source + " · " + series.Origin
			patientRows[name] = append(patientRows[name], row)
			patientOrder = append(patientOrder, row)
		}
		label := strings.TrimSpace(item.StudyDescription)
		if label == "" {
			label = a.tr("Estudio")
		}
		if date, err := time.Parse("20060102", item.Date); err == nil {
			label = date.Format("2006-01-02") + " · " + label
		}
		id := strings.TrimSpace(item.StudyID)
		if id == "" {
			id = strings.TrimSpace(item.Accession)
		}
		if id != "" {
			label += " · " + id
		}
		studyRow := fyne.NewMenuItem(label, func() {
			selected, found := a.index().Lookup(item.RecordKey())
			if !found {
				return
			}
			changed := a.studyScope != study || a.search.Text != ""
			a.studyScope = study
			if changed {
				a.browser.Scroll.ScrollToTop()
				if a.search.Text != "" {
					a.search.SetText("")
				} else {
					a.filter()
				}
			}
			active := a.panes[a.active].Item
			if active == nil || usecase.StudyKey(*active) != study || a.activeMPR != nil {
				a.selectRecord(selected.RecordKey())
			}
			if changed {
				a.refreshStudyExplorer()
			}
		})
		studyRow.Checked = a.studyScope == study
		studyRow.Icon = components.ModalFolderIcon
		patient.Items = append(patient.Items, studyRow)
	}
	for _, patient := range patients {
		duplicates := make(map[string][]*fyne.MenuItem)
		for _, row := range patient.Items {
			duplicates[row.Label] = append(duplicates[row.Label], row)
		}
		for name, rows := range duplicates {
			if len(rows) > 1 {
				for i, row := range rows {
					row.Label = fmt.Sprintf("%s (%d)", name, i+1)
				}
			}
		}
	}
	// Patient records from separate sources stay separate even when names match.
	for _, rows := range patientRows {
		if len(rows) > 1 {
			for i, row := range rows {
				row.Label += fmt.Sprintf(" · %s (%d)", patientOrigins[row], i+1)
			}
		}
	}
	if len(patientOrder) == 0 {
		empty := fyne.NewMenuItem("No hay estudios disponibles", nil)
		empty.Disabled = true
		menu.Items = append(menu.Items, empty)
	} else {
		menu.Items = append(menu.Items, fyne.NewMenuItemSeparator())
		menu.Items = append(menu.Items, patientOrder...)
	}
	return menu
}

func (a *Desktop) refreshStudyExplorer() {
	// Lay out the replaced series slots after Fyne has removed the menu overlay.
	fyne.Do(func() {
		if !a.closed {
			a.browser.ResetStudyScroll()
		}
	})
}
