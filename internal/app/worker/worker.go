package worker

import (
	"context"
	"sync"
)

// The queue holds at most one pending job per key. A new view invalidates stale work.
type job struct {
	key    string
	ctx    context.Context
	cancel context.CancelFunc
	run    func(context.Context)
}
type Worker struct {
	done    chan struct{}
	mu      sync.Mutex
	wake    *sync.Cond
	queue   []job
	active  job
	closed  bool
	cleanup []func()
}

func New(cleanup ...func()) *Worker {
	w := &Worker{done: make(chan struct{}), cleanup: cleanup}
	w.wake = sync.NewCond(&w.mu)
	go w.loop()
	return w
}
func (w *Worker) Submit(key string, front bool, run func(context.Context)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.closed {
		return
	}
	w.remove(key)
	ctx, cancel := context.WithCancel(context.Background())
	j := job{key, ctx, cancel, run}
	if front {
		w.queue = append(w.queue, job{})
		copy(w.queue[1:], w.queue[:len(w.queue)-1])
		w.queue[0] = j
	} else {
		w.queue = append(w.queue, j)
	}
	w.wake.Signal()
}
func (w *Worker) remove(key string) {
	if w.active.key == key && w.active.cancel != nil {
		w.active.cancel()
	}
	for i, j := range w.queue {
		if j.key == key {
			j.cancel()
			copy(w.queue[i:], w.queue[i+1:])
			// The backing array remains reachable after reslicing. Clear the
			// vacated slot so closures cannot retain images until another job.
			w.queue[len(w.queue)-1] = job{}
			w.queue = w.queue[:len(w.queue)-1]
			return
		}
	}
}
func (w *Worker) Cancel(key string) { w.mu.Lock(); defer w.mu.Unlock(); w.remove(key) }
func (w *Worker) loop() {
	defer close(w.done)
	defer func() {
		for _, cleanup := range w.cleanup {
			cleanup()
		}
	}()
	for {
		w.mu.Lock()
		for len(w.queue) == 0 && !w.closed {
			w.wake.Wait()
		}
		if w.closed {
			w.mu.Unlock()
			return
		}
		j := w.queue[0]
		w.queue[0] = job{}
		w.queue = w.queue[1:]
		w.active = j
		w.mu.Unlock()
		j.run(j.ctx)
		j.cancel()
		w.mu.Lock()
		w.active = job{}
		w.mu.Unlock()
	}
}
func (w *Worker) Close() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.closed = true
	if w.active.cancel != nil {
		w.active.cancel()
	}
	for _, j := range w.queue {
		j.cancel()
	}
	w.queue = nil
	w.wake.Signal()
}

// Wait blocks until queued work and cleanup have stopped.
func (w *Worker) Wait() { <-w.done }
