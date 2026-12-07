package library

import (
	"context"
	"path/filepath"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/platform"
	"dicomviewer/internal/infra/transfer"
)

func AvailableBytes(root string) (uint64, error) {
	available, err := platform.Free(root)
	if err == nil {
		return available, nil
	}
	return platform.Free(filepath.Dir(root))
}

func Import(ctx context.Context, prefs *config.Store, root string, items []filesystem.Item, preserve bool, limits archive.Limits, progress transfer.Progress) (transfer.Imported, bool, error) {
	path, temporary, err := prefs.ImportPathFor(root)
	if err != nil {
		return transfer.Imported{}, false, err
	}
	result, err := transfer.Import(ctx, path, items, preserve, limits, progress)
	return result, temporary, err
}
