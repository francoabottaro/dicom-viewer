package mprview

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"

	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

func (m *MprTab) zoomControls() *fyne.Container {
	bar := container.New(layout.NewCustomPaddedHBoxLayout(4))
	for i := range m.ZoomButtons {
		button := components.NewPillButton("", nil, func() { m.SetSingleZoom(i == 0) })
		m.ZoomButtons[i] = button
		style := uitheme.NewSurface("tool")
		style.Tool = button
		bar.Add(container.NewThemeOverride(button, style))
	}
	m.updateZoomLabels()
	m.refreshZoomControls()
	return bar
}

func (m *MprTab) SetSingleZoom(single bool) {
	if m.Closed || !m.Ready {
		return
	}
	m.Mu.Lock()
	m.State.SetSingleZoom(single, mpr.Plane(m.Active))
	m.Mu.Unlock()
	m.refreshZoomControls()
	m.Render()
}

func (m *MprTab) refreshZoomControls() {
	m.Mu.Lock()
	single := m.State.SingleZoom
	m.Mu.Unlock()
	for i, button := range m.ZoomButtons {
		if button != nil {
			button.Active = single == (i == 0)
			button.Refresh()
		}
	}
}

func (m *MprTab) updateZoomLabels() {
	for i, label := range []string{"Zoom simple", "Zoom múltiple"} {
		if button := m.ZoomButtons[i]; button != nil {
			button.SetText(m.App.Text(label))
		}
	}
}
