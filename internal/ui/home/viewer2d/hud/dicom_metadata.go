package viewer

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/shared/components"
)

// DicomMetadata is a presentation model, independent of Fyne and image loading.
type DicomMetadata struct {
	Corners     [4][]string // top left/right, bottom left/right
	Edges       [4]string   // top, right, bottom, left
	PixelsPerMM float64
	Calibration string
}

func clinicalDate(raw string) string {
	if d, err := time.Parse("20060102", raw); err == nil {
		return d.Format("Jan 02, 2006")
	}
	return "—"
}
func clinicalTime(raw string) string {
	for _, layout := range []string{"150405.999999", "150405", "1504", "15"} {
		if d, err := time.Parse(layout, raw); err == nil {
			return d.Format("03:04:05 PM")
		}
	}
	return "—"
}
func patientAge(info dicom.Info) string {
	if len(info.Age) == 4 {
		n, err := strconv.Atoi(info.Age[:3])
		units := map[byte]string{'Y': "Years", 'M': "Months", 'W': "Weeks", 'D': "Days"}
		if err == nil && units[info.Age[3]] != "" {
			return fmt.Sprintf("%d %s", n, units[info.Age[3]])
		}
	}
	b, e1 := time.Parse("20060102", info.BirthDate)
	d, e2 := time.Parse("20060102", info.Date)
	if e1 == nil && e2 == nil && !d.Before(b) {
		n := d.Year() - b.Year()
		if d.Month() < b.Month() || d.Month() == b.Month() && d.Day() < b.Day() {
			n--
		}
		return fmt.Sprintf("%d Years", n)
	}
	return "—"
}
func numericMM(raw string) string {
	n, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(n) || math.IsInf(n, 0) {
		return "—"
	}
	return strconv.FormatFloat(n, 'f', -1, 64) + " mm"
}
func imagePlane(orientation string) string {
	parts := strings.Split(orientation, "\\")
	if len(parts) != 6 {
		return "—"
	}
	var v [6]float64
	for i, s := range parts {
		n, e := strconv.ParseFloat(s, 64)
		if e != nil || math.IsNaN(n) || math.IsInf(n, 0) {
			return "—"
		}
		v[i] = n
	}
	// Validate direction cosines before interpreting their normal.
	if _, b := (viewport.View{}).EdgeLabels(orientation); b == "" {
		return "—"
	}
	n := [3]float64{v[1]*v[5] - v[2]*v[4], v[2]*v[3] - v[0]*v[5], v[0]*v[4] - v[1]*v[3]}
	for i, s := range []string{"SAGITTAL", "CORONAL", "AXIAL"} {
		if math.Abs(n[i]) > .999 {
			return s
		}
	}
	return "OBLIQUE"
}
func PixelReadout(info dicom.Info, img *imaging.Image, x, y int) string {
	v, ok := img.ValueAt(x, y)
	if !ok {
		return "Pixel: —"
	}
	unit := ""
	if strings.EqualFold(info.RescaleType, "HU") && img.Modality == nil || img.Modality != nil && strings.EqualFold(info.ModalityUnits, "HU") {
		unit = " HU"
	}
	return fmt.Sprintf("Pixel: %g%s - (%d,%d)", v, unit, x, y)
}
func MetadataFor(info dicom.Info, img *imaging.Image, view viewport.View, mapping viewport.Mapping, scale float64, index, total int, pixel string) DicomMetadata {
	date, clock := info.AcquisitionDate, info.AcquisitionTime
	if len(info.AcquisitionDateTime) >= 8 && date == "" {
		date = info.AcquisitionDateTime[:8]
	}
	if len(info.AcquisitionDateTime) >= 14 && clock == "" {
		clock = info.AcquisitionDateTime[8:14]
	}
	sex := map[string]string{"F": "Female", "M": "Male", "O": "Other"}[info.Sex]
	a, b := mapping.Forward(viewport.Point{}), mapping.Forward(viewport.Point{X: 1})
	zoom := math.Hypot(b.X-a.X, b.Y-a.Y)
	if pixel == "" {
		pixel = "Pixel: —"
	}
	d := DicomMetadata{Corners: [4][]string{
		{components.PatientName(info.Patient), clinicalDate(info.BirthDate), "ID: " + components.ClinicalText(info.PatientID), components.ClinicalText(sex), patientAge(info)},
		{components.ClinicalText(info.Institution), components.ClinicalText(info.StudyDescription), "Study ID: " + components.ClinicalText(info.StudyID), "Ac. Nb: " + components.ClinicalText(info.Accession), "Acq.: " + clinicalDate(date), "Acq.: " + clinicalTime(clock)},
		{fmt.Sprintf("Frame: [1] %d / %d", index, total), fmt.Sprintf("Zoom: %.2f%%", zoom*scale*100), fmt.Sprintf("Window/Level: %g/%g", img.Default.Width, img.Default.Center), pixel, fmt.Sprintf("%s (%dx%d) - %s", components.ClinicalText(info.Modality), img.Width, img.Height, imagePlane(info.Orientation))},
		{fmt.Sprintf("Series Nb: %d", info.SeriesNumber), components.ClinicalText(info.Description), "Thickness: " + numericMM(info.Thickness), "Location: " + numericMM(info.Location)},
	}}
	right, bottom := view.EdgeLabels(info.Orientation)
	d.Edges = [4]string{viewport.Opposite(bottom), right, bottom, viewport.Opposite(right)}
	if strings.HasPrefix(img.Unit, "mm") && img.ColSpacing > 0 && img.RowSpacing > 0 {
		d.PixelsPerMM = zoom / img.ColSpacing
		d.Calibration = img.Unit
	}
	return d
}
