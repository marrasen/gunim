//go:build !unix && !windows

package install

import "os"

// openLock opens the lock file at path, made if need be where create is
// true.
func openLock(path string, create bool) (*os.File, error) {
	flag := os.O_RDONLY
	if create {
		flag |= os.O_CREATE
	}
	return os.OpenFile(path, flag, 0o644)
}

func openBusy(error) bool { return false }

// lockFile holds only the lock within the process here: the system has
// no lock on files to give.
func lockFile(*os.File) (bool, error) { return true, nil }
func unlockFile(*os.File) error       { return nil }
