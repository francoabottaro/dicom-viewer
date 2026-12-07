package shell

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/test"

	"dicomviewer/internal/infra/config"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/ui/home/browser"
)

func tapSeriesForRecord(t *testing.T, a *Desktop, key string) {
	t.Helper()
	for _, card := range a.browser.Cards {
		for _, item := range card.Item.Items {
			if item.RecordKey() == key {
				test.Tap(card)
				return
			}
		}
	}
	t.Fatal("missing card for discovered instance")
}

// REQ-007,009,011,014,017,028,036. Drive real files through cards, search,
// bounded asynchronous thumbnail work, navigation and replacement of a source.
func TestVisualSeriesSidebar(t *testing.T) {
	native := test.NewApp()
	app := eventApp{native, &eventDriver{native.Driver(), make(chan func(), 2048)}}
	fyne.SetCurrentApp(app)
	defer fyne.SetCurrentApp(native)
	defer app.Quit()
	root := t.TempDir()
	exe := filepath.Join(root, "viewer")
	if err := os.WriteFile(exe, nil, 0700); err != nil {
		t.Fatal(err)
	}
	prefs, err := config.Open(exe)
	if err != nil {
		t.Fatal(err)
	}
	a := New(app, prefs)
	defer func() { a.Close(); a.Wait() }()
	a.win.Show()
	dir := filepath.Join(root, "DICOM")
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	const uid = "1.2.826.0.1.3680043.10.543.901"
	write := func(name, fixture string, series, study int, patient, date string) string {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join("../../../../testdata/dicom", fixture))
		if err != nil {
			t.Fatal(err)
		}
		for _, pair := range [][2]string{{uid + ".21", fmt.Sprintf("%s.%02d", uid, series)}, {uid + ".20", fmt.Sprintf("%s.%02d", uid, study)}, {"SINTETICO", "PACIENTE" + patient}, {"PHANTOM", "ALFA00" + patient}, {"20000101", date}} {
			if len(pair[0]) != len(pair[1]) {
				t.Fatal("fixture substitution must preserve encoded lengths")
			}
			raw = bytes.ReplaceAll(raw, []byte(pair[0]), []byte(pair[1]))
		}
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	for i := 0; i < 12; i++ {
		study, patient, date := 70, "A", "20260729"
		if i >= 8 {
			study, patient, date = 71, "B", "20260730"
		}
		write(fmt.Sprintf("IM%02d", i), "NATIVE8", 30+i, study, patient, date)
	}
	write("second", "NATIVE16", 30, 70, "A", "20260729")
	scan := func(paths ...string) []filesystem.Item {
		t.Helper()
		var items []filesystem.Item
		err := filesystem.Scan(context.Background(), paths, true, prefs.ZIP, func(p filesystem.Progress) { items = append(items, p.Items...) })
		if err != nil {
			t.Fatal(err)
		}
		return items
	}
	hold := func() func() {
		t.Helper()
		ready, release := make(chan struct{}), make(chan struct{})
		var once sync.Once
		a.worker.Submit("hold", true, func(context.Context) { close(ready); <-release })
		select {
		case <-ready:
		case <-time.After(5 * time.Second):
			t.Fatal("worker did not start")
		}
		return func() { once.Do(func() { close(release) }) }
	}
	release := hold()
	defer release()
	for _, item := range scan(dir) {
		a.updateRecord(item)
	}
	a.filter()
	if len(a.browser.Visible) != 12 || len(a.items) != 13 || len(a.pending) == 0 || len(a.pending) > 8 || len(a.thumbs) != 0 || a.panes[0].Img != nil {
		t.Fatalf("metadata should remain usable while decoding is blocked: series=%d files=%d pending=%d thumbs=%d", len(a.browser.Visible), len(a.items), len(a.pending), len(a.thumbs))
	}
	last := a.browser.Visible[len(a.browser.Visible)-1].ThumbnailItem().ImageKey()
	if a.pending[last] != 0 {
		t.Fatal("offscreen series was decoded eagerly")
	}
	a.search.SetText("PACIENTEA")
	if len(a.browser.Visible) != 8 {
		t.Fatal("patient search")
	}
	a.search.SetText("does not exist")
	if len(a.browser.Visible) != 0 || len(a.pending) != 0 {
		t.Fatal("filter retained hidden work")
	}
	a.search.SetText("")
	a.browser.Scroll.ScrollToBottom()
	lastVisible := false
	for _, card := range a.browser.VisibleCards() {
		lastVisible = lastVisible || card.Item.ThumbnailItem().ImageKey() == last
	}
	if !lastVisible || len(a.pending) > 8 {
		t.Fatal("scroll did not expose the last series within the thumbnail queue budget")
	}
	release()
	for range 3 {
		app.driver.waitIdle(t, a.worker)
	}
	if a.thumbs[last] == nil {
		t.Fatal("visible thumbnail did not finish")
	}
	a.browser.Scroll.ScrollToTop()
	a.search.SetText("PACIENTEA")
	app.driver.waitIdle(t, a.worker)
	if len(a.thumbs) > seriesThumbnailCapacity || len(a.pending) > 8 {
		t.Fatal("thumbnail bounds")
	}
	var selected *browser.SeriesCard
	for _, card := range a.browser.Cards {
		if strings.HasSuffix(card.Item.ID, uid+".30") {
			selected = card
			break
		}
	}
	if selected == nil {
		t.Fatal("missing first series")
	}
	first := selected.Item.Representative()
	center := selected.Item.ThumbnailItem()
	if len(selected.Item.Items) != 2 || first.Instance != 1 || center.Instance != 2 || a.thumbs[center.ImageKey()] == nil || !selected.HasThumbnail() {
		t.Fatal("the visible card did not render its central cut")
	}
	test.Tap(selected)
	app.driver.waitIdle(t, a.worker)
	p := a.panes[0]
	if p.Img == nil || p.Img.Allocated != 8 || !selected.Selected || selected.Item.Slices != 2 {
		t.Fatal("card did not load its first frame/count")
	}
	// REQ-017: only the next instance is prepared in the existing byte budget.
	app.driver.waitIdle(t, a.worker)
	if next, ok := a.nextSeriesItem(*p.Item, 1); !ok || a.cached(next.ImageKey()) == nil {
		t.Fatal("next slice was not prepared")
	}
	if a.images.Stats().Used > a.images.Stats().Limit {
		t.Fatal("lookahead exceeded the cache budget")
	}
	a.navigate(1)
	app.driver.waitIdle(t, a.worker)
	if p.Img.Allocated != 16 || p.Item.Series != uid+".30" {
		t.Fatal("series navigation")
	}
	key := p.Item.RecordKey()
	a.navigate(1)
	if p.Item.RecordKey() != key {
		t.Fatal("navigation crossed a series boundary")
	}
	a.layout(2, 1)
	a.activate(1)
	test.Tap(selected)
	app.driver.waitIdle(t, a.worker)
	if a.panes[0].Img.Allocated != 16 || a.panes[1].Img == nil || a.panes[1].Img.Allocated != 8 {
		t.Fatal("card was assigned to the wrong viewport")
	}
	// A queued old thumbnail cannot outlive replacement of the original.
	oldItem := *a.panes[1].Item
	oldKey := oldItem.ImageKey()
	release2 := hold()
	defer release2()
	delete(a.thumbs, oldKey)
	a.thumbnail(oldItem)
	path := filepath.Join(oldItem.Root, oldItem.Name)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 0xff
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	stamp := time.Now().Add(3 * time.Second)
	if err := os.Chtimes(path, stamp, stamp); err != nil {
		t.Fatal(err)
	}
	for _, item := range scan(path) {
		a.updateRecord(item)
	}
	a.filter()
	newKey := a.panes[1].Item.ImageKey()
	if newKey == oldKey {
		t.Fatal("fixture version did not change")
	}
	release2()
	app.driver.waitIdle(t, a.worker)
	if a.thumbs[oldKey] != nil || a.panes[1].Img == nil || a.panes[1].Img.Data[len(a.panes[1].Img.Data)-1] != raw[len(raw)-1] {
		t.Fatal("stale pixels/thumbnail survived replacement")
	}
}
