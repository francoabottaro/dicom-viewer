// Package help provides cancelable, event-driven help timing independent of Fyne.
package help

import (
	"sync"
	"time"
)

const DefaultDelay = 300 * time.Millisecond
const DefaultExit = 120 * time.Millisecond

// Controller dispatches immutable events. The receiver rechecks Current on its UI thread.
type Controller struct {
	mu          sync.Mutex
	timer       *time.Timer
	generation  uint64
	closed      bool
	Delay, Exit time.Duration
	emit        func(uint64, string)
}

func New(delay, exit time.Duration, emit func(uint64, string)) *Controller {
	return &Controller{Delay: delay, Exit: exit, emit: emit}
}
func (c *Controller) schedule(key string, delay time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return
	}
	c.generation++
	id := c.generation
	if c.timer != nil {
		c.timer.Stop()
	}
	c.timer = time.AfterFunc(max(0, delay), func() {
		c.mu.Lock()
		valid := !c.closed && id == c.generation
		f := c.emit
		c.mu.Unlock()
		if valid && f != nil {
			f(id, key)
		}
	})
}
func (c *Controller) Hover(key string)     { c.schedule(key, c.Delay) }
func (c *Controller) Leave()               { c.schedule("", c.Exit) }
func (c *Controller) Immediate(key string) { c.schedule(key, 0) }
func (c *Controller) Current(id uint64) bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.closed && id == c.generation
}
func (c *Controller) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	c.generation++
	if c.timer != nil {
		c.timer.Stop()
	}
}
