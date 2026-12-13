package install

import (
	"errors"
	"os"

	"golang.org/x/sys/windows"
)

// openLock opens the lock file at path, made if need be where create is
// true. It opens it to read only, which LockFileEx needs and no more,
// so it stands in the way of other programs, such as a virus scanner,
// as little as it can. Others may read, write and take it away while it
// is open, so an uninstall can take it away while it holds the lock.
func openLock(path string, create bool) (*os.File, error) {
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, err
	}
	how := uint32(windows.OPEN_EXISTING)
	if create {
		how = windows.OPEN_ALWAYS
	}
	h, err := windows.CreateFile(p, windows.GENERIC_READ,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, how, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// openBusy reports whether openLock failed only for a moment: the file
// is being taken away, and stays until every handle to it is closed, or
// another program has it open and shares it with no one.
func openBusy(err error) bool {
	return errors.Is(err, windows.ERROR_ACCESS_DENIED) || errors.Is(err, windows.ERROR_DELETE_PENDING) ||
		errors.Is(err, windows.ERROR_SHARING_VIOLATION)
}

// lockFile locks f's first byte, and reports false where another handle
// holds it. The lock belongs to the handle, so the system lets it go
// when the process that has it ends.
func lockFile(f *os.File) (bool, error) {
	var ol windows.Overlapped
	err := windows.LockFileEx(windows.Handle(f.Fd()),
		windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &ol)
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, windows.ERROR_LOCK_VIOLATION):
		return false, nil
	default:
		return false, err
	}
}

// unlockFile lets f's lock go.
func unlockFile(f *os.File) error {
	var ol windows.Overlapped
	return windows.UnlockFileEx(windows.Handle(f.Fd()), 0, 1, 0, &ol)
}
