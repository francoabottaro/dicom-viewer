package viewer2d

import (
	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/presets"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
)

// ImageHost supplies the active image and commits changes to its owner in the shell.
type ImageHost struct {
	Window                        fyne.Window
	Catalog                       func() *presets.Catalog
	Current                       func() Presentation
	Commit                        func(Presentation, viewpane.DisplayChange)
	Text                          func(string) string
	PresetName                    func(string, string) string
	SetInvertActive               func(bool)
	SyncDialog, PreferencesDialog func()
}

type ImageControls struct {
	host          ImageHost
	presetOptions []PresetOption
	controlsValid bool
	lastControls  Presentation
}

func NewImageControls(host ImageHost) *ImageControls {
	return &ImageControls{host: host}
}

func (a *ImageControls) Reset() {
	a.lastControls = Presentation{}
	a.controlsValid = false
}

func (a *ImageControls) Relocalize() {
	a.controlsValid = false
}

type PresetOption struct {
	ID, Label string
	Checked   bool
}

func (a *ImageControls) PresetOptions() []PresetOption { return a.presetOptions }

func (a *ImageControls) SelectedPreset() string {
	for _, option := range a.presetOptions {
		if option.Checked {
			return option.Label
		}
	}
	return ""
}
