package library

import (
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
)

func (a *Controller) Detail(title, body string) {
	label := widget.NewLabel(body)
	label.Wrapping = fyne.TextWrapWord
	dlg := dialog.NewCustom(title, "Cerrar", label, a.host.Window)
	dlg.Resize(fyne.NewSize(480, 240))
	dlg.Show()
}

func (a *Controller) Info() {
	i := a.host.ActiveItem()
	if i == nil {
		return
	}
	source := "Externo"
	if i.Local {
		source = "Mi biblioteca"
	}
	tr := a.host.Text
	lines := []string{tr(source), components.PatientName(i.Patient)}
	for _, field := range []struct{ label, value string }{
		{"Fecha del estudio", i.Date}, {"ID del paciente", i.PatientID},
		{"Emisor del ID", i.Issuer}, {"Estudio", i.StudyDescription},
		{"ID del estudio", i.StudyID}, {"Número de acceso", i.Accession},
		{"Modalidad", i.Modality}, {"Serie", i.Description},
		{"UID del estudio", i.Study}, {"UID de la serie", i.Series}, {"UID de la instancia", i.UID},
		{"Transferencia", i.Syntax},
	} {
		if field.value != "" {
			lines = append(lines, tr(field.label)+": "+field.value)
		}
	}
	a.showInformation("Información del estudio", strings.Join(lines, "\n"), nil, fyne.NewSize(490, 420))
}

func (a *Controller) PatientInfo() {
	i := a.host.ActiveItem()
	if i == nil {
		return
	}
	tr := a.host.Text
	birth := components.ClinicalText(i.BirthDate)
	if date, err := time.Parse("20060102", birth); err == nil {
		birth = date.Format(time.DateOnly)
	}
	sex := components.ClinicalText(i.Sex)
	switch sex {
	case "F":
		sex = tr("Femenino")
	case "M":
		sex = tr("Masculino")
	case "O":
		sex = tr("Otro")
	}
	var lines []string
	for _, field := range []struct{ label, value string }{
		{"Nombre", components.PatientName(i.Patient)},
		{"ID del paciente", components.ClinicalText(i.PatientID)},
		{"Emisor del ID", components.ClinicalText(i.Issuer)},
		{"Fecha de nacimiento", birth},
		{"Sexo", sex},
		{"Edad registrada", components.ClinicalText(i.Age)},
	} {
		lines = append(lines, tr(field.label)+": "+field.value)
	}
	a.showInformation("Información del paciente", strings.Join(lines, "\n"), components.ModalPatientIcon, fyne.NewSize(450, 300))
}

func (a *Controller) showInformation(title, body string, icon fyne.Resource, size fyne.Size) {
	tr := a.host.Text
	label := widget.NewLabel(body)
	label.Wrapping = fyne.TextWrapWord
	scroll := container.NewVScroll(label)
	scroll.SetMinSize(fyne.NewSize(240, 180))
	var modal *components.Modal
	close := a.host.Button("Cerrar", func() { modal.Hide() })
	modal = components.NewModalWithIcon(a.host.Window, tr(title), tr("Cerrar"), icon, scroll, nil, close, nil)
	modal.Show(size)
}

func (a *Controller) FileMenu() *fyne.Menu {
	m := fyne.NewMenu("Archivo")
	add := func(s string, f func()) { m.Items = append(m.Items, fyne.NewMenuItem(s, f)) }
	divider := func() { m.Items = append(m.Items, fyne.NewMenuItemSeparator()) }
	add("Inicio", a.host.ShowHome)
	for _, v := range []string{"Abrir archivo…", "Abrir carpeta…", "Abrir ZIP…", "Abrir DICOMDIR…"} {
		add(v, func() { a.host.Choose(v, v == "Abrir carpeta…", a.host.Open) })
	}
	divider()
	imp := fyne.NewMenu("Agregar a biblioteca", fyne.NewMenuItem("Archivos o ZIP…", func() { a.host.Choose("Agregar archivos", false, a.FindImport) }), fyne.NewMenuItem("Carpeta…", func() { a.host.Choose("Agregar carpeta", true, a.FindImport) }), fyne.NewMenuItem("Estudio activo…", func() { a.ConfirmImport(a.Scope("Estudio activo", nil), 0) }))
	m.Items = append(m.Items, components.Submenu(imp))
	add("Cambiar carpeta de biblioteca…", func() {
		a.host.Choose("Seleccionar biblioteca", true, func(paths []string) {
			e := a.host.Prefs.Choose(paths[0])
			a.host.LibraryChanged()
			if e != nil {
				a.host.Message(e.Error())
			}
		})
	})
	add("Actualizar biblioteca", a.host.RefreshLibrary)
	divider()
	add("Exportar estudio…", func() { a.ExportDialog(false) })
	add("Crear paquete portable…", func() { a.ExportDialog(true) })
	add("Cerrar estudio", a.host.CloseStudy)
	divider()
	add("Información del estudio", a.Info)
	add("Mostrar ubicación", a.host.Location)
	return m
}
