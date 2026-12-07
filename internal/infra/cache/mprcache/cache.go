package mprcache

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"sort"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/domain/imaging"
	"dicomviewer/internal/domain/mpr"
)

const cacheVersion = 2

type cacheFile struct {
	Name, Hash string
	Size       int64
}
type manifest struct {
	Version   int
	Key, Hash string
	Volume    *mpr.Volume
	Files     []cacheFile
}

func DefaultCacheDir() (string, error) {
	p, e := os.UserCacheDir()
	if e != nil {
		return "", fmt.Errorf("MPR: no se pudo localizar la caché de usuario: %w", e)
	}
	return filepath.Join(p, "dicom-viewer", "mpr-v1"), nil
}
func Key(sources []mpr.Source) (string, error) {
	type identity struct {
		Version string
		Info    dicom.Info
	}
	ids := make([]identity, len(sources))
	for i, s := range sources {
		if s.Version == "" {
			return "", errors.New("MPR: fuente sin versión verificable")
		}
		ids[i] = identity{s.Version, s.Info}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i].Version < ids[j].Version })
	b, e := json.Marshal(struct {
		Version int
		Sources []identity
	}{cacheVersion, ids})
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
func hashFile(ctx context.Context, path string) (string, int64, error) {
	st, e := os.Lstat(path)
	if e != nil {
		return "", 0, e
	}
	if !st.Mode().IsRegular() {
		return "", 0, errors.New("MPR: caché no regular")
	}
	if st.Size() > mpr.DefaultMaxBytes+(8<<20) {
		return "", 0, errors.New("MPR: archivo de caché fuera de presupuesto")
	}
	f, e := os.Open(path)
	if e != nil {
		return "", 0, e
	}
	defer f.Close()
	h := sha256.New()
	buf := make([]byte, 64<<10)
	var count int64
	for {
		if e := ctx.Err(); e != nil {
			return "", 0, e
		}
		n, e := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			count += int64(n)
		}
		if e == io.EOF {
			break
		}
		if e != nil {
			return "", 0, e
		}
	}
	return hex.EncodeToString(h.Sum(nil)), count, nil
}
func writeBytes(ctx context.Context, path string, b []byte) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	for len(b) > 0 {
		if e := ctx.Err(); e != nil {
			return e
		}
		n := min(len(b), 64<<10)
		written, e := f.Write(b[:n])
		if e != nil {
			return e
		}
		if written != n {
			return io.ErrShortWrite
		}
		b = b[n:]
	}
	if e := f.Sync(); e != nil {
		return e
	}
	return f.Close()
}
func loadCache(ctx context.Context, path, key string, sources []mpr.Source, limit int64, progress mpr.Progress) (*mpr.Volume, error) {
	f, e := os.Open(filepath.Join(path, "manifest.json"))
	if e != nil {
		return nil, e
	}
	var m manifest
	b, readErr := io.ReadAll(io.LimitReader(f, (8<<20)+1))
	if readErr != nil || len(b) > 8<<20 {
		f.Close()
		return nil, errors.New("MPR: manifiesto de caché fuera de presupuesto")
	}
	e = json.Unmarshal(b, &m)
	f.Close()
	checksum, e2 := os.Open(filepath.Join(path, "manifest.sha256"))
	if e2 != nil {
		return nil, e2
	}
	expected, e2 := io.ReadAll(io.LimitReader(checksum, 65))
	checksum.Close()
	sum := sha256.Sum256(b)
	if e2 != nil || string(expected) != hex.EncodeToString(sum[:]) {
		return nil, errors.New("MPR: manifiesto de caché modificado")
	}
	if e != nil || m.Version != cacheVersion || m.Key != key || m.Volume == nil {
		return nil, errors.New("MPR: manifiesto de caché inválido")
	}
	return loadValidatedCache(ctx, path, &m, sources, limit, progress)
}

