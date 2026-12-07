package source

import (
	"container/list"
	"context"
	"errors"
	"io"
	"os"
	"sync"

	"dicomviewer/internal/infra/platform"
)

var ErrBudget = errors.New("La caché temporal alcanzó su límite de bytes; cierre otro estudio o ajuste su presupuesto")
var ErrCleanup = errors.New("No se pudo completar la limpieza de la caché temporal privada")
var ErrClosed = errors.New("La fuente se cerró durante la lectura")

type tempEntry struct {
	key, path string
	size      int64
	refs      int
	ready     chan struct{}
	err       error
	retired   bool
	order     *list.Element
}
type TempStats struct {
	Used, Limit   int64
	Files, Active int
	Fallback      bool
}

// TempCache owns only its random private session directory. Entries are charged
// before extraction, coalesced while loading, and pinned until every lease closes.
type TempCache struct {
	mu               sync.Mutex
	parent, root     string
	limit, used      int64
	entries          map[string]*tempEntry
	order            list.List
	closed, fallback bool
	onFallback       func()
}

func NewTempCache(parent string, limit int64, fallback func()) *TempCache {
	return &TempCache{parent: parent, limit: max(limit, 0), entries: make(map[string]*tempEntry), onFallback: fallback}
}
func (c *TempCache) Stats() TempStats {
	c.mu.Lock()
	defer c.mu.Unlock()
	s := TempStats{Used: c.used, Limit: c.limit, Files: len(c.entries), Fallback: c.fallback}
	for _, e := range c.entries {
		s.Active += e.refs
	}
	return s
}

func (c *TempCache) directory() (string, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.closed {
		return "", ErrClosed
	}
	if c.root != "" {
		return c.root, nil
	}
	parent := c.parent
	if parent != "" {
		if err := os.MkdirAll(parent, 0700); err != nil || !platform.CanWriteDirectory(parent) {
			parent = ""
		}
	}
	dir, err := os.MkdirTemp(parent, ".dicom-session-")
	if err == nil {
		err = platform.PrivateDirectory(dir)
		if err != nil {
			os.Remove(dir)
		}
	}
	if err != nil && parent != "" {
		parent = ""
		dir, err = os.MkdirTemp("", ".dicom-session-")
		if err == nil {
			err = platform.PrivateDirectory(dir)
			if err != nil {
				os.Remove(dir)
			}
		}
	}
	if err != nil {
		return "", ErrRead
	}
	c.root = dir
	c.fallback = c.parent != "" && parent == ""
	// Callback only schedules a UI notice; it must never call back into this cache.
	if c.fallback && c.onFallback != nil {
		c.onFallback()
	}
	return dir, nil
}

func (c *TempCache) remove(e *tempEntry) error {
	if e.path != "" {
		if err := os.Remove(e.path); err != nil && !os.IsNotExist(err) {
			e.retired = true
			return ErrCleanup
		}
	}
	if c.entries[e.key] == e {
		delete(c.entries, e.key)
	}
	if e.order != nil {
		c.order.Remove(e.order)
		e.order = nil
	}
	c.used -= e.size
	e.retired = true
	return nil
}

func (c *TempCache) Acquire(ctx context.Context, key string, size int64, open func() (io.ReadCloser, error)) (*Lease, error) {
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, ErrClosed
		}
		if e := c.entries[key]; e != nil {
			ready := e.ready
			c.mu.Unlock()
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-ready:
			}
			c.mu.Lock()
			if c.entries[key] != e && e.err == nil && !c.closed {
				c.mu.Unlock()
				continue
			}
			if e.size != size {
				c.mu.Unlock()
				return nil, ErrChanged
			}
			if e.err != nil || e.retired || c.closed {
				err := e.err
				if err == nil {
					err = ErrClosed
				}
				c.mu.Unlock()
				if errors.Is(err, context.Canceled) && ctx.Err() == nil {
					continue
				}
				return nil, err
			}
			e.refs++
			c.order.MoveToFront(e.order)
			c.mu.Unlock()
			return c.lease(e)
		}
		if size < 0 || size > c.limit {
			c.mu.Unlock()
			return nil, ErrBudget
		}
		for c.used > c.limit-size {
			var victim *tempEntry
			for node := c.order.Back(); node != nil; node = node.Prev() {
				e := node.Value.(*tempEntry)
				if e.refs == 0 {
					victim = e
					break
				}
			}
			if victim == nil {
				c.mu.Unlock()
				return nil, ErrBudget
			}
			if err := c.remove(victim); err != nil {
				c.mu.Unlock()
				return nil, err
			}
		}
		e := &tempEntry{key: key, size: size, refs: 1, ready: make(chan struct{})}
		c.entries[key] = e
		c.used += size
		c.mu.Unlock()
		name, err := c.extract(ctx, size, open)
		c.mu.Lock()
		e.path, e.err = name, err
		if err == nil && (c.closed || e.retired) {
			e.err = ErrClosed
		}
		if e.err != nil {
			e.refs = 0
			e.err = errors.Join(e.err, c.remove(e))
		} else {
			e.order = c.order.PushFront(e)
		}
		close(e.ready)
		c.cleanup()
		c.mu.Unlock()
		if e.err != nil {
			return nil, e.err
		}
		return c.lease(e)
	}
}

