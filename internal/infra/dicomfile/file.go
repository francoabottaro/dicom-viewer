package dicomfile

import (
	"context"
	"os"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

func Inspect(ctx context.Context, f *os.File) (dicom.Info, error) {
	s, e := f.Stat()
	if e != nil || !s.Mode().IsRegular() {
		return dicom.Info{}, dicom.Invalid
	}
	return dicom.Read(ctx, f, s.Size())
}
func Decode(ctx context.Context, f *os.File) (dicom.Info, *imaging.Image, error) {
	st, e := f.Stat()
	if e != nil || !st.Mode().IsRegular() {
		return dicom.Info{}, nil, dicom.Invalid
	}
	return dicom.DecodeReader(ctx, f, st.Size())
}
