package shell

import (
	"context"
	"testing"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/config"
)

type activityTestDriver struct {
	*eventDriver
	running map[*fyne.Animation]bool
}

func (d *activityTestDriver) StartAnimation(a *fyne.Animation) {
	if a.RepeatCount == fyne.AnimationRepeatForever {
		d.running[a] = true
	}
	d.Driver.StartAnimation(a)
}

func (d *activityTestDriver) StopAnimation(a *fyne.Animation) {
	delete(d.running, a)
	d.Driver.StopAnimation(a)
}

type activityTestApp struct {
	fyne.App
	driver *activityTestDriver
}

func (a activityTestApp) Driver() fyne.Driver { return a.driver }

// REQ-007,017,041. Completion from canceled work must not stop its replacement.
func TestActivityReplacementAndCancel(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 512)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	started := make(chan struct{})
	release := make(chan struct{})
	a.trackWork(a.scanner, "test", false, "Leyendo carpeta…", func(context.Context) {
		close(started)
		<-release
	})
	<-started
	if !a.spinner.Visible() || a.welcome.Spinner.Visible() || a.welcome.Status.Text != "Leyendo carpeta…" {
		t.Fatal("missing action feedback")
	}
	next := make(chan struct{})
	a.trackWork(a.scanner, "test", false, "Leyendo estudios…", func(ctx context.Context) {
		close(next)
		<-ctx.Done()
	})
	close(release)
	<-next // The previous completion callback has now been queued.
	drain := func() {
		for {
			select {
			case f := <-app.driver.events:
				f()
			default:
				return
			}
		}
	}
	drain()
	if !a.spinner.Visible() || a.welcome.Status.Text != "Leyendo estudios…" {
		t.Fatal("previous task stopped its replacement")
	}
	a.cancelBackground("test")
	app.driver.waitIdle(t, a.scanner)
	if a.spinner.Visible() || a.welcome.Spinner.Visible() || len(a.activities) != 0 {
		t.Fatal("cancellation left an activity indicator running")
	}
	a.trackWork(a.scanner, "test", false, "Preparando importación…", func(context.Context) {})
	app.driver.waitIdle(t, a.scanner)
	if a.spinner.Visible() || len(a.activities) != 0 {
		t.Fatal("completed work left the indicator running")
	}
}

// REQ-017/020. Only the surface hosting the activity feedback animates.
func TestActivityMovesFromLauncherToFooter(t *testing.T) {
	native := test.NewApp()
	driver := &activityTestDriver{
		eventDriver: &eventDriver{native.Driver(), make(chan func(), 512)},
		running:     make(map[*fyne.Animation]bool),
	}
	app := activityTestApp{native, driver}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	prefs, _ := config.Open("")
	a := NewLauncher(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	if a.spinner.Visible() || a.welcome.Spinner.Visible() || len(driver.running) != 0 {
		t.Fatal("idle launcher started an indicator")
	}
	a.trackWork(a.scanner, "test", false, "Leyendo carpeta…", func(ctx context.Context) {
		<-ctx.Done()
	})
	if a.spinner.Visible() || !a.welcome.Spinner.Visible() || len(driver.running) != 1 {
		t.Fatal("only the launcher should indicate activity")
	}
	a.continueToViewer()
	a.showHome()
	if !a.spinner.Visible() || a.welcome.Spinner.Visible() || len(driver.running) != 1 {
		t.Fatal("only the footer should indicate activity with Home open")
	}
	a.cancelBackground("test")
	app.driver.waitIdle(t, a.scanner)
	if a.spinner.Visible() || a.welcome.Spinner.Visible() || len(driver.running) != 0 {
		t.Fatal("idle viewer left an indicator running")
	}
}
