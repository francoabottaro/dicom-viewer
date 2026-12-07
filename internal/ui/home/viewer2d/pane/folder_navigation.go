package pane

import (
	"path/filepath"

	"dicomviewer/internal/infra/filesystem"
)

type FolderNavigation struct {
	Path      string
	Recursive bool
}

func (f FolderNavigation) caption(item filesystem.Item) string {
	rel, _ := filepath.Rel(f.Path, filesystem.SourceName(item))
	return filepath.Join(filepath.Base(f.Path), rel)
}

func (f FolderNavigation) Contains(item filesystem.Item) bool {
	rel, err := filepath.Rel(f.Path, filepath.Dir(filesystem.SourceName(item)))
	return err == nil && (rel == "." || f.Recursive && filepath.IsLocal(rel))
}
