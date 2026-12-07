// Package session owns resources shared by views, independently of Fyne.
package session

import (
	"sync"

	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/cache"
)

// Frame is an opaque lease on an original. Active views retain the original
// even if it exceeds the reusable cache budget.
type Frame struct {
	pixels *imaging.Image
	users  int
}

// Images serializes cache access and tracks active leases. Reset replaces only
// the reusable cache; it does not invalidate originals still used by views.
type Images struct {
	mu         sync.Mutex
	frames     map[string]*Frame
	cache      *cache.Cache
	generation uint64
}

type ImageStats struct {
	Used, Limit, Active int
	Generation          uint64
}

func NewImages(limit int) *Images {
	return &Images{frames: make(map[string]*Frame), cache: cache.New(limit)}
}
func (s *Images) Reset(limit int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.cache = cache.New(limit)
	s.generation++
}
func (s *Images) Acquire(key string) *Frame {
	s.mu.Lock()
	defer s.mu.Unlock()
	frame := s.frames[key]
	if frame == nil {
		frame = &Frame{pixels: s.cache.Get(key)}
		s.frames[key] = frame
	}
	frame.users++
	return frame
}
func (s *Images) Release(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	frame := s.frames[key]
	if frame == nil {
		return
	}
	frame.users--
	if frame.users == 0 {
		delete(s.frames, key)
	}
}
func (s *Images) Cached(key string) *imaging.Image {
	s.mu.Lock()
	defer s.mu.Unlock()
	if frame := s.frames[key]; frame != nil && frame.pixels != nil {
		return frame.pixels
	}
	return s.cache.Get(key)
}

// Store rejects a completion belonging to a released/replaced lease.
func (s *Images) Store(key string, frame *Frame, img *imaging.Image) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if frame == nil || s.frames[key] != frame {
		return
	}
	frame.pixels = img
	s.cache.Put(key, img)
}

// Prefetch publishes only into the cache generation used to budget the request.
func (s *Images) Prefetch(key string, img *imaging.Image, generation uint64) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.generation == generation {
		s.cache.Put(key, img)
	}
}
func (s *Images) Stats() ImageStats {
	s.mu.Lock()
	defer s.mu.Unlock()
	return ImageStats{Used: s.cache.Used, Limit: s.cache.Limit, Active: len(s.frames), Generation: s.generation}
}
