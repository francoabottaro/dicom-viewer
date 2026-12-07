package shell

import (
	"context"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
	"fyne.io/fyne/v2/widget"
)

func (a *Desktop) saveDisplayPreferences() {
	value := a.prefs.Display
	value.Shortcuts = copyShortcuts(value.Shortcuts)
	a.scanner.Submit("save-display", false, func(ctx context.Context) {
		err := a.prefs.SaveDisplay(value)
		if err != nil {
			fyne.Do(func() {
				if !a.closed {
					a.Notice(err.Error())
				}
			})
		}
	})
}

func copyShortcuts(m map[string]string) map[string]string {
	copy := make(map[string]string, len(m))
	for k, v := range m {
		copy[k] = v
	}
	return copy
}

func (a *Desktop) displayPreferencesDialog() {
	value := a.prefs.Display
	value.Shortcuts = copyShortcuts(value.Shortcuts)
	keyboard := a.tr("Teclado (Haz clic para cambiar)")
	notice := widget.NewLabel(keyboard)
	notice.Truncation = fyne.TextTruncateEllipsis
	clearNotice := func() {
		if notice.Text != keyboard {
			notice.Importance = widget.MediumImportance
			notice.SetText(keyboard)
		}
	}
	rows := container.New(layout.NewCustomPaddedVBoxLayout(11))
	keys := make(map[string]*shortcutKeycap, 4)
	defaults := config.DefaultDisplay()
	var reset *widget.Button
	updateReset := func() {
		changed := value.LevelDirection != defaults.LevelDirection
		for id, key := range defaults.Shortcuts {
			changed = changed || value.Shortcuts[id] != key
		}
		if changed {
			reset.Enable()
		} else {
			reset.Disable()
		}
	}
	for _, action := range []struct{ id, label, icon string }{
		{"Invert", "Invertir", "invert-colors"},
		{"Restore", "Restaurar", "rotate-ccw"},
		{"Window", "Ventana/nivel", "contrast"},
		{"Auto", "Contraste auto", "wand-sparkles"},
	} {
		label := a.tr(action.label)
		cap := newShortcutKeycap(a.win, value.Shortcuts[action.id], label, func(name fyne.KeyName) bool {
			key := strings.ToUpper(string(name))
			// Clearing remains available for users who disable individual shortcuts.
			if name == fyne.KeyBackspace || name == fyne.KeyDelete {
				key = ""
			}
			previous := value.Shortcuts[action.id]
			value.Shortcuts[action.id] = key
			if !value.Valid() {
				value.Shortcuts[action.id] = previous
				notice.Importance = widget.DangerImportance
				notice.SetText(a.tr("Use una letra libre y no reservada."))
				return false
			}
			keys[action.id].key = key
			updateReset()
			return true
		})
		cap.onCaptureEnd = clearNotice
		keys[action.id] = cap
		icon := canvas.NewImageFromResource(actionIcon(action.icon))
		icon.FillMode = canvas.ImageFillContain
		icon.SetMinSize(fyne.NewSquareSize(22))
		command := container.NewHBox(icon, widget.NewLabel(label))
		rows.Add(container.NewBorder(nil, nil, command, cap))
	}
	direction := widget.NewCheck(a.tr("Invertir dirección del gesto de nivel"), nil)
	direction.SetChecked(value.LevelDirection < 0)
	direction.OnChanged = func(on bool) {
		value.LevelDirection = 1
		if on {
			value.LevelDirection = -1
		}
		updateReset()
	}
	caption := func(text string) fyne.CanvasObject {
		return components.ModalCaption(widget.NewLabel(a.tr(text)))
	}
	body := container.NewVBox(components.ModalCaption(notice), rows,
		widget.NewSeparator(), caption("Gesto de nivel:"), components.ModalCheck(direction))
	reset = a.newButton("Restablecer", func() {
		for id, cap := range keys {
			value.Shortcuts[id] = defaults.Shortcuts[id]
			cap.key = value.Shortcuts[id]
			cap.Refresh()
		}
		direction.SetChecked(false)
		clearNotice()
		updateReset()
	})
	reset.SetIcon(theme.ViewRefreshIcon())
	updateReset()
	var modal *components.Modal
	cancel := a.newButton("Cancelar", func() { modal.Hide() })
	save := a.newButton("Guardar", func() {
		if !value.Valid() {
			return
		}
		a.prefs.Display = value
		a.saveDisplayPreferences()
		modal.Hide()
	})
	save.Importance = widget.HighImportance
	save.SetIcon(theme.ConfirmIcon())
	modal = components.NewModalWithIcon(a.win, a.tr("Atajos de imagen"), a.tr("Cerrar"), actionIcon("keyboard"),
		body, reset, container.NewHBox(cancel, save), nil)
	modal.Show(fyne.NewSize(490, 392))
}

func (a *Desktop) imageShortcut(key fyne.KeyName) bool {
	for action, configured := range a.prefs.Display.Shortcuts {
		if configured == "" || string(key) != configured {
			continue
		}
		switch action {
		case "Invert":
			a.invert()
		case "Restore":
			a.restoreCurrent()
		case "Window":
			a.setTool("Ventana y nivel")
		case "Auto":
			a.describe("Presets", true)
			a.imageControls.ChoosePreset("auto")
		default:
			return false
		}
		return true
	}
	return false
}
