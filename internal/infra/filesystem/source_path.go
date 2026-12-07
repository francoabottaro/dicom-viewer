package filesystem

import (
	"path/filepath"
)

// A ZIP behaves as a folder in the sidebar, including its internal directories.
func SourceName(item Item) string {
	return filepath.Join(item.Root, item.Name, filepath.FromSlash(item.Member))
}
