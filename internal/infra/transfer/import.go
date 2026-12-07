package transfer

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/platform"
)

type Summary struct {
	Studies, Series, Files int
	Bytes                  int64
}

func Summarize(items []filesystem.Item) Summary {
	studies, series := map[string]bool{}, map[string]bool{}
	var s Summary
	for _, i := range items {
		key := i.PatientKey() + "\x00" + i.Study
		studies[key] = true
		series[key+"\x00"+i.Series] = true
		s.Bytes += i.Size
	}
	s.Studies = len(studies)
	s.Series = len(series)
	s.Files = len(items)
	return s
}
func Discover(ctx context.Context, paths []string, l archive.Limits) ([]filesystem.Item, filesystem.Progress, error) {
	var items []filesystem.Item
	var last filesystem.Progress
	e := filesystem.Scan(ctx, paths, true, l, func(p filesystem.Progress) { items = append(items, p.Items...); last = p })
	return items, last, e
}
func digest(ctx context.Context, i filesystem.Item) ([32]byte, error) {
	var result [32]byte
	r, e := i.Open(ctx)
	if e != nil {
		return result, e
	}
	defer r.Close()
	h := sha256.New()
	n, e := io.Copy(h, checkedReader{ctx, r})
	if e != nil || n != i.Size {
		return result, errors.New("No se pudo contrastar el original")
	}
	copy(result[:], h.Sum(nil))
	return result, nil
}

type Imported struct{ Added, Duplicates int }

func Import(ctx context.Context, lib string, items []filesystem.Item, keepZIP bool, l archive.Limits, progress Progress) (Imported, error) {
	var result Imported
	if !filepath.IsAbs(lib) || len(items) == 0 {
		return result, errors.New("Seleccione una biblioteca y al menos un estudio")
	}
	if e := ctx.Err(); e != nil {
		return result, e
	}
	if e := os.MkdirAll(lib, 0700); e != nil {
		return result, e
	}
	lock := filepath.Join(lib, ".dicom-import.lock")
	if e := os.Mkdir(lock, 0700); e != nil {
		return result, errors.New("Biblioteca ocupada o sin permiso de escritura")
	}
	defer os.Remove(lock)
	existing, _, e := Discover(ctx, []string{lib}, l)
	if e != nil {
		return result, e
	}
	index := map[string][]filesystem.Item{}
	for _, i := range existing {
		index[i.UID] = append(index[i.UID], i)
	}
	var fresh []filesystem.Item
	for _, i := range items {
		if e := ctx.Err(); e != nil {
			return result, e
		}
		matches := index[i.UID]
		if len(matches) > 0 {
			sum, e := digest(ctx, i)
			if e != nil {
				return result, e
			}
			for _, prev := range matches {
				if prev.Series != i.Series || prev.Study != i.Study || prev.Size != i.Size {
					return result, ErrConflict
				}
				other, e := digest(ctx, prev)
				if e != nil {
					return result, e
				}
				if sum != other {
					return result, ErrConflict
				}
			}
			result.Duplicates++
			continue
		}
		fresh = append(fresh, i)
		index[i.UID] = []filesystem.Item{i}
	}
	if len(fresh) == 0 {
		return result, nil
	}
	if progress == nil {
		progress = func(int, int) {}
	}
	var id [12]byte
	if _, e := rand.Read(id[:]); e != nil {
		return result, e
	}
	name := "set_" + hex.EncodeToString(id[:])
	tmp, e := os.MkdirTemp(lib, ".dicom-stage-")
	if e != nil {
		return result, e
	}
	defer os.RemoveAll(tmp)
	if free, e := platform.Free(lib); e == nil && uint64(Summarize(fresh).Bytes) > free {
		return result, ErrSpace
	}
	groups := map[string][]filesystem.Item{}
	for _, i := range fresh {
		if keepZIP && i.Member != "" {
			p := filepath.Join(i.Root, i.Name)
			groups[p] = append(groups[p], i)
			continue
		}
		ps, e := entries(ctx, []filesystem.Item{i}, Options{Format: Folder})
		if e != nil {
			return result, e
		}
		e = writeFile(ctx, filepath.Join(tmp, fmt.Sprintf("IM%08d", result.Added+1)), ps[0])
		if e != nil {
			return result, e
		}
		result.Added++
		progress(result.Added, len(fresh))
	}
	for _, members := range groups {
		want := map[string]filesystem.Item{}
		for _, i := range members {
			want[i.Member] = i
		}
		source := members[0]
		f, st, e := source.OpenSource()
		if errors.Is(e, filesystem.ErrChanged) {
			return result, ErrConflict
		}
		if e != nil {
			return result, e
		}
		f.Close()
		path := filepath.Join(tmp, fmt.Sprintf("ARCH%08d.zip", result.Added+1))
		e = writeFile(ctx, path, payload{size: st.Size(), mode: 0600, open: func() (io.ReadCloser, error) {
			r, _, err := source.OpenSource()
			return r, err
		}})
		if e != nil {
			return result, e
		}
		list, _, e := Discover(ctx, []string{path}, l)
		if e != nil {
			return result, e
		}
		if len(list) != len(want) {
			return result, errors.New("La selección ZIP es parcial. Autorice copiar sólo las instancias elegidas sin el contenedor ZIP")
		}
		for _, i := range list {
			m, ok := want[i.Member]
			if !ok || !i.SameMember(m) {
				return result, ErrConflict
			}
		}
		if e := validateZIP(ctx, path, l); e != nil {
			return result, e
		}
		result.Added += len(list)
		progress(result.Added, len(fresh))
	}
	if e := ctx.Err(); e != nil {
		return result, e
	}
	e = platform.Publish(tmp, filepath.Join(lib, name))
	if e != nil {
		return Imported{}, e
	}
	return result, nil
}
func validateZIP(ctx context.Context, path string, l archive.Limits) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	s, e := f.Stat()
	if e != nil {
		return e
	}
	z, e := archive.Open(f, s.Size(), l)
	if e != nil {
		return e
	}
	for _, entry := range z.Files {
		r, e := z.Stream(ctx, entry)
		if e != nil {
			return e
		}
		_, e = io.Copy(io.Discard, r)
		r.Close()
		if e != nil {
			return e
		}
	}
	return nil
}
