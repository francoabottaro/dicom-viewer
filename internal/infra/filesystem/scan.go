// Package filesystem enumerates only user-selected roots. Pixel data is loaded separately.
package filesystem

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/dicomfile"
	"dicomviewer/internal/infra/platform"
	"dicomviewer/internal/infra/source"
	"dicomviewer/internal/shared/stream"
)

type Item struct {
	Root, Name, Member string
	modified           int64
	checksum           uint32
	containerSize      int64
	snapshot           string
	Limits             archive.Limits
	Local              bool
	dicom.Info
}

func (i Item) Key() string {
	if i.Member != "" {
		return filepath.Join(i.Root, i.Name) + "\x00" + i.Member
	}
	return filepath.Join(i.Root, i.Name)
}

// ImageKey identifies this discovery of an immutable source, independently of
// whether the user reached it through the library or the external file picker.
func (i Item) ImageKey() string { return i.snapshot }

var ErrChanged = source.ErrChanged

func (i Item) RecordKey() string {
	if i.Local {
		return "L" + i.Key()
	}
	return "E" + i.Key()
}
func (i Item) PatientKey() string {
	if i.PatientID == "" || i.Issuer == "" {
		return "study\x00" + i.Study + "\x00" + i.PatientID
	}
	return "issuer\x00" + i.Issuer + "\x00" + i.PatientID
}
func Sort(items []Item) {
	if len(items) < 2 {
		return
	}
	positions := physicalOrder(items)
	sort.SliceStable(items, func(a, b int) bool {
		x, y := items[a], items[b]
		for _, v := range [][2]string{{x.PatientKey(), y.PatientKey()}, {x.Date, y.Date}, {x.Study, y.Study}} {
			if v[0] != v[1] {
				return v[0] < v[1]
			}
		}
		if x.SeriesNumber != y.SeriesNumber {
			return x.SeriesNumber < y.SeriesNumber
		}
		if x.Series != y.Series {
			return x.Series < y.Series
		}
		if orderGroup(x) != orderGroup(y) {
			return orderGroup(x) < orderGroup(y)
		}
		if px, ok := positions[x.Key()]; ok {
			if py := positions[y.Key()]; px != py {
				return px < py
			}
		}
		if x.Instance != y.Instance {
			return x.Instance < y.Instance
		}
		return x.Key() < y.Key()
	})
}
func (i Item) Decode(ctx context.Context) (*imaging.Image, error) { return i.decode(ctx, nil) }
func (i Item) decode(ctx context.Context, pool *source.TempCache) (*imaging.Image, error) {
	if i.Opaque {
		return nil, dicom.Unsupported
	}
	r, err := i.Source().RandomAccess(ctx, pool)
	if err != nil {
		return nil, err
	}
	info, img, err := dicom.DecodeReader(ctx, r, r.Size)
	err = errors.Join(err, r.Close())
	if err != nil {
		return nil, err
	}
	if info.UID != i.UID || info.Study != i.Study || info.Series != i.Series {
		return nil, dicom.Invalid
	}
	return img, nil
}

// Source is the shared immutable access descriptor used by rendering and transfers.
func (i Item) Source() source.Descriptor {
	return source.Descriptor{Root: i.Root, Name: i.Name, Member: i.Member, Size: i.Size, Modified: i.modified, ContainerSize: i.containerSize, CRC: i.checksum, Version: i.snapshot, Limits: i.Limits}
}

type Progress struct {
	Visited, Skipped int
	Items            []Item
	LastError        error
}

type scanner struct {
	ctx       context.Context
	limits    archive.Limits
	recursive bool
	seen      map[string]bool
	visited   map[string]bool
	progress  Progress
	report    func(Progress)
	manager   *Manager
	emitted   bool
}

