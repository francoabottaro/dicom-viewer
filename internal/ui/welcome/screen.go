// Package welcome owns the welcome screen, recent-access presentation and previews.
package welcome

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/ui/shared/components"
	"dicomviewer/internal/ui/welcome/recents"
)

// Screen owns its controls and transient model; it never owns clinical views.
type Screen struct {
	opts      Options
	List      *components.ActivationList
	Search    *widget.Entry
	Order     *widget.Select
	Languages [2]*widget.Button
	Counter   *widget.Label

	order                         int
	root                          fyne.CanvasObject
	textOnly                      bool
	decorations                   []fyne.CanvasObject
	openButtons                   []*widget.Button
	Empty                         *widget.Label
	Favorites, GroupPatients      *favoriteToggle
	Spinner                       *widget.Activity
	Status                        *widget.Label
	Activity                      *fyne.Container
	recentRows                    []rowModel
	recentPreviews                map[string]*recents.Preview
	recentCollapsed               map[string]bool
	recentActive, recentHighlight widget.ListItemID
	homeRecents                   []config.Recent
}

func New(opts Options) *Screen {
	s := &Screen{opts: opts, Spinner: widget.NewActivity(), Status: widget.NewLabel("")}
	s.Spinner.Hide()
	s.Status.Hide()
	s.Status.Truncation = fyne.TextTruncateEllipsis
	return s
}

// Recents and Rows return defensive presentation snapshots.
func (s *Screen) Recents() []config.Recent { return append([]config.Recent(nil), s.homeRecents...) }

type RowSnapshot struct {
	Recent       int
	Group, Label string
}

func (s *Screen) Rows() []RowSnapshot {
	out := make([]RowSnapshot, len(s.recentRows))
	for i, r := range s.recentRows {
		out[i] = RowSnapshot{r.recent, r.group, r.label}
	}
	return out
}

// Preview returns a metadata/thumbnail snapshot, not the mutable loading record.
func (s *Screen) Preview(path string) *PreviewSnapshot {
	p := s.recentPreviews[path]
	if p == nil {
		return nil
	}
	return &PreviewSnapshot{p.Item, p.Ready, p.Loading, p.Ambiguous, p.State, p.Thumb}
}
func (s *Screen) InvalidatePreview(path string) { delete(s.recentPreviews, path) }
