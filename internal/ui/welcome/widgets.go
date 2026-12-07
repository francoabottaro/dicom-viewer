package welcome

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/welcome/recents"
)

// Retain Check's keyboard and SetChecked behavior with a compact filter face.
type favoriteToggle struct {
	widget.Check
	icon    fyne.Resource
	caption string
	surface *canvas.Rectangle
	label   *canvas.Text
	focused bool
}

func newFavoriteToggle(icon fyne.Resource, changed func(bool)) *favoriteToggle {
	t := &favoriteToggle{Check: widget.Check{OnChanged: changed}, icon: icon}
	t.ExtendBaseWidget(t)
	return t
}
func (t *favoriteToggle) CreateRenderer() fyne.WidgetRenderer {
	t.surface = canvas.NewRectangle(color.Transparent)
	t.surface.CornerRadius = 6
	t.surface.StrokeWidth = 1
	t.label = canvas.NewText(t.caption, color.Transparent)
	t.label.TextSize = newWelcomeTheme("filter").Size(theme.SizeNameText)
	icon := canvas.NewImageFromResource(t.icon)
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSquareSize(13))
	body := container.New(layout.NewCustomPaddedLayout(4, 4, 7, 7),
		container.New(layout.NewCustomPaddedHBoxLayout(4), icon, t.label))
	r := &favoriteToggleRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(t.surface, body)), toggle: t, icon: icon}
	r.Refresh()
	return r
}

type favoriteToggleRenderer struct {
	fyne.WidgetRenderer
	toggle *favoriteToggle
	icon   *canvas.Image
}

func (r *favoriteToggleRenderer) Refresh() {
	t := r.toggle
	th, variant := newWelcomeTheme("filter"), theme.VariantDark
	t.label.Text = t.caption
	t.label.Color = th.Color(theme.ColorNamePlaceHolder, variant)
	t.surface.FillColor = th.Color(theme.ColorNameButton, variant)
	t.surface.StrokeColor = th.Color(theme.ColorNameSeparator, variant)
	if t.Checked {
		t.label.Color = th.Color(welcomeActiveText, variant)
		t.surface.FillColor = th.Color(theme.ColorNameSelection, variant)
	}
	if t.Checked || t.focused {
		t.surface.StrokeColor = th.Color(theme.ColorNamePrimary, variant)
	}
	if t.icon == nil {
		r.icon.Hide()
	} else {
		r.icon.Resource = t.icon
		r.icon.Show()
		r.icon.Refresh()
	}
	t.label.Refresh()
	t.surface.Refresh()
	r.WidgetRenderer.Refresh()
}

func (t *favoriteToggle) FocusGained()                           { t.focused = true; t.Check.FocusGained() }
func (t *favoriteToggle) FocusLost()                             { t.focused = false; t.Check.FocusLost() }
func (t *favoriteToggle) AccessibilityLabel() string             { return t.Text }
func (t *favoriteToggle) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleButton }

// A thin border defines the compact toolbar controls without a heavy card.
func outlined(content fyne.CanvasObject) fyne.CanvasObject {
	return bordered(content, "control")
}

func badge(content fyne.CanvasObject) fyne.CanvasObject {
	return bordered(content, "badge")
}

func bordered(content fyne.CanvasObject, role string) fyne.CanvasObject {
	s := newWelcomeSurface(content)
	s.outline = true
	return container.NewThemeOverride(s, newWelcomeTheme(role))
}

// Keep the virtual list's navigation and selection; only row drawing and hover
// are customized. Buttons forward hover so the outline surrounds the whole row.
type RecentRow struct {
	widget.BaseWidget
	onTap           func()
	onSecondary     func(fyne.Position)
	preview         *canvas.Image
	thumbnail       fyne.CanvasObject
	study           *fyne.Container
	groupHeading    *fyne.Container
	groupArrow      *canvas.Image
	groupName       *widget.Label
	groupCount      *widget.Label
	groupAccess     *widget.Label
	modality        *widget.Label
	modalityBadge   fyne.CanvasObject
	name            *widget.Label
	date            *widget.Label
	indent          *canvas.Rectangle
	divider         *canvas.Rectangle
	Star, Edit      *RecentAction
	frame           *canvas.Rectangle
	id              widget.ListItemID
	hovered, active bool
	group, indented bool
}

