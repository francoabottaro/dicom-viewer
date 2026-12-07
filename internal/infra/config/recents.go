package config

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

const MaxRecents = 50

type Recent struct {
	Path      string
	Alias     string
	Kind      string
	OpenedAt  time.Time
	Favorite  bool
	Recursive bool
}

func (s *Store) RecentPath(r Recent) string {
	if filepath.IsAbs(r.Path) {
		return r.Path
	}
	return filepath.Join(s.base, filepath.FromSlash(r.Path))
}

func (s *Store) Remember(path, kind string, recursive bool) {
	absolute, err := filepath.Abs(path)
	if err != nil {
		return
	}
	if s.base != "" {
		absolute = resolveRecentPath(absolute)
	}
	ref := absolute
	if s.base != "" {
		if relative, err := filepath.Rel(s.base, absolute); err == nil {
			ref = filepath.ToSlash(relative)
		}
	}
	r := Recent{Path: ref, Kind: kind, OpenedAt: time.Now(), Recursive: recursive}
	for i, previous := range s.Recents {
		if s.RecentPath(previous) == absolute {
			r.Alias, r.Favorite = previous.Alias, previous.Favorite
			s.Recents = slices.Delete(s.Recents, i, i+1)
			break
		}
	}
	if len(s.Recents) == MaxRecents {
		index := -1
		// Remove the oldest unpinned access.
		for i := len(s.Recents) - 1; i >= 0; i-- {
			if !s.Recents[i].Favorite {
				index = i
				break
			}
		}
		if index < 0 {
			return
		}
		s.Recents = slices.Delete(s.Recents, index, index+1)
	}
	s.Recents = append([]Recent{r}, s.Recents...)
	slices.SortStableFunc(s.Recents, func(a, b Recent) int { return b.OpenedAt.Compare(a.OpenedAt) })
}

// The portable base is already physical. Resolve existing aliases before
// making a recent relative, including paths with a missing final component.
func resolveRecentPath(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	parent := filepath.Dir(path)
	if parent == path {
		return path
	}
	return filepath.Join(resolveRecentPath(parent), filepath.Base(path))
}

func (s *Store) loadRecents() error {
	f, err := os.Open(filepath.Join(s.dir, "recents.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return ErrInvalid
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 262145))
	var records []Recent
	if err != nil || len(data) > 262144 || json.Unmarshal(data, &records) != nil || len(records) > MaxRecents {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for _, r := range records {
		if r.Path == "" || len(r.Path) > 4096 || len(r.Alias) > 256 || strings.ContainsRune(r.Path, 0) ||
			strings.ContainsAny(r.Alias, "\r\n\x00") || r.OpenedAt.IsZero() || seen[r.Path] ||
			(r.Kind != "folder" && r.Kind != "zip" && r.Kind != "dicom") {
			return ErrInvalid
		}
		seen[r.Path] = true
	}
	slices.SortStableFunc(records, func(a, b Recent) int { return b.OpenedAt.Compare(a.OpenedAt) })
	s.Recents = records
	return nil
}

// SaveRecents receives an immutable snapshot for the background I/O queue.
func (s *Store) SaveRecents(records []Recent) error {
	if records == nil {
		records = []Recent{}
	}
	data, err := json.Marshal(records)
	if err != nil {
		return ErrInvalid
	}
	return s.saveFile("recents.json", data)
}
