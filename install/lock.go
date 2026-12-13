package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// lockName is the file in the install's folder that a process holds a
// lock on while it writes the install: its files, its record and its
// entries. The lock is the system's, on the open file, so the system
// lets it go when the process ends, however it ends. The file itself
// stays: taking it away as the lock is let go would let a process that
// waits lock a file no longer in the folder, while another makes a new
// one and locks that. Only an uninstall takes it away.
const lockName = ".installing"

// lockEvery is how often a write that waits for the lock tries again.
var lockEvery = 100 * time.Millisecond

// uninstallLock is how long an uninstall waits for another write of the
// install to end before it gives up.
var uninstallLock = 5 * time.Second

// filesHeld is held by the write of the install in this process, and
// the lock on the lock file by the one across all of them. A write
// moves each file it replaces aside and takes the copy away after, so
// two at once, in two copies of the program, could each take away the
// copy the other would put back.
var filesHeld = make(chan struct{}, 1)

// errLocked says another process writes the install.
var errLocked = errors.New("another copy of the program is writing the install")

// installLock is the lock on the install in one folder, held.
type installLock struct {
	f    *os.File
	path string
	once sync.Once
}

// lockFiles waits until no other write of the install in dir runs, in
// this process or another, and holds it until unlock. It tries at least
// once, and stops waiting when ctx ends, with errLocked. unlock may be
// called more than once.
func lockFiles(ctx context.Context, dir string) (unlock func(), err error) {
	l, err := lockInstall(ctx, dir)
	if err != nil {
		return nil, err
	}
	return l.unlock, nil
}

// lockInstall is lockFiles, giving the lock itself.
func lockInstall(ctx context.Context, dir string) (*installLock, error) {
	select {
	case filesHeld <- struct{}{}:
	default:
		select {
		case filesHeld <- struct{}{}:
		case <-ctx.Done():
			return nil, errLocked
		}
	}
	path := filepath.Join(dir, lockName)
	busy := 0
	for {
		f, held, err := tryLock(path)
		switch {
		case err != nil && openBusy(err) && busy < 50:
			// Being taken away by an uninstall.
			busy++
		case err != nil:
			<-filesHeld
			return nil, fmt.Errorf("install: lock %s: %w", dir, err)
		case held:
			if sameFile(f, path) {
				return &installLock{f: f, path: path}, nil
			}
			// An uninstall took the file away while this one waited
			// on it: lock the one in the folder now, if there is one.
			_ = unlockFile(f)
			_ = f.Close()
			continue
		default:
			_ = f.Close()
			busy = 0
		}
		select {
		case <-ctx.Done():
			<-filesHeld
			return nil, errLocked
		case <-time.After(lockEvery):
		}
	}
}

// tryLock opens the lock file at path, made if need be, and locks it if
// no other process holds it. Where it reports false, the caller closes
// f.
func tryLock(path string) (f *os.File, held bool, err error) {
	f, err = openLock(path)
	if err != nil {
		return nil, false, err
	}
	held, err = lockFile(f)
	if err != nil {
		_ = f.Close()
		return nil, false, err
	}
	return f, held, nil
}

// sameFile reports whether path still names the file f has open.
func sameFile(f *os.File, path string) bool {
	a, err := f.Stat()
	if err != nil {
		return false
	}
	b, err := os.Stat(path)
	return err == nil && os.SameFile(a, b)
}

// unlock lets the lock go. The file stays.
func (l *installLock) unlock() {
	l.once.Do(func() {
		_ = unlockFile(l.f)
		_ = l.f.Close()
		<-filesHeld
	})
}

// remove takes the lock file away and lets the lock go, for an
// uninstall that leaves the folder empty. It is taken away while still
// held, so no other process can lock it in between; one that waited on
// it sees it gone once it gets the lock.
func (l *installLock) remove() {
	l.once.Do(func() {
		_ = os.Remove(l.path)
		_ = unlockFile(l.f)
		_ = l.f.Close()
		<-filesHeld
	})
}
