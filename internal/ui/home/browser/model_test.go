package browser

import (
	"testing"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/filesystem"
)

// REQ-007,030,036. Group identities and instance order without decoding pixels.
func TestSeriesMetadataGrouping(t *testing.T) {
	base := filesystem.Item{Root: "/source", Name: "b", Info: dicom.Info{Patient: "Paciente", PatientID: "1", Issuer: "hospital", Study: "study", Series: "series", Date: "20260729", Description: "VOLUMEN SIMPLE", Instance: 2, Frames: 1}}
	first := base
	first.Name = "a"
	first.Instance = 1
	otherOrigin := base
	otherOrigin.Root = "/other"
	otherIssuer := base
	otherIssuer.Issuer = "other hospital"
	otherStudy := base
	otherStudy.Study = "other study"
	otherSeries := base
	otherSeries.Series = "other series"
	archive := base
	archive.Name = "study.zip"
	archive.Member = "IM1"
	local := base
	local.Local = true
	missing := base
	missing.Series = ""
	missing.Name = "unknown1"
	missing2 := missing
	missing2.Name = "unknown2"
	frames := base
	frames.Series = "multiframe"
	frames.Frames = 101
	frames.Opaque = true
	all := BuildSeriesItems([]filesystem.Item{base, first, otherOrigin, otherIssuer, otherStudy, otherSeries, archive, local, missing, missing2, frames})
	if len(all) != 10 {
		t.Fatal("independent identities were merged", len(all))
	}
	for _, series := range all {
		if series.ID == SeriesID(base) && (len(series.Items) != 2 || series.Items[0].Instance != 1 || series.Slices != 2 || series.Name != "VOLUMEN SIMPLE") {
			t.Fatal("series order/count/description", series)
		}
		if series.ID == SeriesID(frames) && series.Slices != 101 {
			t.Fatal("badge lost multiframe metadata")
		}
	}
	if StudyDate("20260729") != "29 jul 2026" || StudyDate("") != "Sin fecha" {
		t.Fatal("date header formatting")
	}
	if !all[0].Matches("2026") {
		t.Fatal("date search")
	}
	// Unqualified patient IDs are scoped to origin and name, not one study.
	unqualified := base
	unqualified.Issuer = ""
	secondStudy := unqualified
	secondStudy.Study = "second study"
	secondStudy.Patient = "  PACIENTE  "
	if OriginID(unqualified) != OriginID(secondStudy) || SeriesID(unqualified) == SeriesID(secondStudy) {
		t.Fatal("patient chooser should span distinct studies without merging series")
	}
	secondStudy.Patient = "Otra persona"
	if OriginID(unqualified) == OriginID(secondStudy) {
		t.Fatal("unqualified patient ID merged different names")
	}
}

func TestThumbnailItemUsesCentralDecodableSlice(t *testing.T) {
	series := SeriesItem{Items: []filesystem.Item{
		{Name: "first"}, {Name: "before middle"}, {Name: "middle"}, {Name: "after middle"}, {Name: "last"},
	}}
	if got := series.ThumbnailItem().Name; got != "middle" {
		t.Fatal("expected middle thumbnail", got)
	}
	series.Items[2].Opaque = true
	series.Items[1].Opaque = true
	if got := series.ThumbnailItem().Name; got != "after middle" {
		t.Fatal("expected closest decodable thumbnail", got)
	}
	if got := series.Representative().Name; got != "first" {
		t.Fatal("opening the series must still select the first decodable slice", got)
	}
	for i := range series.Items {
		series.Items[i].Opaque = true
	}
	if got := series.ThumbnailItem().Name; got != "first" {
		t.Fatal("expected metadata representative when no thumbnail is supported", got)
	}
	if got := (SeriesItem{}).ThumbnailItem().Name; got != "" {
		t.Fatal("unexpected thumbnail for empty series", got)
	}
}
