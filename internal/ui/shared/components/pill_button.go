package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type PillButton struct {
	widget.Button
	Active, Primary bool
	Describe        func(string, bool)
	Leave           func()
	HelpKey         string
	AccessibleName  string
	OnEscape        func()
}

var _ desktop.Hoverable = (*PillButton)(nil)

func NewPillButton(name string, icon fyne.Resource, action func()) *PillButton {
	b := &PillButton{Button: widget.Button{Text: name, Icon: icon, OnTapped: action}}
	b.Primary = name == "Abrir"
	if b.Primary {
		b.Importance = widget.HighImportance
	}
	b.ExtendBaseWidget(b)
	return b
}

// BindHelp adds contextual help to a configured button without replacing its action.
func (b *PillButton) BindHelp(key string, describe func(string, bool), leave func()) {
	b.HelpKey, b.Describe, b.Leave = key, describe, leave
	action := b.OnTapped
	b.OnTapped = func() {
		if b.Describe != nil {
			b.Describe(b.HelpKey, true)
		}
		if action != nil {
			action()
		}
	}
}

type pillRenderer struct {
	fyne.WidgetRenderer
	button *PillButton
}

func (b *PillButton) MouseIn(e *desktop.MouseEvent) {
	b.Button.MouseIn(e)
	if b.Describe != nil {
		b.Describe(b.HelpKey, false)
	}
}

func (b *PillButton) MouseOut() {
	b.Button.MouseOut()
	if b.Leave != nil {
		b.Leave()
	}
}

func (b *PillButton) FocusGained() {
	b.Button.FocusGained()
	if b.Describe != nil {
		b.Describe(b.HelpKey, true)
	}
}

func (b *PillButton) AccessibilityLabel() string {
	if b.AccessibleName != "" {
		return b.AccessibleName
	}
	return b.Button.AccessibilityLabel()
}

func (b *PillButton) TypedKey(e *fyne.KeyEvent) {
	if e.Name == fyne.KeyEscape && b.OnEscape != nil {
		b.OnEscape()
		return
	}
	b.Button.TypedKey(e)
}

func (b *PillButton) CreateRenderer() fyne.WidgetRenderer {
	return &pillRenderer{WidgetRenderer: b.Button.CreateRenderer(), button: b}
}

func (r *pillRenderer) Refresh() {
	r.WidgetRenderer.Refresh()
	if r.button.Importance == widget.LowImportance {
		return
	}
	background := r.Objects()[0].(*canvas.Rectangle)
	background.StrokeWidth = 1
	background.StrokeColor = r.button.Theme().Color(theme.ColorNameInputBorder, fyne.CurrentApp().Settings().ThemeVariant())
	background.Refresh()
}
