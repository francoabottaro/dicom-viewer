package pane

import (
	"image/color"
	"strconv"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/app/session"
	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/viewer2d/hud"
)

type Pane struct {
	widget.BaseWidget
	host                    *PaneHost
	Id                      int
	Item                    *filesystem.Item
	Navigation              FolderNavigation
	source                  *session.Frame
	Img                     *imaging.Image
	View                    viewport.View
	Window                  imaging.Window
	Display                 imaging.Display
	Invert, Manual          bool
	Marks                   []measurement.Mark
	markVisuals             []markVisual
	SelectedMark, DraftMark int
	Points                  []viewport.Point
	SuppressTap             bool
	Preview                 *viewport.Point
	Picture                 *canvas.Image
	Frame                   *canvas.Rectangle
	Overlay                 *fyne.Container
	Panel                   *fyne.Container
	Heading                 *widget.Label
	Version                 uint64
	lastRender              worker.RenderRequest
	RenderValid             bool
	Direction               int
	Hud                     *viewer.ViewportOverlay
	Pixel                   string
	cursor                  fyne.Position
	cursorInside            bool
}

func NewPane(host *PaneHost, id int) *Pane {
	p := &Pane{SelectedMark: -1, DraftMark: -1, host: host, Id: id, Picture: canvas.NewImageFromImage(nil), Frame: canvas.NewRectangle(color.Transparent), Overlay: container.NewWithoutLayout()}
	p.Picture.ScaleMode = canvas.ImageScalePixels
	p.Picture.FillMode = canvas.ImageFillContain
	p.Hud = viewer.NewViewportOverlay()
	p.Hud.Hide()
	p.Frame.StrokeWidth = 1
	p.ExtendBaseWidget(p)
	p.Heading = widget.NewLabel("")
	p.Heading.Truncation = fyne.TextTruncateEllipsis
	p.Heading.Hide()
	p.Panel = container.NewBorder(p.Heading, nil, nil, nil, p)
	return p
}
func (p *Pane) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(canvas.NewRectangle(color.Black), p.Picture, p.Overlay, p.Hud, p.Frame))
}
func (p *Pane) Resize(sz fyne.Size) {
	changed := p.Size() != sz
	p.BaseWidget.Resize(sz)
	if changed && p.Item != nil {
		p.Draw()
	}
}
func (p *Pane) Key() string { return "pane" + strconv.Itoa(p.Id) }
func (p *Pane) Clear() {
	p.resetSource(false)
}

// A neighbouring slice replaces the presentation only when its render is ready.
// Pixel ownership and interaction state are released immediately in either case.
func (p *Pane) resetSource(keepDisplay bool) {
	p.Version++
	p.RenderValid = false
	p.host.CancelBackground(p.Key())
	p.host.Worker.Cancel(p.Key() + "-prefetch")
	if p.Item != nil {
		p.host.Images.Release(p.Item.ImageKey())
	}
	p.Item = nil
	p.Navigation = FolderNavigation{}
	p.Heading.Hide()
	p.source = nil
	p.Img = nil
	if !keepDisplay {
		p.Hud.Hide()
		p.Picture.Image = nil
		p.Picture.Refresh()
		p.Overlay.RemoveAll()
	}
	p.Marks = nil
	p.markVisuals = nil
	p.SelectedMark = -1
	p.DraftMark = -1
	p.Pixel = ""
	p.Points = nil
	p.Preview = nil
	p.SuppressTap = false
}
func (p *Pane) SelectItem(item filesystem.Item) {
	p.RenderValid = false // Explicit re-selection retains its refresh semantics.
	p.ShowItem(item, FolderNavigation{})
}

func (p *Pane) ShowItem(item filesystem.Item, scope FolderNavigation) {
	p.host.HideHome()
	empty := p.Item == nil
	sameSeries := !empty && filesystem.SeriesID(*p.Item) == filesystem.SeriesID(item)
	changed := empty || p.Item.RecordKey() != item.RecordKey() || p.Item.ImageKey() != item.ImageKey()
	if changed {
		if !empty && p.Item.Key() != item.Key() && p.confirmDraft() {
			p.CommitMarks()
		}
		keepDisplay := sameSeries && p.Item.RecordKey() != item.RecordKey()
		p.resetSource(keepDisplay)
		p.Item = &item
		p.source = p.host.Images.Acquire(item.ImageKey())
		p.host.OpenPatient(item)
		p.loadMarks()
	}
	p.Navigation = scope
	if scope.Path != "" {
		p.Heading.SetText(scope.caption(item))
		p.Heading.Show()
	} else {
		p.Heading.Hide()
	}
	if changed {
		// Geometry belongs to this viewport, even when its original is replaced.
		if empty {
			p.View = viewport.View{Zoom: 1}
		}
		if !sameSeries {
			p.Manual = false
			p.Invert = false
			p.Display = imaging.Display{}
		}
	}
	p.Draw()
	if changed && sameSeries {
		p.host.SyncNavigation(p)
	}
}
func (p *Pane) Restore() {
	p.View = viewport.View{Zoom: 1}
	p.Manual = false
	p.Invert = false
	p.Display = imaging.Display{}
	p.Points = nil
	p.Preview = nil
	p.Draw()
	p.host.SyncPresentation(p, ChangeAll)
}
