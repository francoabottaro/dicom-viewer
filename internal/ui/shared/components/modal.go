package components

import (
	"image/color"
	"unicode"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/shared/help"
)

// Modal uses Fyne's modal overlay for input and focus, with shared chrome.
type Modal struct {
	popup        *widget.PopUp
	window       fyne.Window
	hint         *fyne.Container
	closeHint    func()
	onClosed     func()
	prepareTitle func(float32)
}

func NewModal(win fyne.Window, title, closeLabel string, body, left, right fyne.CanvasObject, closed func()) *Modal {
	return NewModalWithIcon(win, title, closeLabel, nil, body, left, right, closed)
}

func NewModalWithIcon(win fyne.Window, title, closeLabel string, icon fyne.Resource, body, left, right fyne.CanvasObject, closed func()) *Modal {
	m := &Modal{window: win, onClosed: closed}
	heading := modalTitleText(title)
	close := NewCloseButton(closeLabel, m.Hide)
	closeView := container.NewThemeOverride(container.NewGridWrap(fyne.NewSquareSize(34), close), &modalTheme{role: "close", hover: func() bool { return close.hovered }})
	var titleView fyne.CanvasObject = heading
	if icon != nil {
		image := canvas.NewImageFromResource(icon)
		image.FillMode = canvas.ImageFillContain
		image.SetMinSize(fyne.NewSquareSize(22))
		lines := container.New(layout.NewCustomPaddedVBoxLayout(1), heading)
		titleView = container.NewHBox(image, lines)
		m.prepareTitle = func(width float32) {
			gutters := 32 + closeView.MinSize().Width + image.MinSize().Width + 2*theme.Padding()
			lines.Objects = wrapModalTitle(title, max(1, width-gutters))
			lines.Refresh()
		}
	}
	header := container.NewBorder(nil, nil, titleView, closeView)
	footer := container.NewBorder(nil, nil, left, right)
	view := container.NewBorder(container.NewVBox(modalPad(header, 9), modalRule()),
		container.NewVBox(modalRule(), modalPad(footer, 12)), nil, nil, modalPad(body, 14))
	m.hint = container.NewWithoutLayout()
	card := modalSurface(view, modalColor(0x16171a), modalColor(0x2a2d34), 12)
	content := container.NewThemeOverride(container.NewStack(card, m.hint), &modalTheme{})
	m.popup = widget.NewModalPopUp(content, win.Canvas())
	// Scope the popup itself so its stock background doesn't fill the corners.
	container.NewThemeOverride(m.popup, &modalTheme{role: "chrome"})
	return m
}

func (m *Modal) Show(size fyne.Size) {
	_, available := m.window.Canvas().InteractiveArea()
	if m.prepareTitle != nil {
		m.prepareTitle(min(size.Width, available.Width-24))
	}
	minimum := m.popup.MinSize()
	m.popup.Resize(fyne.NewSize(min(available.Width, max(minimum.Width, min(size.Width, available.Width-24))),
		min(available.Height, max(minimum.Height, min(size.Height, available.Height-24)))))
	m.popup.Show()
}

func modalTitleText(title string) *canvas.Text {
	text := canvas.NewText(title, modalColor(0xf5f6f8))
	text.TextStyle.Bold = true
	text.TextSize = 17
	return text
}

func wrapModalTitle(title string, width float32) []fyne.CanvasObject {
	prototype := modalTitleText(title)
	runes := []rune(title)
	var lines []fyne.CanvasObject
	for len(runes) > 0 {
		end, space := 0, 0
		for end < len(runes) && fyne.MeasureText(string(runes[:end+1]), prototype.TextSize, prototype.TextStyle).Width <= width {
			if unicode.IsSpace(runes[end]) {
				space = end
			}
			end++
		}
		if end < len(runes) && space > 0 {
			end = space
		}
		end = max(1, end)
		lines = append(lines, modalTitleText(string(runes[:end])))
		runes = runes[end:]
		for len(runes) > 0 && unicode.IsSpace(runes[0]) {
			runes = runes[1:]
		}
	}
	return lines
}