func (c *TempCache) extract(ctx context.Context, size int64, open func() (io.ReadCloser, error)) (name string, err error) {
	dir, err := c.directory()
	if err != nil {
		return "", err
	}
	r, err := open()
	if err != nil {
		return "", err
	}
	f, err := os.CreateTemp(dir, "frame-")
	if err != nil {
		r.Close()
		return "", ErrRead
	}
	name = f.Name()
	defer func() {
		err = errors.Join(err, r.Close(), f.Close())
		if err != nil {
			if removal := os.Remove(name); removal == nil || os.IsNotExist(removal) {
				name = ""
			} else {
				err = errors.Join(err, ErrCleanup)
			}
		}
	}()
	buf := make([]byte, 64<<10)
	remaining := size
	for {
		if err = ctx.Err(); err != nil {
			return name, err
		}
		n, e := r.Read(buf[:min(int64(len(buf)), remaining+1)])
		if int64(n) > remaining {
			return name, ErrBudget
		}
		if n > 0 {
			written, we := f.Write(buf[:n])
			if we != nil {
				return name, we
			}
			if written != n {
				return name, io.ErrShortWrite
			}
			remaining -= int64(n)
		}
		if e == io.EOF {
			if remaining != 0 {
				return name, io.ErrUnexpectedEOF
			}
			return name, nil
		}
		if e != nil {
			return name, e
		}
		if n == 0 {
			return name, io.ErrNoProgress
		}
	}
}

type Lease struct {
	*os.File
	cache *TempCache
	entry *tempEntry
	once  sync.Once
	err   error
}

func (c *TempCache) lease(e *tempEntry) (*Lease, error) {
	f, err := os.Open(e.path)
	if err != nil {
		c.mu.Lock()
		e.retired = true
		c.mu.Unlock()
		c.release(e)
		return nil, ErrRead
	}
	return &Lease{File: f, cache: c, entry: e}, nil
}
func (l *Lease) Close() error {
	l.once.Do(func() { l.err = errors.Join(l.File.Close(), l.cache.release(l.entry)) })
	return l.err
}
func (c *TempCache) release(e *tempEntry) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	e.refs--
	var err error
	if e.refs == 0 && (e.retired || c.closed) {
		err = c.remove(e)
	}
	return errors.Join(err, c.trim(), c.cleanup())
}
func (c *TempCache) trim() error {
	for node := c.order.Back(); node != nil && c.used > c.limit; {
		previous := node.Prev()
		e := node.Value.(*tempEntry)
		if e.refs == 0 {
			if err := c.remove(e); err != nil {
				return err
			}
		}
		node = previous
	}
	return nil
}
func (c *TempCache) SetLimit(limit int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.limit = max(limit, 0)
	return c.trim()
}
func (c *TempCache) cleanup() error {
	if c.closed && len(c.entries) == 0 && c.root != "" {
		if err := os.RemoveAll(c.root); err != nil {
			return ErrCleanup
		}
		c.root = ""
	}
	return nil
}
func (c *TempCache) Forget(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[key]; e != nil {
		e.retired = true
		if e.refs == 0 {
			return c.remove(e)
		}
	}
	return nil
}
func (c *TempCache) Close() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	var err error
	for _, e := range c.entries {
		e.retired = true
		if e.refs == 0 {
			err = errors.Join(err, c.remove(e))
		}
	}
	return errors.Join(err, c.cleanup())
}
