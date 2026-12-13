//go:build unix

package install

import (
	"errors"
	"os"

	"golang.org/x/sys/unix"
)

// openLock opens the lock file at path, to read, made if need be where
// create is true. flock needs no more.
func openLock(path string, create bool) (*os.File, error) {
	flag := os.O_RDONLY
	if create {
		flag |= os.O_CREATE
	}
	return os.OpenFile(path, flag, 0o644)
}

// openBusy reports whether openLock failed only for a moment.
func openBusy(error) bool { return false }

// lockFile locks f, and reports false where another open file holds the
// lock. flock belongs to the open file, so the system lets it go when
// the last process with the file open ends.
func lockFile(f *os.File) (bool, error) {
	for {
		err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
		switch {
		case err == nil:
			return true, nil
		case errors.Is(err, unix.EWOULDBLOCK):
			return false, nil
		case errors.Is(err, unix.EINTR):
			continue
		default:
			return false, err
		}
	}
}

// unlockFile lets f's lock go.
func unlockFile(f *os.File) error {
	return unix.Flock(int(f.Fd()), unix.LOCK_UN)
}
