// Package dicom adapts godicom's bounded metadata reads to native monochrome frames.
package dicom

import (
	"bytes"
	"compress/flate"
	"context"
	"encoding/binary"
	"errors"
	"io"
	"log/slog"
	"math"
	"strconv"
	"strings"

	g "github.com/godicom-dev/godicom"
	t "github.com/godicom-dev/godicom/tag"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/shared/stream"
)

var Invalid = errors.New("Archivo DICOM incompleto o inválido")
var Unsupported = errors.New("Sintaxis o presentación DICOM no compatible")
var Limit = errors.New("El archivo excede los límites de lectura")

const maxHeader = 4 << 20

// MaxPixelBytes is the single native frame budget shared by readers/derivers.
const MaxPixelBytes = 32 << 20
const maxPixels = MaxPixelBytes

type Info struct {
	ModalityUnits                                                                             string
	ImagePosition, ImageOrientation, FrameOfReference, PixelSpacing, SliceSpacing, GantryTilt string
	BirthDate, Sex, Age, Institution, AcquisitionDate, AcquisitionTime, AcquisitionDateTime   string
	Thickness, Location, ImageType, RescaleType                                               string
	SeriesText, InstanceText, Laterality                                                      string
	Opaque                                                                                    bool
	Syntax, Class, StudyDescription, StudyTime, StudyID, Accession                            string
	Size                                                                                      int64
	Format                                                                                    imaging.Format
	Patient, PatientID, Issuer, Study, Series, UID, Modality, Date, Description, Orientation  string
	Frames, Instance, SeriesNumber                                                            int
	Offset                                                                                    int64
	Bytes                                                                                     int
	References                                                                                []string
}

var le = binary.LittleEndian

const deflatedUID = "1.2.840.10008.1.2.1.99"

type deflatedMeta struct{ end, uid, length int }

func (deflatedMeta) Error() string { return "Deflated Explicit VR Little Endian" }

// Inspect only file meta before allowing the library to select a transfer syntax.
// In particular, compressed or deflated inputs never reach its decompressor.
func preflight(r io.ReaderAt, size int64) error {
	var prefix [144]byte
	if _, e := r.ReadAt(prefix[:], 0); e != nil || string(prefix[128:132]) != "DICM" || !bytes.Equal(prefix[132:140], []byte{2, 0, 0, 0, 'U', 'L', 4, 0}) {
		return Invalid
	}
	n := int64(le.Uint32(prefix[140:]))
	if n <= 0 || n > 65536 || 144+n+4 > size {
		return Invalid
	}
	b := make([]byte, n+4)
	if _, e := r.ReadAt(b, 144); e != nil {
		return Invalid
	}
	found := false
	var deflated *deflatedMeta
	for off := 0; off < int(n); {
		if off+8 > int(n) || le.Uint16(b[off:]) != 2 {
			return Invalid
		}
		id := le.Uint16(b[off+2:])
		vr := string(b[off+4 : off+6])
		length := int64(le.Uint16(b[off+6:]))
		off += 8
		switch vr {
		case "OB", "UN":
			if off+4 > int(n) {
				return Invalid
			}
			length = int64(le.Uint32(b[off:]))
			off += 4
		case "UI", "SH", "AE", "UR", "UL":
			if vr == "UR" {
				if off+4 > int(n) {
					return Invalid
				}
				length = int64(le.Uint32(b[off:]))
				off += 4
			}
		default:
			return Invalid
		}
		if length > n-int64(off) {
			return Invalid
		}
		if id == 0x10 {
			if found || vr != "UI" {
				return Invalid
			}
			found = true
			ts := strings.TrimRight(string(b[off:off+int(length)]), "\x00 ")
			if ts == deflatedUID {
				deflated = &deflatedMeta{144 + int(n), 144 + off, int(length)}
			} else if ts != "1.2.840.10008.1.2" && ts != "1.2.840.10008.1.2.1" && ts != "1.2.840.10008.1.2.2" && ts != "1.2.840.10008.1.2.5" && !strings.HasPrefix(ts, "1.2.840.10008.1.2.4.") {
				return Unsupported
			}
		}
		off += int(length)
	}
	if !found || le.Uint16(b[n:]) == 2 {
		return Invalid
	}
	if deflated != nil {
		return deflated
	}
	return nil
}

var fields = map[g.Tag]bool{}

