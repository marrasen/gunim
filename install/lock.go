package install

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// lockName is the file in the install's folder that says a process is
// writing the install: its files, its record and its entries.
const lockName = ".installing"

// lockStale is how old a lock file is before it counts as left by a
// process that ended without letting it go, whatever process now has
// its number.
const lockStale = 10 * time.Minute

// lockEvery is how often a write that waits for the lock tries again.
var lockEvery = 100 * time.Millisecond

// filesHeld is held by the write of the install in this process, and
// the lock file by the one across all of them. A write moves each file
// it replaces aside and takes the copy away after, so two at once, in
// two copies of the program, could each take away the copy the other
// would put back.
var filesHeld = make(chan struct{}, 1)

// errLocked says another process writes the install.
var errLocked = errors.New("another copy of the program is writing the install")

// lockFiles waits until no other write of the install in dir runs, in
// this process or another, and holds it until unlock. It tries at least
// once, and stops waiting when ctx ends, with errLocked. unlock may be
// called more than once.
func lockFiles(ctx context.Context, dir string) (unlock func(), err error) {
	select {
	case filesHeld <- struct{}{}:
	default:
		select {
		case filesHeld <- struct{}{}:
		case <-ctx.Done():
			return nil, errLocked
		}
	}
	release := func() { <-filesHeld }
	path := filepath.Join(dir, lockName)
	for {
		held, err := takeLock(path)
		if err != nil {
			release()
			return nil, err
		}
		if held {
			var once sync.Once
			return func() {
				once.Do(func() {
					_ = os.Remove(path)
					release()
				})
			}, nil
		}
		select {
		case <-ctx.Done():
			release()
			return nil, errLocked
		case <-time.After(lockEvery):
		}
	}
}

// takeLock makes the lock file at path, and reports false when a live
// process holds it already. One left by a process that has ended is
// taken away first.
func takeLock(path string) (bool, error) {
	for range 2 {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
		if err == nil {
			_, werr := f.WriteString(strconv.Itoa(os.Getpid()))
			if cerr := f.Close(); werr == nil {
				werr = cerr
			}
			if werr != nil {
				_ = os.Remove(path)
				return false, fmt.Errorf("install: write %s: %w", path, werr)
			}
			return true, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return false, fmt.Errorf("install: lock %s: %w", filepath.Dir(path), err)
		}
		if lockHeld(path) {
			return false, nil
		}
		// Left by a process that ended without letting it go.
		_ = os.Remove(path)
	}
	return false, nil
}

// lockHeld reports whether the lock file at path belongs to a process
// that still runs. This process holds filesHeld, so a lock file with its
// own number is left from before.
func lockHeld(path string) bool {
	fi, err := os.Stat(path)
	if err != nil {
		return false
	}
	if time.Since(fi.ModTime()) > lockStale {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		// Being written or taken away: someone has it.
		return true
	}
	s := strings.TrimSpace(string(raw))
	if s == "" {
		// Made, its number not yet written.
		return time.Since(fi.ModTime()) < time.Second
	}
	pid, err := strconv.Atoi(s)
	if err != nil || pid == os.Getpid() {
		return false
	}
	alive, done := watchProcess(pid)
	defer done()
	return alive()
}
