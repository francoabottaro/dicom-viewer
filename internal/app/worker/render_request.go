package worker

import (
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
)

// A raster request is unchanged by hover, focus, status text or repainting a
// surrounding widget. Published surfaces remain immutable until replacement.
type RenderRequest struct {
	source         string
	view           viewport.View
	window         imaging.Window
	display        imaging.Display
	manual, invert bool
	size           [2]float32
	scale          float32
}

func NewRenderRequest(source string, view viewport.View, window imaging.Window, display imaging.Display, manual, invert bool, width, height, scale float32) RenderRequest {
	return RenderRequest{source, view, window, display, manual, invert, [2]float32{width, height}, scale}
}
