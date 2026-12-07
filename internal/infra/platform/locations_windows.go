package platform

import "golang.org/x/sys/windows"

func systemLocations(home string) []Location {
	var list []Location
	for _, folder := range []struct {
		name string
		id   *windows.KNOWNFOLDERID
	}{{"Escritorio", windows.FOLDERID_Desktop}, {"Documentos", windows.FOLDERID_Documents}, {"Descargas", windows.FOLDERID_Downloads}} {
		if p, e := windows.KnownFolderPath(folder.id, 0); e == nil {
			list = append(list, Location{folder.name, p})
		}
	}
	drives, _ := windows.GetLogicalDrives()
	for i := 0; i < 26; i++ {
		if drives&(1<<i) != 0 {
			p := string(rune('A'+i)) + `:\`
			list = append(list, Location{p, p})
		}
	}
	return list
}
