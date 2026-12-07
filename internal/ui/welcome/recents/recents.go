package recents

import (
	"fmt"
	"net/url"
	"path/filepath"
	"strings"

	"dicomviewer/internal/infra/config"
)

func Label(r config.Recent) string {
	name := filepath.Base(filepath.FromSlash(r.Path))
	kind := filepath.Ext(name)
	if r.Kind == "folder" {
		kind = "Carpeta"
	} else if kind == "" {
		kind = "Sin extensión"
	}
	if r.Alias != "" {
		return fmt.Sprintf("%s · %s · %s", kind, r.Alias, name)
	}
	return fmt.Sprintf("%s · %s", kind, name)
}

func Show(r config.Recent) bool {
	return r.Kind != "folder" || !strings.EqualFold(filepath.Base(filepath.FromSlash(r.Path)), "index")
}

// RFC8089 drive/UNC forms; the OS handles only the explicitly chosen location.
func FileLocationURL(path string, windows bool) *url.URL {
	if windows {
		path = strings.ReplaceAll(path, "\\", "/")
		if strings.HasPrefix(path, "//") {
			parts := strings.SplitN(path[2:], "/", 2)
			if len(parts) == 2 {
				return &url.URL{Scheme: "file", Host: parts[0], Path: "/" + parts[1]}
			}
		}
		if len(path) > 1 && path[1] == ':' {
			path = "/" + path
		}
	}
	return &url.URL{Scheme: "file", Path: path}
}
