//go:build !windows

package platform

import (
	"errors"
	"os"
)

// PrivateDirectory is only used on directories newly created by this session.
func PrivateDirectory(path string) error {
	if err := os.Chmod(path, 0700); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.IsDir() || st.Mode().Perm()&0077 != 0 {
		return errors.New("El medio no admite temporales privados")
	}
	return nil
}
