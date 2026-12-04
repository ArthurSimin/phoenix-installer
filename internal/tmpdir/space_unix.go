//go:build unix

package tmpdir

import (
	"errors"

	"golang.org/x/sys/unix"
)

// OutOfSpace reports whether err means the target filesystem filled up or
// refused the write because of a quota.
func OutOfSpace(err error) bool {
	return errors.Is(err, unix.ENOSPC) || errors.Is(err, unix.EDQUOT)
}
