package transfer

import (
	"errors"

	"golang.org/x/sys/windows"
)

const fileTooLarge = windows.ERROR_FILE_TOO_LARGE

func diskFull(err error) bool {
	return errors.Is(err, windows.ERROR_DISK_FULL) || errors.Is(err, windows.ERROR_HANDLE_DISK_FULL) || errors.Is(err, windows.ERROR_DISK_QUOTA_EXCEEDED)
}
