package shell

import (
	"image"
	"path/filepath"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/assets"
	"dicomviewer/internal/app/session"
	"dicomviewer/internal/app/worker"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/source"
	"dicomviewer/internal/shared/help"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/library"
	"dicomviewer/internal/ui/home/mpr"
	"dicomviewer/internal/ui/home/viewer2d"
	viewpane "dicomviewer/internal/ui/home/viewer2d/pane"
	"dicomviewer/internal/ui/shared/components"
	classic "dicomviewer/internal/ui/shared/theme"
	"dicomviewer/internal/ui/welcome"
)

type Desktop struct {
	annotationStore           *measurement.Store
	helpView                  *helpLayer
	localizedBindings         []func() bool
	locale                    *i18n.Catalog
	unsubscribeLanguage       func()
	helpDelay                 *help.Controller
	helpMenu                  *menuCascade
	helpKey                   string
	helpAnchor                helpBounds
	pendingHelpAnchor         helpBounds
	helpIcon, pendingHelpIcon bool
	tutorial                  *tutorialView
	tutorialHost              *fyne.Container
	home                      fyne.CanvasObject
	viewerReady               bool
	spinner                   *widget.Activity
	activities                map[string]activity
	activityID                uint64
	lastMessage               string
	welcome                   *welcome.Screen
	recentCompare             []string
	search                    *widget.Entry
	recentsDirty              bool
	patientAliasesDirty       bool
	patientAliasSnapshot      map[string]string
	recentSnapshot            []config.Recent
	catalog                   []filesystem.Item
	catalogIndex              *session.Catalog
	indexedCatalog            []filesystem.Item
	seriesModels              []browser.SeriesItem
	studyScope                string
	query, warning            string
	imageControls             *viewer2d.ImageControls
	libraryID                 uint64
	library                   *library.Controller
	fyne                      fyne.App
	win                       fyne.Window
	prefs                     *config.Store
	worker, scanner           *worker.Worker
	images                    *session.Images
	engine                    *imaging.Engine
	sources                   *filesystem.Manager
	panes                     [4]*viewpane.Pane
	active, cols, rows        int
	stackedRight              bool
	expanded, closed          bool
	tool, measure             string
	items                     []filesystem.Item
	known                     map[string]string
	browser                   *browser.SeriesSidebar
	nodes                     library.CatalogTree
	selection                 string
	split                     *container.Split
	center, area              *fyne.Container
	sidebar                   fyne.CanvasObject
	sidebarToggle             *seriesSidebarToggle
	sidebarEdge               *fyne.Container
	fullButton                *components.PillButton
	footer                    fyne.CanvasObject
	zoomSlider                *widget.Slider
	zoomLabel                 *widget.Label
	footerPane, presetPane    int
	refreshingZoom            bool
	toolbar                   *fyne.Container
	toolButtons               map[string]*components.PillButton
	state, technical          *widget.Label
	scanID                    uint64
	thumbs                    map[string]image.Image
	thumbOrder                []string
	pending                   map[string]uint64
	thumbFailed               map[string]bool
	thumbGeneration           uint64
	filmstrip                 *viewer2d.VerticalFilmstrip
	patientTabs               *PatientTabBar
	openPatients              map[string]*patientAccess
	syncingPatients           bool
	medical                   *fyne.Container
	dismissedPatients         map[string]bool
	patientBar                fyne.CanvasObject
	mprTabs                   map[*container.TabItem]*mprview.MprTab
	activeMPR                 *mprview.MprTab
	mprSequence               uint64
	mprCacheRoot              string // empty selects os.UserCacheDir; injectable cache policy
}

func newDesktop(app fyne.App, prefs *config.Store) *Desktop {
	app.SetIcon(fyne.NewStaticResource("dicom-viewer.png", assets.Icon))
	budgets := prefs.Cache
	if !budgets.Valid() {
		budgets = config.Default().Cache
	}
	parent := ""
	if prefs.BaseDir() != "" {
		parent = filepath.Join(prefs.BaseDir(), "cache")
	}
	var a *Desktop
	pool := source.NewTempCache(parent, budgets.Temporary, func() {
		fyne.Do(func() {
			if !a.closed {
				a.message("Medio sin escritura: se usa una caché temporal privada del sistema")
			}
		})
	})
	manager := filesystem.NewManager(budgets.Metadata, pool)
	engine := imaging.NewEngine(imaging.TableBudget(prefs.LowPower))
	app.Settings().SetTheme(classic.New())
	a = &Desktop{engine: engine, sources: manager, fyne: app, prefs: prefs, win: app.NewWindow("DICOM Viewer"), worker: worker.New(func() { manager.Close(); engine.Clear() }), scanner: worker.New(), known: map[string]string{}, tool: "Mover", measure: "Distancia", cols: 1, rows: 1, thumbs: map[string]image.Image{}, pending: map[string]uint64{}, thumbFailed: map[string]bool{}}
	a.annotationStore = measurement.NewStore(4 << 20)
	a.initLanguage()
	a.initHelp()
	a.activities = make(map[string]activity)
	a.dismissedPatients = make(map[string]bool)
	a.mprTabs = make(map[*container.TabItem]*mprview.MprTab)
	a.spinner = widget.NewActivity()
	a.spinner.Hide()
	a.initWelcome()
	a.state = widget.NewLabel("")
	a.state.Truncation = fyne.TextTruncateEllipsis
	a.technical = widget.NewLabel("")
	return a
}

func New(app fyne.App, prefs *config.Store) *Desktop {
	a := newDesktop(app, prefs)
	a.buildViewer()
	return a
}

func (a *Desktop) Window() fyne.Window { return a.win }

// Start is invoked on the desktop event loop once the main window is visible.
func (a *Desktop) Start(paths []string) {
	if len(paths) > 0 {
		if a.viewerReady {
			a.RefreshLibrary()
		}
		a.Open(paths)
		return
	}
	a.showHome()
	if a.viewerReady {
		a.RefreshLibrary()
	}
}
