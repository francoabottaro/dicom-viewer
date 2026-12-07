// Package transfer copies original objects independently of the display pipeline.
package transfer

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"dicomviewer/internal/domain/dicom"
	"dicomviewer/internal/infra/archive"
	"dicomviewer/internal/infra/filesystem"
	"dicomviewer/internal/infra/platform"
	"dicomviewer/internal/shared/stream"
)

const (
	Folder     = "Carpeta DICOM"
	ZIP        = "ZIP DICOM"
	Original   = "Archivo original"
	FileSet    = "Carpeta con DICOMDIR"
	FileSetZIP = "ZIP con DICOMDIR"
	Package    = "Paquete portable"
)

var ErrConflict = errors.New("Conflicto de UID con contenido diferente. Se conservaron los originales")
var ErrSpace = errors.New("Espacio disponible insuficiente")

type Options struct {
	Format, Compression, Binary, Target string
	Limits                              archive.Limits
}
type Progress func(done, total int)
type payload struct {
	name  string
	mode  fs.FileMode
	size  int64
	open  func() (io.ReadCloser, error)
	item  *filesystem.Item
	store bool
}

func fromBytes(name string, b []byte) payload {
	return payload{name: name, mode: 0600, size: int64(len(b)), open: func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(b)), nil }}
}

type checkedReader struct {
	ctx context.Context
	r   io.Reader
}

