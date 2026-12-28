package browser

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"dicomviewer/internal/infra/filesystem"
)

// SeriesItem contains discovery metadata only. Building the sidebar never reads
// Pixel Data; thumbnails and viewport originals are requested independently.
type SeriesItem struct {
	ID, OriginID, StudyID                  string
	Name, Date, Patient, Origin, StudyName string
	Local                                  bool
	Slices                                 int64
	Items                                  []filesystem.Item
	folders                                map[string]string
}

func OriginID(item filesystem.Item) string { return filesystem.OriginID(item) }
func SeriesID(item filesystem.Item) string { return filesystem.SeriesID(item) }
func BuildSeriesItems(items []filesystem.Item) []SeriesItem {
	return BuildSeriesGroups(filesystem.GroupSeries(items))
}

// BuildSeriesGroups shares the clinical-order slices of the session index.
func BuildSeriesGroups(groups [][]filesystem.Item) []SeriesItem {
	out := make([]SeriesItem, 0, len(groups))
	for _, items := range groups {
		if len(items) == 0 {
			continue
		}
		item := items[0]
		name := strings.Join(strings.Fields(item.Description), " ")
		if name == "" {
			name = fmt.Sprintf("Serie %d", item.SeriesNumber)
			if item.Modality != "" {
				name = item.Modality + " · " + name
			}
		}
		origin := filepath.Base(item.Root)
		if item.Member != "" {
			origin = filepath.Base(item.Name)
		}
		study := strings.TrimSpace(item.StudyDescription)
		if study == "" {
			study = "Estudio " + item.StudyID
		}
		originID := OriginID(item)
		model := SeriesItem{ID: SeriesID(item), OriginID: originID, StudyID: originID + "\x00" + item.Study, Name: name, Date: item.Date, Patient: strings.Trim(item.Patient, "^ "), Origin: origin, StudyName: strings.TrimSpace(study), Local: item.Local, Items: items, folders: make(map[string]string)}
		for _, i := range items {
			model.Slices += int64(max(1, i.Frames))
			for dir := filepath.Dir(filesystem.SourceName(i)); ; dir = filepath.Dir(dir) {
				if _, exists := model.folders[dir]; exists {
					break
				}
				relative, err := filepath.Rel(i.Root, dir)
				if err != nil || !filepath.IsLocal(relative) {
					break
				}
				model.folders[dir] = filepath.Join(filepath.Base(i.Root), relative)
				if relative == "." {
					break
				}
			}
		}
		out = append(out, model)
	}
	sort.SliceStable(out, func(i, j int) bool {
		a, b := out[i], out[j]
		if a.Date != b.Date {
			return a.Date > b.Date
		}
		if a.StudyID != b.StudyID {
			return a.StudyID < b.StudyID
		}
		if a.Items[0].SeriesNumber != b.Items[0].SeriesNumber {
			return a.Items[0].SeriesNumber < b.Items[0].SeriesNumber
		}
		return a.ID < b.ID
	})
	return out
}

func (s SeriesItem) Representative() filesystem.Item {
	for _, item := range s.Items {
		if !item.Opaque {
			return item
		}
	}
	if len(s.Items) > 0 {
		return s.Items[0]
	}
	return filesystem.Item{}
}

// ThumbnailItem prefers the middle of the stack because outer slices can
// contain little anatomy.
func (s SeriesItem) ThumbnailItem() filesystem.Item {
	middle := len(s.Items) / 2
	for distance := 0; distance <= middle && len(s.Items) > 0; distance++ {
		if left := middle - distance; !s.Items[left].Opaque {
			return s.Items[left]
		}
		if right := middle + distance; distance > 0 && right < len(s.Items) && !s.Items[right].Opaque {
			return s.Items[right]
		}
	}
	return s.Representative()
}

func (s SeriesItem) Matches(query string) bool {
	if query == "" {
		return true
	}
	for _, item := range s.Items {
		text := strings.Join([]string{item.Patient, item.PatientID, item.Issuer, item.Date, StudyDate(item.Date), item.Modality, item.Description, item.StudyDescription, item.Study, item.Series, item.UID, item.Name, item.Member}, " ")
		if strings.Contains(strings.ToLower(text), query) {
			return true
		}
	}
	return false
}
func StudyDate(raw string) string {
	t, err := time.Parse("20060102", raw)
	if err != nil {
		if raw == "" {
			return "Sin fecha"
		}
		return raw
	}
	months := [...]string{"ene", "feb", "mar", "abr", "may", "jun", "jul", "ago", "sep", "oct", "nov", "dic"}
	return fmt.Sprintf("%d %s %d", t.Day(), months[t.Month()-1], t.Year())
}
