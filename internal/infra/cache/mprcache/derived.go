package mprcache

import (
	"context"
	"encoding/binary"
	"os"
	"strconv"
	"strings"
	"unicode/utf8"

	g "github.com/godicom-dev/godicom"
	t "github.com/godicom-dev/godicom/tag"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
)

func description(s string) string {
	for len(s) > 64 {
		_, size := utf8.DecodeLastRuneInString(s)
		s = s[:len(s)-size]
	}
	return s
}

// WriteDerived writes a Secondary Capture image with the image plane and frame
// of reference modules (DICOM PS3.3 A.8). It never writes to the source files.
func WriteDerived(ctx context.Context, path string, info dicom.Info, img *imaging.Image) error {
	fd := &g.FileDataset{Dataset: g.NewDataset(), FileMeta: g.NewFileMetaDataset()}
	fd.FileMeta.Set(g.NewDataElement(t.TransferSyntaxUID, g.VRUI, "1.2.840.10008.1.2.1"))
	for _, v := range []struct {
		tag   g.Tag
		vr    g.VR
		value string
	}{
		{t.SpecificCharacterSet, g.VRCS, "ISO_IR 192"}, {t.SOPClassUID, g.VRUI, info.Class}, {t.SOPInstanceUID, g.VRUI, info.UID}, {t.PatientName, g.VRPN, info.Patient}, {t.PatientID, g.VRLO, info.PatientID}, {t.IssuerOfPatientID, g.VRLO, info.Issuer}, {t.PatientBirthDate, g.VRDA, info.BirthDate}, {t.PatientSex, g.VRCS, info.Sex}, {t.PatientAge, g.VRAS, info.Age},
		{t.StudyInstanceUID, g.VRUI, info.Study}, {t.SeriesInstanceUID, g.VRUI, info.Series}, {t.FrameOfReferenceUID, g.VRUI, info.FrameOfReference}, {t.PositionReferenceIndicator, g.VRLO, ""}, {t.Modality, g.VRCS, info.Modality}, {t.StudyDate, g.VRDA, info.Date}, {t.StudyTime, g.VRTM, info.StudyTime}, {t.StudyID, g.VRSH, info.StudyID}, {t.AccessionNumber, g.VRSH, info.Accession}, {t.StudyDescription, g.VRLO, description(info.StudyDescription)}, {t.SeriesDescription, g.VRLO, description(info.Description)},
		{t.InstitutionName, g.VRLO, description(info.Institution)}, {t.ReferringPhysicianName, g.VRPN, ""}, {t.Manufacturer, g.VRLO, "DICOM Viewer"}, {t.ConversionType, g.VRCS, "WSD"}, {t.ImageType, g.VRCS, info.ImageType}, {t.DerivationDescription, g.VRST, "Orthogonal reformat; original voxel samples preserved"}, {t.InstanceNumber, g.VRIS, info.InstanceText}, {t.SeriesNumber, g.VRIS, info.SeriesText},
		// Unknown laterality is left empty. The Image Plane module below
		// carries the orientation and position of the derived samples.
		{t.Laterality, g.VRCS, info.Laterality}, {t.PatientOrientation, g.VRCS, ""},
		{t.ImageOrientationPatient, g.VRDS, info.ImageOrientation}, {t.ImagePositionPatient, g.VRDS, info.ImagePosition}, {t.PixelSpacing, g.VRDS, info.PixelSpacing}, {t.SliceThickness, g.VRDS, info.Thickness}, {t.SpacingBetweenSlices, g.VRDS, info.SliceSpacing}, {t.SliceLocation, g.VRDS, info.Location}, {t.RescaleType, g.VRLO, info.RescaleType}, {t.RescaleSlope, g.VRDS, ds(img.Slope)}, {t.RescaleIntercept, g.VRDS, ds(img.Intercept)}, {t.WindowWidth, g.VRDS, ds(img.Default.Width)}, {t.WindowCenter, g.VRDS, ds(img.Default.Center)}, {t.AcquisitionDate, g.VRDA, info.AcquisitionDate}, {t.AcquisitionTime, g.VRTM, info.AcquisitionTime},
	} {
		if img.Modality != nil && (v.tag == t.RescaleSlope || v.tag == t.RescaleIntercept || v.tag == t.RescaleType) {
			continue
		}
		fd.Set(g.NewDataElement(v.tag, v.vr, v.value))
	}
	photo := "MONOCHROME2"
	if img.Negative {
		photo = "MONOCHROME1"
	}
	if img.Photometric != "" {
		photo = img.Photometric
	}
	fd.Set(g.NewDataElement(t.PhotometricInterpretation, g.VRCS, photo))
	if img.PresentationShape != "" && img.Presentation == nil {
		fd.Set(g.NewDataElement(t.PresentationLUTShape, g.VRCS, img.PresentationShape))
	}
	if len(img.Windows) > 0 {
		var centers, widths, names []string
		for _, w := range img.Windows {
			centers = append(centers, ds(w.Window.Center))
			widths = append(widths, ds(w.Window.Width))
			names = append(names, w.Name)
		}
		fd.Set(g.NewDataElement(t.WindowCenter, g.VRDS, strings.Join(centers, "\\")))
		fd.Set(g.NewDataElement(t.WindowWidth, g.VRDS, strings.Join(widths, "\\")))
		fd.Set(g.NewDataElement(t.WindowCenterWidthExplanation, g.VRLO, strings.Join(names, "\\")))
	}
	sign := 0
	if img.Signed {
		sign = 1
	}
	for _, v := range []struct {
		tag   g.Tag
		value int
	}{{t.Rows, img.Height}, {t.Columns, img.Width}, {t.SamplesPerPixel, 1}, {t.BitsAllocated, img.Allocated}, {t.BitsStored, img.Stored}, {t.HighBit, img.High}, {t.PixelRepresentation, sign}} {
		fd.Set(g.NewDataElement(v.tag, g.VRUS, uint16(v.value)))
	}
	// Preserve all lookup tables as sequences, rather than baking windowed bytes.
	for _, v := range []struct {
		tag g.Tag
		lut *imaging.LUT
	}{{t.ModalityLUTSequence, img.Modality}, {t.VOILUTSequence, img.VOI}, {t.PresentationLUTSequence, img.Presentation}} {
		if v.lut == nil {
			continue
		}
		tables := []*imaging.LUT{v.lut}
		var names []string
		if v.tag == t.VOILUTSequence && len(img.VOIs) > 0 {
			tables = nil
			for _, p := range img.VOIs {
				tables = append(tables, p.LUT)
				names = append(names, p.Name)
			}
		}
		var items []*g.Dataset
		for n, lut := range tables {
			item := g.NewDataset()
			if n < len(names) && names[n] != "" {
				item.Set(g.NewDataElement(t.LUTExplanation, g.VRLO, names[n]))
			}
			first := uint16(lut.First)
			count := uint16(len(lut.Values))
			if lut.First < 0 {
				item.Set(g.NewDataElement(t.LUTDescriptor, g.VRSS, []int{int(int16(count)), int(int16(first)), lut.Bits}))
			} else {
				item.Set(g.NewDataElement(t.LUTDescriptor, g.VRUS, []uint16{count, first, uint16(lut.Bits)}))
			}
			data := make([]byte, 2*len(lut.Values))
			for i, n := range lut.Values {
				binary.LittleEndian.PutUint16(data[2*i:], n)
			}
			item.Set(g.NewDataElement(t.LUTData, g.VROW, data))
			if v.tag == t.ModalityLUTSequence {
				units := info.ModalityUnits
				if units == "" {
					units = "US"
				}
				item.Set(g.NewDataElement(t.ModalityLUTType, g.VRLO, units))
			}
			items = append(items, item)
		}
		fd.Set(g.NewDataElement(v.tag, g.VRSQ, g.NewSequence(items)))
	}
	if img.Function != "" {
		fd.Set(g.NewDataElement(t.VOILUTFunction, g.VRCS, img.Function))
	}
	if img.Padding {
		if img.Signed {
			fd.Set(g.NewDataElement(t.PixelPaddingValue, g.VRSS, int16(img.PadMin)))
			fd.Set(g.NewDataElement(t.PixelPaddingRangeLimit, g.VRSS, int16(img.PadMax)))
		} else {
			fd.Set(g.NewDataElement(t.PixelPaddingValue, g.VRUS, uint16(img.PadMin)))
			fd.Set(g.NewDataElement(t.PixelPaddingRangeLimit, g.VRUS, uint16(img.PadMax)))
		}
	}
	vr := g.VROB
	if img.Allocated == 16 {
		vr = g.VROW
	}
	fd.Set(g.NewDataElement(t.PixelData, vr, img.Data))
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		return e
	}
	err := g.WriteContext(ctx, f, fd, &g.WriteOptions{EnforceFileFormat: true, ValueValidation: g.ValidationRaise})
	if err == nil {
		err = f.Sync()
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func ds(x float64) string { return strconv.FormatFloat(x, 'g', 9, 64) }
