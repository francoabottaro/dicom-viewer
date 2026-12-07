package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"
)

type descriptiveSlider struct {
	widget.Slider
	app *Desktop
}

func (a *Desktop) newZoomSlider(min, max float64) *descriptiveSlider {
	s := &descriptiveSlider{Slider: widget.Slider{Min: min, Max: max, Step: 1, Orientation: widget.Horizontal}, app: a}
	s.ExtendBaseWidget(s)
	return s
}
func (s *descriptiveSlider) MouseIn(e *desktop.MouseEvent) {
	s.Slider.MouseIn(e)
	s.app.describeAt(s, "Zoom", false)
}
func (s *descriptiveSlider) MouseOut() { s.Slider.MouseOut(); s.app.leaveHelp() }
func (s *descriptiveSlider) FocusGained() {
	s.Slider.FocusGained()
	s.app.describeAt(s, "Zoom", true)
}
func (s *descriptiveSlider) Tapped(e *fyne.PointEvent) {
	s.Slider.Tapped(e)
	if !s.Disabled() {
		s.app.describeAt(s, "Zoom", true)
	}
}
