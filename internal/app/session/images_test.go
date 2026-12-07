package session

import (
	"sync"
	"testing"

	"dicomviewer/internal/domain/imaging"
)

// REQ-017/044/064: originals shared by active views outlive cache eviction;
// obsolete decodes and preloads never publish into a new lease/generation.
func TestSharedOriginalLifetime(t *testing.T) {
	img := &imaging.Image{Format: imaging.Format{Width: 2, Height: 2, Allocated: 8}, Data: []byte{1, 2, 3, 4}}
	s := NewImages(1)
	first := s.Acquire("image")
	if second := s.Acquire("image"); second != first {
		t.Fatal("views did not share original lease")
	}
	s.Store("image", first, img)
	s.Release("image")
	s.Reset(1)
	if s.Cached("image") != img || s.Stats().Active != 1 || s.Stats().Used != 0 {
		t.Fatal("cache reset invalidated an active original")
	}
	s.Release("image")
	if s.Cached("image") != nil || s.Stats().Active != 0 {
		t.Fatal("last view retained oversized original")
	}
	next := s.Acquire("image")
	s.Store("image", first, img)
	if s.Cached("image") != nil {
		t.Fatal("obsolete lease published into reopened view")
	}
	s.Store("image", next, img)
	if s.Cached("image") != img {
		t.Fatal("current lease was rejected")
	}
	s.Release("image")
	s.Reset(img.MemoryBytes())
	generation := s.Stats().Generation
	s.Reset(img.MemoryBytes())
	s.Prefetch("stale", img, generation)
	if s.Cached("stale") != nil {
		t.Fatal("obsolete prefetch survived reset")
	}
	s.Prefetch("current", img, s.Stats().Generation)
	if s.Cached("current") != img {
		t.Fatal("current prefetch was rejected")
	}
	lease := s.Acquire("current")
	if s.Cached("current") != img {
		t.Fatal("lease lost cached original")
	}
	s.Store("current", lease, img)
	s.Release("current")
	if s.Cached("current") != img || s.Stats().Used > s.Stats().Limit {
		t.Fatal("closing view cleared bounded cache")
	}
}

// REQ-017/044: decoding, leases and cache reset use one synchronization owner.
func TestConcurrentImages(t *testing.T) {
	s := NewImages(4096)
	img := &imaging.Image{Data: []byte{1, 2, 3, 4}}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			for range 100 {
				f := s.Acquire("same")
				s.Store("same", f, img)
				s.Cached("same")
				stats := s.Stats()
				s.Prefetch("other", img, stats.Generation)
				s.Reset(4096)
				s.Release("same")
			}
		})
	}
	wg.Wait()
	if s.Stats().Active != 0 {
		t.Fatal("leases leaked")
	}
}
