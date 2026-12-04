//go:build windows

package tmpdir

import (
	"errors"
	"syscall"

	"golang.org/x/sys/windows"
)

// OutOfSpace reports whether err means the target volume filled up.
func OutOfSpace(err error) bool {
	return errors.Is(err, syscall.ENOSPC) ||
		errors.Is(err, windows.ERROR_DISK_FULL) ||
		errors.Is(err, windows.ERROR_HANDLE_DISK_FULL)
}
