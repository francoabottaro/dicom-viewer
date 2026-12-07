// Package archive validates ZIP directories before archive/zip allocates its entry table.
// Members are streamed. Only a complete read verifies the checksum.
package archive

import (
	"archive/zip"
	"context"
	"hash/crc32"
	"io"
	"io/fs"
	"path"
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/unicode/norm"

	"dicomviewer/internal/shared/stream"
)

var ErrUnsafe = stream.ErrUnsafeZIP

type Limits struct {
	Entries       int
	Member, Total int64
	Ratio         int64
}

func Default() Limits { return Limits{10000, 256 << 20, 4 << 30, 1000} }
func (l Limits) Valid() bool {
	return l.Entries >= 1 && l.Entries <= 50000 && l.Member >= 1024 && l.Member <= 1<<30 && l.Total >= l.Member && l.Total <= 64<<30 && l.Ratio >= 1 && l.Ratio <= 4000
}

type Archive struct {
	Files  []*zip.File
	byName map[string]*zip.File
	hidden map[string]bool
	limits Limits
}

func ValidName(name string) bool {
	name = strings.TrimSuffix(name, "/")
	if !fs.ValidPath(name) || name == "." || len(name) > 1024 || !utf8.ValidString(name) || strings.ContainsAny(name, `\:<>"|?*`) {
		return false
	}
	for _, p := range strings.Split(name, "/") {
		if len(p) > 255 || strings.HasSuffix(p, ".") || strings.HasSuffix(p, " ") {
			return false
		}
		for _, r := range p {
			if unicode.IsControl(r) {
				return false
			}
		}
		base := strings.ToUpper(strings.SplitN(p, ".", 2)[0])
		switch base {
		case "AUX", "PRN", "NUL", "CON", "CONIN$", "CONOUT$":
			return false
		}
		if strings.HasPrefix(base, "COM") || strings.HasPrefix(base, "LPT") {
			if len(base) == 4 && base[3] >= '0' && base[3] <= '9' || strings.ContainsAny(base, "¹²³") {
				return false
			}
		}
	}
	return true
}
func Open(r io.ReaderAt, size int64, l Limits) (*Archive, error) {
	return OpenContext(context.Background(), r, size, l)
}

// HasSignature recognizes the local file header or the end record of an empty ZIP.
func HasSignature(r io.ReaderAt) bool {
	var signature [4]byte
	_, err := r.ReadAt(signature[:], 0)
	return err == nil && (string(signature[:]) == "PK\x03\x04" || string(signature[:]) == "PK\x05\x06")
}

func OpenContext(ctx context.Context, r io.ReaderAt, size int64, l Limits) (*Archive, error) {
	count, e := directory(ctx, r, size, l)
	if e != nil {
		return nil, e
	}
	z, e := zip.NewReader(r, size)
	if e != nil || len(z.File) != count {
		return nil, ErrUnsafe
	}
	a := &Archive{limits: l, byName: map[string]*zip.File{}}
	names := map[string]bool{}
	spelling := map[string]string{}
	dirs := map[string]string{}
	var total uint64
	for _, f := range z.File {
		if e := ctx.Err(); e != nil {
			return nil, e
		}
		// Go leaves legacy names as raw bytes. Decode before checking paths/collisions.
		if !utf8.ValidString(f.Name) {
			if f.Flags&0x800 != 0 {
				return nil, ErrUnsafe
			}
			f.Name, e = charmap.CodePage437.NewDecoder().String(f.Name)
			if e != nil {
				return nil, ErrUnsafe
			}
		}
		if !ValidName(f.Name) || f.Flags&(1|64|8192) != 0 || f.Method != zip.Store && f.Method != zip.Deflate {
			return nil, ErrUnsafe
		}
		dir := strings.HasSuffix(f.Name, "/")
		if !f.Mode().IsRegular() && !(f.Mode().IsDir() && dir) {
			return nil, ErrUnsafe
		}
		key := strings.ToLower(norm.NFC.String(strings.TrimSuffix(f.Name, "/")))
		if _, ok := names[key]; ok {
			return nil, ErrUnsafe
		}
		names[key] = dir
		spelling[key] = strings.TrimSuffix(f.Name, "/")
		// DOS hidden bit in a central record, including explicit directories.
		if (f.CreatorVersion>>8 == 0 || f.CreatorVersion>>8 == 10 || f.CreatorVersion>>8 == 11) && f.ExternalAttrs&2 != 0 {
			if a.hidden == nil {
				a.hidden = make(map[string]bool)
			}
			a.hidden[strings.TrimSuffix(f.Name, "/")] = true
		}
		if f.UncompressedSize64 > uint64(l.Member) || f.CompressedSize64 > uint64(size) || f.UncompressedSize64 > uint64(l.Ratio)*max(uint64(1), f.CompressedSize64) {
			return nil, ErrUnsafe
		}
		total += f.UncompressedSize64
		if total > uint64(l.Total) {
			return nil, ErrUnsafe
		}
		for p := path.Dir(f.Name); p != "."; p = path.Dir(p) {
			k := strings.ToLower(norm.NFC.String(p))
			if old, ok := dirs[k]; ok && old != p {
				return nil, ErrUnsafe
			}
			dirs[k] = p
		}
		if !dir {
			a.Files = append(a.Files, f)
			a.byName[f.Name] = f
		}
	}
	for k := range dirs {
		if isDir, ok := names[k]; ok && !isDir {
			return nil, ErrUnsafe
		}
		if actual, exists := spelling[k]; exists && actual != dirs[k] {
			return nil, ErrUnsafe
		}
	}
	return a, nil
}
func (a *Archive) Find(name string) *zip.File { return a.byName[name] }

// Hidden only filters discovery. Original container validation still covers every entry.
func (a *Archive) Hidden(name string) bool {
	for name != "." && name != "/" {
		if strings.HasPrefix(path.Base(name), ".") || a.hidden[name] ||
			strings.EqualFold(path.Base(name), "index") && a.byName[name] == nil {
			return true
		}
		name = path.Dir(name)
	}
	return false
}

type Stream struct {
	ctx       context.Context
	closer    io.ReadCloser
	remaining int64
	crc, sum  uint32
}

func (a *Archive) Stream(ctx context.Context, f *zip.File) (*Stream, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if f == nil || a.byName[f.Name] != f {
		return nil, ErrUnsafe
	}
	rc, e := f.Open()
	if e != nil {
		return nil, ErrUnsafe
	}
	return &Stream{ctx: ctx, closer: rc, remaining: int64(f.UncompressedSize64), sum: f.CRC32}, nil
}
func (s *Stream) Read(p []byte) (int, error) {
	if e := s.ctx.Err(); e != nil {
		return 0, e
	}
	p = p[:min(int64(len(p)), s.remaining+1)]
	n, e := s.closer.Read(p)
	s.remaining -= int64(n)
	if s.remaining < 0 {
		return 0, ErrUnsafe
	}
	s.crc = crc32.Update(s.crc, crc32.IEEETable, p[:n])
	if e == io.EOF && (s.remaining != 0 || s.crc != s.sum) {
		return n, ErrUnsafe
	}
	return n, e
}
func (s *Stream) Close() error { return s.closer.Close() }
