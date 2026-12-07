package shell

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"

	"dicomviewer/internal/ui/home/mpr"
)

func (a *Desktop) mprHost() *mprview.MprHost {
	return &mprview.MprHost{Win: a.win, Driver: a.fyne.Driver(), Prefs: a.prefs, Engine: a.engine, Worker: a.worker,
		Closed: func() bool { return a.closed }, IsActive: func(tab *mprview.MprTab) bool { return a.activeMPR == tab },
		SetAccessory:     func(tab *container.TabItem, object fyne.CanvasObject) { a.patientTabs.SetAccessory(tab, object) },
		SubmitBackground: a.submitBackground, CancelBackground: a.cancelBackground, ActivityText: a.activityText,
		Message: a.message, RefreshImageControls: a.refreshImageControls, RefreshFooter: a.refreshFooter,
		Text: a.tr, NewLabel: a.newLabel, NewButton: a.newButton, Present: a.mprPresentation}
}
