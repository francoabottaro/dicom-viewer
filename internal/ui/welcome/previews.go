package welcome

import (
	"context"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/welcome/patient"
	"dicomviewer/internal/ui/welcome/recents"
)

func (a *Screen) RequestPreview(r config.Recent) { a.requestPreview(r, true) }

func (a *Screen) requestPreview(r config.Recent, thumbnail bool) {
	if a.opts.Closed() || !a.opts.Visible() {
		return
	}
	p := a.recentPreviews[r.Path]
	if p != nil {
		if thumbnail && p.Ready && !p.ThumbRequested && !p.Item.Opaque && p.Item.Name != "" {
			a.requestThumbnail(r, p)
		}
		return
	}
	p = &recents.Preview{Loading: true, State: "Leyendo estudio…"}
	a.recentPreviews[r.Path] = p
	path := a.opts.Prefs.RecentPath(r)
	limits := a.opts.Prefs.ZIP
	a.opts.Submit("recent-preview:"+r.Path, false, func(ctx context.Context) {
		result := recents.Inspect(ctx, a.opts.Sources, path, r.Recursive, limits, patient.Compatible)
		if ctx.Err() != nil {
			return
		}
		fyne.Do(func() {
			if a.opts.Closed() || a.recentPreviews[r.Path] != p {
				return
			}
			*p = recents.Preview{Item: result.Item, Ready: true, Ambiguous: result.Ambiguous, State: result.State}
			a.Refresh()
		})
	})
}

func (a *Screen) requestThumbnail(r config.Recent, preview *recents.Preview) {
	preview.ThumbRequested, preview.ThumbLoading = true, true
	item := preview.Item
	a.opts.Submit("recent-preview:"+r.Path, false, func(ctx context.Context) {
		thumb := recents.Thumbnail(ctx, a.opts.Sources, a.opts.Engine, item)
		if ctx.Err() != nil {
			return
		}
		fyne.Do(func() {
			if a.opts.Closed() || a.recentPreviews[r.Path] != preview || !preview.ThumbLoading {
				return
			}
			preview.ThumbLoading, preview.Thumb = false, thumb
			if thumb == nil && preview.State == "" {
				preview.State = "Miniatura no disponible"
			}
			// Metadata is available for every recent access; only visible rows
			// request pixel decoding. Keep at most 16 thumbnails.
			count := 0
			for _, p := range a.recentPreviews {
				if p.Thumb != nil {
					count++
				}
			}
			if count > 16 {
				for key, p := range a.recentPreviews {
					if key != r.Path && p.Thumb != nil {
						p.Thumb = nil
						break
					}
				}
			}
			a.List.Refresh()
		})
	})
}

func (a *Screen) CancelPreviews() {
	for key, p := range a.recentPreviews {
		if p.Loading {
			a.opts.Cancel("recent-preview:" + key)
			delete(a.recentPreviews, key)
		} else if p.ThumbLoading {
			a.opts.Cancel("recent-preview:" + key)
			// A replacement record prevents an already queued callback from
			// publishing a canceled preview into a later request.
			next := *p
			next.ThumbRequested, next.ThumbLoading = false, false
			a.recentPreviews[key] = &next
		}
	}
}
