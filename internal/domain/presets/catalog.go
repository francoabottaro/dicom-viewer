// Package presets owns embedded display resources and bounded optional catalogs.
// It has no UI or patient identity and never changes a DICOM object.
package presets

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"

	"dicomviewer/internal/domain/imaging"
)

//go:embed resources/presets.json resources/luts/*.lut
var resources embed.FS

type Window struct {
	Name, Modality string
	WW, WC         float64
	Function       string
}
type File struct {
	Version int
	Presets []Window
}
type Item struct {
	ID, Name string
	Window   imaging.Window
	Function string
	VOI      int
}
type Catalog struct {
	Presets  File
	Palettes []*imaging.Palette
}

func validName(name string) bool {
	if strings.TrimSpace(name) != name || len(name) < 1 || len(name) > 64 {
		return false
	}
	for _, r := range name {
		if !unicode.IsPrint(r) {
			return false
		}
	}
	return true
}
func Validate(f File) error {
	if f.Version != 1 || len(f.Presets) > 64 {
		return errors.New("Versión o cantidad de presets inválida")
	}
	seen := map[string]bool{}
	for _, p := range f.Presets {
		key := strings.ToLower(p.Modality + "\x00" + p.Name)
		if !validName(p.Name) || len(p.Modality) < 1 || len(p.Modality) > 16 || strings.Trim(p.Modality, "ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789_") != "" || !imaging.ValidWindow(imaging.Window{Center: p.WC, Width: p.WW}, p.Function) || seen[key] {
			return errors.New("Preset inválido o duplicado")
		}
		seen[key] = true
	}
	return nil
}
func Read(r io.Reader) (File, error) {
	data, err := io.ReadAll(io.LimitReader(r, 32769))
	if err != nil {
		return File{}, err
	}
	if len(data) > 32768 {
		return File{}, errors.New("Catálogo de presets excesivo")
	}
	var file File
	if json.Unmarshal(data, &file) != nil {
		return File{}, errors.New("JSON de presets inválido")
	}
	return file, Validate(file)
}
func Defaults() *Catalog {
	f, _ := resources.Open("resources/presets.json")
	defer f.Close()
	file, err := Read(f)
	if err != nil {
		panic(err)
	}
	c := &Catalog{Presets: file}
	for _, name := range []string{"Gray", "Hot Iron", "Fire", "Ice", "Rainbow"} {
		f, err := resources.Open("resources/luts/" + name + ".lut")
		if err != nil {
			panic(err)
		}
		p, err := ReadPalette(name, f)
		f.Close()
		if err != nil {
			panic(err)
		}
		c.Palettes = append(c.Palettes, p)
	}
	return c
}
func (c *Catalog) Items(i *imaging.Image, modality string) []Item {
	var items []Item
	for n, p := range i.Windows {
		name := p.Name
		if name == "" {
			name = fmt.Sprintf("Ventana %d", n+1)
		}
		items = append(items, Item{ID: fmt.Sprintf("dicom:%d", n), Name: "DICOM · " + name, Window: p.Window, Function: p.Function})
	}
	if len(i.Windows) == 0 && imaging.ValidWindow(i.Window, i.Function) {
		items = append(items, Item{ID: "dicom:0", Name: "DICOM · Ventana", Window: i.Window, Function: i.Function})
	}
	for n, p := range i.VOIs {
		name := p.Name
		if name == "" {
			name = fmt.Sprintf("Tabla %d", n+1)
		}
		items = append(items, Item{ID: fmt.Sprintf("voi:%d", n), Name: "DICOM VOI · " + name, VOI: n})
	}
	if len(i.VOIs) == 0 && i.VOI != nil {
		items = append(items, Item{ID: "voi:0", Name: "DICOM VOI · Tabla", VOI: 0})
	}
	items = append(items, Item{ID: "auto", Name: "Contraste automático", Function: "LINEAR"}, Item{ID: "range", Name: "Rango dinámico completo", Function: "LINEAR"})
	for n, p := range c.Presets.Presets {
		if p.Modality == modality {
			items = append(items, Item{ID: fmt.Sprintf("extra:%d", n), Name: modality + " · " + p.Name, Window: imaging.Window{Width: p.WW, Center: p.WC}, Function: p.Function})
		}
	}
	return append(items, Item{ID: "Manual", Name: "Manual", Function: "LINEAR"})
}
