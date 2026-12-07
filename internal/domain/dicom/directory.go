package dicom

import (
	"errors"
	"regexp"
	"strings"

	g "github.com/godicom-dev/godicom"
	t "github.com/godicom-dev/godicom/tag"
)

var fileID = regexp.MustCompile(`^[A-Z0-9_]{1,8}(/[A-Z0-9_]{1,8}){0,7}$`)

// Directory derives new records for exactly this selection. Originals are copied separately.
func Directory(infos []Info, names []string) ([]byte, error) {
	if len(infos) == 0 || len(infos) != len(names) {
		return nil, Invalid
	}
	files := map[string]bool{}
	for _, name := range names {
		if !fileID.MatchString(name) || files[name] {
			return nil, Invalid
		}
		files[name] = true
	}
	fs, e := g.NewFileSet()
	if e != nil {
		return nil, e
	}
	fs.ID = "DICOM"
	seen := map[string]bool{}
	issuers := map[string]string{}
	for j, i := range infos {
		if seen[i.UID] {
			return nil, errors.New("UID repetido en la selección")
		}
		seen[i.UID] = true
		identity := i.Issuer
		if identity == "" {
			identity = i.Study
		}
		if issuer, ok := issuers[i.PatientID]; ok && issuer != identity {
			return nil, errors.New("Identidad de paciente ambigua")
		}
		issuers[i.PatientID] = identity
		ds := &g.FileDataset{Dataset: g.NewDataset(), FileMeta: g.NewFileMetaDataset()}
		ds.FileMeta.Set(g.NewDataElement(t.TransferSyntaxUID, g.VRUI, i.Syntax))
		for _, v := range []struct {
			key  g.Tag
			vr   g.VR
			text string
		}{{t.SOPClassUID, g.VRUI, i.Class},
			{t.SOPInstanceUID, g.VRUI, i.UID},
			{t.PatientName, g.VRPN, i.Patient},
			{t.PatientID, g.VRLO, i.PatientID},
			{t.StudyInstanceUID, g.VRUI, i.Study},
			{t.SeriesInstanceUID, g.VRUI, i.Series},
			{t.Modality, g.VRCS, i.Modality},
			{t.StudyDate, g.VRDA, i.Date},
			{t.StudyTime, g.VRTM, i.StudyTime},
			{t.StudyID, g.VRSH, i.StudyID},
			{t.StudyDescription, g.VRLO, i.StudyDescription},
			{t.AccessionNumber, g.VRSH, i.Accession},
			{t.InstanceNumber, g.VRIS, i.InstanceText},
			{t.SeriesNumber, g.VRIS, i.SeriesText}} {
			ds.Set(g.NewDataElement(v.key, v.vr, v.text))
		}
		inst, e := fs.Add(ds)
		if e != nil {
			return nil, errors.New("Faltan atributos para crear los registros DICOMDIR de esta selección")
		}
		inst.Node.Record.Set(g.NewDataElement(t.ReferencedFileID, g.VRCS, strings.Split(names[j], "/")))
		for n := inst.Node; n != nil && n.Record != nil; n = n.Parent {
			n.Record.Set(g.NewDataElement(t.SpecificCharacterSet, g.VRCS, "ISO_IR 192"))
			// godicom creates this US flag as UL. Correct it before encoding
			// so the library calculates offsets from the final record sizes.
			n.Record.Set(g.NewDataElement(t.RecordInUseFlag, g.VRUS, uint16(0xFFFF)))
		}
	}
	return fs.EncodeDICOMDIR(nil)
}
