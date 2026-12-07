package mprcache

import (
	"context"
	"crypto/rand"

	"dicomviewer/internal/domain/mpr"
)

func buildVolume(ctx context.Context, sources []mpr.Source, limit int64, progress mpr.Progress) (*mpr.Volume, error) {
	return mpr.Build(ctx, sources, limit, progress, rand.Read)
}

func vector(v [3]float64) string { return ds(v[0]) + "\\" + ds(v[1]) + "\\" + ds(v[2]) }
