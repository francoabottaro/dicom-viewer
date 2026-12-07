package shell

import "slices"

func (a *Desktop) continueToViewer() {
	if a.closed {
		return
	}
	if !a.viewerReady {
		a.home.Hide()
		a.buildViewer()
		a.RefreshLibrary()
	}
	a.home.Hide()
}

func (a *Desktop) openComparison(paths []string) {
	a.recentCompare = slices.Clone(paths)
	a.openPaths(paths, true)
}

func (a *Desktop) showHome() {
	a.home.Show()
	a.welcome.Refresh()
}
