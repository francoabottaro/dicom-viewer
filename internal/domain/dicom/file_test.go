package dicom

import (
	"context"
	"os"
	"path/filepath"

	"dicomviewer/internal/domain/imaging"
)

func decodeFixture(ctx context.Context, f *os.File) (Info, *imaging.Image, error) {
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return Info{}, nil, Invalid
	}
	return DecodeReader(ctx, f, st.Size())
}

func fixture(name string) string { return filepath.Join("..", "..", "..", "testdata", "dicom", name) }
