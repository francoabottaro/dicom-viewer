package patient

import (
	"strings"

	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/shared/components"
)

// Confirmed cross-origin identity requires a qualified issuer. Demographic
// conflicts are checked separately before any shared patient edit.
func Group(item filesystem.Item, usable bool) string {
	if !usable || item.PatientID == "" || item.Issuer == "" {
		return ""
	}
	return item.Issuer + "\x00" + item.PatientID
}
func Compatible(a, b filesystem.Item) bool {
	for _, pair := range [][2]string{{a.Patient, b.Patient}, {a.BirthDate, b.BirthDate}, {a.Sex, b.Sex}} {
		if pair[0] != "" && pair[1] != "" && strings.ToUpper(strings.TrimSpace(pair[0])) != strings.ToUpper(strings.TrimSpace(pair[1])) {
			return false
		}
	}
	return a.PatientID == b.PatientID && a.Issuer == b.Issuer
}

func OriginalName(item filesystem.Item) string {
	if item.Patient != "" {
		return components.PatientName(item.Patient)
	}
	if item.PatientID != "" {
		return "Paciente " + item.PatientID
	}
	return "Paciente sin nombre"
}
