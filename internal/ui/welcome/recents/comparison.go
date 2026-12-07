package recents

import (
	"path/filepath"

	"dicomviewer/internal/infra/filesystem"
)

// Comparison chooses at most four visible originals, prioritizing distinct series.
func Comparison(catalog []filesystem.Item, seen map[string]bool) []filesystem.Item {
	choices := []filesystem.Item{}
	groups := map[string]bool{}
	for _, item := range catalog {
		if !seen[item.Key()] || item.Opaque {
			continue
		}
		key := filepath.Dir(filesystem.SourceName(item)) + "\x00" + item.Series
		if !groups[key] {
			choices = append(choices, item)
			groups[key] = true
		}
		if len(choices) == 4 {
			break
		}
	}
	if len(choices) < 2 {
		choices = nil
		for _, item := range catalog {
			if seen[item.Key()] && !item.Opaque {
				choices = append(choices, item)
			}
			if len(choices) == 4 {
				break
			}
		}
	}
	return choices
}
