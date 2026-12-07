package picker

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/platform"
	"dicomviewer/internal/ui/shared/components"
)

// Options supplies window and scheduling services without owning the desktop.
type Options struct {
	Window        fyne.Window
	Recursive     bool
	SaveRecursive func(bool)
	Text          func(string) string
	NewButton     func(string, func()) *widget.Button
	Submit        func(string, bool, func(context.Context))
	Cancel        func(string)
}

type Mode uint8

const (
	Files Mode = iota
	Folders
	ZIP
)

func Show(opts Options, title string, mode Mode, accept func([]string)) {
	folder := mode == Folders
	selectorTitle := strings.TrimSuffix(title, "…")
	tr := opts.Text
	if tr == nil {
		tr = func(s string) string { return s }
	}
	home, _ := os.UserHomeDir()
	current := home
	entry := widget.NewEntry()
	entry.SetText(current)
	var entries []os.DirEntry
	chosen := map[string]bool{}
	var list *components.ActivationList
	var open *widget.Button
	selectedID := -1
	selectedDirectory := ""
	var modal *components.Modal
	var load func(string)
	note := widget.NewLabel("")
	activity := widget.NewActivity()
	activity.Hide()
	ended := false
	epoch := 0
	updateCount := func() {
		count := len(chosen)
		if folder && selectedDirectory != "" {
			count++
		}
		note.SetText(fmt.Sprintf(tr("%d seleccionados"), count))
	}
	list = components.NewActivationList(func() int { return len(entries) }, func() fyne.CanvasObject {
		return newRow()
	}, func(i widget.ListItemID, o fyne.CanvasObject) {
		if i >= len(entries) {
			return
		}
		d := entries[i]
		row := o.(*Row)
		selected := chosen[filepath.Join(current, d.Name())]
		icon := theme.FileIcon()
		if d.IsDir() {
			icon = components.ModalFolderIcon
		} else if selected {
			icon = theme.ConfirmIcon()
		}
		row.icon.SetResource(icon)
		row.label.SetText(d.Name())
		row.selectRow = func() { opts.Window.Canvas().Focus(list); list.Select(i) }
		row.activate = func() {
			if d.IsDir() {
				load(filepath.Join(current, d.Name()))
			} else if !folder {
				chosen[filepath.Join(current, d.Name())] = true
				open.OnTapped()
			}
		}

	})
	load = func(path string) {
		selectedID = -1
		selectedDirectory = ""
		epoch++
		id := epoch
		path = filepath.Clean(path)
		if !filepath.IsAbs(path) {
			path = filepath.Join(current, path)
		}
		note.SetText(tr("Leyendo carpeta…"))
		activity.Show()
		activity.Start()
		opts.Submit("picker", true, func(ctx context.Context) {
			ds, e := Entries(path, mode)
			if ctx.Err() != nil {
				return
			}
			fyne.Do(func() {
				if ended || id != epoch {
					return
				}
				activity.Stop()
				activity.Hide()
				if e != nil {
					note.SetText(tr("Carpeta inaccesible"))
					return
				}
				current = path
				entry.SetText(path)
				entries = ds
				list.UnselectAll()
				list.Refresh()
				list.ScrollToTop()
				updateCount()
			})
		})
	}
	list.OnSelected = func(i widget.ListItemID) {
		if i >= len(entries) {
			return
		}
		d := entries[i]
		p := filepath.Join(current, d.Name())
		selectedID = i
		if d.IsDir() {
			selectedDirectory = p
			if folder {
				updateCount()
			}
		} else if !folder {
			selectedDirectory = ""
			list.UnselectAll()
			if chosen[p] {
				delete(chosen, p)
			} else {
				chosen[p] = true
			}
			list.RefreshItem(i)
			updateCount()
		}
	}
	list.OnHighlighted = func(i widget.ListItemID) {
		selectedID = i
		selectedDirectory = ""
		if i >= 0 && i < len(entries) && entries[i].IsDir() {
			selectedDirectory = filepath.Join(current, entries[i].Name())
		}
		if folder {
			updateCount()
		}
	}
	list.OnOpen = func() {
		id := selectedID
		if id < 0 {
			id = 0
		}
		if id >= len(entries) {
			return
		}
		d := entries[id]
		if d.IsDir() {
			load(filepath.Join(current, d.Name()))
		} else if !folder {
			chosen[filepath.Join(current, d.Name())] = true
			open.OnTapped()
		}
	}
	entry.OnSubmitted = load
	locations := platform.Locations()
	labels := make([]string, len(locations))
	for i, l := range locations {
		labels[i] = tr(l.Label)
	}
	places := widget.NewSelect(labels, func(label string) {
		for _, l := range locations {
			if label == tr(l.Label) {
				load(l.Path)
				break
			}
		}
	})
	places.PlaceHolder = tr("Ubicaciones")
	recursive := opts.Recursive
	open = opts.NewButton("Abrir", func() {
		var paths []string
		if folder {
			paths = []string{current}
			if selectedDirectory != "" {
				paths = []string{selectedDirectory}
			}
		} else {
			for p := range chosen {
				paths = append(paths, p)
			}
			sort.Strings(paths)
			if len(paths) == 0 {
				note.SetText(tr("Seleccione al menos un archivo"))
				return
			}
		}
		opts.SaveRecursive(recursive)
		modal.Hide()
		accept(paths)
	})
	closed := func() {
		ended = true
		activity.Stop()
		opts.Cancel("picker")
	}
	list.HideSeparators = true
	up := components.NewPillButton("", components.ModalUpIcon, func() { load(filepath.Dir(current)) })
	up.AccessibleName = tr("Subir")
	top := container.NewBorder(nil, nil, up, components.ModalLocations(places), entry)
	body := container.NewBorder(top, nil, nil, nil, components.ModalPanel(list))
	cancel := opts.NewButton("Cancelar", func() { modal.Hide() })
	open.Importance = widget.HighImportance
	open.SetIcon(theme.FolderOpenIcon())
	var footer []fyne.CanvasObject
	if folder {
		subdirs := widget.NewCheck(tr("Incluir subcarpetas"), func(on bool) { recursive = on })
		subdirs.Checked = recursive
		footer = append(footer, components.ModalCheck(subdirs))
	}
	footer = append(footer, components.ModalPill(note), activity)
	modal = components.NewModal(opts.Window, tr(selectorTitle), tr("Cerrar"), body,
		container.NewHBox(footer...), container.NewHBox(cancel, open), closed)
	modal.BindTooltip(up, tr("Subir"))
	modal.Show(fyne.NewSize(620, 400))
	opts.Window.Canvas().Focus(entry)
	load(home)
}

// ReadDir already sorts by name. Keep that order inside each group.
func Entries(dir string, mode Mode) ([]os.DirEntry, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	visible := entries[:0]
	for _, entry := range entries {
		if platform.HiddenEntry(entry) {
			continue
		}
		if !entry.IsDir() && (mode == Folders ||
			mode == ZIP && (!entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(entry.Name()), ".zip"))) {
			continue
		}
		visible = append(visible, entry)
	}
	sort.SliceStable(visible, func(i, j int) bool { return visible[i].IsDir() && !visible[j].IsDir() })
	return visible, nil
}
