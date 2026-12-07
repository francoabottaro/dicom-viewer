package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/presets"
)

func TestPaletteValidation(t *testing.T) {
	good := paletteText()
	for _, raw := range []string{"", strings.Repeat("0 0 0\n", 255), good + "0 0 0\n", strings.Replace(good, "0 255 0", "256 0 0", 1), strings.Replace(good, "0 255 0", "-1 0 0", 1), strings.Replace(good, "0 255 0", "0 X 0", 1), strings.Repeat("1", 8193)} {
		if _, err := presets.ReadPalette("Custom", strings.NewReader(raw)); err == nil {
			t.Fatal("accepted invalid RGB", len(raw))
		}
	}
	p, err := presets.ReadPalette("Custom", strings.NewReader(good))
	if err != nil || p.Values[0] != (imaging.RGB{G: 255}) || p.At(0, true) != (imaging.RGB{R: 255, B: 127}) {
		t.Fatal("RGB order/index inversion", p, err)
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "Gray.lut"), []byte(good), 0600)
	os.WriteFile(filepath.Join(dir, "Custom.lut"), []byte(good), 0600)
	c := presets.Defaults()
	if err := loadPalettes(c, dir); err == nil {
		t.Fatal("duplicate reserved name accepted")
	}
	if p, err := c.Palette("Custom"); p == nil || err != nil {
		t.Fatal(err)
	}
	if _, err := presets.Read(strings.NewReader(`{"Version":2}`)); err == nil {
		t.Fatal("version accepted")
	}
	if err := presets.Validate(presets.File{Version: 1, Presets: []presets.Window{{Name: "Test", Modality: "CT", WW: 0}}}); err == nil {
		t.Fatal("invalid window preset")
	}
}
func FuzzPalette(f *testing.F) {
	f.Add(paletteText())
	f.Add("255 0 1\n")
	f.Fuzz(func(t *testing.T, s string) {
		p, err := presets.ReadPalette("Test", strings.NewReader(s))
		if err == nil && p == nil {
			t.Fatal("nil palette")
		}
	})
}

func paletteText() string {
	var s strings.Builder
	for n := 0; n < 256; n++ {
		fmt.Fprintf(&s, "%d %d %d\n", n, 255-n, n/2)
	}
	return s.String()
}