func Scan(ctx context.Context, paths []string, recursive bool, limits archive.Limits, report func(Progress)) error {
	return scanWith(ctx, paths, recursive, limits, report, nil)
}
func scanWith(ctx context.Context, paths []string, recursive bool, limits archive.Limits, report func(Progress), manager *Manager) error {
	s := scanner{ctx: ctx, limits: limits, recursive: recursive, seen: map[string]bool{}, visited: map[string]bool{}, report: report, manager: manager}
	defer s.flush()
	for _, p := range paths {
		if e := ctx.Err(); e != nil {
			return e
		}
		s.selected(p)
	}
	return ctx.Err()
}
func (s *scanner) flush() {
	s.emitted = s.emitted || len(s.progress.Items) > 0
	s.report(s.progress)
	s.progress.Items = nil
}
func (s *scanner) skip(e error) { s.progress.Skipped++; s.progress.LastError = e }
func (s *scanner) emit(i Item) {
	key := i.Key()
	if s.seen[key] {
		return
	}
	s.seen[key] = true
	i.snapshot = fmt.Sprintf("%s\x00%s\x00%s\x00%s\x00%d:%d:%d", key, i.Study, i.Series, i.UID, i.Size, i.modified, i.checksum) + fmt.Sprintf(":%d", i.containerSize)
	// The catalog needs geometry only. Potentially large LUTs belong to the decoded image.
	i.Format.Modality = nil
	i.Format.VOI = nil
	i.Format.Presentation = nil
	i.Format.VOIs = nil
	s.progress.Items = append(s.progress.Items, i)
}
func (s *scanner) tick() {
	if s.progress.Visited == 1 || !s.emitted && len(s.progress.Items) > 0 || len(s.progress.Items) >= 32 || s.progress.Visited%64 == 0 {
		s.flush()
	}
}
func (s *scanner) selected(selected string) {
	if selected == "" {
		s.skip(dicom.Invalid)
		return
	}
	abs, e := filepath.Abs(selected)
	if e != nil {
		s.skip(dicom.Invalid)
		return
	}
	st, e := os.Lstat(abs)
	if e != nil || !st.IsDir() && !st.Mode().IsRegular() {
		s.skip(dicom.Invalid)
		return
	}
	base, name := abs, "."
	if platform.HiddenEntry(fs.FileInfoToDirEntry(st)) {
		return
	}
	if !st.IsDir() {
		base, name = filepath.Dir(abs), filepath.Base(abs)
	}
	root, e := os.OpenRoot(base)
	if e != nil {
		s.skip(dicom.Invalid)
		return
	}
	defer root.Close()
	if !st.IsDir() {
		before, skipped := len(s.seen), s.progress.Skipped
		s.file(root, name, true)
		// Opening an index authorizes its parent file-set. Recover from a broken
		// or incomplete index through the same confined scanner and recursion flag.
		if !strings.EqualFold(name, "DICOMDIR") || len(s.seen) > before && s.progress.Skipped == skipped {
			return
		}
	}
	_ = fs.WalkDir(root.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if e := s.ctx.Err(); e != nil {
			return e
		}
		if err != nil {
			s.skip(dicom.Invalid)
			return nil
		}
		name := filepath.FromSlash(p)
		if d.IsDir() {
			if p != "." && (!s.recursive || platform.HiddenEntry(d)) {
				return fs.SkipDir
			}
			index := filepath.Join(name, "DICOMDIR")
			if st, e := root.Lstat(index); e == nil && st.Mode().IsRegular() {
				s.file(root, index, true)
			}
			return nil
		}
		if d.Type().IsRegular() && d.Name() != "DICOMDIR" && !strings.HasPrefix(d.Name(), ".") {
			s.file(root, name, true)
		}
		return nil
	})
}
func safeRef(ref string) (string, bool) {
	if strings.Contains(ref, "/") {
		return "", false
	}
	name := strings.ReplaceAll(ref, "\\", "/")
	return name, archive.ValidName(name)
}
func (s *scanner) file(root *os.Root, name string, follow bool) {
	key := filepath.Join(root.Name(), name)
	if s.ctx.Err() != nil || s.visited[key] {
		return
	}
	s.visited[key] = true
	st, e := root.Lstat(name)
	if e != nil || !st.Mode().IsRegular() {
		s.skip(dicom.Invalid)
		return
	}
	if platform.HiddenEntry(fs.FileInfoToDirEntry(st)) {
		return
	}
	s.progress.Visited++
	defer s.tick()
	f, e := root.Open(name)
	if e != nil {
		s.skip(dicom.Invalid)
		return
	}
	defer f.Close()
	var sig [4]byte
	_, _ = f.ReadAt(sig[:], 0)
	if follow && (string(sig[:]) == "PK\x03\x04" || string(sig[:]) == "PK\x05\x06") {
		z, e := archive.OpenContext(s.ctx, f, st.Size(), s.limits)
		if e != nil {
			s.skip(e)
			return
		}
		s.zip(root.Name(), name, st.ModTime().UnixNano(), st.Size(), z)
		return
	}
	key = fmt.Sprintf("%s\x00%s\x00%d:%d", root.Name(), name, st.Size(), st.ModTime().UnixNano())
	var info dicom.Info
	var cached bool
	if s.manager != nil {
		info, cached = s.manager.Metadata.Get(key)
	}
	if !cached {
		info, e = dicomfile.Inspect(s.ctx, f)
		if e == nil && s.manager != nil {
			s.manager.Metadata.Put(key, info)
		}
	}
	if e != nil {
		s.skip(e)
		return
	}
	if info.References == nil {
		s.emit(Item{Root: root.Name(), Name: name, modified: st.ModTime().UnixNano(), containerSize: st.Size(), Limits: s.limits, Info: info})
		return
	}
	if !follow {
		s.skip(dicom.Invalid)
		return
	}
	for _, ref := range info.References {
		if s.ctx.Err() != nil {
			return
		}
		rel, ok := safeRef(ref)
		if !ok {
			s.skip(dicom.Invalid)
			continue
		}
		// An index can refer directly to a descendant that WalkDir would skip.
		parent := filepath.Dir(name)
		visible := true
		for _, part := range strings.Split(path.Dir(rel), "/") {
			if part == "." {
				continue
			}
			parent = filepath.Join(parent, part)
			dir, err := root.Lstat(parent)
			if err != nil || !dir.IsDir() {
				s.skip(dicom.Invalid)
				visible = false
				break
			}
			if platform.HiddenEntry(fs.FileInfoToDirEntry(dir)) {
				visible = false
				break
			}
		}
		if visible {
			s.file(root, filepath.Join(filepath.Dir(name), filepath.FromSlash(rel)), false)
		}
	}
}
func (s *scanner) zip(base, name string, modified, containerSize int64, z *archive.Archive) {
	visited := map[string]bool{}
	read := func(f *zip.File) []string {
		if visited[f.Name] || s.ctx.Err() != nil || z.Hidden(f.Name) {
			return nil
		}
		visited[f.Name] = true
		s.progress.Visited++
		defer s.tick()
		key := fmt.Sprintf("%s\x00%s\x00%d:%d\x00%s:%d:%d", base, name, containerSize, modified, f.Name, f.UncompressedSize64, f.CRC32)
		if s.manager != nil {
			if info, ok := s.manager.Metadata.Get(key); ok {
				if info.References == nil {
					s.emit(Item{Root: base, Name: name, Member: f.Name, modified: modified, containerSize: containerSize, checksum: f.CRC32, Limits: s.limits, Info: info})
				}
				return info.References
			}
		}
		rc, e := z.Stream(s.ctx, f)
		if e != nil {
			s.skip(e)
			return nil
		}
		defer rc.Close()
		info, e := dicom.Read(s.ctx, &stream.Prefix{Stream: rc, Max: 4 << 20}, int64(f.UncompressedSize64))
		if e != nil {
			s.skip(e)
			return nil
		}
		if s.manager != nil {
			s.manager.Metadata.Put(key, info)
		}
		if info.References == nil {
			s.emit(Item{Root: base, Name: name, Member: f.Name, modified: modified, containerSize: containerSize, checksum: f.CRC32, Limits: s.limits, Info: info})
		}
		return info.References
	}
	visit := func(f *zip.File) {
		for _, ref := range read(f) {
			rel, ok := safeRef(ref)
			if !ok {
				s.skip(dicom.Invalid)
				continue
			}
			target := z.Find(path.Join(path.Dir(f.Name), rel))
			if target == nil {
				s.skip(dicom.Invalid)
				continue
			}
			read(target)
		}
	}
	var indexes []*zip.File
	for _, f := range z.Files {
		if path.Base(f.Name) == "DICOMDIR" {
			indexes = append(indexes, f)
		}
	}
	sort.SliceStable(indexes, func(i, j int) bool {
		a, b := indexes[i].Name, indexes[j].Name
		da, db := strings.Count(a, "/"), strings.Count(b, "/")
		if da != db {
			return da < db
		}
		return a < b
	})
	for _, f := range indexes {
		if path.Base(f.Name) == "DICOMDIR" {
			visit(f)
		}
	}
	for _, f := range z.Files {
		if s.ctx.Err() != nil {
			return
		}
		visit(f)
	}
}

// OpenSource opens the physical original (including its ZIP container, if any)
// through the authorized root and verifies the recorded modification time.
func (i Item) OpenSource() (*os.File, os.FileInfo, error) { return i.Source().OpenPhysical() }

// SameMember checks the identity recorded in the ZIP central directory,
// independently of the location of the container.
func (i Item) SameMember(other Item) bool {
	return i.Member != "" && i.Member == other.Member && i.Size == other.Size &&
		i.checksum == other.checksum && i.UID == other.UID && i.Study == other.Study && i.Series == other.Series
}

// Open returns the original byte stream, confined to the selected root.
func (i Item) Open(ctx context.Context) (io.ReadCloser, error) { return i.Source().Open(ctx) }
