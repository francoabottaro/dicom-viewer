package picker

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

// Selection and navigation are separate native events, without a click timer.
type Row struct {
	widget.BaseWidget
	label               *widget.Label
	icon                *widget.Icon
	selectRow, activate func()
}

func newRow() *Row {
	r := &Row{label: widget.NewLabel(""), icon: widget.NewIcon(theme.FileIcon())}
	r.label.Truncation = fyne.TextTruncateEllipsis
	r.ExtendBaseWidget(r)
	return r
}
func (r *Row) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewBorder(nil, nil, r.icon, nil, r.label))
}
func (r *Row) Tapped(*fyne.PointEvent) {
	if r.selectRow != nil {
		r.selectRow()
	}
}
func (r *Row) DoubleTapped(*fyne.PointEvent) {
	if r.activate != nil {
		r.activate()
	}
}

// Name returns the displayed directory entry.
func (r *Row) Name() string { return r.label.Text }