func init() {
	fields[t.ModalityLUTType] = true
	for _, v := range []g.Tag{t.ImagePositionPatient, t.FrameOfReferenceUID, t.SpacingBetweenSlices, t.GantryDetectorTilt, t.Laterality} {
		fields[v] = true
	}
	for _, v := range []g.Tag{t.PatientBirthDate, t.PatientSex, t.PatientAge, t.InstitutionName, t.AcquisitionDate, t.AcquisitionTime, t.AcquisitionDateTime, t.SliceThickness, t.SliceLocation, t.ImageType, t.RescaleType} {
		fields[v] = true
	}
	for _, v := range []g.Tag{t.SOPClassUID, t.StudyDescription, t.StudyID, t.StudyTime, t.AccessionNumber, t.PatientName, t.PatientID, t.IssuerOfPatientID, t.StudyInstanceUID, t.SeriesInstanceUID, t.SOPInstanceUID, t.Modality, t.StudyDate, t.SeriesDescription, t.InstanceNumber, t.SeriesNumber, t.PatientOrientation, t.ImageOrientationPatient, t.Rows, t.Columns, t.BitsAllocated, t.BitsStored, t.HighBit, t.PixelRepresentation, t.PhotometricInterpretation, t.SamplesPerPixel, t.NumberOfFrames, t.PixelSpacing, t.ImagerPixelSpacing, t.PixelAspectRatio, t.PixelSpacingCalibrationType, t.RescaleSlope, t.RescaleIntercept, t.WindowCenter, t.WindowWidth, t.WindowCenterWidthExplanation, t.LUTExplanation, t.VOILUTFunction, t.ModalityLUTSequence, t.VOILUTSequence, t.PresentationLUTSequence, t.PresentationLUTShape, t.LUTDescriptor, t.LUTData, t.PixelPaddingValue, t.PixelPaddingRangeLimit, t.DirectoryRecordSequence, t.ReferencedFileID, t.RecordInUseFlag, t.SharedFunctionalGroupsSequence, t.PerFrameFunctionalGroupsSequence} {
		fields[v] = true
	}
}
func Read(ctx context.Context, r io.ReaderAt, size int64) (out Info, err error) {
	err = preflight(r, size)
	if m, ok := err.(*deflatedMeta); ok {
		// Feed godicom only the metadata it requests. The default decoder for
		// this syntax inflates the entire dataset, including all pixel data.
		header := make([]byte, m.end)
		if _, e := r.ReadAt(header, 0); e != nil {
			return Info{}, Invalid
		}
		explicit := []byte("1.2.840.10008.1.2.1\x00")
		copy(header[m.uid:], explicit)
		copy(header[m.uid+len(explicit):], header[m.uid+m.length:])
		header = header[:len(header)-m.length+len(explicit)]
		le.PutUint16(header[m.uid-2:], uint16(len(explicit)))
		le.PutUint32(header[140:], uint32(len(header)-144))
		input := io.NewSectionReader(r, int64(m.end), min(size-int64(m.end), maxHeader-int64(m.end)))
		inflated := flate.NewReader(input)
		defer inflated.Close()
		prefix := &stream.Prefix{Stream: io.MultiReader(bytes.NewReader(header), inflated), Max: maxHeader}
		return inspectDataset(ctx, io.NewSectionReader(prefix, 0, maxHeader), maxHeader, size)
	}
	if err != nil {
		return Info{}, err
	}
	if err := ctx.Err(); err != nil {
		return Info{}, err
	}
	// Undefined-length sequences can make godicom read the remainder of its input
	// while looking for item delimiters. Most radiograph headers fit on one page.
	// Only a complete native Pixel Data header is conclusive on a partial input.
	first := make([]byte, min(size, 4096))
	if _, err := r.ReadAt(first, 0); err != nil {
		return Info{}, Invalid
	}
	info, err := inspectDataset(ctx, bytes.NewReader(first), size, 0)
	if int64(len(first)) < size && (err != nil || info.Bytes == 0) {
		if err := ctx.Err(); err != nil {
			return Info{}, err
		}
		info, err = inspectDataset(ctx, io.NewSectionReader(r, 0, min(size, maxHeader)), size, 0)
	}
	if err == Unsupported && info.UID != "" {
		info.Opaque = true
		return info, nil
	}
	return info, err
}

