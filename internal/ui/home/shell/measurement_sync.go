package shell

import (
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

func (a *Desktop) syncMarks(p *viewpane.Pane) {
	for _, other := range a.panes {
		if other != p && sameMeasurementImage(p, other) {
			other.RestoreMarks(a.annotationStore.Load(other.Item.Key(), other.Item.ImageKey()))
		}
	}
}

func (a *Desktop) clearMeasurements() {
	p := a.panes[a.active]
	// During a slice change the previous raster can still be visible while
	// Item already points at the next slice. Require a published image.
	if a.activeMPR != nil || p.Item == nil || p.Img == nil {
		return
	}
	for _, other := range a.panes {
		if sameMeasurementImage(p, other) {
			other.ResetMeasurements()
		}
	}
	p.CommitMarks()
}

func sameMeasurementImage(source, other *viewpane.Pane) bool {
	return other != nil && other.Item != nil &&
		other.Item.Key() == source.Item.Key() && other.Item.ImageKey() == source.Item.ImageKey()
}
