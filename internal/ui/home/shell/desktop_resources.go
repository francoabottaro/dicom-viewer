package shell

import (
	"context"
	"strings"

	"dicomviewer/internal/app/session"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
)

// In low-power mode new I/O and rendering jobs share one worker. Existing
// jobs retain their context when the user switches modes mid-operation.
func (a *Desktop) submitBackground(key string, front bool, run func(context.Context)) {
	queue, other := a.scanner, a.worker
	if a.prefs.LowPower {
		queue, other = other, queue
	}
	other.Cancel(key)
	labels := map[string]string{
		"picker":   "Leyendo carpeta…",
		"library":  "Buscando estudios en Mi biblioteca…",
		"scan":     "Leyendo estudios…",
		"prepare":  "Preparando importación…",
		"transfer": "Copiando y verificando originales…",
	}
	label := labels[key]
	if strings.HasPrefix(key, "mpr-") {
		label = "Construyendo MPR…"
	}
	a.trackWork(queue, key, front, label, run)
}

func (a *Desktop) cancelBackground(key string) {
	a.scanner.Cancel(key)
	a.worker.Cancel(key)
	if _, exists := a.activities[key]; exists {
		delete(a.activities, key)
		a.refreshActivity()
	}
}

func (a *Desktop) resetCache() {
	a.engine.SetLimit(imaging.TableBudget(a.prefs.LowPower))
	for _, p := range a.panes {
		if p != nil {
			a.worker.Cancel(p.Key() + "-prefetch")
		}
	}
	budgets := a.prefs.Cache
	if !budgets.Valid() {
		budgets = config.Default().Cache
	}
	budget := budgets.Images
	if a.prefs.LowPower {
		budget = min(budget, 8<<20)
	}
	if a.images == nil {
		a.images = session.NewImages(budget)
	} else {
		a.images.Reset(budget)
	}
	metadata, temporary := budgets.Metadata, budgets.Temporary
	if a.prefs.LowPower {
		metadata = min(metadata, 1<<20)
		temporary = min(temporary, 32<<20)
	}
	a.worker.Submit("source-budgets", false, func(context.Context) { a.sources.Metadata.SetLimit(metadata); a.sources.Temporary.SetLimit(temporary) })
}

func (a *Desktop) releaseSource(item filesystem.Item) {
	a.worker.Submit("source-forget-"+item.ImageKey(), false, func(context.Context) { a.sources.Forget(item) })
}

func (a *Desktop) cached(key string) *imaging.Image { return a.images.Cached(key) }
