package recents

import (
	"context"
	"image"
	"os"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
)

type Metadata struct {
	Item      filesystem.Item
	State     string
	Ambiguous bool
}

func Inspect(ctx context.Context, sources *filesystem.Manager, path string, recursive bool, limits archive.Limits, compatible func(filesystem.Item, filesystem.Item) bool) Metadata {
	result := Metadata{}
	if _, err := os.Stat(path); err != nil {
		result.State = "Origen no disponible · Localizar…"
	} else {
		scanCtx, cancel := context.WithCancel(ctx)
		defer cancel()
		count := 0
		err := sources.Scan(scanCtx, []string{path}, recursive, limits, func(progress filesystem.Progress) {
			for _, item := range progress.Items {
				count++
				if count == 1 {
					result.Item = item
				} else if !compatible(result.Item, item) || result.Item.Study != item.Study {
					result.Ambiguous = true
				}
			}
			if progress.Visited > 4096 {
				result.Ambiguous = true
				result.State = "Vista previa limitada · Abra el origen para explorar"
				cancel()
			}
		})
		if err != nil || count == 0 {
			result.Ambiguous = true
			if result.State == "" {
				result.State = "No se pudo completar la lectura"
			}
		}
	}
	return result
}
func Thumbnail(ctx context.Context, sources *filesystem.Manager, engine *imaging.Engine, item filesystem.Item) image.Image {
	var thumb image.Image
	if img, err := sources.Decode(ctx, item); err == nil {
		mapping := (viewport.View{}).Map(img.Width, img.Height, img.ColSpacing, img.RowSpacing, 64, 64)
		if tf, err := (imaging.Display{}).Prepare(ctx, img, img.Default, false, false); err == nil {
			thumb, _ = viewport.RenderDisplay(ctx, engine, img, mapping, tf, nil, false, 64, 64, 1)
		}
	}
	return thumb
}
