// Package platform discovers shortcuts without scanning their contents.
package platform

import (
	"os"
	"path/filepath"
	"runtime"
)

type Location struct{ Label, Path string }

func Locations() []Location {
	home, _ := os.UserHomeDir()
	exe, _ := os.Executable()
	list := append([]Location{{"Inicio", home}, {"Aplicación", filepath.Dir(exe)}}, systemLocations(home)...)
	seen := map[string]bool{}
	var out []Location
	for _, l := range list {
		if l.Path != "" && filepath.IsAbs(l.Path) && !seen[l.Path] {
			seen[l.Path] = true
			out = append(out, l)
		}
	}
	return out
}

// ResolveExecutable prefers the physical path. Some mapped Windows drives
// allow opening the executable but do not support resolving its final name.
func ResolveExecutable(name string) (string, error) {
	real, err := filepath.EvalSymlinks(name)
	if err == nil {
		return real, nil
	}
	if runtime.GOOS == "windows" && filepath.IsAbs(name) {
		if info, statErr := os.Lstat(name); statErr == nil && info.Mode().IsRegular() {
			return filepath.Clean(name), nil
		}
	}
	return "", err
}
