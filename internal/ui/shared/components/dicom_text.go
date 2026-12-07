package components

import (
	"strings"
)

func ClinicalText(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if s == "" {
		return "—"
	}
	return s
}
func PatientName(s string) string {
	parts := strings.Split(strings.Split(s, "=")[0], "^")
	if len(parts) > 1 {
		s = parts[0] + ", " + strings.Join(parts[1:], " ")
	}
	return ClinicalText(strings.Trim(s, ", "))
}
