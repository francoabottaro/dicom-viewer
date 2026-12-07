package shell

import (
	"image/color"
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

const menuMaxWidth = 340

type menuPanel struct {
	view    *fyne.Container
	scroll  *container.Scroll
	rows    *fyne.Container
	buttons []*components.PillButton
	trigger *components.PillButton
}

// Keep the panels in one overlay so Fyne hit-tests both the parent and the
// cascade. Replacing PopUp.Content left the renderer's original child in its
// object tree. Stacking independent PopUps would put a dismiss surface over
// the parent and prevent its rows from receiving clicks.
type menuCascade struct {
	app           *Desktop
	overlay       *fyne.Container
	backdrop      *menuBackdrop
	panels        []*menuPanel
	at            fyne.Position
	fallback      string
	context       bool
	toolbar       bool
	presets       bool
	studies       bool
	onClosed      func()
	targetCurrent func() bool
}

func (a *Desktop) showHelpMenu(menu *fyne.Menu, at fyne.Position) {
	a.showHelpMenuFor(menu, at, "")
}

func (a *Desktop) showHelpMenuFor(menu *fyne.Menu, at fyne.Position, fallback string) {
	a.showMenuCascade(menu, at, fallback, false)
}

func (a *Desktop) showMenuCascade(menu *fyne.Menu, at fyne.Position, fallback string, context bool) {
	a.openMenuCascade(menu, at, fallback, context, false)
}

func (a *Desktop) showToolbarMenu(menu *fyne.Menu, at fyne.Position) *menuCascade {
	return a.openMenuCascade(menu, at, "", false, true)
}

func (a *Desktop) openMenuCascade(menu *fyne.Menu, at fyne.Position, fallback string, context, toolbar bool) *menuCascade {
	if len(menu.Items) == 0 {
		return nil
	}
	if a.helpMenu != nil {
		a.helpMenu.Hide()
	}
	if toolbar || context {
		if a.helpDelay != nil {
			a.helpDelay.Immediate("")
		}
		a.renderHelp("")
	}
	m := &menuCascade{app: a, at: at, fallback: fallback, context: context, toolbar: toolbar, presets: menu.Label == "Presets", studies: menu.Label == studyMenuKey}
	m.backdrop = &menuBackdrop{menu: m}
	m.backdrop.ExtendBaseWidget(m.backdrop)
	m.overlay = container.New(m, m.backdrop)
	m.addPanel(menu, nil)
	a.helpMenu = m
	c := a.win.Canvas()
	origin, size := c.InteractiveArea()
	m.overlay.Move(origin)
	m.overlay.Resize(size)
	c.Overlays().Add(m.overlay)
	a.refreshHelp()
	return m
}

func (m *menuCascade) addPanel(menu *fyne.Menu, trigger *components.PillButton) {
	styled := m.toolbar || m.context
	panel := &menuPanel{rows: container.NewVBox(), trigger: trigger}
	if styled {
		panel.rows = container.New(layout.NewCustomPaddedVBoxLayout(1))
	}
	style := contextStyle(m.app.fyne.Settings())
	for _, entry := range menu.Items {
		if styled && menu.Label == "LUT" && entry.Label == "Opciones avanzadas" {
			panel.rows.Add(widget.NewSeparator())
		}
		if entry.IsSeparator {
			panel.rows.Add(widget.NewSeparator())
			continue
		}
		label, key := m.app.tr(entry.Label), entry.Label
		if styled {
			label = toolbarDropdownLabel(menu.Label, entry, m.app.tr)
		}
		if m.studies && entry.Icon != nil {
			label = entry.Label
		}
		if entry.Checked && !styled {
			label = "✓ " + label
		}
		if entry.ChildMenu != nil && !styled {
			label += "  ›"
		}
		icon := entry.Icon
		var swatch bool
		if styled {
			icon, swatch = m.toolbarRowIcon(menu.Label == "LUT" && entry.ChildMenu == nil, key, icon)
		}
		if name := contextIcons[key]; m.context && icon == nil && name != "" {
			icon = actionIcon(name)
		}
		if descriptions[key] == "" && m.fallback != "" {
			key = m.fallback
		}
		var row *components.PillButton
		row = components.NewPillButton(label, icon, func() {
			if m.targetCurrent != nil && !m.targetCurrent() {
				m.Hide()
				return
			}
			if entry.ChildMenu != nil {
				m.closeAfter(panel)
				m.addPanel(entry.ChildMenu, row)
				m.app.refreshHelp()
				return
			}
			m.Hide()
			if entry.Action != nil {
				entry.Action()
			}
		})
		row.Alignment = widget.ButtonAlignLeading
		row.OnEscape = m.back
		if styled {
			row.HelpKey = key
		} else {
			m.app.bindHelp(row, key)
		}
		if entry.Disabled {
			row.Disable()
		}
		panel.buttons = append(panel.buttons, row)
		if styled {
			rowStyle := toolbarDropdownTheme{contextMenuTheme: style, checked: entry.Checked, destructive: key == "Borrar marcas", swatch: swatch || key == "Restaurar"}
			panel.rows.Add(menuRow(row, entry.ChildMenu != nil, entry.Checked, rowStyle))
		} else {
			panel.rows.Add(row)
		}
	}
	panel.scroll = container.NewVScroll(panel.rows)
	panel.scroll.OnScrolled = func(fyne.Position) {
		m.closeAfter(panel)
		m.app.leaveHelp()
	}
	th, variant := fyne.CurrentApp().Settings().Theme(), fyne.CurrentApp().Settings().ThemeVariant()
	background := canvas.NewRectangle(th.Color(theme.ColorNameOverlayBackground, variant))
	background.CornerRadius = th.Size(theme.SizeNamePopupRadius)
	if styled {
		background.FillColor = uitheme.RGB(0x1a1c20)
		background.StrokeColor = uitheme.RGB(0x2c3038)
		background.StrokeWidth, background.CornerRadius = 1, 7
	}
	if styled {
		shadow := canvas.NewRectangle(color.Transparent)
		shadow.StrokeWidth, shadow.CornerRadius = 3, 8
		shadow.StrokeColor = color.NRGBA{A: 30}
		inset := container.New(layout.NewCustomPaddedLayout(6, 6, 6, 6), panel.scroll)
		panel.view = container.NewStack(shadow, background, inset)
	} else {
		panel.view = container.NewStack(background, container.NewPadded(panel.scroll))
	}
	m.panels = append(m.panels, panel)
	m.overlay.Add(panel.view)
	canvas.Refresh(m.overlay)
}

func (m *menuCascade) Visible() bool { return m.app.win.Canvas().Overlays().Top() == m.overlay }

func (m *menuCascade) Hide() {
	c := m.app.win.Canvas()
	if !slices.Contains(c.Overlays().List(), fyne.CanvasObject(m.overlay)) {
		m.notifyClosed()
		return
	}
	if m.Visible() && c.Focused() != nil {
		c.Unfocus()
	}
	c.Overlays().Remove(m.overlay)
	m.notifyClosed()
	m.app.refreshHelp()
}

func (m *menuCascade) notifyClosed() {
	if closed := m.onClosed; closed != nil {
		m.onClosed = nil
		closed()
	}
}

func (m *menuCascade) back() {
	if len(m.panels) <= 1 {
		m.Hide()
		m.app.leaveHelp()
		return
	}
	trigger := m.panels[len(m.panels)-1].trigger
	m.closeAfter(m.panels[len(m.panels)-2])
	m.app.win.Canvas().Focus(trigger)
	m.app.refreshHelp()
}

func (m *menuCascade) closeAfter(panel *menuPanel) {
	last := slices.Index(m.panels, panel)
	if last < 0 || last == len(m.panels)-1 {
		return
	}
	c := m.app.win.Canvas()
	focused, _ := c.Focused().(fyne.CanvasObject)
	removed := m.panels[last+1:]
	m.panels = m.panels[:last+1]
	for _, child := range removed {
		for _, row := range child.buttons {
			if row == focused {
				c.Unfocus()
				break
			}
		}
		m.overlay.Remove(child.view)
	}
	canvas.Refresh(m.overlay)
}

func (*menuCascade) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.Size{} }

