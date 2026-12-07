package shell

import (
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

const (
	helpTooltipWidth = 300
	helpTextSize     = 12
	helpInsetX       = 10
	helpInsetY       = 6
	helpEdge         = 6
	helpGap          = 8
)

type helpBounds struct {
	pos  fyne.Position
	size fyne.Size
}

// The tooltip is the last child of the content stack, with no minimum size or
// input handlers. Unlike the old sign, it needs no reserved toolbar space.
type helpLayer struct {
	widget.BaseWidget
	card       *fyne.Container
	layer      *fyne.Container
	background *canvas.Rectangle
	text       string
	lines      [2]*canvas.Text
	lowPower   bool
	anchor     helpBounds
	menu       helpBounds
}

func newHelpLayer() *helpLayer {
	background := canvas.NewRectangle(uitheme.RGB(0x1d2b45))
	background.CornerRadius = 6
	background.StrokeWidth = 1
	background.StrokeColor = uitheme.RGB(0x47638b)
	ink := uitheme.RGB(0xf1f5ff)
	lines := [2]*canvas.Text{canvas.NewText("", ink), canvas.NewText("", ink)}
	for _, line := range lines {
		line.TextSize = helpTextSize
	}
	card := container.NewWithoutLayout(background, lines[0], lines[1])
	card.Hide()
	h := &helpLayer{card: card, layer: container.NewWithoutLayout(card), background: background, lines: lines}
	h.ExtendBaseWidget(h)
	return h
}

func (h *helpLayer) MinSize() fyne.Size                     { return fyne.Size{} }
func (h *helpLayer) AccessibilityLabel() string             { return h.text }
func (h *helpLayer) AccessibilityRole() fyne.AccessibleRole { return fyne.AccessibleRoleText }
func (h *helpLayer) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(h.layer)
}

func (h *helpLayer) Resize(size fyne.Size) {
	if h.Size() == size {
		return
	}
	h.BaseWidget.Resize(size)
	h.place()
}

func (h *helpLayer) setText(text string, anchor, menu helpBounds, lowPower bool) {
	if h.text == text && h.anchor == anchor && h.menu == menu && h.lowPower == lowPower {
		return
	}
	h.text, h.anchor, h.menu, h.lowPower = text, anchor, menu, lowPower
	h.place()
}

func (h *helpLayer) place() {
	room := h.Size()
	lineHeight := fyne.MeasureText("Ág", helpTextSize, fyne.TextStyle{}).Height
	if h.text == "" || room.Width <= 2*helpEdge+2*helpInsetX || room.Height < 2*helpEdge+2*helpInsetY+lineHeight {
		h.hideCard()
		return
	}
	width := min(room.Width-2*helpEdge, helpTooltipWidth, helpTextWidth(h.text)+2*helpInsetX)
	double := !h.lowPower && room.Height >= 2*helpEdge+2*helpInsetY+2*lineHeight
	lines := helpTextLines(h.text, width-2*helpInsetX, double)
	lineCount := float32(1)
	if lines[1] != "" {
		lineCount = 2
	}
	height := lineCount*lineHeight + 2*helpInsetY
	size := fyne.NewSize(width, height)
	pos, ok := helpPosition(h.anchor, h.menu, size, room)
	if !ok {
		h.hideCard()
		return
	}
	h.card.Move(pos)
	h.card.Resize(size)
	h.background.Resize(size)
	h.background.Refresh()
	for i, line := range h.lines {
		if lines[i] == "" {
			if line.Visible() {
				line.Hide()
			}
			continue
		}
		line.Text = lines[i]
		line.Move(fyne.NewPos(helpInsetX, helpInsetY+float32(i)*lineHeight))
		line.Refresh()
		line.Show()
	}
	h.card.Show()
	// Container.Show does not invalidate the canvas. Invalidate this layer so
	// the first tooltip appears even when nothing else is being redrawn.
	canvas.Refresh(h)
}

func (h *helpLayer) hideCard() {
	if h.card.Visible() {
		h.card.Hide()
		canvas.Refresh(h)
	}
}

func helpTextWidth(text string) float32 {
	return fyne.MeasureText(text, helpTextSize, fyne.TextStyle{}).Width
}

func helpTextLines(text string, width float32, double bool) [2]string {
	if helpTextWidth(text) <= width {
		return [2]string{text}
	}
	if !double {
		return [2]string{fitHelpText(text, width, "…")}
	}
	first := fitHelpText(text, width, "")
	if len(first) < len(text) && text[len(first)] != ' ' {
		if split := strings.LastIndexByte(first, ' '); split > 0 {
			first = first[:split]
		}
	}
	rest := strings.TrimSpace(text[len(first):])
	if helpTextWidth(rest) > width {
		rest = fitHelpText(rest, width, "…")
	}
	return [2]string{strings.TrimSpace(first), rest}
}

func fitHelpText(text string, width float32, suffix string) string {
	if helpTextWidth(suffix) > width {
		return ""
	}
	runes := []rune(text)
	low, high := 0, len(runes)
	for low < high {
		middle := (low + high + 1) / 2
		if helpTextWidth(string(runes[:middle])+suffix) <= width {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return strings.TrimSpace(string(runes[:low])) + suffix
}

func helpPosition(anchor, menu helpBounds, size, room fyne.Size) (fyne.Position, bool) {
	xMax, yMax := room.Width-size.Width-helpEdge, room.Height-size.Height-helpEdge
	x := min(xMax, max(helpEdge, anchor.pos.X))
	y := min(yMax, max(helpEdge, anchor.pos.Y+(anchor.size.Height-size.Height)/2))
	below := fyne.NewPos(x, anchor.pos.Y+anchor.size.Height+helpGap)
	above := fyne.NewPos(x, anchor.pos.Y-size.Height-helpGap)
	right := fyne.NewPos(anchor.pos.X+anchor.size.Width+helpGap, y)
	left := fyne.NewPos(anchor.pos.X-size.Width-helpGap, y)
	candidates := []fyne.Position{below, above, right, left}
	if !menu.size.IsZero() {
		// A menu lives above this content layer. Place its row's help just
		// outside the menu if the row's immediate surroundings are covered.
		candidates = append(candidates,
			fyne.NewPos(menu.pos.X+menu.size.Width+helpGap, y),
			fyne.NewPos(menu.pos.X-size.Width-helpGap, y),
			fyne.NewPos(x, menu.pos.Y+menu.size.Height+helpGap),
			fyne.NewPos(x, menu.pos.Y-size.Height-helpGap))
	}
	for _, at := range candidates {
		if at.X < helpEdge || at.X > xMax || at.Y < helpEdge || at.Y > yMax {
			continue
		}
		if menu.size.IsZero() || at.X+size.Width <= menu.pos.X || at.X >= menu.pos.X+menu.size.Width ||
			at.Y+size.Height <= menu.pos.Y || at.Y >= menu.pos.Y+menu.size.Height {
			return at, true
		}
	}
	return fyne.NewPos(x, min(yMax, max(helpEdge, below.Y))), menu.size.IsZero()
}
