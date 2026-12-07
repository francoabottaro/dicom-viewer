package presets

import (
	"testing"

	"dicomviewer/internal/domain/imaging"
)

func TestCatalogOrderAndModalities(t *testing.T) {
	c := Defaults()
	img := &imaging.Image{Format: imaging.Format{Windows: []imaging.WindowPreset{{Name: "Fabricante", Window: imaging.Window{Width: 5}}}, VOIs: []imaging.VOIPreset{{Name: "VOI original", LUT: &imaging.LUT{}}}}}
	items := c.Items(img, "CT")
	if len(items) != 11 || items[0].Name != "DICOM · Fabricante" || items[1].ID != "voi:0" || items[2].ID != "auto" || items[3].ID != "range" || items[4].Window != (imaging.Window{Width: 110, Center: 35}) || items[10].ID != "Manual" {
		t.Fatal(items)
	}
	for _, modality := range []string{"CR", "DX", "MG", "MR", "US"} {
		if len(c.Items(img, modality)) != 5 {
			t.Fatal("CT presets leaked", modality)
		}
	}
	if len(c.Palettes) != 5 {
		t.Fatal("missing embedded palettes")
	}
	for _, p := range c.Palettes {
		for n := 0; n < 256; n++ {
			if p.Values[n] != p.Reversed[255-n] {
				t.Fatal("reversed RGB index")
			}
		}
	}
}
