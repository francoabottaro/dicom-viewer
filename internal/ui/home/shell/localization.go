package shell

import (
	"strings"
	"weak"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/shared/components"
)

const languagePreference = "viewer.language"

func (a *Desktop) tr(key string) string {
	if a.locale == nil {
		return key
	}
	translated := a.locale.Text(key)
	if translated != key {
		return translated
	}
	// Composite UI messages keep their values while translating known captions.
	parts := strings.Split(key, " · ")
	if len(parts) > 1 {
		for n, part := range parts {
			parts[n] = a.locale.Text(part)
		}
		return strings.Join(parts, " · ")
	}
	return translated
}
func (a *Desktop) initLanguage() {
	a.locale = i18n.New(i18n.Language(a.fyne.Preferences().StringWithFallback(languagePreference, "ES")))
	a.unsubscribeLanguage = a.locale.Subscribe(func(_ i18n.Language) {
		fyne.Do(func() {
			if a.closed {
				return
			}
			a.fyne.Preferences().SetString(languagePreference, string(a.locale.Language()))
			a.relocalize()
		})
	})
}
func (a *Desktop) relocalize() {
	alive := a.localizedBindings[:0]
	for _, update := range a.localizedBindings {
		if update() {
			alive = append(alive, update)
		}
	}
	a.localizedBindings = alive
	if a.viewerReady {
		a.fullButton.AccessibleName = a.tr(a.fullLabel())
		a.patientTabs.Refresh()
		for _, tab := range a.mprTabs {
			tab.Relocalize()
		}
		for _, pane := range a.panes {
			pane.OverlayMarks()
		}
		a.imageControls.Relocalize()
		a.refreshImageControls()
		a.browser.SetTranslator(a.tr)
		a.browser.Search.PlaceHolder = a.tr("Buscar paciente, fecha o estudio")
		a.browser.Search.Refresh()
		a.filter()
	}
	if a.tutorial != nil {
		a.tutorial.refresh()
	}
	if a.helpMenu != nil {
		a.helpMenu.Hide()
		a.helpMenu = nil
	}
	a.refreshHelp()
	if a.welcome != nil {
		a.welcome.Relocalize()
	}
	if !a.viewerReady && a.welcome != nil {
		a.welcome.UpdateLauncherTitle()
	}
	if a.home != nil && a.home.Visible() {
		a.home.Refresh()
	}
	a.refreshActivity()
}
func (a *Desktop) localizeMenu(m *fyne.Menu) {
	key := m.Label
	m.Label = a.tr(key)
	for _, item := range m.Items {
		if item.IsSeparator {
			continue
		}
		actionKey := item.Label
		item.Label = toolbarDropdownLabel(key, item, a.tr)
		if item.ChildMenu != nil {
			a.localizeMenu(item.ChildMenu)
		}
		if f := item.Action; f != nil {
			item.Action = func() { a.describe(actionKey, true); f() }
		}
	}
}

// Only known UI preset names are translated. Manufacturer names stay untouched.
func (a *Desktop) presetName(id, name string) string {
	if strings.HasPrefix(id, "dicom:") || strings.HasPrefix(id, "window:") {
		if name == "DICOM · Ventana" {
			return "DICOM · " + a.tr("Ventana") + " 1"
		}
		if strings.HasPrefix(name, "DICOM · Ventana ") {
			return strings.Replace(name, "Ventana", a.tr("Ventana"), 1)
		}
		return name
	}
	return a.tr(name)
}
func (a *Desktop) newLabel(key string) *widget.Label {
	w := widget.NewLabel(a.tr(key))
	ref := weak.Make(w)
	a.localizedBindings = append(a.localizedBindings, func() bool {
		if w := ref.Value(); w != nil {
			w.SetText(a.tr(key))
			return true
		}
		return false
	})
	return w
}
func (a *Desktop) newButton(key string, action func()) *widget.Button {
	w := widget.NewButton(a.tr(key), action)
	a.bindButtonText(w, key)
	return w
}

func (a *Desktop) bindButtonText(w *widget.Button, key string) {
	ref := weak.Make(w)
	a.localizedBindings = append(a.localizedBindings, func() bool {
		if w := ref.Value(); w != nil {
			if text := a.tr(key); w.Text != text {
				w.SetText(text)
			}
			return true
		}
		return false
	})
}

func (a *Desktop) bindAccessibleName(b *components.PillButton, key string) {
	b.AccessibleName = a.tr(key)
	ref := weak.Make(b)
	a.localizedBindings = append(a.localizedBindings, func() bool {
		if button := ref.Value(); button != nil {
			button.AccessibleName = a.tr(key)
			return true
		}
		return false
	})
}

func (a *Desktop) blockingOverlay() bool {
	top := a.win.Canvas().Overlays().Top()
	return top != nil
}

func (a *Desktop) canonical(text string) string { return i18n.Text(i18n.ES, text) }
