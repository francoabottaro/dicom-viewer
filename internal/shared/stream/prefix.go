package stream

import (
	"errors"
	"io"
)

var ErrUnsafeZIP = errors.New("ZIP inválido o fuera de los límites de seguridad")

// Prefix provides bounded, lazy random access to the metadata of a streamed member.
type Prefix struct {
	Stream io.Reader
	Max    int64
	buf    []byte
}

func (p *Prefix) ReadAt(dst []byte, off int64) (int, error) {
	if off < 0 || off > p.Max || int64(len(dst)) > p.Max-off {
		return 0, ErrUnsafeZIP
	}
	end := int(off) + len(dst)
	if end > len(p.buf) {
		start := len(p.buf)
		p.buf = append(p.buf, make([]byte, end-start)...)
		n, e := io.ReadFull(p.Stream, p.buf[start:])
		if e != nil {
			p.buf = p.buf[:start+n]
		}
	}
	if int64(len(p.buf)) <= off {
		return 0, io.EOF
	}
	n := copy(dst, p.buf[off:])
	if n < len(dst) {
		return n, io.EOF
	}
	return n, nil
}
