//go:build !windows

package transfer

import (
	"errors"
	"syscall"
)

const fileTooLarge = syscall.EFBIG

func diskFull(err error) bool {
	return errors.Is(err, syscall.ENOSPC) || errors.Is(err, syscall.EDQUOT)
}
