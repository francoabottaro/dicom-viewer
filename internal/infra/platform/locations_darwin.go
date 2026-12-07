package platform

import (
	"os"
	"path/filepath"
)

func systemLocations(home string) []Location {
	var list []Location
	for _, v := range []Location{{"Escritorio", "Desktop"}, {"Documentos", "Documents"}, {"Descargas", "Downloads"}} {
		p := filepath.Join(home, v.Path)
		if s, e := os.Stat(p); e == nil && s.IsDir() {
			list = append(list, Location{v.Label, p})
		}
	}
	dirs, _ := os.ReadDir("/Volumes")
	for _, d := range dirs {
		list = append(list, Location{d.Name(), filepath.Join("/Volumes", d.Name())})
	}
	return list
}
