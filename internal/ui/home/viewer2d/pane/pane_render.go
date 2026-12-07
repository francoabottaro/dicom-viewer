package pane

import (
	"context"
	"fmt"
	"math"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
)

func (p *Pane) Mapping() viewport.Mapping {
	f := p.Item.Format
	s := p.Size()
	scale := float64(p.host.Win.Canvas().Scale())
	return p.mapAtScale(f, s, scale)
}

func (p *Pane) mapAtScale(f imaging.Format, s fyne.Size, scale float64) viewport.Mapping {
	v := p.View
	if v.Original && scale > 0 {
		v.Zoom /= scale
	}
	return v.Map(f.Width, f.Height, f.ColSpacing, f.RowSpacing, float64(s.Width), float64(s.Height))
}

func (p *Pane) Draw() {
	if p.Item == nil || !p.Visible() {
		return
	}
	s := p.Size()
	if s.Width < 2 || s.Height < 2 {
		return
	}
	request := p.request()
	if p.RenderValid && request == p.lastRender {
		p.prefetchNext()
		return
	}
	p.lastRender = request
	p.RenderValid = true
	p.Version++
	p.host.Worker.Cancel(p.Key() + "-prefetch")
	generation := p.Version
	item := *p.Item
	source := p.source
	img := p.Img
	if img == nil {
		img = p.host.Images.Cached(item.ImageKey())
	}
	scale := float64(p.host.Win.Canvas().Scale())
	if scale <= 0 {
		scale = 1
	}
	m := p.mapAtScale(item.Format, s, scale)
	w, h := int(math.Round(float64(s.Width)*scale)), int(math.Round(float64(s.Height)*scale))
	win, manual, inv := p.Window, p.Manual, p.Invert
	display := p.Display
	label := fmt.Sprintf("Actualizando imagen del visor %d…", p.Id+1)
	if img == nil {
		label = fmt.Sprintf("Cargando imagen del visor %d…", p.Id+1)
	}
	run := func(ctx context.Context) {
		var err error
		if img == nil {
			img = p.host.Images.Cached(item.ImageKey())
			if img == nil {
				img, err = p.host.Sources.Decode(ctx, item)
				if err == nil && ctx.Err() == nil {
					p.host.Images.Store(item.ImageKey(), source, img)
				}
			}
		}
		if ctx.Err() != nil {
			return
		}
		if err != nil {
			fyne.Do(func() {
				if generation == p.Version && !p.host.Closed() {
					p.imageError(err)
				}
			})
			return
		}
		fyne.Do(func() {
			if generation == p.Version && !p.host.Closed() {
				p.host.ActivityText(p.Key(), fmt.Sprintf("Renderizando imagen del visor %d…", p.Id+1))
			}
		})
		transform, e := display.Prepare(ctx, img, win, manual, inv)
		if e != nil {
			fyne.Do(func() {
				if generation == p.Version && !p.host.Closed() {
					p.imageError(e)
				}
			})
			return
		}
		win = transform.Window
		palette, e := p.host.Prefs.Catalog.Palette(display.Palette)
		if e != nil {
			fyne.Do(func() {
				if generation == p.Version && !p.host.Closed() {
					p.imageError(e)
				}
			})
			return
		}
		dst, e := viewport.RenderDisplay(ctx, p.host.Engine, img, m, transform, palette, display.ReversePalette, w, h, scale)
		if ctx.Err() != nil {
			return
		}
		if e != nil {
			fyne.Do(func() {
				if generation == p.Version && !p.host.Closed() {
					p.imageError(e)
				}
			})
			return
		}
		fyne.Do(func() {
			if p.host.Closed() || generation != p.Version {
				return
			}
			p.Img = img
			p.Window = win
			if display.Preset == "auto" || display.Preset == "range" || display.Preset == "" && !imaging.ValidWindow(img.Window, img.Function) && img.VOI == nil {
				p.Manual = true
				if display.Preset == "" {
					p.Display.Preset = "auto"
				}
			}
			if p.Display.Preset == "auto" || p.Display.Preset == "range" {
				p.host.SyncPresentation(p, ChangePreset)
			}
			p.Picture.Image = dst
			p.Picture.Refresh()
			p.OverlayMarks()
			p.lastRender = p.request()
			p.host.Rendered(p)
			p.prefetchNext()
		})
	}
	if img == nil {
		p.host.TrackWork(p.Key(), p.Id == p.host.Active(), label, run)
	} else {
		p.host.Worker.Submit(p.Key(), p.Id == p.host.Active(), run)
	}
}

func (p *Pane) imageError(err error) {
	p.RenderValid = false
	p.Hud.Hide()
	p.Picture.Image = nil
	p.Picture.Refresh()
	p.Overlay.RemoveAll()
	p.host.Rendered(p)
	p.host.Message(err.Error())
}

func (p *Pane) Caption() string {
	if p.Item == nil {
		return "Sin imagen"
	}
	f := p.Item.Format
	if p.Img == nil {
		return fmt.Sprintf("%s   %d × %d", p.Item.Modality, f.Width, f.Height)
	}
	m := p.Mapping()
	a, b := m.Forward(viewport.Point{}), m.Forward(viewport.Point{X: 1})
	zoom := math.Hypot(b.X-a.X, b.Y-a.Y) * float64(p.host.Win.Canvas().Scale())
	return fmt.Sprintf("%s   %d × %d   Zoom %.0f%%   V %.1f / N %.1f", p.Item.Modality, f.Width, f.Height, 100*zoom, p.Window.Width, p.Window.Center)
}
