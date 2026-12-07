package shell

import (
	"fmt"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/widget"

	uitheme "dicomviewer/internal/ui/shared/theme"
)

var tutorials = [][]string{
	{"Abrir carpeta, ZIP o DICOM permite inspeccionar estudios sin modificar los originales.", "Seleccione una tarjeta de serie y recorra los cortes con la rueda. El pie controla paneo y zoom.", "× retira sólo la pestaña. El estudio queda en el explorador; pulse su tarjeta para reabrirlo sin reindexar.", "MPR 2D abre tres planos ortogonales y permite elegir el alcance del zoom. MPR 3D abre la proyección en otra pestaña."},
	{"Elija una herramienta de medición y marque puntos sobre la imagen. Enter fija la medición.", "Escape elimina el primer punto de la medición en curso. Suprimir borra todas las mediciones del corte activo.", "Cambiar de corte confirma una medición completa. Vuelva a su corte de origen para verla en las mismas coordenadas. Zoom, paneo y contraste conservan el anclaje.", "Pulse una marca para seleccionarla. Con clic derecho cambie su color individual o elimínela; las demás se conservan."},
}

type tutorialView struct {
	app                  *Desktop
	kind, step           int
	panel                fyne.CanvasObject
	title, body          *widget.Label
	next, previous, skip *widget.Button
}

func (a *Desktop) openTutorial(kind int) {
	if kind < 0 || kind >= len(tutorials) {
		return
	}
	if a.tutorial != nil {
		a.tutorial.close(false)
	}
	if a.tutorialHost == nil {
		return
	}
	if a.helpMenu != nil {
		a.helpMenu.Hide()
	}
	a.helpDelay.Leave()
	t := &tutorialView{app: a, kind: kind, title: widget.NewLabel(""), body: widget.NewLabel("")}
	a.tutorial = t
	t.title.TextStyle.Bold = true
	t.body.Wrapping = fyne.TextWrapWord
	t.skip = widget.NewButton("", func() { t.close(true) })
	t.previous = widget.NewButton("", func() {
		if t.step > 0 {
			t.step--
			t.refresh()
		}
	})
	t.next = widget.NewButton("", func() {
		if t.step+1 == len(tutorials[t.kind]) {
			t.close(true)
		} else {
			t.step++
			t.refresh()
		}
	})
	buttons := container.New(layout.NewCustomPaddedHBoxLayout(8), t.skip, t.previous, t.next)
	content := container.New(tutorialDockLayout{}, t.title, t.body, buttons)
	t.panel = container.NewThemeOverride(surface(container.NewBorder(desktopRule("line"), nil, nil, nil, content), "tutorial"), uitheme.NewSurface("tutorial"))
	a.tutorialHost.Objects = []fyne.CanvasObject{t.panel}
	a.tutorialHost.Show()
	a.tutorialHost.Refresh()
	t.refresh()
	a.win.Content().Refresh()
}
func (t *tutorialView) refresh() {
	a := t.app
	title := []string{"Tutorial de navegación", "Tutorial de mediciones"}[t.kind]
	t.title.SetText(fmt.Sprintf("%s · %d / %d", a.tr(title), t.step+1, len(tutorials[t.kind])))
	t.body.SetText(a.tr(tutorials[t.kind][t.step]))
	t.skip.SetText(a.tr("Omitir"))
	t.previous.SetText(a.tr("Anterior"))
	t.previous.Enable()
	if t.step == 0 {
		t.previous.Disable()
	}
	key := "Siguiente"
	if t.step+1 == len(tutorials[t.kind]) {
		key = "Terminar"
	}
	t.next.SetText(a.tr(key))
	t.panel.Refresh()
}
func (t *tutorialView) close(persist bool) {
	t.panel.Hide()
	if t.app.tutorial == t {
		t.app.tutorialHost.Hide()
		t.app.tutorialHost.RemoveAll()
	}
	if persist {
		t.app.fyne.Preferences().SetBool(fmt.Sprintf("viewer.tutorial.%d.dismissed", t.kind), true)
	}
	if t.app.tutorial == t {
		t.app.tutorial = nil
		if persist && !t.app.closed {
			t.app.win.Content().Refresh()
		}
	}
}

// The tutorial participates in the bottom layout instead of floating over
// another panel. Reserve body and actions separately, including at narrow widths.
type tutorialDockLayout struct{}

func (tutorialDockLayout) MinSize([]fyne.CanvasObject) fyne.Size { return fyne.NewSize(320, 128) }
func (tutorialDockLayout) Layout(objects []fyne.CanvasObject, size fyne.Size) {
	width := max(0, size.Width-24)
	title := objects[0]
	body := objects[1]
	actions := objects[2]
	titleHeight := title.MinSize().Height
	actionSize := actions.MinSize()
	title.Move(fyne.NewPos(12, 4))
	title.Resize(fyne.NewSize(width, titleHeight))
	actionY := max(4+titleHeight+8, size.Height-actionSize.Height-8)
	actions.Move(fyne.NewPos(max(12, size.Width-actionSize.Width-12), actionY))
	actions.Resize(actionSize)
	body.Move(fyne.NewPos(12, titleHeight+8))
	body.Resize(fyne.NewSize(width, max(0, actionY-titleHeight-12)))
}