func (m *Modal) Hide() {
	if !m.popup.Visible() {
		return
	}
	if m.closeHint != nil {
		m.closeHint()
	}
	m.popup.Hide()
	if m.onClosed != nil {
		m.onClosed()
	}
}

// BindTooltip keeps the navigation label in the popup's inert content layer.
func (m *Modal) BindTooltip(button *PillButton, label string) {
	var controller *help.Controller
	controller = help.New(help.DefaultDelay, help.DefaultExit, func(id uint64, text string) {
		fyne.Do(func() {
			if !m.popup.Visible() || !controller.Current(id) {
				return
			}
			m.hint.Objects = nil
			if text != "" {
				hint := modalSurface(modalPad(widget.NewLabel(text), 0), modalColor(0x22252b), modalColor(0x3c4555), 6)
				driver := fyne.CurrentApp().Driver()
				at := driver.AbsolutePositionForObject(button).Subtract(driver.AbsolutePositionForObject(m.popup))
				hint.Move(at.AddXY(0, button.Size().Height+3))
				hint.Resize(hint.MinSize())
				m.hint.Objects = []fyne.CanvasObject{hint}
			}
			canvas.Refresh(m.hint)
		})
	})
	m.closeHint = controller.Close
	button.BindHelp(label, func(key string, immediate bool) {
		if immediate {
			controller.Immediate(key)
		} else {
			controller.Hover(key)
		}
	}, controller.Leave)
}

func modalPad(content fyne.CanvasObject, vertical float32) fyne.CanvasObject {
	return container.New(layout.NewCustomPaddedLayout(vertical, vertical, 16, 16), content)
}

func modalRule() fyne.CanvasObject {
	line := canvas.NewRectangle(modalColor(0x262930))
	line.SetMinSize(fyne.NewSize(1, 1))
	return line
}

func modalColor(value uint32) color.Color {
	return color.NRGBA{R: uint8(value >> 16), G: uint8(value >> 8), B: uint8(value), A: 255}
}

func modalSurface(content fyne.CanvasObject, fill, stroke color.Color, radius float32) *fyne.Container {
	bg := canvas.NewRectangle(fill)
	bg.StrokeColor, bg.CornerRadius = stroke, radius
	if stroke != color.Transparent {
		bg.StrokeWidth = 1
	}
	return container.NewStack(bg, content)
}

func ModalPanel(content fyne.CanvasObject) fyne.CanvasObject {
	inset := container.New(layout.NewCustomPaddedLayout(4, 4, 4, 4), content)
	return modalSurface(inset, modalColor(0x111215), modalColor(0x262930), 10)
}

func ModalPreview(content fyne.CanvasObject) fyne.CanvasObject {
	inset := container.New(layout.NewCustomPaddedLayout(4, 4, 4, 4), content)
	return modalSurface(inset, modalColor(0x111215), modalColor(0x2c3038), 8)
}

func ModalBadge(text string, icon fyne.Resource) fyne.CanvasObject {
	label := widget.NewLabel(text)
	label.Truncation = fyne.TextTruncateEllipsis
	var content fyne.CanvasObject = label
	if icon != nil {
		content = container.NewBorder(nil, nil, widget.NewIcon(icon), nil, label)
	}
	badge := modalSurface(container.New(layout.NewCustomPaddedLayout(0, 0, 8, 8), content), modalColor(0x22252b), color.Transparent, 20)
	// The badge fits its content unless shortened by its form column.
	return container.New(&badgeLayout{label: label, icon: icon != nil}, badge)
}

func ModalPill(label *widget.Label) fyne.CanvasObject {
	return ModalPillWithIcon(label, nil)
}

