package pane

import "dicomviewer/internal/app/worker"

func (p *Pane) request() worker.RenderRequest {
	return worker.NewRenderRequest(p.Item.ImageKey(), p.View, p.Window, p.Display, p.Manual, p.Invert, p.Size().Width, p.Size().Height, p.host.Win.Canvas().Scale())
}
