package transfer

import (
	"os"
	"testing"

	"golang.org/x/sys/windows"
)

func TestWindowsStorageCodes(t *testing.T) { // REQ-029,032,040.
	for _, code := range []error{windows.ERROR_HANDLE_DISK_FULL, windows.ERROR_DISK_FULL, windows.ERROR_DISK_QUOTA_EXCEEDED} {
		if got := Message(&os.PathError{Op: "write", Path: "output", Err: code}); got != ErrSpace.Error() {
			t.Errorf("Windows storage code %v: %s", code, got)
		}
	}
}
