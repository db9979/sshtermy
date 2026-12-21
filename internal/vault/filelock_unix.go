//go:build unix

package vault

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// tryLock: ok = gesperrt; final = Sperren geht hier grundsätzlich nicht.
func tryLock(f *os.File) (ok, final bool) {
	err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if err == nil {
		return true, false
	}
	return false, !errors.Is(err, unix.EWOULDBLOCK) && !errors.Is(err, unix.EINTR)
}

func unlockFile(f *os.File) { _ = unix.Flock(int(f.Fd()), unix.LOCK_UN) }
