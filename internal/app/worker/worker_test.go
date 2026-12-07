package worker

import (
	"context"
	"sync"
	"testing"
)

// REQ-017/020/050: unused queue storage must not retain canceled render
// closures (which can own decoded images), even while another job is blocked.
func TestWorkerCancellationReleasesQueuedReferences(t *testing.T) {
	w := &Worker{}
	w.wake = sync.NewCond(&w.mu)
	for _, key := range []string{"first", "middle", "last"} {
		w.Submit(key, false, func(context.Context) {})
	}
	canceled := w.queue[1].ctx
	w.Cancel("middle")
	if canceled.Err() != context.Canceled || len(w.queue) != 2 || w.queue[0].key != "first" || w.queue[1].key != "last" {
		t.Fatal("cancellation changed surviving order or failed to cancel context")
	}
	for _, j := range w.queue[len(w.queue):cap(w.queue)] {
		if j.run != nil || j.ctx != nil || j.cancel != nil || j.key != "" {
			t.Fatal("unused queue storage retains a job after cancellation")
		}
	}
	w.Submit("visible", true, func(context.Context) {})
	if w.queue[0].key != "visible" || w.queue[1].key != "first" || w.queue[2].key != "last" {
		t.Fatal("foreground priority changed surviving order")
	}
	old := w.queue[0].ctx
	w.Submit("visible", true, func(context.Context) {})
	if old.Err() != context.Canceled || len(w.queue) != 3 {
		t.Fatal("replacement did not coalesce/cancel old request")
	}
	contexts := []context.Context{w.queue[0].ctx, w.queue[1].ctx, w.queue[2].ctx}
	w.Close()
	for _, ctx := range contexts {
		if ctx.Err() != context.Canceled {
			t.Fatal("close left a queued context alive")
		}
	}
	w.Submit("after-close", true, func(context.Context) { t.Fatal("closed Worker ran job") })
	if w.queue != nil {
		t.Fatal("closed Worker accepted work")
	}
}

func BenchmarkWorkerForegroundReplacement(b *testing.B) {
	w := &Worker{}
	w.wake = sync.NewCond(&w.mu)
	defer w.Close()
	for _, key := range []string{"thumb1", "thumb2", "thumb3", "thumb4", "thumb5", "thumb6", "thumb7", "thumb8"} {
		w.Submit(key, false, func(context.Context) {})
	}
	b.ReportAllocs()
	b.ResetTimer()
	for b.Loop() {
		w.Submit("visible", true, func(context.Context) {})
	}
}
