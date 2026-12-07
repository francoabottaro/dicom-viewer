package source

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"testing"
)

// REQ-044/046: leases pin bytes and files through eviction and shutdown.
func TestTempLeases(t *testing.T) {
	parent := t.TempDir()
	c := NewTempCache(parent, 8, nil)
	defer c.Close()
	opens := 0
	open := func() (io.ReadCloser, error) { opens++; return io.NopCloser(bytes.NewReader([]byte("12345678"))), nil }
	a, err := c.Acquire(t.Context(), "version1", 8, open)
	if err != nil {
		t.Fatal(err)
	}
	name := a.Name()
	b, err := c.Acquire(t.Context(), "version1", 8, open)
	if err != nil {
		t.Fatal(err)
	}
	if opens != 1 || c.Stats().Used != 8 || c.Stats().Active != 2 {
		t.Fatal("cache was not shared", opens, c.Stats())
	}
	if _, err := c.Acquire(t.Context(), "other", 8, open); !errors.Is(err, ErrBudget) {
		t.Fatal("evicted active bytes", err)
	}
	c.Forget("version1")
	a.Close()
	if _, err := os.Stat(name); err != nil {
		t.Fatal("active file removed", err)
	}
	var p [8]byte
	if _, err := b.ReadAt(p[:], 0); err != nil || string(p[:]) != "12345678" {
		t.Fatal(err)
	}
	c.Close()
	if _, err := os.Stat(name); err != nil {
		t.Fatal("shutdown deleted pinned file")
	}
	b.Close()
	b.Close()
	if _, err := os.Stat(name); !os.IsNotExist(err) || c.Stats().Used != 0 {
		t.Fatal("lease leaked", err, c.Stats())
	}
	entries, _ := os.ReadDir(parent)
	if len(entries) != 0 {
		t.Fatal("session directory leaked", entries)
	}
}

func TestTempEvictionCancellationAndFailure(t *testing.T) {
	c := NewTempCache(t.TempDir(), 8, nil)
	defer c.Close()
	open := func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader([]byte("12345678"))), nil }
	a, err := c.Acquire(t.Context(), "a", 8, open)
	if err != nil {
		t.Fatal(err)
	}
	old := a.Name()
	a.Close()
	b, err := c.Acquire(t.Context(), "b", 8, open)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(old); !os.IsNotExist(err) {
		t.Fatal("old bytes not evicted")
	}
	b.Close()
	c.Forget("b")
	ctx, cancel := context.WithCancel(t.Context())
	_, err = c.Acquire(ctx, "c", 8, func() (io.ReadCloser, error) { cancel(); return open() })
	if !errors.Is(err, context.Canceled) || c.Stats().Used != 0 {
		t.Fatal("canceled extraction leaked", err, c.Stats())
	}
	_, err = c.Acquire(t.Context(), "forged", 2, open)
	if !errors.Is(err, ErrBudget) || c.Stats().Used != 0 {
		t.Fatal("actual size unchecked", err)
	}
	files, _ := filepath.Glob(filepath.Join(c.root, "frame-*"))
	if len(files) != 0 {
		t.Fatal("partial file leaked", files)
	}
}

func TestEmptyLeaseSurvivesClose(t *testing.T) {
	c := NewTempCache(t.TempDir(), 8, nil)
	r, err := c.Acquire(t.Context(), "empty", 0, func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(nil)), nil })
	if err != nil {
		t.Fatal(err)
	}
	name := r.Name()
	c.Close()
	if _, err := os.Stat(name); err != nil {
		t.Fatal("zero-byte active lease deleted", err)
	}
	r.Close()
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatal("empty lease leaked", err)
	}
}

type cancelAfterRead struct {
	io.Reader
	cancel context.CancelFunc
}

func (r cancelAfterRead) Read(p []byte) (int, error) {
	n, err := r.Reader.Read(p)
	if n > 0 {
		r.cancel()
	}
	return n, err
}
func TestPartialTemporaryCancellation(t *testing.T) {
	pool := NewTempCache(t.TempDir(), 128<<10, nil)
	defer pool.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err := pool.Acquire(ctx, "partial", 128<<10, func() (io.ReadCloser, error) {
		return io.NopCloser(cancelAfterRead{bytes.NewReader(make([]byte, 128<<10)), cancel}), nil
	})
	if !errors.Is(err, context.Canceled) || pool.Stats().Used != 0 || pool.Stats().Files != 0 {
		t.Fatal("partial extraction survived", err, pool.Stats())
	}
	entries, err := os.ReadDir(pool.root)
	if err != nil || len(entries) != 0 {
		t.Fatal("partial medical bytes retained", entries, err)
	}
}

func TestConcurrentTempReads(t *testing.T) {
	c := NewTempCache(t.TempDir(), 8, nil)
	defer c.Close()
	entered, release := make(chan struct{}), make(chan struct{})
	open := func() (io.ReadCloser, error) {
		close(entered)
		<-release
		return io.NopCloser(bytes.NewReader([]byte("12345678"))), nil
	}
	var wg sync.WaitGroup
	wg.Go(func() {
		r, err := c.Acquire(t.Context(), "a", 8, open)
		if err != nil {
			t.Error(err)
			return
		}
		r.Close()
	})
	<-entered
	wg.Go(func() {
		r, err := c.Acquire(t.Context(), "a", 8, func() (io.ReadCloser, error) { t.Error("duplicate extraction"); return nil, ErrRead })
		if err != nil {
			t.Error(err)
			return
		}
		r.Close()
	})
	close(release)
	wg.Wait()
	if c.Stats().Files != 1 || c.Stats().Used != 8 {
		t.Fatal(c.Stats())
	}
}

func TestTemporaryFallback(t *testing.T) {
	parent := filepath.Join(t.TempDir(), "not-directory")
	if err := os.WriteFile(parent, []byte("original"), 0600); err != nil {
		t.Fatal(err)
	}
	called := 0
	c := NewTempCache(parent, 8, func() { called++ })
	defer c.Close()
	r, err := c.Acquire(t.Context(), "a", 1, func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader([]byte{1})), nil })
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	if !c.Stats().Fallback || called != 1 || filepath.Dir(c.root) != filepath.Clean(os.TempDir()) {
		t.Fatal("unsafe fallback", c.root, c.Stats())
	}
	if mode, err := os.Stat(c.root); err != nil || runtime.GOOS != "windows" && mode.Mode().Perm()&0077 != 0 {
		t.Fatal("nonprivate root", err)
	}
	data, _ := os.ReadFile(parent)
	if string(data) != "original" {
		t.Fatal("original overwritten")
	}
}
