package shell

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/widget"

	"dicomviewer/internal/app/worker"
)

type activity struct {
	id    uint64
	label string
}

// All activity state belongs to the GUI thread. Completion from superseded work
// cannot remove the indicator of its replacement.
func (a *Desktop) trackWork(queue *worker.Worker, key string, front bool, label string, run func(context.Context)) {
	if a.closed {
		return
	}
	a.activityID++
	id := a.activityID
	a.activities[key] = activity{id, label}
	a.refreshActivity()
	queue.Submit(key, front, func(ctx context.Context) {
		defer fyne.Do(func() {
			if current, ok := a.activities[key]; ok && current.id == id {
				delete(a.activities, key)
				if !a.closed {
					a.refreshActivity()
				}
			}
		})
		run(ctx)
	})
}

func (a *Desktop) activityText(key, label string) {
	current, ok := a.activities[key]
	if ok && current.label != label {
		current.label = label
		a.activities[key] = current
		a.refreshActivity()
	}
}

func (a *Desktop) refreshActivity() {
	label := a.lastMessage
	var latest uint64
	for _, work := range a.activities {
		if work.id > latest {
			latest, label = work.id, work.label
		}
	}
	busy := latest != 0
	// The viewer footer is visible beneath the in-session Home panel. Once
	// mounted, it owns activity feedback, including work started from Home.
	setActivityRunning(a.welcome.Spinner, busy && !a.viewerReady)
	setActivityRunning(a.spinner, busy && a.viewerReady)
	if a.warning != "" {
		label += "   ·   " + a.warning
	}
	translated := a.tr(label)
	setLabelText(a.welcome.Status, translated)
	if visible := label != ""; a.welcome.Status.Visible() != visible {
		if visible {
			a.welcome.Status.Show()
		} else {
			a.welcome.Status.Hide()
		}
	}
	if visible := busy || label != ""; a.welcome.Activity != nil && a.welcome.Activity.Visible() != visible {
		if visible {
			a.welcome.Activity.Show()
			canvas.Refresh(a.welcome.Activity)
		} else {
			a.welcome.Activity.Hide()
		}
	}
	setLabelText(a.state, translated)
}

func setActivityRunning(indicator *widget.Activity, running bool) {
	if indicator.Visible() == running {
		return
	}
	if running {
		indicator.Show()
		indicator.Start()
	} else {
		indicator.Stop()
		indicator.Hide()
	}
}
