package shell

import (
	"dicomviewer/internal/domain/presets"
	"dicomviewer/internal/ui/home/viewer2d"
)

func (a *Desktop) initImageControls() {
	a.imageControls = viewer2d.NewImageControls(viewer2d.ImageHost{
		Window: a.win, Catalog: func() *presets.Catalog { return a.prefs.Catalog },
		Current: a.currentPresentation, Commit: a.commitPresentation,
		Text: a.tr, PresetName: a.presetName, SyncDialog: a.syncDialog, PreferencesDialog: a.displayPreferencesDialog,
		SetInvertActive: func(active bool) {
			if button := a.toolButtons["Invertir"]; button != nil && button.Active != active {
				button.Active = active
				button.Refresh()
			}
		},
	})
}

func (a *Desktop) refreshImageControls() {
	if a.imageControls != nil && (a.presetPane != a.active || !a.waitingForSlice()) {
		a.presetPane = a.active
		a.imageControls.Refresh()
	}
}

// A neighbouring cut can keep the last complete raster on screen while its
// decoded image is pending. Keep the controls for that presentation stable too.
func (a *Desktop) waitingForSlice() bool {
	p := a.panes[a.active]
	return a.activeMPR == nil && p != nil && p.Img == nil && p.Picture.Image != nil
}
