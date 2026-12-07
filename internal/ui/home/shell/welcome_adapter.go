package shell

import (
	"dicomviewer/internal/shared/i18n"
	"dicomviewer/internal/ui/welcome"
)

func (a *Desktop) initWelcome() {
	a.welcome = welcome.New(welcome.Options{
		App: a.fyne, Window: a.win, Prefs: a.prefs, Sources: a.sources, Engine: a.engine,
		Text: a.tr, NewLabel: a.newLabel, NewButton: a.newButton,
		Language:    func() string { return string(a.locale.Language()) },
		SetLanguage: func(lang string) { a.locale.SetLanguage(i18n.Language(lang)) },
		Submit:      a.worker.Submit, SubmitAliases: a.scanner.Submit, Cancel: a.worker.Cancel,
		Closed: func() bool { return a.closed }, Visible: func() bool { return a.home == nil || a.home.Visible() },
		Open: a.Open, OpenPaths: a.openPaths, Choose: a.choose, Compare: a.openComparison, Notice: a.Notice,
		SaveDisplay:    a.saveDisplayPreferences,
		RecentsChanged: func() { a.recentsDirty = true }, AliasesChanged: func() { a.patientAliasesDirty = true },
	})
	a.welcome.BindSearch(func() bool {
		if a.home == nil || !a.home.Visible() {
			return false
		}
		if panel, ok := a.home.(*StartPanel); ok {
			return panel.IsFront()
		}
		return a.win.Canvas().Overlays().Top() == nil
	})
}
