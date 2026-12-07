package mprview

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"strings"
	"sync"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/cache/mprcache"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/viewer2d/hud"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

type MprMode string

const (
	Mpr2D MprMode = "MPR 2D"
	Mpr3D MprMode = "MPR 3D"
)

type MprTab struct {
	App                          *MprHost
	Tab                          *container.TabItem
	Root, body                   *fyne.Container
	progress                     *widget.ProgressBar
	proceed                      *widget.Button
	label                        *widget.Label
	spacingWarning               *mpr.IrregularSpacingError
	previewWarning               *widget.Label
	Panes                        [3]*MprPane
	Projection                   *mprProjection
	Mode                         MprMode
	ZoomButtons                  [2]*components.PillButton
	Ctx                          context.Context
	Cancel                       context.CancelFunc
	Key, SourceID                string
	Sources                      []filesystem.Item
	Mu                           sync.Mutex // volume and presentation snapshots passed to background work
	Volume                       *mpr.Volume
	State                        mpr.State
	Active                       int
	generation                   uint64 // GUI thread only
	Closed, Ready, CacheHit      bool
	LastError                    error
	Tool                         string
	Fingerprint                  string
	InitialInfo                  dicom.Info
	InitialWindow                imaging.Window
	InitialDisplay               imaging.Display
	InitialManual, InitialInvert bool
}

func (m *MprTab) BuildShell(patient string, closeTab func()) {
	m.label = widget.NewLabel(m.App.Text("Validando geometría MPR…"))
	m.label.Wrapping = fyne.TextWrapWord
	m.progress = widget.NewProgressBar()
	stop := m.App.NewButton("Cerrar MPR", closeTab)
	m.proceed = m.App.NewButton("Continuar", nil)
	m.proceed.Importance = widget.HighImportance
	m.proceed.Hide()
	// A wrapped label has a tiny MinSize; reserve a readable progress width.
	progressWidth := canvas.NewRectangle(color.Transparent)
	progressWidth.SetMinSize(fyne.NewSize(300, 0))
	m.body = container.NewStack(container.NewCenter(container.NewStack(progressWidth,
		container.NewVBox(m.label, m.progress, container.NewHBox(stop, m.proceed)))))
	m.Root = container.NewStack(canvas.NewRectangle(color.Black), container.NewThemeOverride(m.body, &uitheme.SeriesSidebar{Theme: uitheme.DarkBase()}))
	m.Tab = container.NewTabItem(viewer.TruncateHUD(components.PatientName(patient), 140, 13, false)+" · "+string(m.Mode), m.Root)
}
func (m *MprTab) StartBuild(cacheRoot string, input []mpr.Source, limit int64) {
	m.build(cacheRoot, input, limit, false)
}

func (m *MprTab) AwaitingConsent() bool {
	return !m.Closed && m.proceed.Visible()
}

func (m *MprTab) Relocalize() {
	m.updateZoomLabels()
	if warning := m.spacingWarning; warning != nil {
		m.label.SetText(fmt.Sprintf(m.App.Text("La separación entre cortes es irregular (desviación %.4g mm, tolerancia %.4g mm). Si continúa, se usará la separación media. La vista puede verse deformada y las distancias serán aproximadas."),
			warning.Deviation, warning.Tolerance))
	}
	if m.previewWarning != nil && m.Volume != nil {
		m.previewWarning.SetText(m.previewWarningText(m.Volume.Geometry.Warnings))
	}
}

func (m *MprTab) previewWarningText(warnings []string) string {
	return strings.Join(append([]string{m.App.Text("MPR aproximado: separación media. Distancias estimadas.")}, warnings...), " · ")
}

