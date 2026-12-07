package components

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

var ModalFolderIcon = modalIcon("modal-folder", "#FBBF24", "M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v9a1 1 0 0 1-1 1H4a1 1 0 0 1-1-1z")
var ModalPatientIcon = modalIcon("modal-patient", "#FBBF24", "M16 8a4 4 0 1 1-8 0 4 4 0 0 1 8 0zM4 21v-2a5 5 0 0 1 5-5h6a5 5 0 0 1 5 5v2")
var ModalBookmarkIcon = modalIcon("modal-bookmark", "#60A5FA", "M6 4h12v17l-6-4-6 4z")

var ModalUpIcon = modalIcon("modal-up", "#E5E7EB", "M12 19V4m-5 5 5-5 5 5M5 21h14")

const modalTrashPath = "M4 6h16m-11 0V3h6v3M6 6l1 15h10l1-15M10 10v7m4-7v7"

var modalTrashOnHover = modalIcon("modal-trash-hover", "#FFFFFF", modalTrashPath)

func modalIcon(name, stroke, path string) fyne.Resource {
	return fyne.NewStaticResource(name+".svg", []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="24" height="24" viewBox="0 0 24 24"><path d="`+path+`" fill="none" stroke="`+stroke+`" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`))
}

// ModalDangerButton keeps the native keyboard and activation behavior.
type ModalDangerButton struct {
	widget.Button
	hovered    bool
	normalIcon fyne.Resource
}

func NewModalDanger(label string, action func()) fyne.CanvasObject {
	icon := modalIcon("modal-trash", "#F87171", modalTrashPath)
	b := &ModalDangerButton{Button: widget.Button{Text: label, Icon: icon, Importance: widget.DangerImportance, OnTapped: action}, normalIcon: icon}
	b.ExtendBaseWidget(b)
	return container.NewThemeOverride(b, &modalTheme{role: "danger", hover: func() bool { return b.hovered }})
}

func (b *ModalDangerButton) MouseIn(e *desktop.MouseEvent) {
	b.hovered = true
	b.Icon = modalTrashOnHover
	b.Button.MouseIn(e)
}

func (b *ModalDangerButton) MouseOut() {
	b.hovered = false
	b.Icon = b.normalIcon
	b.Button.MouseOut()
}

func (b *ModalDangerButton) CreateRenderer() fyne.WidgetRenderer {
	return &dangerRenderer{WidgetRenderer: b.Button.CreateRenderer()}
}

type dangerRenderer struct{ fyne.WidgetRenderer }

func (r *dangerRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	bg := r.Objects()[0].(*canvas.Rectangle)
	bg.StrokeColor = color.NRGBA{R: 239, G: 68, B: 68, A: 115}
	bg.StrokeWidth = 1
	bg.Refresh()
}
