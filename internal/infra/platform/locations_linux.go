package platform

import (
	"bufio"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func systemLocations(home string) []Location {
	var list []Location
	config, err := os.UserConfigDir()
	if err == nil {
		f, err := os.Open(filepath.Join(config, "user-dirs.dirs"))
		if err == nil {
			defer f.Close()
			labels := map[string]string{"XDG_DESKTOP_DIR": "Escritorio", "XDG_DOCUMENTS_DIR": "Documentos", "XDG_DOWNLOAD_DIR": "Descargas"}
			s := bufio.NewScanner(f)
			for s.Scan() {
				key, val, ok := strings.Cut(strings.TrimSpace(s.Text()), "=")
				label := labels[key]
				if !ok || label == "" {
					continue
				}
				path, e := strconv.Unquote(val)
				if e != nil {
					continue
				}
				if strings.HasPrefix(path, "$HOME/") {
					path = filepath.Join(home, path[6:])
				}
				if filepath.IsAbs(path) {
					list = append(list, Location{label, path})
				}
			}
		}
	}
	list = append(list, Location{"Sistema", "/"})
	f, err := os.Open("/proc/self/mountinfo")
	if err != nil {
		return list
	}
	defer f.Close()
	s := bufio.NewScanner(f)
	for s.Scan() {
		fields := strings.Fields(s.Text())
		if len(fields) < 6 {
			continue
		}
		path := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\134`, "\\").Replace(fields[4])
		if strings.HasPrefix(path, "/media/") || strings.HasPrefix(path, "/run/media/") || strings.HasPrefix(path, "/mnt/") || strings.Contains(s.Text(), " - cifs ") || strings.Contains(s.Text(), " - nfs") {
			list = append(list, Location{filepath.Base(path), path})
		}
	}
	return list
}
