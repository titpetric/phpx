//go:build phpx && !windows

package phpx

import (
	"errors"

	"golang.org/x/sys/unix"
)

// phpxFlock answers php's flock() over the file descriptor of an open
// handle. PHP's LOCK_SH, LOCK_EX and LOCK_UN are 1, 2 and 3; the kernel's
// flock(2) calls the lock operation 8.
func phpxFlock(handle any, operation int64, rest ...any) bool {
	_ = rest
	file, ok := handle.(interface{ Fd() uintptr })
	if !ok {
		return true
	}
	var op int
	switch operation & 3 {
	case 1:
		op = unix.LOCK_SH
	case 2:
		op = unix.LOCK_EX
	case 3:
		op = unix.LOCK_UN
	default:
		return false
	}
	if operation&4 != 0 {
		op |= unix.LOCK_NB
	}
	for {
		err := unix.Flock(int(file.Fd()), op)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		return err == nil
	}
}