func loadValidatedCache(ctx context.Context, path string, m *manifest, sources []mpr.Source, limit int64, progress mpr.Progress) (*mpr.Volume, error) {
	bad := errors.New("MPR: entrada de caché incompleta o incompatible")
	infos := make([]dicom.Info, len(sources))
	for i, s := range sources {
		infos[i] = s.Info
	}
	geometry, e := mpr.Validate(infos, limit)
	if e != nil {
		return nil, e
	}
	v := m.Volume
	wantGeometry, gotGeometry := geometry, v.Geometry
	wantGeometry.Order, gotGeometry.Order = nil, nil
	if !reflect.DeepEqual(wantGeometry, gotGeometry) || !reflect.DeepEqual(v.Base, infos[geometry.Order[0]]) || !mpr.CompatibleWithoutLUT(v.Format, v.Base.Format) || v.Default.Width <= 0 || math.IsNaN(v.Default.Width) || math.IsNaN(v.Default.Center) {
		return nil, bad
	}
	if len(v.Format.Windows) > 32 || len(v.Format.VOIs) > 16 {
		return nil, bad
	}
	for _, w := range v.Format.Windows {
		if !imaging.ValidWindow(w.Window, w.Function) {
			return nil, bad
		}
	}
	luts := []*imaging.LUT{v.Format.Modality, v.Format.VOI, v.Format.Presentation}
	for _, p := range v.Format.VOIs {
		luts = append(luts, p.LUT)
	}
	for _, lut := range luts {
		if lut != nil && (len(lut.Values) == 0 || len(lut.Values) > 65536 || lut.Bits < 8 || lut.Bits > 16 || lut.First < -65535 || lut.First > 65535) {
			return nil, bad
		}
	}
	names := map[string]bool{}
	uids := map[string]bool{}
	for p := mpr.Axial; p <= mpr.Sagittal; p++ {
		_, _, axis, _ := p.Axes()
		if len(v.UIDs[p]) != geometry.Dimensions[axis] {
			return nil, bad
		}
		for _, uid := range append(append([]string(nil), v.UIDs[p]...), v.SeriesUID[p]) {
			if len(uid) > 64 || !mpr.ValidUID(uid) || uids[uid] || uid == v.Base.Series || uid == v.Base.UID {
				return nil, bad
			}
			uids[uid] = true
		}
		if p != geometry.SourcePlane {
			for i := 0; i < geometry.Dimensions[axis]; i++ {
				names[fmt.Sprintf("plane-%d/%06d.dcm", p, i+1)] = true
			}
		}
	}
	if len(m.Files) != len(names) {
		return nil, bad
	}
	for n, file := range m.Files {
		if !names[file.Name] || file.Size < 1 || file.Size > (40<<20) {
			return nil, bad
		}
		delete(names, file.Name)
		hash, size, e := hashFile(ctx, filepath.Join(path, filepath.FromSlash(file.Name)))
		if e != nil || hash != file.Hash || size != file.Size {
			return nil, bad
		}
		if progress != nil {
			progress(n+1, len(m.Files), "Validando caché MPR")
		}
	}
	size := int64(v.Format.Allocated / 8)
	for _, n := range geometry.Dimensions {
		size *= int64(n)
	}
	st, e := os.Lstat(filepath.Join(path, "volume.bin"))
	if e != nil || !st.Mode().IsRegular() || st.Size() != size || size > limit {
		return nil, bad
	}
	f, e := os.Open(filepath.Join(path, "volume.bin"))
	if e != nil {
		return nil, e
	}
	defer f.Close()
	data := make([]byte, int(size))
	h := sha256.New()
	for start := 0; start < len(data); start += 64 << 10 {
		if e = ctx.Err(); e != nil {
			return nil, e
		}
		chunk := data[start:min(len(data), start+(64<<10))]
		if _, e = io.ReadFull(f, chunk); e != nil {
			return nil, e
		}
		h.Write(chunk)
	}
	if hex.EncodeToString(h.Sum(nil)) != m.Hash {
		return nil, bad
	}
	v.Data = data
	return v, nil
}

// BuildPreview creates an approximate volume without accessing the cache.
func BuildPreview(ctx context.Context, sources []mpr.Source, limit int64, progress mpr.Progress) (*mpr.Volume, error) {
	return mpr.BuildApproximate(ctx, sources, limit, progress, rand.Read)
}