func inspectDataset(ctx context.Context, src io.Reader, size, deflatedSize int64) (out Info, err error) {
	// Abort a deep or obsolete parse at the library callback, including nested sequences.
	type stop struct{ err error }
	defer func() {
		if v := recover(); v != nil {
			if s, ok := v.(stop); ok {
				err = s.err
			} else {
				err = Invalid
			}
			out = Info{}
		}
	}()
	var pixel g.RawDataElement
	count := 0
	ds, e := g.ReadContext(ctx, src, &g.ReadOptions{
		Logger: slog.New(slog.DiscardHandler), OnDiagnostic: func(g.Diagnostic) error { return Invalid },
		OnElement: func(h g.RawDataElement, path []g.PathStep) g.ElementAction {
			count++
			if count > 50000 || len(path) > 12 {
				panic(stop{Limit})
			}
			if ctx.Err() != nil {
				panic(stop{ctx.Err()})
			}
			if len(path) == 0 && h.Tag == t.PixelData {
				pixel = h
				return g.ElementStop
			}
			if !fields[h.Tag] {
				return g.ElementSkip
			}
			if h.Length != math.MaxUint32 && int64(h.Length) > maxHeader {
				panic(stop{Limit})
			}
			return g.ElementKeep
		}})
	if e != nil {
		return out, Invalid
	}
	if ds.FileMeta != nil {
		uid, _ := ds.FileMeta.GetString(t.MediaStorageSOPClassUID)
		if uid == "1.2.840.10008.1.3.10" {
			if size > maxHeader {
				return out, Limit
			}
			seq, ok := ds.GetSequence(t.DirectoryRecordSequence)
			if !ok {
				return out, Invalid
			}
			out.References = []string{}
			for _, rec := range seq.Items() {
				if flag, ok := rec.GetInt(t.RecordInUseFlag); ok && flag == 0 {
					continue
				}
				if el, ok := rec.Get(t.ReferencedFileID); ok {
					out.References = append(out.References, strings.TrimSpace(string(el.RawValue)))
				}
			}
			return out, nil
		}
	}
	str := func(k g.Tag) string { v, _ := ds.GetString(k); return strings.TrimSpace(v) }
	rawText := func(k g.Tag) string {
		if el, ok := ds.Get(k); ok {
			return strings.TrimSpace(string(el.RawValue))
		}
		return ""
	}
	integer := func(k g.Tag, missing int) int {
		v, ok := ds.GetInt(k)
		if !ok {
			return missing
		}
		return v
	}
	if ds.FileMeta == nil {
		return out, Invalid
	}
	ts, _ := ds.FileMeta.GetString(t.TransferSyntaxUID)
	sop, _ := ds.FileMeta.GetString(t.MediaStorageSOPInstanceUID)
	class, _ := ds.FileMeta.GetString(t.MediaStorageSOPClassUID)
	out = Info{Frames: integer(t.NumberOfFrames, 1), SeriesText: str(t.SeriesNumber), InstanceText: str(t.InstanceNumber), Size: size, Syntax: ts, Class: class, StudyTime: str(t.StudyTime), StudyID: str(t.StudyID), Accession: str(t.AccessionNumber), StudyDescription: str(t.StudyDescription), Patient: str(t.PatientName), PatientID: str(t.PatientID), Issuer: str(t.IssuerOfPatientID), Study: str(t.StudyInstanceUID), Series: str(t.SeriesInstanceUID), UID: str(t.SOPInstanceUID), Modality: str(t.Modality), Date: str(t.StudyDate), Description: str(t.SeriesDescription), Instance: integer(t.InstanceNumber, 0), SeriesNumber: integer(t.SeriesNumber, 0)}
	out.BirthDate, out.Sex, out.Age = str(t.PatientBirthDate), str(t.PatientSex), str(t.PatientAge)
	out.Institution = str(t.InstitutionName)
	out.AcquisitionDate, out.AcquisitionTime, out.AcquisitionDateTime = str(t.AcquisitionDate), str(t.AcquisitionTime), str(t.AcquisitionDateTime)
	out.Thickness, out.Location, out.ImageType, out.RescaleType = str(t.SliceThickness), str(t.SliceLocation), str(t.ImageType), str(t.RescaleType)
	out.Laterality = str(t.Laterality)
	out.ImagePosition, out.ImageOrientation, out.FrameOfReference = rawText(t.ImagePositionPatient), rawText(t.ImageOrientationPatient), str(t.FrameOfReferenceUID)
	out.PixelSpacing, out.SliceSpacing, out.GantryTilt = rawText(t.PixelSpacing), rawText(t.SpacingBetweenSlices), rawText(t.GantryDetectorTilt)
	if out.Study == "" || out.Series == "" || out.UID == "" || out.UID != sop || out.Class != str(t.SOPClassUID) {
		return Info{}, Invalid
	}
	if deflatedSize > 0 {
		if pixel.ValueTell == 0 && (ds.Has(t.Rows) || ds.Has(t.Columns)) {
			return Info{}, Invalid
		}
		out.Opaque = true
		out.Size = deflatedSize
		out.Syntax = deflatedUID
		return out, nil
	}
	if pixel.ValueTell == 0 {
		if size > maxHeader {
			return Info{}, Limit
		}
		if ds.Has(t.Rows) || ds.Has(t.Columns) {
			return Info{}, Invalid
		}
		out.Opaque = true
		return out, nil
	}
	if ts != "1.2.840.10008.1.2" && ts != "1.2.840.10008.1.2.1" || pixel.Length == math.MaxUint32 || ds.Has(t.SharedFunctionalGroupsSequence) || ds.Has(t.PerFrameFunctionalGroupsSequence) {
		out.Opaque = true
		return out, nil
	}
	f := imaging.Format{Width: integer(t.Columns, 0), Height: integer(t.Rows, 0), Allocated: integer(t.BitsAllocated, 0), Stored: integer(t.BitsStored, 0), High: integer(t.HighBit, -1), Slope: 1, Function: str(t.VOILUTFunction)}
	photo := str(t.PhotometricInterpretation)
	sign := integer(t.PixelRepresentation, -1)
	if integer(t.SamplesPerPixel, 0) != 1 || (photo != "MONOCHROME1" && photo != "MONOCHROME2") || integer(t.NumberOfFrames, 1) != 1 || (f.Allocated != 8 && f.Allocated != 16) {
		out.Opaque = true
		return out, nil
	}
	if f.Width < 1 || f.Height < 1 || f.Stored < 1 || f.Stored > f.Allocated || f.High < f.Stored-1 || f.High >= f.Allocated || (sign != 0 && sign != 1) {
		return out, Invalid
	}
	length := int64(f.Width) * int64(f.Height) * int64(f.Allocated/8)
	if int64(pixel.Length) != (length+1)&^int64(1) || pixel.ValueTell+int64(pixel.Length) > size {
		return out, Invalid
	}
	if length > maxPixels {
		out.Opaque = true
		return out, nil
	}
	f.Signed = sign == 1
	f.Photometric = photo
	f.PresentationShape = str(t.PresentationLUTShape)
	f.Negative = photo == "MONOCHROME1"
	if shape := str(t.PresentationLUTShape); shape != "" {
		switch shape {
		case "IDENTITY":
			f.Negative = false
		case "INVERSE":
			f.Negative = true
		default:
			return out, Unsupported
		}
	}
	floats := func(k g.Tag) []float64 {
		if !ds.Has(k) {
			return nil
		}
		el, _ := ds.Get(k)
		raw := strings.TrimSpace(string(el.RawValue))
		if strings.Count(raw, "\\") >= 32 {
			panic(stop{Limit})
		}
		parts := strings.Split(raw, "\\")
		vs := make([]float64, len(parts))
		for i, p := range parts {
			v, e := strconv.ParseFloat(strings.TrimSpace(p), 64)
			if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || math.Abs(v) > 1e30 {
				panic(stop{Invalid})
			}
			vs[i] = v
		}
		return vs
	}
	scalar := func(k g.Tag, def float64) float64 {
		if v := floats(k); len(v) > 0 {
			return v[0]
		}
		return def
	}
	f.Slope = scalar(t.RescaleSlope, 1)
	f.Intercept = scalar(t.RescaleIntercept, 0)
	if f.Slope == 0 || ds.Has(t.RescaleSlope) != ds.Has(t.RescaleIntercept) {
		return out, Invalid
	}
	if f.Function != "" && f.Function != "LINEAR" && f.Function != "SIGMOID" && f.Function != "LINEAR_EXACT" {
		return out, Unsupported
	}
	centers, widths := floats(t.WindowCenter), floats(t.WindowWidth)
	if len(centers) != len(widths) || len(centers) > 32 {
		return out, Invalid
	}
	explanation := rawText(t.WindowCenterWidthExplanation)
	if strings.Count(explanation, "\\") >= 32 {
		return out, Limit
	}
	names := strings.Split(explanation, "\\")
	if el, ok := ds.Get(t.WindowCenterWidthExplanation); ok {
		switch value := el.Value.(type) {
		case *g.MultiValue[string]:
			names = value.Values()
		case string:
			names = strings.Split(value, "\\")
		}
	}
	if len(names) > 32 {
		return out, Limit
	}
	for _, name := range names {
		if len(name) > 256 {
			return out, Limit
		}
	}
	for n, c := range centers {
		w := imaging.Window{Center: c, Width: widths[n]}
		if !imaging.ValidWindow(w, f.Function) {
			continue
		}
		name := ""
		if n < len(names) {
			name = strings.TrimSpace(names[n])
		}
		f.Windows = append(f.Windows, imaging.WindowPreset{Name: name, Window: w, Function: f.Function})
	}
	if len(widths) > 0 && len(f.Windows) == 0 {
		return out, Invalid
	}
	if len(f.Windows) > 0 {
		f.Window = f.Windows[0].Window
	}
	if ds.Has(t.ModalityLUTSequence) && (ds.Has(t.RescaleSlope) || ds.Has(t.RescaleIntercept)) {
		return out, Invalid
	}
	for _, l := range []struct {
		tag g.Tag
		dst **imaging.LUT
	}{{t.ModalityLUTSequence, &f.Modality}, {t.VOILUTSequence, &f.VOI}, {t.PresentationLUTSequence, &f.Presentation}} {
		if ds.Has(l.tag) {
			signed := f.Signed
			if l.tag == t.VOILUTSequence {
				lo, _ := f.ModalityRange()
				signed = lo < 0
			}
			lut, e := readLUT(ds.Dataset, l.tag, signed)
			if e != nil {
				return out, e
			}
			*l.dst = lut
		}
	}
	if seq, ok := ds.GetSequence(t.VOILUTSequence); ok {
		if seq.Len() > 16 {
			return out, Limit
		}
		for n, item := range seq.Items() {
			lut := f.VOI
			if n > 0 {
				lo, _ := f.ModalityRange()
				var e error
				lut, e = readLUTItem(item, t.VOILUTSequence, lo < 0)
				if e != nil {
					return out, e
				}
			}
			name, _ := item.GetString(t.LUTExplanation)
			if len(name) > 256 {
				return out, Limit
			}
			f.VOIs = append(f.VOIs, imaging.VOIPreset{Name: strings.TrimSpace(name), LUT: lut})
		}
	}
	if seq, ok := ds.GetSequence(t.ModalityLUTSequence); ok && seq.Len() > 0 {
		out.ModalityUnits, _ = seq.Get(0).GetString(t.ModalityLUTType)
		out.ModalityUnits = strings.TrimSpace(out.ModalityUnits)
	}
	if f.Presentation != nil {
		if ds.Has(t.PresentationLUTShape) {
			return out, Invalid
		}
		f.Negative = false
	}
	if el, ok := ds.Get(t.PixelPaddingValue); ok {
		readPad := func(el *g.Element) int {
			var v uint16
			if len(el.RawValue) == 2 {
				v = le.Uint16(el.RawValue)
			} else if len(el.RawValue) == 0 {
				n, ok := ds.GetInt(el.Tag)
				if !ok || n < -32768 || n > 65535 {
					panic(stop{Invalid})
				}
				v = uint16(n)
			} else {
				panic(stop{Invalid})
			}
			if f.Signed {
				return int(int16(v))
			}
			return int(v)
		}
		p, q := readPad(el), readPad(el)
		if el, ok := ds.Get(t.PixelPaddingRangeLimit); ok {
			q = readPad(el)
		}
		f.Padding = true
		f.PadMin = min(p, q)
		f.PadMax = max(p, q)
	}
	f.RowSpacing = 1
	f.ColSpacing = 1
	f.Unit = "px"
	for _, k := range []g.Tag{t.PixelSpacing, t.ImagerPixelSpacing, t.PixelAspectRatio} {
		v := floats(k)
		if v == nil {
			continue
		}
		if len(v) != 2 || v[0] <= 0 || v[1] <= 0 {
			return out, Invalid
		}
		f.RowSpacing = v[0]
		f.ColSpacing = v[1]
		switch k {
		case t.ImagerPixelSpacing:
			f.Unit = "mm (detector)"
		case t.PixelSpacing:
			f.Unit = "mm (calibración sin confirmar)"
			cal := str(t.PixelSpacingCalibrationType)
			if cal == "FIDUCIAL" || cal == "GEOMETRY" {
				f.Unit = "mm (calibrados)"
			} else if det := floats(t.ImagerPixelSpacing); len(det) == 2 && v[0] == det[0] && v[1] == det[1] {
				f.Unit = "mm (detector)"
			}
		}
		break
	}
	out.Format = f
	out.Offset = pixel.ValueTell
	out.Bytes = int(length)
	if ds.Has(t.ImageOrientationPatient) {
		v := floats(t.ImageOrientationPatient)
		if len(v) != 6 {
			return Info{}, Invalid
		}
		out.Orientation = strings.TrimSpace(string(ds.GetDataElement(t.ImageOrientationPatient).RawValue))
	} else if el, ok := ds.Get(t.PatientOrientation); ok {
		out.Orientation = strings.TrimSpace(string(el.RawValue))
	}
	return out, nil
}
func readLUT(ds *g.Dataset, key g.Tag, signed bool) (*imaging.LUT, error) {
	seq, ok := ds.GetSequence(key)
	if !ok || seq.Len() == 0 || key != t.VOILUTSequence && seq.Len() != 1 {
		return nil, Invalid
	}
	return readLUTItem(seq.Get(0), key, signed)
}
func readLUTItem(item *g.Dataset, key g.Tag, signed bool) (*imaging.LUT, error) {
	desc, ok := item.Get(t.LUTDescriptor)
	if !ok {
		return nil, Invalid
	}
	d := desc.RawValue
	if len(d) == 0 {
		// godicom resolves ambiguous implicit US/SS after parsing and may clear
		// RawValue. Preserve all three words, including an inferred signed first.
		var words []uint16
		switch v := desc.Value.(type) {
		case *g.MultiValue[uint64]:
			if v.Len() != 3 {
				return nil, Invalid
			}
			for _, n := range v.Values() {
				if n > 65535 {
					return nil, Invalid
				}
				words = append(words, uint16(n))
			}
		case *g.MultiValue[int64]:
			if v.Len() != 3 {
				return nil, Invalid
			}
			for _, n := range v.Values() {
				if n < -32768 || n > 65535 {
					return nil, Invalid
				}
				words = append(words, uint16(n))
			}
		}
		if len(words) != 3 {
			return nil, Invalid
		}
		d = make([]byte, 6)
		for n, v := range words {
			le.PutUint16(d[2*n:], v)
		}
	}
	if len(d) != 6 {
		return nil, Invalid
	}
	data, ok := item.Get(t.LUTData)
	if !ok {
		return nil, Invalid
	}
	count := int(le.Uint16(d))
	if count == 0 {
		count = 65536
	}
	first := int(le.Uint16(d[2:]))
	if desc.VR == g.VRSS || signed && key != t.PresentationLUTSequence {
		first = int(int16(first))
	}
	bits := int(le.Uint16(d[4:]))
	if bits < 8 || bits > 16 {
		return nil, Unsupported
	}
	if key != t.PresentationLUTSequence && bits != 8 && bits != 16 {
		return nil, Unsupported
	}
	if key == t.PresentationLUTSequence && first != 0 {
		return nil, Invalid
	}
	raw := data.RawValue
	if len(raw) != count*2 && !(bits == 8 && len(raw) == (count+1)&^1) {
		return nil, Invalid
	}
	lut := &imaging.LUT{First: first, Bits: bits, Values: make([]uint16, count)}
	for i := range lut.Values {
		v := uint16(raw[i])
		if len(raw) == count*2 {
			v = le.Uint16(raw[2*i:])
		}
		if uint32(v) >= 1<<bits {
			return nil, Invalid
		}
		lut.Values[i] = v
	}
	return lut, nil
}

// DecodeReader permits seekable sources without requiring a physical file.
func DecodeReader(ctx context.Context, r io.ReaderAt, size int64) (Info, *imaging.Image, error) {
	info, e := Read(ctx, r, size)
	if e != nil {
		return info, nil, e
	}
	if info.Bytes == 0 {
		return info, nil, Unsupported
	}
	img := &imaging.Image{Format: info.Format, Data: make([]byte, info.Bytes)}
	for off := 0; off < len(img.Data); {
		if ctx.Err() != nil {
			return info, nil, ctx.Err()
		}
		n := min(1<<20, len(img.Data)-off)
		if _, e := r.ReadAt(img.Data[off:off+n], info.Offset+int64(off)); e != nil {
			return info, nil, Invalid
		}
		off += n
	}
	if e := img.Auto(ctx); e != nil {
		return info, nil, e
	}
	return info, img, nil
}
