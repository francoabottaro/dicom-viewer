// Package source opens immutable originals independently of indexing and UI.
package source

import (
	"archive/zip"
	"context"
	"errors"
	"io"
	"os"

	"dicomviewer/internal/infra/archive"
)

var (
	ErrChanged = errors.New("El original cambió. Vuelva a abrirlo o actualice la biblioteca")
	ErrRead    = errors.New("No se pudo abrir el original dentro del origen autorizado")
)

// StudySource describes one original in a folder, single file, ZIP or DICOMDIR
// file-set. The indexer owns enumeration/grouping; sources never decode DICOM.
type StudySource interface {
	Open(context.Context) (io.ReadCloser, error)
	RandomAccess(context.Context, *TempCache) (*RandomReader, error)
}

type Descriptor struct {
	Root, Name, Member, Version   string
	Size, Modified, ContainerSize int64
	CRC                           uint32
	Limits                        archive.Limits
}

var _ StudySource = Descriptor{}

func (d Descriptor) OpenPhysical() (*os.File, os.FileInfo, error) {
	root, err := os.OpenRoot(d.Root)
	if err != nil {
		return nil, nil, ErrRead
	}
	defer root.Close()
	st, err := root.Lstat(d.Name)
	if err != nil || !st.Mode().IsRegular() {
		return nil, nil, ErrRead
	}
	f, err := root.Open(d.Name)
	if err != nil {
		return nil, nil, ErrRead
	}
	st, err = f.Stat()
	if err != nil || !st.Mode().IsRegular() {
		f.Close()
		return nil, nil, ErrRead
	}
	if d.Version != "" && (st.ModTime().UnixNano() != d.Modified || d.ContainerSize > 0 && st.Size() != d.ContainerSize) {
		f.Close()
		return nil, nil, ErrChanged
	}
	return f, st, nil
}

func (d Descriptor) member(ctx context.Context, f *os.File, size int64) (*archive.Archive, *zip.File, error) {
	z, err := archive.OpenContext(ctx, f, size, d.Limits)
	if err != nil {
		return nil, nil, err
	}
	m := z.Find(d.Member)
	if m == nil || int64(m.UncompressedSize64) != d.Size || m.CRC32 != d.CRC {
		return nil, nil, ErrChanged
	}
	return z, m, nil
}

type stream struct {
	io.ReadCloser
	file *os.File
}
type contextualFile struct {
	*os.File
	ctx context.Context
}

func (r *contextualFile) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.File.Read(p)
}

func (s *stream) Close() error { return errors.Join(s.ReadCloser.Close(), s.file.Close()) }

func (d Descriptor) Open(ctx context.Context) (io.ReadCloser, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, st, err := d.OpenPhysical()
	if err != nil {
		return nil, err
	}
	if d.Member == "" {
		if st.Size() != d.Size {
			f.Close()
			return nil, ErrChanged
		}
		return &contextualFile{f, ctx}, nil
	}
	z, m, err := d.member(ctx, f, st.Size())
	if err != nil {
		f.Close()
		return nil, err
	}
	r, err := z.Stream(ctx, m)
	if err != nil {
		f.Close()
		return nil, err
	}
	return &stream{r, f}, nil
}

type RandomReader struct {
	io.ReaderAt
	Size  int64
	close func() error
}

func (r *RandomReader) Close() error { return r.close() }

// Store members support random access directly. Verify the complete CRC before
// exposing pixels. Deflate needs a seekable backing store; extract only this
// member to a bounded, versioned cache, never the entire archive.
func (d Descriptor) RandomAccess(ctx context.Context, pool *TempCache) (*RandomReader, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	f, st, err := d.OpenPhysical()
	if err != nil {
		return nil, err
	}
	closePhysical := func() error {
		now, err := f.Stat()
		closed := f.Close()
		if err != nil || now.Size() != st.Size() || now.ModTime() != st.ModTime() {
			return ErrChanged
		}
		return closed
	}
	if d.Member == "" {
		if st.Size() != d.Size {
			f.Close()
			return nil, ErrChanged
		}
		return &RandomReader{f, st.Size(), closePhysical}, nil
	}
	z, m, err := d.member(ctx, f, st.Size())
	if err != nil {
		f.Close()
		return nil, err
	}
	if m.Method == zip.Store {
		r, err := z.Stream(ctx, m)
		if err != nil {
			f.Close()
			return nil, err
		}
		_, err = io.Copy(io.Discard, r)
		err = errors.Join(err, r.Close())
		if err != nil {
			f.Close()
			return nil, err
		}
		offset, err := m.DataOffset()
		if err != nil || offset < 0 || offset > st.Size() || d.Size > st.Size()-offset {
			f.Close()
			return nil, archive.ErrUnsafe
		}
		return &RandomReader{io.NewSectionReader(f, offset, d.Size), d.Size, closePhysical}, nil
	}
	f.Close()
	owned := pool == nil
	if owned {
		pool = NewTempCache("", max(d.Size, 1), nil)
	}
	key := d.Version
	if key == "" {
		key = d.Root + "\x00" + d.Name + "\x00" + d.Member
	}
	lease, err := pool.Acquire(ctx, key, d.Size, func() (io.ReadCloser, error) { return d.Open(ctx) })
	if err != nil {
		if owned {
			pool.Close()
		}
		return nil, err
	}
	return &RandomReader{lease, d.Size, func() error {
		err := lease.Close()
		if owned {
			err = errors.Join(err, pool.Close())
		}
		return err
	}}, nil
}
