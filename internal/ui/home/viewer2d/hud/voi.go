package viewer

import (
	"fmt"
	"strings"

	"dicomviewer/internal/domain/imaging"
)

func VOILabel(d imaging.Display, img *imaging.Image, manual bool) string {
	active := strings.HasPrefix(d.Preset, "voi:") || d.Preset == "" && !manual && !imaging.ValidWindow(img.Window, img.Function) && img.VOI != nil
	if !active {
		return ""
	}
	index := d.VOI
	name := fmt.Sprintf("%d", index+1)
	if index >= 0 && index < len(img.VOIs) && img.VOIs[index].Name != "" {
		name = img.VOIs[index].Name
	}
	return "VOI LUT: " + name
}