func (m *menuCascade) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	m.backdrop.Resize(size)
	room := size
	position := m.app.fyne.Driver().AbsolutePositionForObject
	origin, _ := m.app.win.Canvas().InteractiveArea()
	if m.app.footer != nil && m.app.footer.Visible() {
		room.Height = max(0, min(room.Height, position(m.app.footer).Y-origin.Y))
	}
	if m.app.tutorial != nil && m.app.tutorial.panel.Visible() {
		room.Height = max(0, min(room.Height, position(m.app.tutorial.panel).Y-origin.Y))
	}
	inset := theme.Padding()
	if m.toolbar || m.context {
		inset = 6
	}
	for i, panel := range m.panels {
		natural := panel.rows.MinSize().Add(fyne.NewSquareSize(2 * inset))
		if m.context || m.toolbar {
			natural.Width += 18
		}
		width := min(room.Width, float32(menuMaxWidth), max(float32(180), natural.Width))
		height := min(room.Height, natural.Height)
		anchor := m.at.Subtract(origin)
		if m.toolbar && i == 0 {
			height = min(height, max(0, room.Height-anchor.Y))
			if m.presets && m.app.sidebar != nil && m.app.sidebar.Visible() {
				right := position(m.app.sidebar).X + m.app.sidebar.Size().Width - origin.X
				anchor.X = max(anchor.X, right+inset)
				width = min(width, max(0, room.Width-anchor.X))
			}
		}
		at := menuAnchor(anchor, fyne.NewSize(width, height), room)
		if i > 0 {
			parent := m.panels[i-1].view
			rowY := position(panel.trigger).Y - origin.Y
			x, childWidth := cascadeSide(parent.Position().X, parent.Size().Width, width, room.Width)
			width = childWidth
			at = menuAnchor(fyne.NewPos(x, rowY-inset), fyne.NewSize(width, height), room)
		}
		panel.view.Move(at)
		panel.view.Resize(fyne.NewSize(width, height))
	}
}

