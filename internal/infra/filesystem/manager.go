package filesystem

import (
	"context"
	"fmt"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/cache"
	"dicomviewer/internal/infra/source"
)

// Manager shares access/caches across UI views without owning catalog or pixels.
// Indexing still has one implementation, also used by imports and exports.
type Manager struct {
	Metadata  *cache.Metadata
	Temporary *source.TempCache
}

func NewManager(metadata int, temporary *source.TempCache) *Manager {
	return &Manager{Metadata: cache.NewMetadata(metadata), Temporary: temporary}
}
func (m *Manager) Decode(ctx context.Context, item Item) (*imaging.Image, error) {
	return item.decode(ctx, m.Temporary)
}
func (m *Manager) Scan(ctx context.Context, paths []string, recursive bool, limits archive.Limits, report func(Progress)) error {
	return scanWith(ctx, paths, recursive, limits, report, m)
}
func (m *Manager) Forget(item Item) {
	key := fmt.Sprintf("%s\x00%s\x00%d:%d", item.Root, item.Name, item.containerSize, item.modified)
	if item.Member != "" {
		key += fmt.Sprintf("\x00%s:%d:%d", item.Member, item.Size, item.checksum)
	}
	m.Metadata.Remove(key)
	if m.Temporary != nil {
		m.Temporary.Forget(item.ImageKey())
	}
}
func (m *Manager) Close() error {
	m.Metadata.Clear()
	if m.Temporary != nil {
		return m.Temporary.Close()
	}
	return nil
}
