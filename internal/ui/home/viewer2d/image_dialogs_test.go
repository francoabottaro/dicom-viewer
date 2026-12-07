package viewer2d

import (
	"image/color"
	"reflect"
	"strings"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/presets"
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/shared/components"
	uitheme "dicomviewer/internal/ui/shared/theme"
)

// UI-059 / REQ-005,049,051,063. Verify the rendered LUT endpoints, title,
// scale and badges, including names that must wrap and an inverted index.
func TestLUTRampModal(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	app.Settings().SetTheme(uitheme.New())
	win := app.NewWindow("Rampa")
	win.Resize(fyne.NewSize(490, 390))
	win.Show()

	palette := &imaging.Palette{Name: "LUT personalizada · " + strings.Repeat("W", 35)}
	for i := range palette.Values {
		palette.Values[i] = imaging.RGB{R: uint8(i), G: 32, B: uint8(255 - i)}
	}
	palette.Prepare()
	catalog := &presets.Catalog{Palettes: []*imaging.Palette{palette}}
	for _, scenario := range []struct {
		name   string
		value  imaging.Display
		labels []string
		title  string
		table  *imaging.Palette
	}{
		{"default", imaging.Display{}, []string{"Curva: Lineal", "Índice: Normal"}, "Rampa LUT · Predeterminado", nil},
		{"custom inverted", imaging.Display{Palette: palette.Name, ReversePalette: true, Function: "SIGMOID"},
			[]string{"Curva: Sigmoide", "Índice: Invertido"}, "Rampa LUT · " + palette.Name, palette},
	} {
		t.Run(scenario.name, func(t *testing.T) {
			initial := Presentation{Display: scenario.value}
			a := NewImageControls(ImageHost{
				Window: win, Text: i18n.New(i18n.ES).Text,
				Catalog: func() *presets.Catalog { return catalog },
				Current: func() Presentation { return initial },
			})
			a.paletteRamp()
			var raster *canvas.Raster
			var close *components.CloseButton
			var footer *widget.Button
			var titleLines []*canvas.Text
			labels := make(map[string]*widget.Label)
			for _, o := range test.LaidOutObjects(win.Canvas().Overlays().Top()) {
				switch w := o.(type) {
				case *canvas.Text:
					if w.TextStyle.Bold && w.TextSize == 17 {
						titleLines = append(titleLines, w)
					}
				case *widget.Label:
					labels[w.Text] = w
				case *canvas.Raster:
					if w.MinSize() == (fyne.NewSize(180, 44)) {
						raster = w
					}
				case *components.CloseButton:
					close = w
				case *widget.Button:
					if w.Text == "Cerrar" {
						footer = w
					}
				}
			}
			if raster == nil || footer == nil || close == nil {
				t.Fatal("missing ramp or either close control")
			}
			var title strings.Builder
			position := app.Driver().AbsolutePositionForObject
			for _, line := range titleLines {
				title.WriteString(line.Text)
				if position(line).X+line.Size().Width > position(close).X+1 {
					t.Fatal("title overlaps the close button", line.Text)
				}
			}
			collapse := func(s string) string { return strings.Join(strings.Fields(s), "") }
			if collapse(title.String()) != collapse(scenario.title) ||
				scenario.table != nil && len(titleLines) < 2 {
				t.Fatal("title must show the full palette name", title.String())
			}
			img := raster.Generator(256, 44)
			for _, i := range []int{0, 128, 255} {
				want := imaging.ColorAt(scenario.table, byte(i), scenario.value.ReversePalette)
				got := color.NRGBAModel.Convert(img.At(i, 22))
				if got != (color.NRGBA{R: want.R, G: want.G, B: want.B, A: 255}) {
					t.Fatal("ramp does not reflect the active table", i, got, want)
				}
			}
			if _, _, _, alpha := img.At(0, 0).RGBA(); alpha != 0 {
				t.Fatal("ramp corner should be rounded")
			}
			for _, label := range append([]string{"0 (Mín)", "128", "255 (Máx)"}, scenario.labels...) {
				if labels[label] == nil {
					t.Error("missing label", label)
				}
			}
			if !reflect.DeepEqual(initial.Display, scenario.value) {
				t.Fatal("preview mutated the display")
			}
			if scenario.table == nil {
				test.Tap(footer)
			} else {
				test.Tap(close)
			}
			if win.Canvas().Overlays().Top() != nil {
				t.Fatal("close did not dismiss the modal")
			}
		})
	}
}
