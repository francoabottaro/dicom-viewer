//go:build !windows && !darwin

package platform

import "io/fs"

func nativeHidden(fs.DirEntry) bool { return false }
