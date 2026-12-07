package archive

import (
	"bytes"
	"context"
	"encoding/binary"
	"io"
)

// directory bounds allocations before handing the archive to archive/zip.
// Accept single-volume ZIP64, including small archives using extended records.
func directory(ctx context.Context, r io.ReaderAt, size int64, limits Limits) (int, error) {
	if err := ctx.Err(); err != nil {
		return 0, err
	}
	if !limits.Valid() || size < 22 || size > limits.Total+(64<<20) {
		return 0, ErrUnsafe
	}
	le := binary.LittleEndian
	tail := make([]byte, min(size, 65557))
	if _, err := r.ReadAt(tail, size-int64(len(tail))); err != nil {
		return 0, ErrUnsafe
	}
	// A comment may contain the signature: only accept a complete end record.
	off := len(tail) - 22
	for off >= 0 && (!bytes.Equal(tail[off:off+4], []byte{'P', 'K', 5, 6}) || int(le.Uint16(tail[off+20:])) != len(tail)-off-22) {
		off--
	}
	if off < 0 {
		return 0, ErrUnsafe
	}
	end := tail[off:]
	endAt := size - int64(len(end))
	if le.Uint32(end[4:]) != 0 || le.Uint16(end[8:]) != le.Uint16(end[10:]) {
		return 0, ErrUnsafe
	}
	count, length, start := uint64(le.Uint16(end[10:])), uint64(le.Uint32(end[12:])), uint64(le.Uint32(end[16:]))
	var locator [20]byte
	has64 := endAt >= 20
	if has64 {
		_, err := r.ReadAt(locator[:], endAt-20)
		has64 = err == nil && le.Uint32(locator[:]) == 0x07064b50
	}
	if has64 {
		if le.Uint32(locator[4:]) != 0 || le.Uint32(locator[16:]) != 1 {
			return 0, ErrUnsafe
		}
		at := le.Uint64(locator[8:])
		if at > uint64(endAt-20) || uint64(endAt-20)-at < 56 {
			return 0, ErrUnsafe
		}
		var record [56]byte
		if _, err := r.ReadAt(record[:], int64(at)); err != nil || le.Uint32(record[:]) != 0x06064b50 {
			return 0, ErrUnsafe
		}
		recordSize := le.Uint64(record[4:])
		if recordSize < 44 || recordSize > 8<<20 || at+12+recordSize != uint64(endAt-20) || le.Uint64(record[16:]) != 0 || le.Uint64(record[24:]) != le.Uint64(record[32:]) {
			return 0, ErrUnsafe
		}
		n, l, s := le.Uint64(record[32:]), le.Uint64(record[40:]), le.Uint64(record[48:])
		if count != 0xffff && count != n || length != 0xffffffff && length != l || start != 0xffffffff && start != s {
			return 0, ErrUnsafe
		}
		count, length, start, endAt = n, l, s, int64(at)
	} else if count == 0xffff || length == 0xffffffff || start == 0xffffffff {
		return 0, ErrUnsafe
	}
	if count > uint64(limits.Entries) || length > 8<<20 || start > uint64(endAt) || length != uint64(endAt)-start {
		return 0, ErrUnsafe
	}
	// Cross-check actual record count/length independently of EOCD claims.
	var header [46]byte
	position, stop := int64(start), int64(start+length)
	for n := uint64(0); n < count; n++ {
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if position+46 > stop {
			return 0, ErrUnsafe
		}
		if _, err := r.ReadAt(header[:], position); err != nil || le.Uint32(header[:]) != 0x02014b50 || le.Uint16(header[34:]) != 0 {
			return 0, ErrUnsafe
		}
		position += 46 + int64(le.Uint16(header[28:])) + int64(le.Uint16(header[30:])) + int64(le.Uint16(header[32:]))
	}
	if position != stop {
		return 0, ErrUnsafe
	}
	return int(count), nil
}
