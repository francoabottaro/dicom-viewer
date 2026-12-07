package shell

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

// PatientTabBar keeps an always-visible close button on each patient tab.
type PatientTabBar struct {
	widget.BaseWidget
	Items                      []*container.TabItem
	OnSelected, CloseIntercept func(*container.TabItem)
	selected                   *container.TabItem
	text                       func(string) string
	row                        *fyne.Container
	scroll                     *container.Scroll
	accessories                map[*container.TabItem]fyne.CanvasObject
}

func newPatientTabBar(text func(string) string) *PatientTabBar {
	b := &PatientTabBar{text: text, row: container.NewHBox(), accessories: make(map[*container.TabItem]fyne.CanvasObject)}
	b.scroll = container.NewHScroll(b.row)
	b.ExtendBaseWidget(b)
	return b
}
func (b *PatientTabBar) MinSize() fyne.Size {
	return fyne.NewSize(100, max(36, b.row.MinSize().Height))
}
func (b *PatientTabBar) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(b.scroll)
}
func (b *PatientTabBar) Selected() *container.TabItem { return b.selected }
func (b *PatientTabBar) SetAccessory(item *container.TabItem, object fyne.CanvasObject) {
	b.accessories[item] = object
	b.Refresh()
}
func (b *PatientTabBar) Select(item *container.TabItem) {
	if b.selected == item {
		return
	}
	b.selected = item
	b.Refresh()
	if b.OnSelected != nil {
		b.OnSelected(item)
	}
}
func (b *PatientTabBar) Append(item *container.TabItem) {
	b.Items = append(b.Items, item)
	if b.selected == nil {
		b.selected = item
	}
	b.Refresh()
}
func (b *PatientTabBar) Remove(item *container.TabItem) {
	delete(b.accessories, item)
	for i, p := range b.Items {
		if p == item {
			b.Items = append(b.Items[:i], b.Items[i+1:]...)
			break
		}
	}
	if b.selected == item {
		b.selected = nil
		if len(b.Items) > 0 {
			b.selected = b.Items[0]
		}
	}
	b.Refresh()
}
func (b *PatientTabBar) Refresh() {
	b.row.Objects = nil
	for _, item := range b.Items {
		selectButton := widget.NewButton(item.Text, func() { b.Select(item) })
		selectButton.Importance = widget.LowImportance
		closeButton := components.NewCloseButton(b.text("Cerrar"), func() {
			if b.CloseIntercept != nil {
				b.CloseIntercept(item)
			}
		})
		closeButton.Importance = widget.LowImportance
		ink := color.Color(color.Transparent)
		if item == b.selected {
			ink = uitheme.Accent
		}
		line := canvas.NewRectangle(ink)
		line.SetMinSize(fyne.NewSize(1, 1))
		var title fyne.CanvasObject = selectButton
		if item == b.selected {
			if accessory := b.accessories[item]; accessory != nil {
				title = container.NewHBox(selectButton, accessory)
			}
		}
		b.row.Objects = append(b.row.Objects, container.NewBorder(nil, line, nil, closeButton, title))
	}
	b.row.Refresh()
	b.BaseWidget.Refresh()
}
