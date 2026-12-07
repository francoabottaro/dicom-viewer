package welcome

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/welcome/patient"
)

type rowModel struct {
	recent                  int
	group, label            string
	path                    string
	patient, count, summary string
	collapsed, demographic  bool
}

func (a *Screen) buildHomeRows() {
	a.recentRows = nil
	groups := map[string][]int{}
	order := []string{}
	var matches map[string]patient.DemographicGroup
	if a.GroupPatients.Checked {
		matches = a.demographicGroups()
	}
	for i, r := range a.homeRecents {
		key := ""
		if a.GroupPatients.Checked {
			key = matches[r.Path].Key
			if key == "" {
				key = a.PatientKey(r)
			}
		}
		if key == "" {
			key = fmt.Sprintf("separate:%d", i)
		}
		if _, ok := groups[key]; !ok {
			order = append(order, key)
		}
		groups[key] = append(groups[key], i)
	}
	hasGroup := false
	for _, key := range order {
		indices := groups[key]
		if !strings.HasPrefix(key, "separate:") {
			first := a.homeRecents[indices[0]]
			match, demographic := matches[first.Path]
			p := a.recentPreviews[first.Path]
			name := a.displayPatient(p)
			if alias := a.opts.Prefs.PatientAliases[config.PatientAliasKey(key)]; !demographic && alias != "" {
				name = alias
			}
			collapsed, edited := a.recentCollapsed[key]
			if !edited {
				collapsed = hasGroup
			}
			hasGroup = true
			arrow := "▾"
			if collapsed {
				arrow = "▸"
			}
			studies := map[string]bool{}
			var lastAccess time.Time
			for _, index := range indices {
				r := a.homeRecents[index]
				if r.OpenedAt.After(lastAccess) {
					lastAccess = r.OpenedAt
				}
				uid := a.recentPreviews[r.Path].Item.Study
				if uid == "" {
					uid = r.Path
				}
				studies[uid] = true
			}
			countText := a.countLabel(len(studies), "estudio", "estudios")
			summary := fmt.Sprintf("· %s %s", a.opts.Text("Acceso"), lastAccess.Local().Format("02/01/2006"))
			if demographic {
				summary = "· " + a.ageLabel(match.Age) + " · " + a.opts.Text("Posible coincidencia") + " " + summary
			} else if len(indices) == 1 {
				if age, ok := patient.AgeAtStudy(p.Item); ok {
					summary = "· " + a.ageLabel(age) + " " + summary
				}
			}
			a.recentRows = append(a.recentRows, rowModel{
				recent: -1, group: key, label: strings.Join([]string{arrow, name, countText, summary}, " "),
				patient: name, count: countText, summary: summary, collapsed: collapsed, demographic: demographic,
			})
			if collapsed {
				continue
			}
		}
		for _, i := range indices {
			row := rowModel{recent: i, path: a.homeRecents[i].Path}
			if !strings.HasPrefix(key, "separate:") {
				row.group = key
			}
			a.recentRows = append(a.recentRows, row)
		}
	}
}
func (a *Screen) refreshRows() {
	previous := a.recentRows
	a.buildHomeRows()
	// A metadata result can change the order or insert a group header while
	// the user navigates with the keyboard. Keep the logical row selected.
	reposition := func(id int) int {
		if id < 0 || id >= len(previous) {
			return -1
		}
		old := previous[id]
		return slices.IndexFunc(a.recentRows, func(row rowModel) bool {
			if old.path != "" {
				return row.path == old.path
			}
			return row.path == "" && row.group == old.group
		})
	}
	a.recentActive = reposition(a.recentActive)
	a.recentHighlight = reposition(a.recentHighlight)
	for i, row := range a.recentRows {
		height := float32(55)
		if row.recent < 0 {
			height = 36
		}
		a.List.SetItemHeight(i, height)
	}
	a.List.Refresh()
}

func (a *Screen) recentTitle(r config.Recent) string {
	if r.Alias != "" {
		return r.Alias
	}
	if p := a.recentPreviews[r.Path]; p != nil && p.Item.StudyDescription != "" {
		return p.Item.StudyDescription
	}
	return filepath.Base(filepath.FromSlash(r.Path))
}

func recentKind(r config.Recent) string {
	switch r.Kind {
	case "folder":
		return "Carpeta"
	case "zip":
		return "ZIP"
	default:
		return "DICOM"
	}
}

func (a *Screen) matchesRecent(r config.Recent, query []string) bool {
	if len(query) == 0 {
		return true
	}
	fields := []string{a.recentTitle(r), recentKind(r), a.opts.Text(recentKind(r)), r.Kind}
	if p := a.recentPreviews[r.Path]; p != nil && p.Ready {
		fields = append(fields, p.Item.Patient, patient.OriginalName(p.Item), p.Item.StudyDescription, p.Item.Description, p.Item.Modality)
		if key := a.PatientKey(r); key != "" {
			fields = append(fields, a.opts.Prefs.PatientAliases[config.PatientAliasKey(key)])
		}
	}
	index := strings.ToLower(strings.Join(fields, " "))
	for _, term := range query {
		if !strings.Contains(index, term) {
			return false
		}
	}
	return true
}

func (a *Screen) studyDate(r config.Recent) time.Time {
	if p := a.recentPreviews[r.Path]; p != nil && p.Ready {
		date, _ := time.Parse("20060102", p.Item.Date)
		return date
	}
	return time.Time{}
}

func (a *Screen) sortRecents() {
	slices.SortStableFunc(a.homeRecents, func(first, second config.Recent) int {
		switch a.order {
		case 1:
			if result := a.studyDate(second).Compare(a.studyDate(first)); result != 0 {
				return result
			}
		case 2, 3:
			result := cmp.Compare(strings.ToLower(a.recentTitle(first)), strings.ToLower(a.recentTitle(second)))
			if a.order == 3 {
				result = -result
			}
			if result != 0 {
				return result
			}
		}
		return second.OpenedAt.Compare(first.OpenedAt)
	})
}

func (a *Screen) countLabel(count int, singular, plural string) string {
	if count == 1 {
		plural = singular
	}
	return fmt.Sprintf("%d %s", count, a.opts.Text(plural))
}

func (a *Screen) refreshCounter() {
	patients, studies := map[string]bool{}, map[string]bool{}
	for _, r := range a.homeRecents {
		if key := a.PatientKey(r); key != "" {
			patients[key] = true
		}
		study := "source:" + r.Path
		if p := a.recentPreviews[r.Path]; p != nil && p.Ready && !p.Ambiguous && p.Item.Study != "" {
			study = "dicom:" + p.Item.Study
		}
		studies[study] = true
	}
	a.Counter.SetText(a.countLabel(len(patients), "paciente", "pacientes") + " · " + a.countLabel(len(studies), "estudio", "estudios"))
}

func (a *Screen) recentDetail(r config.Recent) string {
	fields := []string{a.opts.Text(recentKind(r)), a.opts.Text("Acceso") + " " + r.OpenedAt.Local().Format("02/01/2006 15:04")}
	date := "—"
	if d := a.studyDate(r); !d.IsZero() {
		date = d.Format("02/01/2006")
	}
	fields = append(fields, a.opts.Text("Estudio")+" "+date)
	if p := a.recentPreviews[r.Path]; p != nil {
		if p.State != "" {
			fields = append(fields, a.opts.Text(p.State))
		}
	}
	return strings.Join(fields, " · ")
}
