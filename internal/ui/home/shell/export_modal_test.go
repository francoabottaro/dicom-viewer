package shell

import (
	"math"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
)

// UI-072 / REQ-005,033–036,063. Check the shared modal on a compact canvas.
func TestExportModalLayout(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(674, 462))
	c := a.win.Canvas()
	a.library.ExportDialog(false)
	var closeButton *components.CloseButton
	var format *widget.Select
	var summary *widget.Label
	for _, object := range test.LaidOutObjects(c.Overlays().Top()) {
		switch w := object.(type) {
		case *components.CloseButton:
			closeButton = w
		case *widget.Select:
			if w.Selected == "ZIP DICOM" {
				format = w
			}
		case *widget.Label:
			if strings.HasPrefix(w.Text, "1 estudio · ") {
				summary = w
			}
		}
	}
	if closeButton == nil || format == nil || summary == nil {
		t.Fatal("export modal is missing its header, format or selection summary")
	}
	cancel := dialogButton(t, a, "Cancelar")
	export := dialogButton(t, a, "Exportar")
	cancelBox, exportBox, summaryBox := boundsOf(a, cancel), boundsOf(a, export), boundsOf(a, summary)
	if math.Abs(float64(cancelBox.y-exportBox.y)) > 1 || cancelBox.x+cancelBox.w > exportBox.x ||
		summaryBox.y+summaryBox.h > exportBox.y || exportBox.x+exportBox.w > c.Size().Width || exportBox.y+exportBox.h > c.Size().Height ||
		export.Icon == nil || export.Importance != widget.HighImportance {
		t.Fatal("export summary or footer is misaligned", summaryBox, cancelBox, exportBox)
	}
	format.SetSelected("Paquete portable")
	var executable, packageName bool
	for _, object := range test.LaidOutObjects(c.Overlays().Top()) {
		if entry, ok := object.(*widget.Entry); ok {
			executable = executable || entry.PlaceHolder == "Vacío para usar el visor actual"
			packageName = packageName || entry.Text == "Estudios_Portables.zip"
		}
	}
	if !executable || !packageName {
		t.Fatal("portable format lost its executable or default filename")
	}
	test.Tap(cancel)
	if c.Overlays().Top() != nil {
		t.Fatal("Cancel did not close the export modal")
	}
	test.Tap(a.welcome.Languages[1])
	idle()
	a.library.ExportDialog(false)
	var title, selection bool
	for _, object := range test.LaidOutObjects(c.Overlays().Top()) {
		switch w := object.(type) {
		case *canvas.Text:
			title = title || w.Text == "Export selection"
		case *widget.Select:
			selection = selection || w.Selected == "Active study"
		case *components.CloseButton:
			closeButton = w
		}
	}
	if !title || !selection {
		t.Fatal("export modal did not load localized labels")
	}
	test.Tap(closeButton)
	if c.Overlays().Top() != nil {
		t.Fatal("the header close button did not dismiss the export modal")
	}
}
