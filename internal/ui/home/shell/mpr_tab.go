package shell

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"sort"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
	"dicomviewer/internal/ui/home/mpr"
)

func (a *Desktop) openMPR() { a.openMPRMode(mprview.Mpr2D) }

func (a *Desktop) openMPRMode(mode mprview.MprMode) {
	p := a.panes[a.active]
	item := p.Item
	active := a.activeMPR
	if active != nil && len(active.Sources) > 0 {
		item = &active.Sources[0]
	}
	if item == nil {
		a.message("MPR: seleccione primero una serie")
		return
	}
	scan := "scan"
	if item.Local {
		scan = "library"
	}
	if _, scanning := a.activities[scan]; scanning {
		a.activityText(scan, "MPR: espere a que termine el escaneo")
		return
	}
	id := browser.SeriesID(*item)
	var sources []filesystem.Item
	for _, item := range a.catalog {
		if browser.SeriesID(item) == id {
			sources = append(sources, item)
		}
	}
	input := make([]mpr.Source, len(sources))
	for i, item := range sources {
		input[i] = mpr.Source{Info: item.Info, Version: item.ImageKey(), Decode: func(ctx context.Context) (*imaging.Image, error) { return a.sources.Decode(ctx, item) }}
	}
	versions := make([]string, len(sources))
	for i, item := range sources {
		versions[i] = item.ImageKey()
	}
	sort.Strings(versions)
	hash := sha256.New()
	for _, version := range versions {
		fmt.Fprintf(hash, "%d:%s", len(version), version)
	}
	fingerprint := hex.EncodeToString(hash.Sum(nil))
	var shared *mpr.Volume
	for _, tab := range a.mprTabs {
		if tab.SourceID != id || tab.Closed {
			continue
		}
		if tab.Fingerprint != fingerprint || tab.LastError != nil {
			a.closeMPR(tab)
			continue
		}
		if tab.Mode == mode || tab.AwaitingConsent() {
			a.patientTabs.Select(tab.Tab)
			return
		}
		if !tab.Ready {
			a.message("MPR: espere a que termine la reconstrucción")
			return
		}
		shared = tab.Volume
	}
	if len(a.mprTabs) >= 2 {
		a.message("MPR: cierre una de las dos pestañas MPR antes de abrir otra serie")
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	m := &mprview.MprTab{App: a.mprHost(), Ctx: ctx, Cancel: cancel, SourceID: id, Sources: sources, Mode: mode, Tool: "Mover"}
	m.Fingerprint = fingerprint
	m.InitialInfo = item.Info
	m.InitialWindow = p.Window
	m.InitialManual = p.Manual
	m.InitialInvert = p.Invert
	m.InitialDisplay = p.Display
	if active != nil {
		m.InitialInfo = active.InitialInfo
	}
	m.Key = fmt.Sprintf("mpr-%d", a.mprSequence)
	a.mprSequence++
	m.BuildShell(item.Patient, func() { a.closeMPR(m) })
	a.mprTabs[m.Tab] = m
	a.syncingPatients = true
	a.patientTabs.Append(m.Tab)
	a.syncingPatients = false
	a.patientTabs.Select(m.Tab)
	a.showMPR(m)
	if shared != nil {
		m.Finish(shared, false)
		return
	}
	limit := mpr.DefaultMaxBytes
	if a.prefs.LowPower {
		limit = 128 << 20
	}
	cacheRoot := a.mprCacheRoot
	m.StartBuild(cacheRoot, input, limit)
}