func newRecentRow() *RecentRow {
	r := &RecentRow{id: -1}
	r.ExtendBaseWidget(r)
	r.preview = canvas.NewImageFromResource(theme.FileImageIcon())
	r.preview.FillMode = canvas.ImageFillContain
	r.preview.SetMinSize(fyne.NewSquareSize(26))
	r.thumbnail = container.NewCenter(outlined(container.NewPadded(r.preview)))
	r.name = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	r.name.Truncation = fyne.TextTruncateEllipsis
	r.date = widget.NewLabel("")
	r.date.Truncation = fyne.TextTruncateEllipsis
	r.date.Importance = widget.LowImportance
	r.date.SizeName = welcomeMetaText
	r.modality = widget.NewLabelWithStyle("", fyne.TextAlignCenter, fyne.TextStyle{Bold: true})
	r.modality.SizeName = welcomeMetaText
	r.modalityBadge = badge(r.modality)
	meta := container.NewBorder(nil, nil, r.modalityBadge, nil, r.date)
	r.study = container.New(layout.NewCustomPaddedVBoxLayout(0), r.name, meta)
	r.groupArrow = canvas.NewImageFromResource(recents.ChevronRight)
	r.groupArrow.FillMode = canvas.ImageFillContain
	r.groupArrow.SetMinSize(fyne.NewSquareSize(10))
	r.groupName = widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	r.groupName.SizeName = welcomeGroupText
	r.groupName.Truncation = fyne.TextTruncateEllipsis
	r.groupCount = widget.NewLabel("")
	r.groupCount.SizeName, r.groupCount.Importance = welcomeMetaText, widget.LowImportance
	r.groupAccess = widget.NewLabel("")
	r.groupAccess.SizeName, r.groupAccess.Importance = welcomeMetaText, widget.LowImportance
	r.groupHeading = container.New(patientHeaderLayout{name: r.groupName},
		r.groupArrow, r.groupName, badge(r.groupCount), r.groupAccess)
	r.indent = canvas.NewRectangle(color.Transparent)
	r.indent.SetMinSize(fyne.NewSize(14, 1))
	r.divider = canvas.NewRectangle(color.Transparent)
	r.divider.SetMinSize(fyne.NewSize(1, 1))
	r.Star = newRecentAction(r, recents.RecentStar(false))
	r.Edit = newRecentAction(r, recents.PencilIcon)
	return r
}
func (r *RecentRow) CreateRenderer() fyne.WidgetRenderer {
	r.frame = canvas.NewRectangle(color.Transparent)
	r.frame.SetMinSize(fyne.NewSize(120, 28))
	text := container.NewStack(r.study, r.groupHeading)
	buttons := container.New(layout.NewCustomPaddedHBoxLayout(5),
		container.NewThemeOverride(r.Star, newWelcomeTheme("action")),
		container.NewThemeOverride(r.Edit, newWelcomeTheme("action")))
	body := container.NewBorder(nil, nil, container.NewHBox(r.indent, r.thumbnail), buttons, text)
	padded := container.New(layout.NewCustomPaddedLayout(5, 3, 17, 17), body)
	r.updateFrame()
	return widget.NewSimpleRenderer(container.NewThemeOverride(container.NewStack(r.frame, container.NewBorder(nil, r.divider, nil, nil, padded)), newWelcomeTheme("row")))
}

// Welcome stacks flush bands around the list's native scroll area.
type welcomeLayout struct{}

func (welcomeLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	top, list, footer := objects[0], objects[1], objects[2]
	topHeight, footerHeight := top.MinSize().Height, footer.MinSize().Height
	top.Resize(fyne.NewSize(size.Width, topHeight))
	list.Move(fyne.NewPos(0, topHeight))
	list.Resize(fyne.NewSize(size.Width, max(0, size.Height-topHeight-footerHeight)))
	footer.Move(fyne.NewPos(0, size.Height-footerHeight))
	footer.Resize(fyne.NewSize(size.Width, footerHeight))
}

func (welcomeLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	for _, object := range objects {
		item := object.MinSize()
		size.Width = max(size.Width, item.Width)
		size.Height += item.Height
	}
	return size
}

type patientHeaderLayout struct {
	name *widget.Label
}

func (l patientHeaderLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	nameWidth := fyne.MeasureText(l.name.Text, l.name.Theme().Size(welcomeGroupText), l.name.TextStyle).Width + 14
	nameWidth = min(nameWidth, max(0, size.Width-l.MinSize(objects).Width+objects[1].MinSize().Width))
	var x float32
	for _, object := range objects {
		if !object.Visible() {
			continue
		}
		item := object.MinSize()
		if object == l.name {
			item.Width = nameWidth
		}
		object.Move(fyne.NewPos(x, (size.Height-item.Height)/2))
		object.Resize(item)
		x += item.Width + 4
	}
}

func (l patientHeaderLayout) MinSize(objects []fyne.CanvasObject) fyne.Size {
	var size fyne.Size
	visible := 0
	for _, object := range objects {
		if !object.Visible() {
			continue
		}
		visible++
		item := object.MinSize()
		size.Width += item.Width
		size.Height = max(size.Height, item.Height)
	}
	size.Width += 4 * float32(max(0, visible-1))
	return size
}

