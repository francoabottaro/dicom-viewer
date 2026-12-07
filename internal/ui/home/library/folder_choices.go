package library

import (
	"fmt"
	"sort"
	"strings"
)

// ComparisonFolderChoices keeps separate catalog branches selectable when an
// explicitly opened folder also appears as a descendant of the library root.
func (t CatalogTree) ComparisonFolderChoices() ([]string, map[string]string) {
	paths := make(map[string]string, len(t.Folders))
	counts := make(map[string]int, len(t.Folders))
	folders := make([]string, 0, len(t.Folders))
	for id, folder := range t.Folders {
		label := folder.Path
		if label == "" {
			label = folder.Name
		}
		paths[id] = label
		counts[label]++
		folders = append(folders, id)
	}
	sort.Strings(folders)
	labels := make([]string, 0, len(folders))
	ids := make(map[string]string, len(folders))
	for _, id := range folders {
		base := paths[id]
		if counts[base] > 1 {
			root, _, _ := strings.Cut(strings.TrimPrefix(id, "folder\x00"), "\x00")
			base += " · " + root
		}
		label := base
		for n := 2; ids[label] != "" || label != paths[id] && counts[label] != 0; n++ {
			label = fmt.Sprintf("%s · %d", base, n)
		}
		ids[label] = id
		labels = append(labels, label)
	}
	sort.Strings(labels)
	return labels, ids
}