func menuAnchor(at fyne.Position, menu, room fyne.Size) fyne.Position {
	return fyne.NewPos(max(0, min(at.X, room.Width-menu.Width)), max(0, min(at.Y, room.Height-menu.Height)))
}

func cascadeSide(parentX, parentWidth, desired, roomWidth float32) (x, width float32) {
	rightX := parentX + parentWidth
	right, left := max(0, roomWidth-rightX), parentX
	if right >= desired || right >= left && left < desired {
		return rightX, min(desired, right)
	}
	width = min(desired, left)
	return parentX - width, width
}

func (m *menuCascade) bounds() helpBounds {
	first := m.panels[0].view
	lo, hi := first.Position(), first.Position().AddXY(first.Size().Width, first.Size().Height)
	for _, panel := range m.panels[1:] {
		p, s := panel.view.Position(), panel.view.Size()
		lo = fyne.NewPos(min(lo.X, p.X), min(lo.Y, p.Y))
		hi = fyne.NewPos(max(hi.X, p.X+s.Width), max(hi.Y, p.Y+s.Height))
	}
	origin := m.overlay.Position().Subtract(m.app.fyne.Driver().AbsolutePositionForObject(m.app.helpView))
	return helpBounds{pos: lo.Add(origin), size: fyne.NewSize(hi.X-lo.X, hi.Y-lo.Y)}
}

type menuBackdrop struct {
	widget.BaseWidget
	menu *menuCascade
}

func (*menuBackdrop) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(canvas.NewRectangle(color.Transparent))
}

func (b *menuBackdrop) Tapped(e *fyne.PointEvent) {
	for _, panel := range b.menu.panels {
		p, s := panel.view.Position(), panel.view.Size()
		if e.Position.X >= p.X && e.Position.X < p.X+s.Width && e.Position.Y >= p.Y && e.Position.Y < p.Y+s.Height {
			return
		}
	}
	b.menu.back()
}

func (b *menuBackdrop) TappedSecondary(e *fyne.PointEvent) { b.Tapped(e) }
