package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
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
// this process or another, and holds it until unlock. It makes the lock
// file where there is none, so the folder must be there. It tries at
// least once, and stops waiting when ctx ends, with errLocked. unlock
// may be called more than once.
func lockFiles(ctx context.Context, dir string) (unlock func(), err error) {
	l, err := lockInstall(ctx, dir, true)
	if err != nil {
		return nil, err
	}
	return l.unlock, nil
}

// lockInstalled is lockInstall for a write that finishes what is
// installed in dir, and so never makes the lock file once an uninstall
// has taken it away: that would leave the folder behind. It makes the
// lock file only where an install made before there was one has its
// record and no lock file. Where the install is gone, or goes while it
// waits, it returns an error that is [fs.ErrNotExist].
func lockInstalled(ctx context.Context, dir string) (*installLock, error) {
	return lockInstall(ctx, dir, false)
}

// lockWaits, when set, hears that a lock is held by another, in this
// process or another, once for each wait, as the tests wait for that.
var lockWaits func()

// lockInstall is lockFiles, giving the lock itself. Where makes is
// false, it is lockInstalled.
func lockInstall(ctx context.Context, dir string, makes bool) (*installLock, error) {
	heard := false
	select {
	case filesHeld <- struct{}{}:
	default:
		heard = true
		if lockWaits != nil {
			lockWaits()
		}
		select {
		case filesHeld <- struct{}{}:
		case <-ctx.Done():
			return nil, errLocked
		}
	}
	path := filepath.Join(dir, lockName)
	busy := 0
	create := makes
	moved := false
	for {
		f, held, err := tryLock(path, create)
		if err != nil && !create && !moved && errors.Is(err, fs.ErrNotExist) && hasRecord(dir) {
			// Installed before there was a lock file.
			create = true
			f, held, err = tryLock(path, true)
		}
		switch {
		case err != nil && openBusy(err) && busy < 50:
			// Being taken away by an uninstall, or open in another
			// program that shares it with none, for a moment.
			busy++
		case err != nil:
			<-filesHeld
			return nil, fmt.Errorf("install: lock %s: %w", dir, err)
		case held:
			if sameFile(f, path) {
				return &installLock{f: f, path: path}, nil
			}
			// An uninstall took the file away while this one waited
			// on it. A write that finishes the install stops there, as
			// the install is gone; one that makes it locks the file in
			// the folder now, if there is one.
			_ = unlockFile(f)
			_ = f.Close()
			moved = true
			create = makes
			continue
		default:
			_ = f.Close()
			busy = 0
			if !heard && lockWaits != nil {
				heard = true
				lockWaits()
			}
		}
		select {
		case <-ctx.Done():
			<-filesHeld
			return nil, errLocked
		case <-time.After(lockEvery):
		}
	}
}

// hasRecord reports whether dir holds an install's record.
func hasRecord(dir string) bool {
	_, err := os.Stat(filepath.Join(dir, manifestName))
	return err == nil
}

// tryLock opens the lock file at path, made if need be where create is
// true, and locks it if no other process holds it. Where it reports
// false, the caller closes f.
func tryLock(path string, create bool) (f *os.File, held bool, err error) {
	f, err = openLock(path, create)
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

// unlockGone lets the lock go, for a write that found no install's
// record once it held the lock, as after an uninstall. Then the lock
// file goes too, and the folder, if that leaves it empty, as the
// uninstall would have taken them away.
func (l *installLock) unlockGone() {
	dir := filepath.Dir(l.path)
	if hasRecord(dir) {
		l.unlock()
		return
	}
	l.remove()
	_ = os.Remove(dir)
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
