package shell

import (
	"slices"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"
)

// UI-070 / REQ-005,009,010,036,063. Exercise the visible menu and its model.
func TestWorkspaceMenuBar(t *testing.T) {
	a, idle := optimizationDesktop(t)
	a.win.Resize(fyne.NewSize(960, 640))
	c := a.win.Canvas()
	labels := func(menu *fyne.Menu) []string {
		var list []string
		for _, item := range menu.Items {
			if !item.IsSeparator {
				list = append(list, item.Label)
			}
		}
		return list
	}
	menus := a.menu().Items
	file, imageMenu, view := menus[0], menus[1], menus[2]
	want := []string{"Inicio", "Abrir archivo…", "Abrir carpeta…", "Abrir ZIP…", "Abrir DICOMDIR…",
		"Agregar a biblioteca", "Cambiar carpeta de biblioteca…", "Actualizar biblioteca", "Exportar estudio…",
		"Crear paquete portable…", "Cerrar estudio", "Información del estudio", "Mostrar ubicación"}
	if got := labels(file); !slices.Equal(got, want) || a.win.MainMenu() != nil {
		t.Fatalf("unexpected Archivo options or native Quit injection: %q", got)
	}
	if !slices.Contains(labels(imageMenu), "Información del paciente") || !slices.Contains(labels(view), "Bajo consumo") {
		t.Fatal("the updated Image or View menu is missing an action")
	}
	open := func(label string) (*widget.Button, *widget.PopUpMenu) {
		t.Helper()
		for _, obj := range test.LaidOutObjects(c.Content()) {
			if b, ok := obj.(*widget.Button); ok && b.Text == label && b.Visible() {
				test.Tap(b)
				if popup, ok := c.Focused().(*widget.PopUpMenu); ok && popup.Visible() {
					return b, popup
				}
				t.Fatalf("menu %q failed to open with keyboard focus", label)
			}
		}
		t.Fatalf("menu button %q missing", label)
		return nil, nil
	}
	button, popup := open("Archivo")
	if len(popup.Items) != len(file.Items) || overlaps(boundsOf(a, button), boundsOf(a, popup)) {
		t.Fatal("Archivo popup has extra rows or covers its trigger")
	}
	popup.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if c.Overlays().Top() != nil || c.Focused() != button {
		t.Fatal("Escape did not close the menu or return focus")
	}
	raster := a.panes[0].Picture.Image
	_, popup = open("Imagen")
	popup.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if a.panes[0].Picture.Image != raster {
		t.Fatal("opening Imagen changed the raster")
	}
	test.Tap(a.welcome.Languages[1])
	idle()
	_, popup = open("View")
	popup.TypedKey(&fyne.KeyEvent{Name: fyne.KeyEscape})
	if got := a.menu().Items; got[0].Label != "File" || got[1].Label != "Image" || !slices.Contains(labels(got[2]), "Low power") {
		t.Fatal("menus did not follow the live language")
	}
	_, popup = open("File")
	popup.TypedKey(&fyne.KeyEvent{Name: fyne.KeyDown})
	popup.TypedKey(&fyne.KeyEvent{Name: fyne.KeyReturn})
	if !a.home.(*StartPanel).IsFront() || popup.Visible() {
		t.Fatal("the File → Home keyboard action did not open Welcome")
	}
}
