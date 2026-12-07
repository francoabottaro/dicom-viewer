package welcome

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/assets"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/welcome/recents"
)

var Size = fyne.NewSize(674, 462)

var orderLabels = [...]string{"Último acceso", "Fecha de estudio", "Nombre A–Z", "Nombre Z–A"}

func (a *Screen) Build() fyne.CanvasObject {
	if a.root != nil {
		return a.root
	}
	a.recentPreviews = map[string]*recents.Preview{}
	a.recentCollapsed = map[string]bool{}
	a.recentActive, a.recentHighlight = -1, -1

	var logo fyne.Resource
	if a.opts.App != nil {
		logo = a.opts.App.Icon()
	}
	if logo == nil {
		logo = fyne.NewStaticResource("dicom-viewer.png", assets.Icon)
	}
	icon := canvas.NewImageFromResource(logo)
	icon.FillMode = canvas.ImageFillContain
	icon.SetMinSize(fyne.NewSquareSize(32))
	brand := container.NewCenter(icon)
	a.decorations = append(a.decorations, brand)
	title := widget.NewLabelWithStyle("DICOM Viewer", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	title.SizeName = welcomeTitleText
	subtitle := a.opts.NewLabel("Visor de imágenes médicas")
	subtitle.SizeName, subtitle.Importance = welcomeMetaText, widget.LowImportance
	for i, lang := range []string{"ES", "EN"} {
		a.Languages[i] = widget.NewButton(lang, func() {
			if a.opts.SetLanguage != nil {
				a.opts.SetLanguage(lang)
			}
		})
	}
	segments := container.New(layout.NewCustomPaddedHBoxLayout(1),
		controlWidth(a.Languages[0], 27), controlWidth(a.Languages[1], 27))
	languages := outlined(container.New(layout.NewCustomPaddedLayout(1, 1, 2, 2), segments))
	header := container.NewBorder(nil, nil, container.New(layout.NewCustomPaddedHBoxLayout(8), brand, container.New(layout.NewCustomPaddedHBoxLayout(2), title, subtitle)),
		languages)
	open := func(label string, folder bool, icon fyne.Resource) *widget.Button {
		button := a.opts.NewButton(label, func() { a.opts.Choose(label, folder, a.opts.Open) })
		button.SetIcon(icon)
		a.openButtons = append(a.openButtons, button)
		return button
	}
	folder := open("Abrir carpeta", true, recents.FolderIcon)
	folder.Importance = widget.HighImportance
	actions := container.New(layout.NewCustomPaddedHBoxLayout(8),
		controlWidth(folder, 100), outlined(controlWidth(open("Abrir ZIP", false, recents.ZIPIcon), 82)))

	a.Search = widget.NewEntry()
	a.Search.OnChanged = func(string) { a.filterChanged() }
	a.Order = widget.NewSelect(nil, func(value string) {
		for i, label := range orderLabels {
			if value == a.opts.Text(label) && a.order != i {
				a.order = i
				a.filterChanged()
				return
			}
		}
	})
	a.GroupPatients = newFavoriteToggle(recents.GroupIcon, func(value bool) {
		a.opts.Prefs.Display.GroupPatients = value
		a.filterChanged()
		a.opts.SaveDisplay()
	})
	a.GroupPatients.Checked = a.opts.Prefs.Display.GroupPatients
	a.Favorites = newFavoriteToggle(recents.FavoriteFilterIcon, func(bool) { a.filterChanged() })
	searchGlyph := canvas.NewImageFromResource(theme.SearchIcon())
	searchGlyph.FillMode = canvas.ImageFillContain
	searchGlyph.SetMinSize(fyne.NewSquareSize(12))
	searchDecoration := container.NewCenter(container.New(layout.NewCustomPaddedLayout(0, 0, 7, 1), searchGlyph))
	a.decorations = append(a.decorations, searchDecoration)
	search := outlined(container.NewBorder(nil, nil, searchDecoration, nil,
		container.NewThemeOverride(a.Search, newWelcomeTheme("search"))))
	filters := container.NewBorder(nil, nil, nil,
		container.New(layout.NewCustomPaddedHBoxLayout(7), outlined(controlWidth(a.Order, 110)), controlWidth(a.GroupPatients, 71), controlWidth(a.Favorites, 75)), search)

	a.List = components.NewActivationList(func() int { return len(a.recentRows) },
		func() fyne.CanvasObject { return newRecentRow() }, a.updateRow)
	a.List.HideSeparators = true
	a.List.OnOpen = func() {
		id := max(a.recentHighlight, 0)
		a.activateHomeRow(id)
	}
	a.List.OnHighlighted = func(id widget.ListItemID) { a.recentHighlight = id }
	a.List.OnSelected = func(id widget.ListItemID) {
		a.recentActive, a.recentHighlight = id, id
		a.List.Refresh()
	}
	a.Empty = widget.NewLabel("")
	a.Empty.Alignment = fyne.TextAlignCenter
	a.Counter = widget.NewLabel("")
	a.Counter.Importance = widget.LowImportance
	a.Counter.SizeName = welcomeMetaText
	a.Activity = container.NewBorder(nil, nil, a.Spinner, nil, a.Status)
	a.Activity.Hide()
	line := func(object fyne.CanvasObject, inset float32, role string) fyne.CanvasObject {
		content := container.New(layout.NewCustomPaddedLayout(inset, inset, 17, 18), object)
		return container.NewThemeOverride(newWelcomeSurface(content), newWelcomeTheme(role))
	}
	top := container.New(layout.NewCustomPaddedVBoxLayout(0), line(header, 10, "band"),
		widget.NewSeparator(), line(actions, 11, "bar"), widget.NewSeparator(), line(filters, 8, "band"),
		a.Activity, widget.NewSeparator())
	list := container.NewThemeOverride(a.List, newWelcomeTheme("list"))
	panel := container.NewStack(container.NewThemeOverride(newWelcomeSurface(list), newWelcomeTheme("panel")), container.NewCenter(a.Empty))
	counter := container.New(layout.NewCustomPaddedLayout(7, 7, 14, 18), a.Counter)
	footer := container.New(layout.NewCustomPaddedVBoxLayout(0), widget.NewSeparator(),
		container.NewThemeOverride(newWelcomeSurface(counter), newWelcomeTheme("bar")))
	body := container.New(welcomeLayout{}, top, panel, footer)
	surface := &welcomeMenuSurface{
		welcomeSurface: welcomeSurface{content: container.New(layout.NewCustomPaddedLayout(1, 1, 1, 1), body), outline: true},
		secondary:      a.welcomeMenu,
	}
	surface.ExtendBaseWidget(surface)
	a.root = container.NewThemeOverride(surface, newWelcomeTheme("screen"))
	a.Relocalize()
	return a.root
}

// Keep the controls at the design's minimum widths across both languages.
func controlWidth(object fyne.CanvasObject, width float32) fyne.CanvasObject {
	space := canvas.NewRectangle(color.Transparent)
	space.SetMinSize(fyne.NewSize(width, 0))
	return container.NewStack(space, object)
}

func (a *Screen) Relocalize() {
	if a.root == nil {
		return
	}
	a.Search.SetPlaceHolder(a.opts.Text("Buscar paciente, estudio, modalidad…"))
	lang := "ES"
	if a.opts.Language != nil {
		lang = a.opts.Language()
	}
	for _, button := range a.Languages {
		button.Importance = widget.LowImportance
		if button.Text == lang {
			button.Importance = widget.HighImportance
		}
		button.Refresh()
	}
	options := make([]string, len(orderLabels))
	for i, label := range orderLabels {
		options[i] = a.opts.Text(label)
	}
	a.Order.SetOptions(options)
	a.Order.PlaceHolder = options[0]
	for _, option := range options[1:] {
		if len([]rune(option)) > len([]rune(a.Order.PlaceHolder)) {
			a.Order.PlaceHolder = option
		}
	}
	// Reserve room for the widest short label, including the dropdown arrow.
	a.Order.PlaceHolder += " "
	a.Order.SetSelectedIndex(a.order)
	a.GroupPatients.SetText(a.opts.Text("Agrupar por paciente"))
	a.GroupPatients.caption = a.opts.Text("Agrupar")
	a.GroupPatients.Refresh()
	a.Favorites.SetText(a.opts.Text("Sólo favoritos"))
	a.Favorites.caption = a.opts.Text("Favoritos")
	a.Favorites.Refresh()
	a.Refresh()
}

func (a *Screen) filterChanged() {
	a.recentActive, a.recentHighlight = -1, -1
	a.List.UnselectAll()
	a.Refresh()
	a.List.ScrollToTop()
}

func (a *Screen) updateRow(id widget.ListItemID, obj fyne.CanvasObject) {
	if id < 0 || id >= len(a.recentRows) {
		return
	}
	model := a.recentRows[id]
	row := obj.(*RecentRow)
	if row.id != id {
		row.hovered = false
	}
	row.id, row.group = id, model.recent < 0
	row.active = id == a.recentActive
	row.indented = !row.group && model.group != ""
	row.onSecondary = nil
	row.onTap = func() {
		a.recentHighlight = id
		a.activateHomeRow(id)
	}
	row.thumbnail.Hide()
	row.Star.Hide()
	row.Edit.Show()
	row.groupArrow.Show()
	if row.group {
		row.study.Hide()
		row.groupName.SetText(model.patient)
		row.groupCount.SetText(model.count)
		row.groupAccess.SetText(model.summary)
		row.groupArrow.Resource = recents.ChevronDown
		if model.collapsed {
			row.groupArrow.Resource = recents.ChevronRight
		}
		row.groupArrow.Refresh()
		if a.textOnly {
			row.groupArrow.Hide()
			action := "Plegar"
			if model.collapsed {
				action = "Desplegar"
			}
			row.groupName.SetText(a.opts.Text(action) + " · " + model.patient)
		}
		row.groupHeading.Show()
		row.groupHeading.Refresh()
		if model.demographic {
			row.Edit.SetIcon(recents.TrashIcon)
			row.Edit.label = a.opts.Text("Eliminar paciente")
			row.Edit.OnTapped = func() { a.confirmDemographicRemoval(model.group, model.patient) }
		} else {
			row.Edit.SetIcon(recents.PencilIcon)
			row.Edit.label = a.opts.Text("Nombre del paciente en Welcome")
			row.Edit.OnTapped = func() { a.EditPatient(model.group) }
		}
	} else {
		r := a.homeRecents[model.recent]
		row.groupHeading.Hide()
		row.study.Show()
		row.modalityBadge.Hide()
		a.RequestPreview(r)
		row.name.SetText(a.recentTitle(r))
		row.date.SetText(a.recentDetail(r))
		row.preview.Resource = theme.FileImageIcon()
		row.preview.Image = nil
		if p := a.recentPreviews[r.Path]; p != nil {
			if p.Item.Modality != "" {
				row.modality.SetText(p.Item.Modality)
				row.modalityBadge.Show()
			}
			if p.Thumb != nil {
				row.preview.Resource, row.preview.Image = nil, p.Thumb
			}
		}
		if !a.textOnly || row.preview.Image != nil {
			row.thumbnail.Show()
			row.preview.Refresh()
		}
		row.Star.Show()
		row.Star.SetIcon(recents.RecentStar(r.Favorite))
		row.Star.label = a.opts.Text("Añadir o quitar favorito")
		row.Star.OnTapped = func() { a.toggleRecentFavorite(r) }
		row.Edit.SetIcon(recents.PencilIcon)
		row.Edit.label = a.opts.Text("Editar estudio")
		row.Edit.OnTapped = func() { a.EditRecent(r) }
		row.onSecondary = func(pos fyne.Position) { a.recentMenu(r, pos) }
		if a.textOnly {
			row.Star.SetIcon(nil)
			label := "Favorito"
			if r.Favorite {
				label = "Quitar favorito"
			}
			row.Star.SetText(a.opts.Text(label))
		}
	}
	if a.textOnly {
		row.Edit.SetIcon(nil)
		label := "Editar"
		if row.group && model.demographic {
			label = "Eliminar"
		}
		row.Edit.SetText(a.opts.Text(label))
	}
	row.Refresh()
}

// UseTextControls switches the shared screen to its in-session presentation.
// The same list, filters and controller survive the transition from the launcher.
func (a *Screen) UseTextControls() {
	if a.textOnly {
		return
	}
	a.textOnly = true
	for _, decoration := range a.decorations {
		decoration.Hide()
	}
	for _, button := range a.openButtons {
		button.SetIcon(nil)
	}
	a.GroupPatients.icon = nil
	a.Favorites.icon = nil
	a.Relocalize()
	a.root.Refresh()
}