func ModalPillWithIcon(label *widget.Label, icon fyne.Resource) fyne.CanvasObject {
	var content fyne.CanvasObject = label
	if icon != nil {
		content = container.NewHBox(widget.NewIcon(icon), label)
	}
	return modalSurface(container.New(layout.NewCustomPaddedLayout(0, 0, 5, 5), content),
		modalColor(0x22252b), color.Transparent, 15)
}

type badgeLayout struct {
	label *widget.Label
	icon  bool
}

func (l *badgeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size { return objects[0].MinSize() }
func (l *badgeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	text := fyne.MeasureText(l.label.Text, theme.TextSize(), fyne.TextStyle{}).Width
	padding := float32(31)
	if l.icon {
		padding += 24
	}
	objects[0].Resize(fyne.NewSize(min(size.Width, text+padding), size.Height))
}

func ModalCaption(label *widget.Label) fyne.CanvasObject {
	return container.NewThemeOverride(label, &modalTheme{role: "caption"})
}

func ModalCheck(check *widget.Check) fyne.CanvasObject {
	return container.NewThemeOverride(check, &modalTheme{role: "check"})
}

func ModalLocations(selectWidget *widget.Select) fyne.CanvasObject {
	bookmark := NewPillButton("", ModalBookmarkIcon, func() { selectWidget.Tapped(&fyne.PointEvent{}) })
	bookmark.AccessibleName = selectWidget.PlaceHolder
	bookmark.Importance = widget.LowImportance
	control := container.NewThemeOverride(container.NewBorder(nil, nil, bookmark, nil, selectWidget), &modalTheme{role: "locations"})
	return modalSurface(control, modalColor(0x2a2d34), color.Transparent, 8)
}

type modalTheme struct {
	role  string
	hover func() bool
}

func (t *modalTheme) base() fyne.Theme                        { return fyne.CurrentApp().Settings().Theme() }
func (t *modalTheme) Font(s fyne.TextStyle) fyne.Resource     { return t.base().Font(s) }
func (t *modalTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.base().Icon(n) }
func (t *modalTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameButtonRadius:
		return 8
	case theme.SizeNameInputBorder:
		return 1
	case theme.SizeNameText:
		if t.role == "close" {
			return 19
		}
	}
	return t.base().Size(n)
}
func (t *modalTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	switch n {
	case theme.ColorNameBackground:
		if t.role == "check" {
			return color.White
		}
	case theme.ColorNameOverlayBackground:
		if t.role == "chrome" {
			return color.Transparent
		}
		return modalColor(0x16171a)
	case theme.ColorNameForeground:
		if t.role == "caption" || t.role == "close" {
			if t.hover != nil && t.hover() {
				return modalColor(0xffffff)
			}
			return modalColor(0x9ca3af)
		}
	case theme.ColorNameError:
		if t.role == "danger" {
			if t.hover() {
				return modalColor(0x9c252b)
			}
			return color.NRGBA{R: 239, G: 68, B: 68, A: 36}
		}
	case theme.ColorNameForegroundOnError:
		if t.role == "danger" {
			if t.hover() {
				return color.White
			}
			return modalColor(0xf87171)
		}
	case theme.ColorNameButton:
		return modalColor(0x2a2d34)
	case theme.ColorNameInputBackground:
		if t.role == "locations" {
			return color.Transparent
		}
		return modalColor(0x111215)
	case theme.ColorNameInputBorder:
		return modalColor(0x353941)
	case theme.ColorNameFocus:
		if t.role == "locations" {
			return modalColor(0x334865)
		}
		return modalColor(0x3b82f6)
	case theme.ColorNamePrimary:
		return modalColor(0x2563eb)
	case theme.ColorNameForegroundOnPrimary:
		return color.White
	case theme.ColorNameHover:
		return modalColor(0x343941)
	case theme.ColorNameSelection:
		return modalColor(0x263447)
	}
	return t.base().Color(n, theme.VariantDark)
}
