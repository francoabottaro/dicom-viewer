package patient

import (
	"fmt"
	"strconv"
	"strings"
	"time"
	"unicode"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/welcome/recents"
)

type StudyAge struct {
	Value int
	Unit  byte
}

func AgeAtStudy(item filesystem.Item) (StudyAge, bool) {
	age := strings.TrimSpace(item.Age)
	if len(age) == 4 && strings.ContainsRune("DWMY", rune(age[3])) {
		digits := age[:3]
		if strings.Trim(digits, "0123456789") == "" {
			value, _ := strconv.Atoi(digits)
			return StudyAge{Value: value, Unit: age[3]}, true
		}
	}
	born, birthErr := time.Parse("20060102", item.BirthDate)
	date, studyErr := time.Parse("20060102", item.Date)
	if birthErr != nil || studyErr != nil || date.Before(born) {
		return StudyAge{}, false
	}
	years := date.Year() - born.Year()
	if date.Month() < born.Month() || date.Month() == born.Month() && date.Day() < born.Day() {
		years--
	}
	return StudyAge{Value: years, Unit: 'Y'}, true
}

type DemographicGroup struct {
	Key string
	Age StudyAge
}

// Consider the entire recent history so filtering cannot hide contradictory
// demographics. These keys group recent entries without changing patient identity.
func DemographicGroups(history []config.Recent, lookup func(string) (filesystem.Item, bool)) map[string]DemographicGroup {
	type candidate struct {
		paths      []string
		age        StudyAge
		id         string
		birth      string
		sex        string
		conflicted bool
	}
	candidates := make(map[string]*candidate)
	for _, recent := range history {
		item, ok := lookup(recent.Path)
		if !recents.Show(recent) || !ok || Group(item, true) != "" {
			continue
		}
		name := strings.Join(strings.FieldsFunc(strings.SplitN(item.Patient, "=", 2)[0], func(r rune) bool {
			return r == '^' || unicode.IsSpace(r)
		}), " ")
		age, ok := AgeAtStudy(item)
		if name == "" || !ok {
			continue
		}
		key := fmt.Sprintf("demographic:%s\x00%03d%c", strings.ToLower(name), age.Value, age.Unit)
		group := candidates[key]
		if group == nil {
			group = &candidate{age: age}
			candidates[key] = group
		}
		group.paths = append(group.paths, recent.Path)
		for _, field := range []struct {
			stored *string
			value  string
		}{{&group.id, item.PatientID}, {&group.birth, item.BirthDate}, {&group.sex, strings.ToUpper(item.Sex)}} {
			value := strings.TrimSpace(field.value)
			if value == "" {
				continue
			}
			if *field.stored == "" {
				*field.stored = value
			} else if *field.stored != value {
				group.conflicted = true
			}
		}
	}
	matches := make(map[string]DemographicGroup)
	for key, group := range candidates {
		if !group.conflicted && len(group.paths) > 1 {
			for _, path := range group.paths {
				matches[path] = DemographicGroup{Key: key, Age: group.age}
			}
		}
	}
	return matches
}
