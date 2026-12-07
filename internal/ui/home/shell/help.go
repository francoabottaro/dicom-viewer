package shell

import (
	"time"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/shared/help"
	"dicomviewer/internal/ui/shared/components"
)

var descriptions = map[string]string{
	"Abrir":           "Seleccione archivos, carpetas o ZIP para abrir estudios.",
	studyMenuKey:      "Elija un paciente y un estudio para ver sus series.",
	"Presets":         "Elija una ventana DICOM o un preset de contraste; los píxeles originales se conservan.",
	"Ventana y nivel": "Arrastre para ajustar ancho y centro de ventana (contraste y brillo).",
	"LUT":             "Elija una paleta, una función VOI LUT o una opción avanzada.",
	"Presentación":    "Restaure la presentación DICOM original del corte activo.",
	"Invertir":        "Cambie la polaridad de presentación sin modificar los píxeles originales.",
	"Rotación":        "Gire la vista 90 grados.", "Restaurar": "Recupere la presentación y el encuadre originales.",
	"Mediciones":          "Trace medidas o anotaciones en coordenadas de imagen.",
	"MPR 2D":              "Reconstruya planos axial, coronal y sagital de la serie actual.",
	"MPR 3D":              "Abra la proyección isométrica y mueva los tres planos con sus deslizadores.",
	"Paneles":             "Elija la distribución de los paneles del visor.",
	"Comparar carpetas":   "Elija una carpeta para comparar sus imágenes o subcarpetas.",
	"Pantalla completa":   "Alterne pantalla completa y modo ventana.",
	"Mover":               "Arrastre para desplazar la imagen; el zoom se controla en el pie.",
	"Zoom":                "Cambie el aumento conservando paneo y contraste.",
	"Alejar":              "Reduzca el aumento de la imagen.",
	"Acercar":             "Aumente el tamaño de la imagen.",
	"Distancia":           "Marque dos puntos y confirme con Enter para medir distancia.",
	"Ángulo":              "Marque tres puntos y confirme con Enter para medir un ángulo.",
	measurement.Rectangle: "Marque dos esquinas opuestas y confirme con Enter para medir el área.",
	"Flecha":              "Marque el inicio y el extremo y confirme con Enter.",
	"Texto":               "Coloque una anotación; puede editar su texto, color y fondo.",
	"Borrar marcas":       "Borre todas las marcas del corte activo.",
	"Idioma":              "Cambie el idioma sin cerrar vistas ni perder mediciones.",
}

func init() {
	for _, key := range []string{"Default", "Gray", "Hot Iron", "Fire", "Ice", "Rainbow", "Opciones avanzadas", "Invertir índice LUT", "Ver rampa LUT…", "VOI LUT Function"} {
		descriptions[key] = descriptions["LUT"]
	}
	for _, key := range []string{"1 × 1", "2 × 1", "1 × 2", "2 × 2", "3 paneles · 1 izq. / 2 der."} {
		descriptions[key] = descriptions["Paneles"]
	}
	for _, key := range []string{"Elegir carpeta para comparar…", "Comparar imágenes de la carpeta", "Comparar subcarpetas"} {
		descriptions[key] = descriptions["Comparar carpetas"]
	}
	for _, key := range []string{"LINEAR", "LINEAR_EXACT", "SIGMOID"} {
		descriptions[key] = descriptions["Ventana y nivel"]
	}
}

func (a *Desktop) initHelp() {
	var controller *help.Controller
	controller = help.New(help.DefaultDelay, help.DefaultExit, func(id uint64, key string) {
		fyne.Do(func() {
			if a.closed || !controller.Current(id) {
				return
			}
			a.renderHelp(key)
		})
	})
	a.helpDelay = controller
}

// ConfigureHelpDelay changes the hover delay; existing requests are canceled.
func (a *Desktop) ConfigureHelpDelay(delay time.Duration) {
	if delay < 0 {
		delay = 0
	}
	a.helpDelay.Close()
	a.initHelp()
	a.helpDelay.Delay = delay
}
func (a *Desktop) describe(key string, immediate bool) {
	if button := a.toolButtons[key]; button != nil {
		a.describeAt(button, key, immediate)
	} else if a.toolbar != nil {
		a.describeAt(a.toolbar, key, immediate)
	}
}

func (a *Desktop) describeAt(target fyne.CanvasObject, key string, immediate bool) {
	if a.helpDelay == nil || a.helpView == nil || (a.helpMenu != nil && (a.helpMenu.toolbar || a.helpMenu.context) && a.helpMenu.Visible()) {
		return
	}
	// Save the anchor even for an action that immediately closes its menu.
	a.pendingHelpAnchor = a.helpBounds(target)
	button, isButton := target.(*components.PillButton)
	a.pendingHelpIcon = isButton && button.Icon != nil && button.Text == ""
	if immediate {
		a.helpDelay.Immediate(key)
	} else {
		a.helpDelay.Hover(key)
	}
}

func (a *Desktop) leaveHelp() {
	if a.helpDelay != nil {
		a.helpDelay.Leave()
	}
}

func (a *Desktop) renderHelp(key string) {
	a.helpKey = key
	a.helpAnchor = a.pendingHelpAnchor
	a.helpIcon = a.pendingHelpIcon
	a.refreshHelp()
}

func (a *Desktop) helpBounds(o fyne.CanvasObject) helpBounds {
	position := a.fyne.Driver().AbsolutePositionForObject
	return helpBounds{pos: position(o).Subtract(position(a.helpView)), size: o.Size()}
}

func (a *Desktop) refreshHelp() {
	if a.helpView == nil {
		return
	}
	text := ""
	var menu helpBounds
	top := a.win.Canvas().Overlays().Top()
	if a.helpMenu != nil && top == a.helpMenu.overlay {
		if a.helpMenu.toolbar || a.helpMenu.context {
			a.helpView.setText("", helpBounds{}, helpBounds{}, a.prefs.LowPower)
			return
		}
		menu = a.helpMenu.bounds()
	}
	if a.helpKey != "" && (top == nil || !menu.size.IsZero()) {
		if a.helpIcon {
			text = a.helpKey
			if text == "Pantalla completa" {
				text = a.fullLabel()
			}
		} else {
			text = descriptions[a.helpKey]
		}
		if text == "" {
			text = "Seleccione una opción para aplicarla a la vista activa."
		}
	}
	a.helpView.setText(a.tr(text), a.helpAnchor, menu, a.prefs.LowPower)
}

func (a *Desktop) bindHelp(b *components.PillButton, key string) {
	b.BindHelp(key, func(key string, immediate bool) { a.describeAt(b, key, immediate) }, a.leaveHelp)
}
