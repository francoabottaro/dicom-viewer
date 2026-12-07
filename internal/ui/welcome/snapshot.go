package welcome

import (
	"image"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/welcome/patient"
)

type PreviewSnapshot struct {
	Item                      filesystem.Item
	Ready, Loading, Ambiguous bool
	State                     string
	Thumb                     image.Image
}

func (p *PreviewSnapshot) OriginalPatient() string {
	return patient.OriginalName(p.Item)
}
