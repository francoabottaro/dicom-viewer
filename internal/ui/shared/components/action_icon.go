package components

import (
	"fyne.io/fyne/v2"

	"dicomviewer/assets"
)

// ActionIcon loads a bundled SVG shared by the toolbar, menus and dialogs.
func ActionIcon(icon string) fyne.Resource {
	name := icon + ".svg"
	svg, err := assets.ToolbarIcons.ReadFile("toolbar/" + name)
	if err != nil {
		panic(err)
	}
	return fyne.NewStaticResource(name, svg)
}
