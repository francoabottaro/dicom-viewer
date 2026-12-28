package shell

import (
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/viewer2d"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
	uitheme "dicomviewer/internal/ui/shared/theme"
	"dicomviewer/internal/ui/welcome"
)

func (a *Desktop) buildViewer() {
	a.win.SetPadded(false)
	a.viewerReady = true
	prefs := a.prefs
	a.resetCache()
	a.initLibrary()
	a.initImageControls()
	for i := range a.panes {
		a.panes[i] = viewpane.NewPane(a.paneHost(), i)
	}
	a.area = container.NewStack()
	a.filmstrip = viewer2d.NewVerticalFilmstrip(func(item filesystem.Item) { a.loadRecord(item.RecordKey(), false) }, a.requestSeriesThumbnails)
	a.bindAccessibleName(a.filmstrip.Up, "Subir")
	a.bindAccessibleName(a.filmstrip.Down, "Bajar")
	a.patientBar = a.newPatientTabs()
	a.medical = container.NewBorder(a.patientBar, nil, nil, a.filmstrip.View, a.area)
	a.center = container.NewStack()
	a.browser = browser.NewSeriesSidebar(a.selectSeries, a.requestSeriesThumbnails)
	a.browser.OnFolderChanged = a.filter
	a.search = a.browser.Search
	a.search.OnChanged = func(q string) { a.query = strings.ToLower(q); a.filter() }
	a.browser.SetTranslator(a.tr)
	a.browser.Search.PlaceHolder = a.tr("Buscar paciente, fecha o estudio")
	a.sidebar = a.browser.View
	a.filter()
	a.sidebarToggle = newSeriesSidebarToggle(a)
	edge := container.NewThemeOverride(a.sidebarToggle, uitheme.NewSurface("edge"))
	a.sidebarEdge = container.NewVBox(layout.NewSpacer(), edge, layout.NewSpacer())
	dock := surface(container.NewBorder(nil, nil, nil, a.sidebarEdge, a.sidebar), "sidebar")
	a.split = container.NewHSplit(dock, a.medical)
	a.split.Offset = .25
	a.center.Add(a.split)
	a.toolbar = a.tools()
	a.layout(1, 1)
	a.home = newStartPanel(a.welcome.Build(), a.win.Canvas(), welcome.Size)
	a.welcome.UseTextControls()
	a.footer = a.makeFooter()
	a.helpView = newHelpLayer()
	top := container.New(layout.NewCustomPaddedVBoxLayout(0), a.newMenuBar(), toolbarPanel(a.toolbar, a.leaveHelp))
	a.tutorialHost = container.NewStack()
	a.tutorialHost.Hide()
	bottom := container.New(layout.NewCustomPaddedVBoxLayout(0), a.tutorialHost, a.footer)
	a.win.SetContent(container.NewStack(container.NewBorder(top, bottom, nil, nil, a.center), a.helpView))
	a.win.Resize(fyne.NewSize(float32(prefs.Width), float32(prefs.Height)))
	a.sizeSidebar(270)
	a.win.CenterOnScreen()
	a.shortcuts()
	a.relocalize()
	a.win.SetOnDropped(func(_ fyne.Position, uris []fyne.URI) {
		var paths []string
		for _, u := range uris {
			if u.Scheme() == "file" {
				paths = append(paths, u.Path())
			}
		}
		a.Open(paths)
	})
	a.win.SetCloseIntercept(func() {
		size := a.win.Canvas().Size()
		a.prefs.Width = int(size.Width)
		a.prefs.Height = int(size.Height)
		a.prefs.Save()
		a.Close()
		a.win.SetCloseIntercept(nil)
		a.win.Close()
	})
}

func (a *Desktop) activate(i int) {
	if i == a.active {
		return
	}
	a.active = i
	a.selection = ""
	a.borders()
	a.status()
}

func (a *Desktop) borders() {
	for i, p := range a.panes {
		stroke := color.NRGBA{R: 42, G: 42, B: 42, A: 255}
		if i == a.active && a.paneCount() > 1 {
			stroke = uitheme.Accent
		}
		if p.Frame.StrokeColor != stroke {
			p.Frame.StrokeColor = stroke
			p.Frame.Refresh()
		}
	}
}

func (a *Desktop) layout(cols, rows int) {
	a.cols, a.rows = cols, rows
	a.stackedRight = false
	a.applyLayout()
}

func (a *Desktop) layoutStackedRight() {
	a.cols, a.rows = 2, 2
	a.stackedRight = true
	a.expanded = false
	a.applyLayout()
}

func (a *Desktop) paneCount() int {
	if a.stackedRight {
		return 3
	}
	return a.cols * a.rows
}

func (a *Desktop) applyLayout() {
	count := a.paneCount()
	if a.active >= count {
		a.active = 0
	}
	var panels []fyne.CanvasObject
	for i, p := range a.panes {
		if a.expanded && i == a.active || !a.expanded && i < count {
			p.Show()
			panels = append(panels, p.Panel)
		} else {
			p.Hide()
			a.cancelBackground(p.Key())
		}
	}
	a.area.RemoveAll()
	switch {
	case a.expanded:
		a.area.Add(panels[0])
	case a.stackedRight:
		right := container.NewGridWithRows(2, panels[1], panels[2])
		a.area.Add(container.NewGridWithColumns(2, panels[0], right))
	default:
		a.area.Add(container.NewGridWithColumns(a.cols, panels...))
	}
	a.borders()
	a.refreshTools()
	for _, p := range a.panes {
		if p.Visible() {
			p.Draw()
		}
	}
	a.status()
}

func (a *Desktop) expand() {
	if a.activeMPR != nil {
		return
	}
	a.expanded = !a.expanded
	a.applyLayout()
}

func (a *Desktop) toggleSidebar() {
	a.center.RemoveAll()
	if a.sidebar.Visible() {
		a.sidebar.Hide()
		a.sidebarToggle.SetIcon(theme.NavigateNextIcon())
		a.center.Add(container.NewBorder(nil, nil, a.sidebarEdge, nil, a.medical))
	} else {
		a.sidebar.Show()
		a.sidebarToggle.SetIcon(theme.NavigateBackIcon())
		a.center.Add(a.split)
	}
	a.requestSeriesThumbnails()
}

// seriesSidebarToggle keeps an accessible action name while rendering only an arrow.
type seriesSidebarToggle struct {
	widget.Button
	app *Desktop
}

func newSeriesSidebarToggle(app *Desktop) *seriesSidebarToggle {
	toggle := &seriesSidebarToggle{
		Button: widget.Button{Icon: theme.NavigateBackIcon(), OnTapped: app.toggleSidebar},
		app:    app,
	}
	toggle.ExtendBaseWidget(toggle)
	return toggle
}

func (toggle *seriesSidebarToggle) AccessibilityLabel() string {
	if toggle.app.sidebar.Visible() {
		return toggle.app.tr("Ocultar")
	}
	return toggle.app.tr("Mostrar")
}
