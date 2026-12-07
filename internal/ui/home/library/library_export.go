package library

import (
	"context"
	"fmt"
	"image/color"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/transfer"
	"dicomviewer/internal/ui/shared/components"
)

func (a *Controller) ExportDialog(pack bool) {
	if a.host.InMPR() {
		a.host.Message("Seleccione la pestaña 2D para exportar sus originales")
		return
	}
	if len(a.host.Catalog()) == 0 {
		a.host.Message("Abra un estudio para exportarlo")
		return
	}
	tr := a.host.Text
	newSelect := func(values []string, initial string) (*widget.Select, func() string) {
		options := make([]string, len(values))
		canonical := make(map[string]string, len(values))
		for i, value := range values {
			options[i] = tr(value)
			canonical[options[i]] = value
		}
		control := widget.NewSelect(options, nil)
		control.SetSelected(tr(initial))
		return control, func() string { return canonical[control.Selected] }
	}
	scope, scopeValue := newSelect([]string{"Imagen activa", "Serie activa", "Estudio activo", "Estudios seleccionados"}, "Estudio activo")
	selected := map[string]bool{}
	labels := map[string]string{}
	var options []string
	for _, i := range a.host.Catalog() {
		k := usecase.StudyKey(i)
		if _, ok := selected[k]; ok {
			continue
		}
		selected[k] = false
		source := "externo"
		if i.Local {
			source = "biblioteca"
		}
		label := fmt.Sprintf("%d · %s · %s · %s · %s", len(options)+1, i.Patient, i.Date, i.Modality, tr(source))
		labels[label] = k
		options = append(options, label)
	}
	sort.Strings(options)
	estimate := widget.NewLabel("")
	estimate.TextStyle.Bold = true
	update := func() {
		s := transfer.Summarize(a.Scope(scopeValue(), selected))
		studies, files := "%d estudios", "%d archivos"
		if s.Studies == 1 {
			studies = "%d estudio"
		}
		if s.Files == 1 {
			files = "%d archivo"
		}
		estimate.SetText(fmt.Sprintf(tr(studies), s.Studies) + " · " + fmt.Sprintf(tr(files), s.Files) +
			fmt.Sprintf(" · %.2f MiB", float64(s.Bytes)/(1<<20)))
	}
	checks := widget.NewList(func() int { return len(options) }, func() fyne.CanvasObject { return widget.NewCheck("", nil) }, func(id widget.ListItemID, obj fyne.CanvasObject) {
		label := options[id]
		key := labels[label]
		box := obj.(*widget.Check)
		box.OnChanged = nil
		box.Text = label
		box.SetChecked(selected[key])
		box.OnChanged = func(on bool) { selected[key] = on; update() }
		box.Refresh()
	})
	listHeight := canvas.NewRectangle(color.Transparent)
	listHeight.SetMinSize(fyne.NewSize(0, 96))
	studyList := components.ModalPanel(container.NewStack(listHeight, checks))
	studyList.Hide()
	if a.host.ActiveItem() == nil {
		scope.SetSelected(tr("Estudios seleccionados"))
		studyList.Show()
	}
	format, formatValue := newSelect([]string{transfer.Folder, transfer.ZIP, transfer.Original, transfer.FileSet, transfer.FileSetZIP, transfer.Package}, transfer.ZIP)
	dest := widget.NewEntry()
	exportPath, temporaryDestination, destinationErr := a.host.Prefs.ExportPath()
	if destinationErr != nil {
		a.host.Message(destinationErr.Error())
		return
	}
	dest.SetText(exportPath)
	name := widget.NewEntry()
	name.SetText("Estudios.zip")
	compression, compressionValue := newSelect([]string{"Sin compresión", "Rápida", "Normal"}, "Sin compresión")
	target := widget.NewSelect([]string{"windows/386", "windows/amd64", "linux/amd64", "linux/386", "linux/arm64", "darwin/amd64", "darwin/arm64"}, nil)
	target.SetSelected(runtime.GOOS + "/" + runtime.GOARCH)
	binary := widget.NewEntry()
	binary.PlaceHolder = tr("Vacío para usar el visor actual")
	browse := func(entry *widget.Entry, folder bool) {
		a.host.Choose("Seleccionar ubicación", folder, func(p []string) { entry.SetText(p[0]) })
	}
	caption := func(key string) fyne.CanvasObject { return components.ModalCaption(a.host.Label(key)) }
	choose := a.host.Button("Elegir", func() { browse(dest, true) })
	choose.SetIcon(theme.FolderOpenIcon())
	destination := container.NewBorder(nil, nil, nil, choose, dest)
	chooseBinary := a.host.Button("Elegir visor", func() { browse(binary, strings.HasPrefix(target.Selected, "darwin/")) })
	binaryRow := container.NewBorder(nil, nil, nil, chooseBinary, binary)
	targetCaption, binaryCaption := caption("Plataforma"), caption("Ejecutable")
	portableFields := []fyne.CanvasObject{targetCaption, target, binaryCaption, binaryRow}
	for _, field := range portableFields {
		field.Hide()
	}
	form := container.New(layout.NewFormLayout(),
		caption("Selección"), scope,
		caption("Formato"), format,
		caption("Destino"), destination,
		caption("Nombre"), name,
		caption("Compresión"), compression,
		targetCaption, target,
		binaryCaption, binaryRow,
	)
	fields := container.NewVScroll(container.NewVBox(form, studyList))
	fields.SetMinSize(fyne.NewSize(0, 112))
	format.OnChanged = func(string) {
		value := formatValue()
		if value == transfer.Package {
			for _, field := range portableFields {
				field.Show()
			}
			name.SetText("Estudios_Portables.zip")
		} else {
			for _, field := range portableFields {
				field.Hide()
			}
			switch value {
			case transfer.Folder, transfer.FileSet:
				name.SetText("Estudios")
			case transfer.Original:
				name.SetText("Imagen.dcm")
			default:
				name.SetText("Estudios.zip")
			}
		}
		form.Refresh()
		fields.Refresh()
	}
	if pack {
		format.SetSelected(tr(transfer.Package))
	}
	scope.OnChanged = func(string) {
		if scopeValue() == "Estudios seleccionados" {
			studyList.Show()
		} else {
			studyList.Hide()
		}
		fields.Refresh()
		update()
	}
	update()
	warning := a.host.Label("La selección puede incluir datos identificables de pacientes.")
	warning.Wrapping = fyne.TextWrapWord
	summary := container.NewVBox(estimate, components.ModalCaption(warning))
	if temporaryDestination {
		note := a.host.Label("Destino inicial temporal: se elimina al cerrar. Elija otra carpeta para conservarlo.")
		note.Wrapping = fyne.TextWrapWord
		summary.Add(components.ModalCaption(note))
	}
	body := container.NewBorder(nil, components.ModalPanel(summary), nil, nil, fields)
	var modal *components.Modal
	cancel := a.host.Button("Cancelar", func() { modal.Hide() })
	export := a.host.Button("Exportar", func() {
		modal.Hide()
		if !filepath.IsAbs(dest.Text) || !archive.ValidName(name.Text) || strings.Contains(name.Text, "/") {
			a.host.Message("Seleccione una carpeta y un nombre de archivo válido")
			return
		}
		items := a.Scope(scopeValue(), selected)
		path := filepath.Join(dest.Text, name.Text)
		o := transfer.Options{Format: formatValue(), Compression: compressionValue(), Target: target.Selected, Binary: binary.Text, Limits: a.host.Prefs.ZIP}
		a.operation("Exportando", func(ctx context.Context, p transfer.Progress) (string, error) {
			return "Exportación verificada", transfer.Export(ctx, path, items, o, p)
		}, nil)
	})
	export.Importance = widget.HighImportance
	export.SetIcon(theme.ConfirmIcon())
	modal = components.NewModalWithIcon(a.host.Window, tr("Exportar selección"), tr("Cerrar"), components.ActionIcon("share"),
		body, nil, container.NewHBox(cancel, export), nil)
	height := float32(392)
	if pack || studyList.Visible() || temporaryDestination {
		height = 440
	}
	modal.Show(fyne.NewSize(560, height))
}
