package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

type ScrollViewport struct {
	widget.BaseWidget
	scroll  *container.Scroll
	changed func()
}

func (v *ScrollViewport) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(v.scroll)
}

func (v *ScrollViewport) Resize(size fyne.Size) {
	changed := v.Size() != size
	v.BaseWidget.Resize(size)
	if changed && v.changed != nil {
		v.changed()
	}
}

func NewScrollViewport(scroll *container.Scroll, changed func()) *ScrollViewport {
	v := &ScrollViewport{scroll: scroll, changed: changed}
	v.ExtendBaseWidget(v)
	return v
}
