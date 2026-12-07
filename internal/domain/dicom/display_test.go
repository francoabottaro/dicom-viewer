package dicom

import (
	"bytes"
	"os"
	"testing"

	g "github.com/godicom-dev/godicom"
	tag "github.com/godicom-dev/godicom/tag"
)

func displayObject(t *testing.T, change func(*g.FileDataset)) []byte {
	t.Helper()
	data, err := os.ReadFile(fixture("NATIVE8"))
	if err != nil {
		t.Fatal(err)
	}
	ds, err := g.ReadContext(t.Context(), bytes.NewReader(data), nil)
	if err != nil {
		t.Fatal(err)
	}
	change(ds)
	var out bytes.Buffer
	if err := g.WriteContext(t.Context(), &out, ds, &g.WriteOptions{EnforceFileFormat: true}); err != nil {
		t.Fatal(err)
	}
	return out.Bytes()
}

// REQ-047/048/054: actual encoded Part10 datasets, not fabricated Info structs.
func TestMultipleWindowsVOIAndPolarity(t *testing.T) {
	data := displayObject(t, func(ds *g.FileDataset) {
		ds.Set(g.NewDataElement(tag.WindowCenter, g.VRDS, "0\\10\\20"))
		ds.Set(g.NewDataElement(tag.WindowWidth, g.VRDS, "0\\20\\40"))
		ds.Set(g.NewDataElement(tag.WindowCenterWidthExplanation, g.VRLO, "Invalid\\Tejido\\Hueso"))
		var items []*g.Dataset
		for n := 0; n < 2; n++ {
			item := g.NewDataset()
			item.Set(g.NewDataElement(tag.LUTDescriptor, g.VRSS, []int{2, -10, 8}))
			item.Set(g.NewDataElement(tag.LUTData, g.VROW, []byte{0, 0, byte(100 + 100*n), 0}))
			item.Set(g.NewDataElement(tag.LUTExplanation, g.VRLO, []string{"Fabricante A", "Fabricante B"}[n]))
			items = append(items, item)
		}
		ds.Set(g.NewDataElement(tag.VOILUTSequence, g.VRSQ, g.NewSequence(items)))
		ds.Set(g.NewDataElement(tag.PhotometricInterpretation, g.VRCS, "MONOCHROME1"))
		ds.Set(g.NewDataElement(tag.PresentationLUTShape, g.VRCS, "INVERSE"))
	})
	_, img, err := DecodeReader(t.Context(), bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	if len(img.Windows) != 2 || img.Windows[0].Name != "Tejido" || len(img.VOIs) != 2 || img.VOIs[1].Name != "Fabricante B" || img.VOIs[0].LUT.First != -10 {
		t.Fatal("multiple alternatives lost", img.Format)
	}
	if !img.Negative || img.Photometric != "MONOCHROME1" || img.PresentationShape != "INVERSE" {
		t.Fatal("original polarity lost or inverted twice")
	}
	a := img.Table(img.Default, false, true)
	b := img.Table(img.Default, true, true)
	for n := range a {
		if uint16(a[n])+uint16(b[n]) != 255 {
			t.Fatal("manual inversion not exactly once")
		}
	}
}

func TestModalityConflictAndUnsupportedColor(t *testing.T) {
	data := displayObject(t, func(ds *g.FileDataset) {
		item := g.NewDataset()
		item.Set(g.NewDataElement(tag.LUTDescriptor, g.VRUS, []uint16{2, 0, 8}))
		item.Set(g.NewDataElement(tag.LUTData, g.VROW, []byte{0, 0, 255, 0}))
		ds.Set(g.NewDataElement(tag.ModalityLUTSequence, g.VRSQ, g.NewSequence([]*g.Dataset{item})))
	})
	if _, err := Read(t.Context(), bytes.NewReader(data), int64(len(data))); err == nil {
		t.Fatal("incompatible modality/rescale accepted")
	}
	for _, photo := range []string{"RGB", "YBR_FULL", "PALETTE COLOR"} {
		data := displayObject(t, func(ds *g.FileDataset) { ds.Set(g.NewDataElement(tag.PhotometricInterpretation, g.VRCS, photo)) })
		info, img, err := DecodeReader(t.Context(), bytes.NewReader(data), int64(len(data)))
		if !info.Opaque || img != nil || err != Unsupported {
			t.Fatal("unsupported color reached monochrome pipeline", photo, err)
		}
	}
}

func TestPhotometricShapeAndImplicitPadding(t *testing.T) {
	for _, photo := range []string{"MONOCHROME1", "MONOCHROME2"} {
		for _, shape := range []string{"IDENTITY", "INVERSE"} {
			data := displayObject(t, func(ds *g.FileDataset) {
				ds.Set(g.NewDataElement(tag.PhotometricInterpretation, g.VRCS, photo))
				ds.Set(g.NewDataElement(tag.PresentationLUTShape, g.VRCS, shape))
				ds.Set(g.NewDataElement(tag.PixelPaddingValue, g.VRUS, uint16(0)))
				ds.Set(g.NewDataElement(tag.PixelPaddingRangeLimit, g.VRUS, uint16(1)))
			})
			_, img, err := DecodeReader(t.Context(), bytes.NewReader(data), int64(len(data)))
			if err != nil {
				t.Fatal(photo, shape, err)
			}
			if img.Negative != (shape == "INVERSE") || !img.Padding || img.PadMin != 0 || img.PadMax != 1 {
				t.Fatal("photometric/shape or implicit padding", photo, shape, img.Format)
			}
		}
	}
}
