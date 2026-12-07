package cache

import (
	"testing"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

func TestMetadataBudgetAndIsolation(t *testing.T) {
	info := dicom.Info{Patient: "SYNTHETIC", References: []string{"IM"}}
	info.Format.Modality = &imaging.LUT{Values: make([]uint16, 65536)}
	n := metadataBytes(info) + 1
	m := NewMetadata(2 * n)
	m.Put("a", info)
	m.Put("b", info)
	a, ok := m.Get("a")
	if !ok || a.Format.Modality != nil {
		t.Fatal("retained LUT")
	}
	a.References[0] = "changed"
	b, _ := m.Get("a")
	if b.References[0] != "IM" {
		t.Fatal("mutable cached metadata")
	}
	m.Put("c", info)
	if _, ok = m.Get("b"); ok || m.Used() > 2*n {
		t.Fatal("not a byte bounded LRU")
	}
	m.Put("e", dicom.Info{References: []string{}})
	e, ok := m.Get("e")
	if !ok || e.References == nil {
		t.Fatal("empty DICOMDIR became an image")
	}
	m.SetLimit(0)
	if m.Used() != 0 {
		t.Fatal("resources not released")
	}
}
