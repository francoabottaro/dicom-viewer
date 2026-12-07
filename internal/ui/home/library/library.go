package library

import (
	"context"
	"errors"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/transfer"
)

func (a *Controller) operation(title string, run func(context.Context, transfer.Progress) (string, error), after func()) {
	if a.busy {
		a.host.Message("Hay una operación en curso")
		return
	}
	a.busy = true
	ctx, cancel := context.WithCancel(context.Background())
	bar := widget.NewProgressBar()
	indicator := widget.NewActivity()
	indicator.Start()
	progress := widget.NewLabel(title + " · Copiando y verificando originales…")
	progress.Wrapping = fyne.TextWrapWord
	dlg := dialog.NewCustom(title, "Cancelar", container.NewBorder(nil, bar, indicator, nil, progress), a.host.Window)
	dlg.Resize(fyne.NewSize(480, 170))
	dlg.SetOnClosed(func() {
		indicator.Stop()
		cancel()
	})
	dlg.Show()
	a.host.SubmitBackground("transfer", true, func(workerCtx context.Context) {
		stop := context.AfterFunc(workerCtx, cancel)
		defer stop()
		var last time.Time
		msg, e := run(ctx, func(n, total int) {
			if time.Since(last) < 100*time.Millisecond && n != total {
				return
			}
			last = time.Now()
			fyne.Do(func() {
				if !a.host.Closed() {
					if total > 0 {
						bar.SetValue(float64(n) / float64(total))
					}
					text := fmt.Sprintf("%s · %d de %d elementos verificados", title, n, total)
					progress.SetText(text)
					a.host.ActivityText("transfer", text)
				}
			})
		})
		fyne.Do(func() {
			indicator.Stop()
			a.busy = false
			if a.host.Closed() {
				cancel()
				return
			}
			dlg.Hide()
			cancel()
			if a.host.Closed() {
				return
			}
			if e != nil {
				if errors.Is(e, context.Canceled) {
					a.host.Message("Operación cancelada")
				} else {
					a.Detail("Operación incompleta", transfer.Message(e))
				}
				return
			}
			if after != nil {
				after()
			}
			a.host.Message(msg)
		})
	})
}

func (a *Controller) RemoveLocal() {
	if a.host.InMPR() {
		a.host.Message("Seleccione la pestaña 2D para gestionar los originales")
		return
	}
	items := a.Scope("Estudio activo", nil)
	if len(items) == 0 || !items[0].Local {
		a.host.Message("Seleccione una copia de Mi biblioteca")
		return
	}
	lib, managed := a.host.Prefs.LocalRoot(items[0].Root)
	if !managed {
		a.host.Message("La copia no pertenece a la biblioteca actual")
		return
	}
	limits := a.host.Prefs.ZIP
	message := widget.NewLabel(fmt.Sprintf("¿Eliminar definitivamente %d objetos de este estudio importado?", len(items)))
	dialog.ShowCustomConfirm(a.host.Text("Eliminar copia local"), a.host.Text("Eliminar"), a.host.Text("Cancelar"), message, func(ok bool) {
		if ok {
			a.operation("Eliminando copia", func(ctx context.Context, p transfer.Progress) (string, error) {
				return "Copia local eliminada", transfer.Remove(ctx, lib, items, limits)
			}, a.host.RefreshLibrary)
		}
	}, a.host.Window)
}
