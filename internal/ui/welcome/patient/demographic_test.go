package patient

import (
	"testing"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/filesystem"
)

func TestAgeAtStudy(t *testing.T) {
	for _, tc := range []struct {
		age, birth, date string
		want             StudyAge
		ok               bool
	}{
		{"006M", "", "", StudyAge{6, 'M'}, true},
		{"+01Y", "", "", StudyAge{}, false},
		{"", "19900610", "20260609", StudyAge{35, 'Y'}, true},
		{"", "19900610", "20260610", StudyAge{36, 'Y'}, true},
		{"", "20260610", "20260609", StudyAge{}, false},
	} {
		got, ok := AgeAtStudy(filesystem.Item{Info: dicom.Info{Age: tc.age, BirthDate: tc.birth, Date: tc.date}})
		if got != tc.want || ok != tc.ok {
			t.Errorf("AgeAtStudy(%+v) = %+v, %v", tc, got, ok)
		}
	}
}

// REQ-073: a collapsed or filtered possible match can be removed from recents.
