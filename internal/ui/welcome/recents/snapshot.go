package recents

import (
	"image"

	"dicomviewer/internal/infra/filesystem"
)

type Preview struct {
	Item                         filesystem.Item
	Ready, Loading, Ambiguous    bool
	State                        string
	Thumb                        image.Image
	ThumbRequested, ThumbLoading bool
}
