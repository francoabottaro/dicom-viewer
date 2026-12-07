package platform

import (
	"io/fs"
	"syscall"
)

func nativeHidden(entry fs.DirEntry) bool {
	info, err := entry.Info()
	if err != nil {
		return true
	}
	data, ok := info.Sys().(*syscall.Win32FileAttributeData)
	return ok && data.FileAttributes&syscall.FILE_ATTRIBUTE_HIDDEN != 0
}
