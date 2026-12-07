package platform

import (
	"io/fs"
	"syscall"

	"golang.org/x/sys/unix"
)

func nativeHidden(entry fs.DirEntry) bool {
	info, err := entry.Info()
	if err != nil {
		return true
	}
	data, ok := info.Sys().(*syscall.Stat_t)
	return ok && data.Flags&unix.UF_HIDDEN != 0
}
