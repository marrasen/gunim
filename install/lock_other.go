//go:build !unix && !windows

package install

import "os"

func openLock(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o644)
}

func openBusy(error) bool { return false }

// lockFile holds only the lock within the process here: the system has
// no lock on files to give.
func lockFile(*os.File) (bool, error) { return true, nil }
func unlockFile(*os.File) error       { return nil }
