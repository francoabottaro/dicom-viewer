package shell

// Session sources outlive their view tabs (REQ-064). Closing a view must not
// invalidate the catalog, bounded caches, indexer or source leases of the session.
func (a *Desktop) finishViewClose() {
	if a.closed {
		return
	}
	a.helpDelay.Leave()
	if len(a.openPatients) == 0 && len(a.mprTabs) == 0 {
		for _, p := range a.panes {
			p.Clear()
		}
		a.selection = ""
	}
	a.filter()
	if tab := a.patientTabs.Selected(); tab != nil {
		a.selectViewTab(tab)
	}
	a.status()
	a.message("")
}