// LoadOrBuild validates a complete cache entry, otherwise builds and publishes a
// fresh directory. The cache is reconstructible and never becomes a library.
func LoadOrBuild(ctx context.Context, root string, sources []mpr.Source, limit int64, progress mpr.Progress) (v *mpr.Volume, hit bool, err error) {
	limit = mpr.VolumeLimit(limit)
	key, e := Key(sources)
	if e != nil {
		return nil, false, e
	}
	if root == "" {
		return nil, false, errors.New("MPR: falta directorio de caché")
	}
	path := filepath.Join(root, key)
	if cached, e := loadCache(ctx, path, key, sources, limit, progress); e == nil {
		return cached, true, nil
	}
	if e := ctx.Err(); e != nil {
		return nil, false, e
	}
	v, e = mpr.Build(ctx, sources, limit, progress, rand.Read)
	if e != nil {
		return nil, false, e
	}
	if e = os.MkdirAll(root, 0700); e != nil {
		return nil, false, fmt.Errorf("MPR: no se puede crear la caché: %w", e)
	}
	stage, e := os.MkdirTemp(root, ".build-")
	if e != nil {
		return nil, false, e
	}
	defer os.RemoveAll(stage)
	if e = writeBytes(ctx, filepath.Join(stage, "volume.bin"), v.Data); e != nil {
		return nil, false, e
	}
	hash, _, e := hashFile(ctx, filepath.Join(stage, "volume.bin"))
	if e != nil {
		return nil, false, e
	}
	m := manifest{Version: cacheVersion, Key: key, Hash: hash, Volume: v}
	total := 0
	for p := mpr.Axial; p <= mpr.Sagittal; p++ {
		if p != v.Geometry.SourcePlane {
			_, _, axis, _ := p.Axes()
			total += v.Geometry.Dimensions[axis]
		}
	}
	done := 0
	var pixels []byte
	for p := mpr.Axial; p <= mpr.Sagittal; p++ {
		if p == v.Geometry.SourcePlane {
			continue
		}
		folder := fmt.Sprintf("plane-%d", p)
		if e = os.Mkdir(filepath.Join(stage, folder), 0700); e != nil {
			return nil, false, e
		}
		_, _, axis, _ := p.Axes()
		for index := 0; index < v.Geometry.Dimensions[axis]; index++ {
			if e := ctx.Err(); e != nil {
				return nil, false, e
			}
			info, img, e := v.SliceWithBuffer(ctx, p, index, pixels)
			if e != nil {
				return nil, false, e
			}
			pixels = img.Data
			name := fmt.Sprintf("%s/%06d.dcm", folder, index+1)
			file := filepath.Join(stage, filepath.FromSlash(name))
			if e = WriteDerived(ctx, file, info, img); e != nil {
				return nil, false, e
			}
			hash, size, e := hashFile(ctx, file)
			if e != nil {
				return nil, false, e
			}
			m.Files = append(m.Files, cacheFile{name, hash, size})
			done++
			if progress != nil {
				progress(done, total, "Reconstruyendo "+p.String())
			}
		}
	}
	b, e := json.Marshal(m)
	if e != nil {
		return nil, false, e
	}
	if e = writeBytes(ctx, filepath.Join(stage, "manifest.json"), b); e != nil {
		return nil, false, e
	}
	metadataHash := sha256.Sum256(b)
	if e = writeBytes(ctx, filepath.Join(stage, "manifest.sha256"), []byte(hex.EncodeToString(metadataHash[:]))); e != nil {
		return nil, false, e
	}
	if e = ctx.Err(); e != nil {
		return nil, false, e
	}
	// A concurrent writer can have published this same version while we built.
	if existing, e := loadCache(ctx, path, key, sources, limit, nil); e == nil {
		return existing, true, nil
	}
	if _, e = os.Lstat(path); e == nil {
		if e = os.RemoveAll(path); e != nil {
			return nil, false, e
		}
	}
	if e = os.Rename(stage, path); e != nil {
		if cached, other := loadCache(ctx, path, key, sources, limit, nil); other == nil {
			return cached, true, nil
		}
		return nil, false, e
	}
	return v, false, nil
}
