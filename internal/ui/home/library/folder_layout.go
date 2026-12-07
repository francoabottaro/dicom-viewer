package library

import (
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"
)

func (a *Controller) ChooseComparisonFolder(nodes CatalogTree, selected func() string, choose func(string)) {
	labels, ids := nodes.ComparisonFolderChoices()
	if len(labels) == 0 {
		a.host.Message("Abra un estudio antes de elegir carpeta")
		return
	}
	selectFolder := widget.NewSelect(labels, nil)
	current := selected()
	for _, label := range labels {
		if ids[label] == current {
			selectFolder.SetSelected(label)
			break
		}
	}
	if selectFolder.Selected == "" {
		selectFolder.SetSelected(labels[0])
	}
	dialog.ShowForm(a.host.Text("Carpeta para comparar"), a.host.Text("Usar carpeta"), a.host.Text("Cancelar"), []*widget.FormItem{widget.NewFormItem(a.host.Text("Carpeta"), selectFolder)}, func(ok bool) {
		if ok {
			if id := ids[selectFolder.Selected]; id != "" {
				choose(id)
			}
		}
	}, a.host.Window)
}
