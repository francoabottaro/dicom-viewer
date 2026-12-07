package pane

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/filesystem"
)

// Prepare immediate neighbours in the byte-bounded LRU using one worker job.
// Foreground navigation cancels this job; no series-wide decoding or timer runs.
func (p *Pane) prefetchNext() {
	a := p.host
	if a.Closed() || a.Prefs.LowPower || p.Item == nil || p.Img == nil || p.Navigation.Path != "" {
		return
	}
	generation := p.Version
	worker.Prefetch(a.Worker, p.Key()+"-prefetch", a.Images, *p.Item, p.Direction, a.NextSeriesItem, a.Sources.Decode,
		func(next filesystem.Item, img *imaging.Image, cacheGeneration uint64) {
			fyne.Do(func() {
				if a.Closed() || a.Prefs.LowPower || p.Version != generation || a.Known(next.RecordKey()) != next.ImageKey() {
					return
				}
				a.Images.Prefetch(next.ImageKey(), img, cacheGeneration)
			})
		})
}
