package measurement

import (
	"errors"
	"math"
	"sync"

	"dicomviewer/internal/domain/viewport"
)

var ErrStoreLimit = errors.New("Se alcanzó el límite de memoria de mediciones; no se guardó el cambio")
var ErrInvalidMark = errors.New("Medición incompleta o inválida")

type savedMarks struct {
	version string
	marks   []Mark
	bytes   int
}

// Store is session-only. It never evicts a confirmed mark to make room for a
// new one: callers must surface a limit error and preserve the previous snapshot.
type Store struct {
	mu          sync.RWMutex
	entries     map[string]savedMarks
	limit, used int
	sequence    uint64
}

func NewStore(limit int) *Store {
	return &Store{entries: make(map[string]savedMarks), limit: max(0, limit)}
}
func cloneMarks(marks []Mark) []Mark {
	out := make([]Mark, len(marks))
	for n, m := range marks {
		m.Points = append([]viewport.Point(nil), m.Points...)
		out[n] = m
	}
	return out
}

func validMark(m Mark) bool {
	if !m.Confirmed || len(m.Text) > 4096 {
		return false
	}
	points := 2
	switch m.Kind {
	case "Texto":
		points = 1
	case "Ángulo":
		points = 3
	case "Distancia", "Flecha":
	case Rectangle:
		if len(m.Points) != 2 || m.Points[0].X == m.Points[1].X || m.Points[0].Y == m.Points[1].Y {
			return false
		}
	default:
		return false
	}
	if len(m.Points) != points {
		return false
	}
	for _, p := range m.Points {
		if math.IsNaN(p.X) || math.IsNaN(p.Y) || math.IsInf(p.X, 0) || math.IsInf(p.Y, 0) {
			return false
		}
	}
	return true
}
func (s *Store) Save(key, version string, marks []Mark) ([]Mark, error) {
	if key == "" || version == "" {
		return nil, ErrInvalidMark
	}
	size := 128 + len(key) + len(version)
	ids := map[uint64]bool{}
	for _, m := range marks {
		if !validMark(m) || m.ID != 0 && ids[m.ID] {
			return nil, ErrInvalidMark
		}
		ids[m.ID] = true
		size += 128 + len(m.Kind) + len(m.Text) + 16*len(m.Points)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	previous := s.entries[key]
	if len(marks) == 0 {
		delete(s.entries, key)
		s.used -= previous.bytes
		return nil, nil
	}
	if size > s.limit || s.used-previous.bytes > s.limit-size {
		return nil, ErrStoreLimit
	}
	saved := cloneMarks(marks)
	for _, mark := range saved {
		s.sequence = max(s.sequence, mark.ID)
	}
	for n := range saved {
		if saved[n].ID == 0 {
			s.sequence++
			saved[n].ID = s.sequence
		} else {
			s.sequence = max(s.sequence, saved[n].ID)
		}
	}
	s.entries[key] = savedMarks{version: version, marks: saved, bytes: size}
	s.used += size - previous.bytes
	return cloneMarks(saved), nil
}
func (s *Store) Load(key, version string) []Mark {
	s.mu.RLock()
	defer s.mu.RUnlock()
	entry, ok := s.entries[key]
	if !ok || entry.version != version {
		return nil
	}
	return cloneMarks(entry.marks)
}
func (s *Store) Forget(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if entry, ok := s.entries[key]; ok {
		s.used -= entry.bytes
		delete(s.entries, key)
	}
}
func (s *Store) Clear() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries = make(map[string]savedMarks)
	s.used = 0
}
func (s *Store) Usage() (int, int) { s.mu.RLock(); defer s.mu.RUnlock(); return s.used, s.limit }
