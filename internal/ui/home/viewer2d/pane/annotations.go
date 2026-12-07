package pane

import (
	"fmt"
	"image/color"
	"strings"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/domain/measurement"
	"dicomviewer/internal/domain/viewport"
	"dicomviewer/internal/ui/home/viewer2d/marks"
)

func (p *Pane) TextAt(pos fyne.Position) int {
	for i := len(p.Marks) - 1; i >= 0; i-- {
		mark := p.Marks[i]
		if mark.Kind != "Texto" || len(mark.Points) == 0 {
			continue
		}
		at, size := p.TextBounds(mark)
		if pos.X >= at.X && pos.Y >= at.Y && pos.X <= at.X+size.Width && pos.Y <= at.Y+size.Height {
			return i
		}
	}
	return -1
}

func (p *Pane) deleteText(index int) {
	if index >= 0 && index < len(p.Marks) && p.Marks[index].Kind == "Texto" {
		p.removeMark(index)
		p.CommitMarks()
	}
}

func (p *Pane) editText(index int, at viewport.Point) {
	item := p.Item
	mark := measurement.Mark{Kind: "Texto", Points: []viewport.Point{at}, Color: marks.AnnotationColors[0].Ink}
	if index >= 0 {
		mark = p.Marks[index]
	}
	entry := widget.NewEntry()
	entry.SetText(mark.Text)
	entry.Validator = func(text string) error {
		if strings.TrimSpace(text) == "" {
			return fmt.Errorf("Escriba un texto")
		}
		return nil
	}
	var names []string
	selected := marks.AnnotationColors[0].Name
	for _, c := range marks.AnnotationColors {
		names = append(names, p.host.Tr(c.Name))
		if c.Ink == marks.Ink(mark) {
			selected = c.Name
		}
	}
	ink := widget.NewSelect(names, nil)
	ink.SetSelected(p.host.Tr(selected))
	background := widget.NewSelect([]string{p.host.Tr("Transparente"), p.host.Tr("Negro"), p.host.Tr("Blanco")}, nil)
	background.SetSelected(p.host.Tr("Transparente"))
	if mark.Background.A != 0 {
		background.SetSelected(p.host.Tr("Negro"))
		if mark.Background.R == 255 {
			background.SetSelected(p.host.Tr("Blanco"))
		}
	}
	fields := []*widget.FormItem{
		widget.NewFormItem(p.host.Tr("Texto"), entry),
		widget.NewFormItem(p.host.Tr("Color del texto"), ink),
		widget.NewFormItem(p.host.Tr("Fondo"), background),
	}
	var form *dialog.FormDialog
	if index >= 0 {
		remove := p.host.NewButton("Eliminar texto", func() {
			if item == p.Item {
				p.deleteText(index)
				p.OverlayMarks()
			}
			form.Hide()
		})
		fields = append(fields, widget.NewFormItem("", remove))
	}
	form = dialog.NewForm(p.host.Tr("Anotación de texto"), p.host.Tr("Guardar"), p.host.Tr("Cancelar"), fields, func(ok bool) {
		if !ok || item != p.Item || entry.Validate() != nil {
			return
		}
		mark.Text = strings.TrimSpace(entry.Text)
		mark.Confirmed = true
		for _, c := range marks.AnnotationColors {
			if p.host.Tr(c.Name) == ink.Selected {
				mark.Color = c.Ink
			}
		}
		mark.Background = color.NRGBA{}
		switch p.host.Canonical(background.Selected) {
		case "Negro":
			mark.Background = color.NRGBA{A: 255}
		case "Blanco":
			mark.Background = color.NRGBA{255, 255, 255, 255}
		}
		if index < 0 {
			p.Marks = append(p.Marks, mark)
		} else if index < len(p.Marks) {
			p.Marks[index] = mark
		}
		p.CommitMarks()
		p.OverlayMarks()
	}, p.host.Win)
	form.Resize(fyne.NewSize(460, form.MinSize().Height))
	form.Show()
	p.host.Win.Canvas().Focus(entry)
}

func (p *Pane) TextBounds(mark measurement.Mark) (fyne.Position, fyne.Size) {
	return marks.TextBounds(p.Mapping(), mark)
}
