package internal_test

import (
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestLayerDependencies checks every platform's Go sources, including files
// excluded by the active build tags. The compiler also checks the import graph.
func TestLayerDependencies(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() || !strings.HasSuffix(path, ".go") {
			return nil
		}
		from := filepath.ToSlash(filepath.Dir(path))
		if from == "." { // Only the boundary test lives at internal's root.
			return nil
		}
		source, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range source.Imports {
			imported, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !allowedImport(from, imported, strings.HasSuffix(path, "_test.go")) {
				t.Errorf("%s imports %q across an architecture boundary", path, imported)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func allowedImport(from, imported string, test bool) bool {
	sourceLayer, _, _ := strings.Cut(from, "/")
	target, internal := strings.CutPrefix(imported, "dicomviewer/internal/")
	if !internal {
		if imported == "fyne.io/fyne/v2" || strings.HasPrefix(imported, "fyne.io/fyne/v2/") {
			return sourceLayer == "ui"
		}
		if sourceLayer == "domain" && !test {
			root, _, _ := strings.Cut(imported, "/")
			return !slices.Contains([]string{"os", "net", "syscall"}, root) &&
				!strings.HasPrefix(imported, "golang.org/x/sys/")
		}
		return true
	}
	targetLayer, _, _ := strings.Cut(target, "/")
	switch sourceLayer {
	case "shared":
		return false
	case "domain":
		return targetLayer == "domain" || targetLayer == "shared"
	case "infra":
		return targetLayer == "infra" || targetLayer == "domain" || targetLayer == "shared"
	case "app":
		return targetLayer == "app" || targetLayer == "infra" || targetLayer == "domain" || targetLayer == "shared"
	case "ui":
		return targetLayer != "ui" || allowedUIImport(from, target)
	default:
		return false
	}
}

func allowedUIImport(from, target string) bool {
	switch {
	case from == "ui":
		return strings.HasPrefix(target, "ui/home/shell")
	case strings.HasPrefix(from, "ui/shared/"):
		return strings.HasPrefix(target, "ui/shared/")
	case strings.HasPrefix(from, "ui/welcome"):
		return strings.HasPrefix(target, "ui/shared/") || strings.HasPrefix(target, "ui/welcome/")
	case strings.HasPrefix(from, "ui/home/shell"):
		return target != "ui"
	case strings.HasPrefix(from, "ui/home/"):
		slice, _, _ := strings.Cut(strings.TrimPrefix(from, "ui/home/"), "/")
		return strings.HasPrefix(target, "ui/shared/") ||
			strings.HasPrefix(target+"/", "ui/home/"+slice+"/") ||
			slice == "mpr" && target == "ui/home/viewer2d/hud"
	default:
		return false
	}
}
