package browser

import (
	"path/filepath"
	"slices"

	"dicomviewer/internal/infra/filesystem"
)

func (s *SeriesSidebar) updateFolders(models []SeriesItem) {
	folders := make(map[string]string)
	for _, model := range models {
		for path, label := range model.folders {
			current, exists := folders[path]
			if !exists || len(label) < len(current) {
				folders[path] = label
			}
		}
	}
	all := s.tr("Todas las carpetas")
	s.Folders.PlaceHolder = s.tr("Carpetas")
	if len(folders) < 2 {
		s.folder = ""
		s.folderPaths = nil
		if s.Folders.Visible() {
			s.Folders.SetOptions(nil)
			s.Folders.ClearSelected()
			s.Folders.Hide()
		}
		return
	}
	counts := make(map[string]int)
	for _, label := range folders {
		counts[label]++
	}
	s.folderPaths = make(map[string]string, len(folders))
	options := make([]string, 0, len(folders))
	selected := all
	for path, label := range folders {
		if counts[label] > 1 || label == all {
			label = path
		}
		s.folderPaths[label] = path
		options = append(options, label)
		if path == s.folder {
			selected = label
		}
	}
	if selected == all {
		s.folder = ""
	}
	slices.Sort(options)
	options = append([]string{all}, options...)
	if !slices.Equal(s.Folders.Options, options) {
		s.Folders.SetOptions(options)
	}
	if s.Folders.Selected != selected {
		s.Folders.SetSelected(selected)
	}
	s.Folders.Show()
}

func (s *SeriesSidebar) ResetFolder() bool {
	changed := s.folder != ""
	s.folder = ""
	return changed
}

func (s *SeriesSidebar) IncludesFolder(item filesystem.Item) bool {
	if s.folder == "" {
		return true
	}
	relative, err := filepath.Rel(s.folder, filesystem.SourceName(item))
	return err == nil && filepath.IsLocal(relative)
}
