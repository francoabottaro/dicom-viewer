package shell

import (
	"context"
	"image"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
)

// At 180² and at most four bytes per pixel, 32 entries stay below 4 MiB.
const seriesThumbnailCapacity = 32

func (a *Desktop) requestSeriesThumbnails() {
	if a.closed || a.browser == nil || a.home != nil && a.home.Visible() && len(a.openPatients) == 0 && len(a.mprTabs) == 0 {
		return
	}
	visible := make(map[string]bool)
	var items []filesystem.Item
	if a.filmstrip != nil {
		for _, thumb := range a.filmstrip.VisibleThumbs() {
			key := thumb.Item.ImageKey()
			visible[key] = true
			if thumb.Thumbnail != nil {
				continue
			}
			if im := a.thumbs[key]; im != nil {
				thumb.SetThumbnail(im)
			} else {
				items = append(items, thumb.Item)
			}
		}
	}
	for _, card := range a.browser.VisibleCards() {
		item := card.Item.ThumbnailItem()
		key := item.ImageKey()
		visible[key] = true
		if im := a.thumbs[key]; im != nil {
			if !card.HasThumbnail() {
				card.SetThumbnail(im)
			}
		} else {
			items = append(items, item)
		}
	}
	for _, card := range a.browser.Cards {
		if !visible[card.Item.ThumbnailItem().ImageKey()] {
			card.SetThumbnail(nil)
		}
	}
	for key := range a.pending {
		if !visible[key] {
			a.worker.Cancel("thumb" + key)
			delete(a.pending, key)
		}
	}
	for _, item := range items {
		a.thumbnail(item)
	}
}
func (a *Desktop) thumbnail(item filesystem.Item) {
	key := item.ImageKey()
	if key == "" || item.Opaque || a.closed || a.pending[key] != 0 || a.thumbFailed[key] || len(a.pending) >= 8 || a.prefs.LowPower {
		return
	}
	a.thumbGeneration++
	generation := a.thumbGeneration
	a.pending[key] = generation
	a.worker.Submit("thumb"+key, false, func(ctx context.Context) {
		img := a.cached(key)
		var err error
		if img == nil {
			img, err = a.sources.Decode(ctx, item)
		}
		var out image.Image
		if img != nil && err == nil && ctx.Err() == nil {
			m := (viewport.View{}).Map(img.Width, img.Height, img.ColSpacing, img.RowSpacing, browser.ThumbnailSize, browser.ThumbnailSize)
			var transform imaging.Transform
			transform, err = (imaging.Display{}).Prepare(ctx, img, img.Default, false, false)
			if err == nil {
				out, err = viewport.RenderDisplay(ctx, a.engine, img, m, transform, nil, false, browser.ThumbnailSize, browser.ThumbnailSize, 1)
			}
		}
		cancelled := ctx.Err() != nil
		fyne.Do(func() {
			if a.pending[key] != generation {
				return
			}
			delete(a.pending, key)
			if a.closed {
				return
			}
			defer a.requestSeriesThumbnails()
			if a.known[item.RecordKey()] != key || cancelled {
				return
			}
			if err != nil || out == nil {
				a.thumbFailed[key] = true
				return
			}
			if len(a.thumbOrder) >= seriesThumbnailCapacity {
				delete(a.thumbs, a.thumbOrder[0])
				a.thumbOrder = a.thumbOrder[1:]
			}
			a.thumbs[key] = out
			a.thumbOrder = append(a.thumbOrder, key)
		})
	})
}