func (m *MprTab) build(cacheRoot string, input []mpr.Source, limit int64, approximate bool) {
	a, ctx := m.App, m.Ctx
	a.SubmitBackground(m.Key, false, func(queueCtx context.Context) {
		buildCtx, stopBuild := context.WithCancel(queueCtx)
		stopTab := context.AfterFunc(ctx, stopBuild)
		defer stopTab()
		defer stopBuild()
		var volume *mpr.Volume
		var hit bool
		lastAction := ""
		progress := func(done, total int, action string) {
			if buildCtx.Err() != nil {
				return
			}
			if done%16 != 0 && done != total && lastAction == action {
				return
			}
			lastAction = action
			fyne.Do(func() {
				if m.Closed || a.Closed() {
					return
				}
				m.label.SetText(fmt.Sprintf("%s · %d / %d", action, done, total))
				if total > 0 {
					m.progress.SetValue(float64(done) / float64(total))
				}
				a.ActivityText(m.Key, m.label.Text)
			})
		}
		var err error
		if approximate {
			volume, err = mprcache.BuildPreview(buildCtx, input, limit, progress)
		} else {
			root := cacheRoot
			if root == "" {
				root, err = mprcache.DefaultCacheDir()
			}
			if err == nil {
				volume, hit, err = mprcache.LoadOrBuild(buildCtx, root, input, limit, progress)
			}
		}
		fyne.Do(func() {
			if m.Closed || a.Closed() || ctx.Err() != nil {
				return
			}
			if err != nil {
				var irregular *mpr.IrregularSpacingError
				if !approximate && errors.As(err, &irregular) {
					m.progress.Hide()
					m.spacingWarning = irregular
					m.Relocalize()
					m.proceed.OnTapped = func() {
						if !m.AwaitingConsent() {
							return
						}
						m.proceed.Hide()
						m.proceed.OnTapped = nil
						m.spacingWarning = nil
						m.label.SetText(a.Text("Construyendo vista MPR aproximada…"))
						m.progress.Show()
						m.build(cacheRoot, input, limit, true)
					}
					m.proceed.Show()
					return
				}
				m.LastError = err
				m.label.SetText(err.Error())
				m.progress.Hide()
				return
			}
			m.Finish(volume, hit)
		})
	})
}
func (m *MprTab) Finish(volume *mpr.Volume, hit bool) {
	a := m.App
	m.Mu.Lock()
	m.Volume = volume
	m.State = mpr.NewState(volume)
	if point, e := volume.Geometry.CenterOf(m.InitialInfo); e == nil {
		m.State.Point = point
	}
	if m.InitialWindow.Width > 0 {
		m.State.Window = m.InitialWindow
		m.State.Manual = m.InitialManual
	}
	m.State.Invert = m.InitialInvert
	m.State.Display = m.InitialDisplay
	m.Mu.Unlock()
	m.CacheHit = hit
	m.Ready = true
	var content fyne.CanvasObject
	if m.Mode == Mpr3D {
		m.Projection = m.newProjection(volume.Geometry)
		content = m.Projection.panel
	} else {
		for i := range m.Panes {
			m.Panes[i] = newMPRPane(m, mpr.Plane(i))
		}
		right := container.NewVSplit(m.Panes[1], m.Panes[2])
		right.SetOffset(.5)
		split := container.NewHSplit(m.Panes[0], right)
		split.SetOffset(.5)
		content = split
		a.SetAccessory(m.Tab, m.zoomControls())
	}
	if volume.Geometry.Approximate || len(volume.Geometry.Warnings) > 0 {
		label := widget.NewLabel("")
		label.Wrapping = fyne.TextWrapWord
		if volume.Geometry.Approximate {
			label.Importance = widget.WarningImportance
			label.SetText(m.previewWarningText(volume.Geometry.Warnings))
			m.previewWarning = label
		} else {
			label.SetText(strings.Join(volume.Geometry.Warnings, " · "))
		}
		content = container.NewBorder(label, nil, nil, nil, content)
	}
	m.body.Objects = []fyne.CanvasObject{content}
	m.body.Refresh()
	m.Render()
	message := "MPR ortogonal listo"
	if hit {
		message += " · caché reutilizada"
	}
	for _, warning := range volume.Geometry.Warnings {
		message += " · " + warning
	}
	a.Message(message)
}

func (m *MprTab) Release() {
	m.Closed = true
	m.Cancel()
	m.generation++
	m.App.CancelBackground(m.Key)
	m.App.CancelBackground(m.Key + "-render")
	m.Mu.Lock()
	m.Volume = nil
	m.Mu.Unlock()
	if m.Projection != nil {
		m.Projection.clear()
	}
	for _, p := range m.Panes {
		if p != nil {
			p.Image.Image = nil
			p.Image.Refresh()
			p.Img = nil
			p.Cached = mprFrame{}
			p.Hud.Hide()
			p.References.RemoveAll()
			p.reference = referenceGeometry{}
		}
	}
}

func (m *MprTab) PanesImage() *imaging.Image {
	if m.Projection != nil {
		return m.Projection.samples[m.Active].img
	}
	if p := m.Panes[m.Active]; p != nil {
		return p.Img
	}
	return nil
}
