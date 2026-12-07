package platform

import (
	"io/fs"
	"strings"
)

// HiddenEntry applies discovery exclusions and the host's hidden attributes.
func HiddenEntry(entry fs.DirEntry) bool {
	return strings.HasPrefix(entry.Name(), ".") ||
		entry.IsDir() && strings.EqualFold(entry.Name(), "index") || nativeHidden(entry)
}