func (r *RecentRow) updateFrame() {
	if r.frame == nil {
		return
	}
	th := newWelcomeTheme("row")
	variant := theme.VariantDark
	r.frame.FillColor = color.Transparent
	r.divider.FillColor = th.Color(theme.ColorNameSeparator, variant)
	if r.hovered || r.active {
		r.frame.FillColor = th.Color(theme.ColorNameHover, variant)
		r.divider.FillColor = th.Color(theme.ColorNamePlaceHolder, variant)
	}
	r.divider.Refresh()
	r.frame.Refresh()
}

func (r *RecentRow) Refresh() {
	if r.indented {
		r.indent.Show()
	} else {
		r.indent.Hide()
	}
	r.updateFrame()
	r.BaseWidget.Refresh()
}
func (r *RecentRow) hover(on bool) {
	if r.hovered != on {
		r.hovered = on
		r.Refresh()
	}
}
func (r *RecentRow) MouseIn(*desktop.MouseEvent)    { r.hover(true) }
func (r *RecentRow) MouseMoved(*desktop.MouseEvent) { r.hover(true) }
func (r *RecentRow) MouseOut()                      { r.hover(false) }

type RecentAction struct {
	widget.Button
	row   *RecentRow
	label string
}

func newRecentAction(row *RecentRow, icon fyne.Resource) *RecentAction {
	b := &RecentAction{Button: widget.Button{Icon: icon, Importance: widget.LowImportance}, row: row}
	b.ExtendBaseWidget(b)
	return b
}
func (b *RecentAction) AccessibilityLabel() string { return b.label }

func (b *RecentAction) MouseIn(e *desktop.MouseEvent)    { b.row.hover(true); b.Button.MouseIn(e) }
func (b *RecentAction) MouseMoved(e *desktop.MouseEvent) { b.row.hover(true); b.Button.MouseMoved(e) }
func (b *RecentAction) MouseOut()                        { b.row.hover(false); b.Button.MouseOut() }

func (r *RecentRow) Tapped(*fyne.PointEvent) {
	if r.onTap != nil {
		r.onTap()
	}
}

// Paint only a flat theme-aware surface, including the standalone launcher.
type welcomeSurface struct {
	widget.BaseWidget
	content    fyne.CanvasObject
	background *canvas.Rectangle
	outline    bool
}

func newWelcomeSurface(content fyne.CanvasObject) *welcomeSurface {
	s := &welcomeSurface{content: content}
	s.ExtendBaseWidget(s)
	return s
}
func (s *welcomeSurface) CreateRenderer() fyne.WidgetRenderer {
	s.background = canvas.NewRectangle(s.Theme().Color(theme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant()))
	if s.outline {
		s.background.CornerRadius = s.Theme().Size(theme.SizeNameButtonRadius)
		s.background.StrokeWidth = 1
		s.background.StrokeColor = s.Theme().Color(theme.ColorNameSeparator, theme.VariantDark)
	}
	return &welcomeSurfaceRenderer{WidgetRenderer: widget.NewSimpleRenderer(container.NewStack(s.background, s.content)), surface: s}
}

type welcomeSurfaceRenderer struct {
	fyne.WidgetRenderer
	surface *welcomeSurface
}

func (r *welcomeSurfaceRenderer) Refresh() {
	r.surface.background.FillColor = r.surface.Theme().Color(theme.ColorNameBackground, fyne.CurrentApp().Settings().ThemeVariant())
	if r.surface.outline {
		r.surface.background.StrokeColor = r.surface.Theme().Color(theme.ColorNameSeparator, theme.VariantDark)
	}
	r.surface.background.Refresh()
	r.WidgetRenderer.Refresh()
}

// The entire filter button is interactive and retains keyboard focus.
func (t *favoriteToggle) Tapped(*fyne.PointEvent) {
	if t.Disabled() {
		return
	}
	if c := fyne.CurrentApp().Driver().CanvasForObject(t); c != nil {
		c.Focus(t)
	}
	t.SetChecked(!t.Checked)
}

func (r *RecentRow) TappedSecondary(e *fyne.PointEvent) {
	if r.onSecondary != nil {
		r.onSecondary(e.AbsolutePosition)
	}
}

// Only the root background handles secondary clicks. Passive row decoration
// must leave mouse activation to the list row.
type welcomeMenuSurface struct {
	welcomeSurface
	secondary func()
}

func (s *welcomeMenuSurface) TappedSecondary(*fyne.PointEvent) { s.secondary() }
