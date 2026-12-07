package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

type shortcutKeycap struct {
	widget.BaseWidget
	window       fyne.Window
	key          string
	label        string
	capturing    bool
	focused      bool
	apply        func(fyne.KeyName) bool
	onCaptureEnd func()
}

func newShortcutKeycap(win fyne.Window, key, label string, apply func(fyne.KeyName) bool) *shortcutKeycap {
	k := &shortcutKeycap{window: win, key: key, label: label, apply: apply}
	k.ExtendBaseWidget(k)
	return k
}

func (k *shortcutKeycap) AccessibilityLabel() string { return k.label + ": " + k.displayKey() }

func (k *shortcutKeycap) displayKey() string {
	if k.key == "" {
		return "—"
	}
	return k.key
}

func (k *shortcutKeycap) Tapped(*fyne.PointEvent) {
	k.window.Canvas().Focus(k)
	k.capturing = true
	k.Refresh()
}

func (k *shortcutKeycap) FocusGained() {
	k.focused = true
	k.Refresh()
}

func (k *shortcutKeycap) FocusLost() {
	if k.capturing {
		k.onCaptureEnd()
	}
	k.capturing, k.focused = false, false
	k.Refresh()
}

func (*shortcutKeycap) TypedRune(rune) {}

func (*shortcutKeycap) TypedShortcut(fyne.Shortcut) {}

func (k *shortcutKeycap) TypedKey(e *fyne.KeyEvent) {
	if !k.capturing {
		if e.Name == fyne.KeyReturn || e.Name == fyne.KeyEnter || e.Name == fyne.KeySpace {
			k.Tapped(nil)
		}
		return
	}
	if e.Name == fyne.KeyEscape || k.apply(e.Name) {
		k.capturing = false
		k.onCaptureEnd()
		k.Refresh()
	}
}

type shortcutKeycapRenderer struct {
	fyne.WidgetRenderer
	keycap *shortcutKeycap
	frame  *canvas.Rectangle
	label  *canvas.Text
}

func (k *shortcutKeycap) CreateRenderer() fyne.WidgetRenderer {
	frame := canvas.NewRectangle(uitheme.RGB(0x22252b))
	frame.CornerRadius, frame.StrokeWidth = 7, 1
	text := canvas.NewText(k.displayKey(), uitheme.RGB(0xffffff))
	text.TextStyle.Monospace = true
	text.Alignment = fyne.TextAlignCenter
	text.TextSize = 17
	pencil := canvas.NewImageFromResource(actionIcon("pencil"))
	pencil.FillMode = canvas.ImageFillContain
	pencil.SetMinSize(fyne.NewSquareSize(14))
	right := container.New(layout.NewCustomPaddedLayout(0, 0, 0, 9), pencil)
	face := container.NewStack(frame, text, container.NewBorder(nil, nil, nil, right))
	view := container.NewGridWrap(fyne.NewSize(96, 34), face)
	r := &shortcutKeycapRenderer{WidgetRenderer: widget.NewSimpleRenderer(view), keycap: k, frame: frame, label: text}
	r.update()
	return r
}

func (r *shortcutKeycapRenderer) update() {
	k := r.keycap
	r.frame.StrokeColor = uitheme.RGB(0x373b47)
	if k.capturing || k.focused {
		r.frame.StrokeColor = uitheme.RGB(0x3b82f6)
	}
	r.label.Text = k.displayKey()
	if k.capturing {
		r.label.Text = "…"
	}
}

func (r *shortcutKeycapRenderer) Refresh() {
	r.update()
	r.frame.Refresh()
	r.label.Refresh()
}
