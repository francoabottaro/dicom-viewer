package worker

import (
	"context"

	"dicomviewer/internal/app/session"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/filesystem"
)

// Prefetch queues the immediately adjacent slices that fit in the cache.
// publish receives the original cache generation. The caller owns viewport
// validity and schedules its publication on the proper thread.
func Prefetch(queue *Worker, key string, images *session.Images, item filesystem.Item, direction int,
	nextItem func(filesystem.Item, int) (filesystem.Item, bool),
	decode func(context.Context, filesystem.Item) (*imaging.Image, error),
	publish func(filesystem.Item, *imaging.Image, uint64)) {
	if direction == 0 {
		direction = 1
	}
	stats := images.Stats()
	limit := int64(stats.Limit)
	var neighbours []filesystem.Item
	var reserved int64
	for _, step := range []int{direction, -direction} {
		next, ok := nextItem(item, step)
		if !ok {
			continue
		}
		f := next.Format
		bytes := int64(f.Width) * int64(f.Height) * int64(f.Allocated/8)
		bytes += int64((&imaging.Image{Format: f}).MemoryBytes())
		// Preserve the neighbour in the navigation direction if both do not fit.
		if bytes <= 0 || bytes > limit-reserved {
			continue
		}
		reserved += bytes
		if images.Cached(next.ImageKey()) == nil {
			neighbours = append(neighbours, next)
		}
	}
	if len(neighbours) == 0 {
		return
	}
	queue.Submit(key, false, func(ctx context.Context) {
		for _, next := range neighbours {
			if ctx.Err() != nil {
				return
			}
			img, err := decode(ctx, next)
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				continue
			}
			publish(next, img, stats.Generation)
		}
	})
}
