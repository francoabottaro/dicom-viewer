package filesystem

import (
	"fmt"
	"strings"
)

func OriginID(item Item) string {
	archive := ""
	if item.Member != "" {
		archive = item.Name
	}
	patient := item.PatientKey()
	if item.PatientID != "" && item.Issuer == "" {
		name := strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(item.Patient, "^", " ")), " "))
		patient = "unqualified\x00" + item.PatientID + "\x00" + name
	}
	return fmt.Sprintf("%t\x00%s\x00%s\x00%s", item.Local, item.Root, archive, patient)
}
func SeriesID(item Item) string {
	uid := item.Series
	if uid == "" {
		uid = item.RecordKey()
	}
	return OriginID(item) + "\x00" + item.Study + "\x00" + uid
}
