package library

import (
	"context"
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	usecase "dicomviewer/internal/app/library"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/transfer"
)

func (a *Controller) FindImport(paths []string) {
	limits := a.host.Prefs.ZIP
	a.host.SubmitBackground("prepare", true, func(ctx context.Context) {
		items, p, e := transfer.Discover(ctx, paths, limits)
		fyne.Do(func() {
			if !a.host.Closed() && e == nil {
				a.ConfirmImport(items, p.Skipped)
			}
		})
	})
}

func (a *Controller) ConfirmImport(items []filesystem.Item, skipped int) {
	if len(items) == 0 {
		a.host.Message("No se encontraron objetos DICOM para agregar")
		return
	}
	s := transfer.Summarize(items)
	lib := a.host.Prefs.LibraryPath()
	limits := a.host.Prefs.ZIP
	free := "desconocido"
	if n, e := usecase.AvailableBytes(lib); e == nil {
		free = fmt.Sprintf("%.1f MiB", float64(n)/(1<<20))
	}
	keep := widget.NewCheck("Conservar archivos ZIP completos", nil)
	keep.Checked = true
	keepHint := a.host.Label("Conservar un ZIP incluye todos sus archivos originales.")
	body := container.NewVBox(widget.NewLabel(fmt.Sprintf("%d estudios · %d series · %d archivos\n%.2f MiB · Disponibles %s\nOmitidos durante la lectura %d", s.Studies, s.Series, s.Files, float64(s.Bytes)/(1<<20), free, skipped)), keep, keepHint)
	if !a.host.Prefs.LibraryWritable() {
		hint := a.host.Label("Biblioteca sin escritura: la copia será temporal y se eliminará al cerrar. Expórtela a un destino permanente para conservarla.")
		hint.Wrapping = fyne.TextWrapWord
		body.Add(hint)
	}
	dialog.ShowCustomConfirm(a.host.Text("Agregar a biblioteca"), a.host.Text("Copiar"), a.host.Text("Cancelar"), body, func(ok bool) {
		if ok {
			preserve := keep.Checked
			a.operation("Importando", func(ctx context.Context, p transfer.Progress) (string, error) {
				r, temporary, e := usecase.Import(ctx, a.host.Prefs, lib, items, preserve, limits, p)
				message := fmt.Sprintf("Agregados %d · Duplicados %d", r.Added, r.Duplicates)
				if temporary {
					message += " · Copia temporal: se elimina al cerrar; exporte para conservarla"
					if e == nil {
						fyne.Do(func() {
							if !a.host.Closed() {
								a.host.Notice("Hay copias temporales: se eliminan al cerrar. Exporte para conservarlas.")
							}
						})
					}
				}
				return message, e
			}, a.host.RefreshLibrary)
		}
	}, a.host.Window)
}
