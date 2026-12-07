package welcome

import (
	"context"
	"errors"
	"maps"
	"slices"

	"fyne.io/fyne/v2"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/welcome/patient"
	"dicomviewer/internal/ui/welcome/recents"
)

// Qualified DICOM identities may share a display alias. Unknown/contradictory
// identities get source-scoped aliases and never become merged by editing a name.
func (a *Screen) PatientKey(r config.Recent) string {
	p := a.recentPreviews[r.Path]
	if p == nil || !p.Ready || p.Ambiguous || p.Item.Patient == "" && p.Item.PatientID == "" {
		return ""
	}
	if key := patientGroup(p); key != "" {
		for _, other := range a.recentPreviews {
			if patientGroup(other) == key && !patient.Compatible(p.Item, other.Item) {
				return "source:" + r.Path
			}
		}
		return key
	}
	return "source:" + r.Path
}
func (a *Screen) displayPatient(p *recents.Preview) string {
	if p.Item.Patient == "" {
		if p.Item.PatientID != "" {
			return a.opts.Text("Paciente") + " " + p.Item.PatientID
		}
		return a.opts.Text("Paciente sin nombre")
	}
	return patient.OriginalName(p.Item)
}

func (a *Screen) EditPatient(identity string) {
	if identity == "" {
		a.opts.Notice("Abra un estudio individual para identificar al paciente")
		return
	}
	original, display := "", ""
	for _, r := range a.opts.Prefs.Recents {
		if a.PatientKey(r) == identity {
			p := a.recentPreviews[r.Path]
			original, display = patient.OriginalName(p.Item), a.displayPatient(p)
			break
		}
	}
	if original == "" {
		a.opts.Notice("Paciente no disponible")
		return
	}
	key := config.PatientAliasKey(identity)
	value := a.opts.Prefs.PatientAliases[key]
	if value == "" {
		value = display
	}
	a.editAccess("Editar paciente", "Nombre original", display, "Nombre visible", value, "Eliminar paciente",
		"Se quitarán de recientes el paciente y todos sus estudios identificados.", components.ModalPatientIcon, func(value string) error {
			if !config.ValidPatientName(value) {
				return errors.New("Use hasta128 bytes sin saltos de línea")
			}
			return nil
		}, func(value string) {
			if value == display {
				value = original
			}
			a.SetPatientAlias(identity, original, value)
		}, a.patientHistoryReady, func() {
			// Use the complete recent history, including collapsed or filtered rows.
			// Evaluate membership before mutating history or its preview cache.
			remove := map[string]bool{}
			for _, r := range a.opts.Prefs.Recents {
				if a.PatientKey(r) == identity {
					remove[r.Path] = true
				}
			}
			a.opts.Prefs.Recents = slices.DeleteFunc(a.opts.Prefs.Recents, func(r config.Recent) bool {
				return remove[r.Path]
			})
			a.SetPatientAlias(identity, original, "")
			a.ChangedRecents()
		})
}

func (a *Screen) patientHistoryReady() bool {
	for _, r := range a.opts.Prefs.Recents {
		if !recents.Show(r) {
			continue
		}
		if p := a.recentPreviews[r.Path]; p == nil || !p.Ready {
			return false
		}
	}
	return true
}

func (a *Screen) SetPatientAlias(identity, original, name string) {
	if identity == "" || !config.ValidPatientName(name) {
		return
	}
	if a.opts.Prefs.PatientAliases == nil {
		a.opts.Prefs.PatientAliases = map[string]string{}
	}
	key := config.PatientAliasKey(identity)
	if name == "" || name == original {
		delete(a.opts.Prefs.PatientAliases, key)
	} else {
		if len(a.opts.Prefs.PatientAliases) >= 128 && a.opts.Prefs.PatientAliases[key] == "" {
			a.opts.Notice("Se alcanzó el límite de nombres personalizados")
			return
		}
		a.opts.Prefs.PatientAliases[key] = name
	}
	a.opts.AliasesChanged()
	a.Refresh()
	snapshot := maps.Clone(a.opts.Prefs.PatientAliases)
	a.opts.SubmitAliases("save-welcome-patient-names", false, func(context.Context) {
		if err := a.opts.Prefs.SavePatientAliases(snapshot); err != nil {
			fyne.Do(func() {
				if !a.opts.Closed() {
					a.opts.Notice("Nombre de Welcome temporal: no se pudo guardar junto al programa")
				}
			})
		}
	})
}

func patientGroup(p *recents.Preview) string {
	if p == nil {
		return ""
	}
	return patient.Group(p.Item, p.Ready && !p.Ambiguous)
}