func (r checkedReader) Read(p []byte) (int, error) {
	if e := r.ctx.Err(); e != nil {
		return 0, e
	}
	return r.r.Read(p)
}
func copyEntry(ctx context.Context, w io.Writer, p payload) (string, error) {
	if e := ctx.Err(); e != nil {
		return "", e
	}
	r, e := p.open()
	if e != nil {
		return "", e
	}
	defer r.Close()
	h := sha256.New()
	source := io.LimitReader(checkedReader{ctx, r}, p.size+1)
	n := int64(0)
	sink := io.MultiWriter(w, h)
	if p.item != nil {
		// Parse the exact bytes being copied, including for a ZIP source replaced since discovery.
		counter := &countWriter{w: sink}
		tee := io.TeeReader(source, counter)
		info, e := dicom.Read(ctx, &stream.Prefix{Stream: tee, Max: 4 << 20}, p.size)
		if err := ctx.Err(); err != nil {
			return "", err
		}
		if counter.err != nil {
			return "", counter.err
		}
		if e != nil || info.UID != p.item.UID || info.Series != p.item.Series || info.Study != p.item.Study {
			return "", errors.New("El original cambió o ya no se puede leer")
		}
		n = counter.n
	}
	rest, e := io.Copy(sink, source)
	if e != nil {
		return "", e
	}
	if rest+n != p.size {
		return "", io.ErrUnexpectedEOF
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

type countWriter struct {
	w   io.Writer
	n   int64
	err error
}

func (c *countWriter) Write(p []byte) (int, error) {
	if c.err != nil {
		return 0, c.err
	}
	n, err := c.w.Write(p)
	c.n += int64(n)
	c.err = err
	return n, err
}
func verify(ctx context.Context, r io.ReadCloser, sum string) error {
	defer r.Close()
	h := sha256.New()
	if _, e := io.Copy(h, checkedReader{ctx, r}); e != nil {
		return e
	}
	if hex.EncodeToString(h.Sum(nil)) != sum {
		return errors.New("La verificación SHA-256 falló")
	}
	return nil
}
func entries(ctx context.Context, items []filesystem.Item, o Options) ([]payload, error) {
	if len(items) == 0 || o.Format == Original && len(items) != 1 {
		return nil, errors.New("Selección vacía o incompatible")
	}
	var out []payload
	var infos []dicom.Info
	var names []string
	for j, i := range items {
		name := fmt.Sprintf("DICOM/IM%06d", j+1)
		names = append(names, name)
		infos = append(infos, i.Info)
		if o.Format == Package {
			name = "DICOMViewer/studies/" + name
		}
		out = append(out, payload{name: name, mode: 0600, size: i.Size, item: &i, store: strings.HasPrefix(i.Syntax, "1.2.840.10008.1.2.4.") || strings.HasSuffix(i.Syntax, ".1.2.5"), open: func() (io.ReadCloser, error) { return i.Open(ctx) }})
	}
	if o.Format == FileSet || o.Format == FileSetZIP {
		d, e := dicom.Directory(infos, names)
		if e != nil {
			return nil, e
		}
		out = append(out, fromBytes("DICOMDIR", d))
	}
	if o.Format == Package {
		extra, e := viewerFiles(o)
		if e != nil {
			return nil, e
		}
		out = append(out, extra...)
	}
	return out, nil
}
func Export(ctx context.Context, dest string, items []filesystem.Item, o Options, progress Progress) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	files, e := entries(ctx, items, o)
	if e != nil {
		return e
	}
	switch o.Format {
	case ZIP, FileSetZIP, Package, Original, FileSet, Folder:
	default:
		return errors.New("Formato desconocido")
	}
	if _, e := os.Lstat(dest); !os.IsNotExist(e) {
		return errors.New("El destino debe tener un nombre nuevo")
	}
	parent := filepath.Dir(dest)
	if e := os.MkdirAll(parent, 0700); e != nil {
		return e
	}
	tmp, e := os.MkdirTemp(parent, ".dicom-stage-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(tmp)
	if progress == nil {
		progress = func(int, int) {}
	}
	var total int64
	for _, p := range files {
		if p.size < 0 || p.size > 1<<42 || total > 1<<50 {
			return archive.ErrUnsafe
		}
		total += p.size
	}
	if free, e := platform.Free(parent); e == nil && uint64(total) > free {
		return ErrSpace
	}
	src := tmp
	switch o.Format {
	case ZIP, FileSetZIP, Package:
		src = filepath.Join(tmp, "output.zip")
		e = writeZip(ctx, src, files, o, progress)
	default:
		for j, p := range files {
			path := filepath.Join(tmp, filepath.FromSlash(p.name))
			if o.Format == Original {
				src = filepath.Join(tmp, "original")
				path = src
			}
			if e = writeFile(ctx, path, p); e != nil {
				break
			}
			progress(j+1, len(files))
		}
	}
	if e != nil {
		return e
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return platform.Publish(src, dest)
}
func writeFile(ctx context.Context, path string, p payload) error {
	if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
		return e
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, p.mode)
	if e != nil {
		return e
	}
	sum, e := copyEntry(ctx, f, p)
	if e == nil {
		e = f.Sync()
	}
	e = errors.Join(e, f.Close())
	if e != nil {
		return e
	}
	r, e := os.Open(path)
	if e != nil {
		return e
	}
	return verify(ctx, r, sum)
}
func writeZip(ctx context.Context, path string, files []payload, o Options, progress Progress) error {
	limits := o.Limits
	if !limits.Valid() {
		limits = archive.Default()
	}
	if len(files) > limits.Entries {
		return archive.ErrUnsafe
	}
	var total int64
	for _, p := range files {
		total += p.size
		if p.size > limits.Member || total > limits.Total {
			return archive.ErrUnsafe
		}
	}
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return e
	}
	defer f.Close()
	z := zip.NewWriter(f)
	level := flate.BestSpeed
	if o.Compression == "Normal" {
		level = flate.DefaultCompression
	}
	z.RegisterCompressor(zip.Deflate, func(w io.Writer) (io.WriteCloser, error) { return flate.NewWriter(w, level) })
	hashes := map[string]string{}
	for j, p := range files {
		if e := ctx.Err(); e != nil {
			return e
		}
		h := &zip.FileHeader{Name: p.name, Method: zip.Store}
		if (o.Compression == "Rápida" || o.Compression == "Normal") && !p.store {
			h.Method = zip.Deflate
		}
		h.SetMode(p.mode)
		w, e := z.CreateHeader(h)
		if e != nil {
			return e
		}
		sum, e := copyEntry(ctx, w, p)
		if e != nil {
			return e
		}
		hashes[p.name] = sum
		progress(j+1, len(files))
	}
	if e = z.Close(); e != nil {
		return e
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	r, e := os.Open(path)
	if e != nil {
		return e
	}
	defer r.Close()
	st, e := r.Stat()
	if e != nil {
		return e
	}
	zr, e := archive.Open(r, st.Size(), limits)
	if e != nil {
		return e
	}
	if len(zr.Files) != len(hashes) {
		return archive.ErrUnsafe
	}
	for _, entry := range zr.Files {
		rc, e := zr.Stream(ctx, entry)
		if e != nil {
			return e
		}
		if e = verify(ctx, rc, hashes[entry.Name]); e != nil {
			return e
		}
	}
	return nil
}
