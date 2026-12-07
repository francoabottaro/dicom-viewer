package platform

import "golang.org/x/sys/unix"

func Publish(src, dst string) error { return unix.RenamexNp(src, dst, unix.RENAME_EXCL) }
func Free(path string) (uint64, error) {
	var s unix.Statfs_t
	e := unix.Statfs(path, &s)
	return uint64(s.Bavail) * uint64(s.Bsize), e
}

func CanWriteDirectory(path string) bool { return unix.Access(path, unix.W_OK) == nil }
