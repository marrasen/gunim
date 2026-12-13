package install

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// holdLock writes dir's lock file as a process with number pid would.
func holdLock(t *testing.T, dir string, pid int) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(dir, lockName), []byte(strconv.Itoa(pid)), 0o644); err != nil {
		t.Fatal(err)
	}
}

// liveOther is a process other than this one that runs for the whole
// test: the one that started it.
func liveOther(t *testing.T) int {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("no way to see whether a process runs here")
	}
	return os.Getppid()
}

// A write of the install waits while another process holds the lock.
func TestTheLockWaitsForAnotherProcess(t *testing.T) {
	dir := t.TempDir()
	holdLock(t, dir, liveOther(t))
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if unlock, err := lockFiles(ctx, dir); !errors.Is(err, errLocked) {
		if unlock != nil {
			unlock()
		}
		t.Fatalf("lockFiles over a live process's lock: %v, want errLocked", err)
	}
	// And takes it once that process lets it go.
	go func() {
		time.Sleep(200 * time.Millisecond)
		_ = os.Remove(filepath.Join(dir, lockName))
	}()
	unlock, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if raw, _ := os.ReadFile(filepath.Join(dir, lockName)); string(raw) != strconv.Itoa(os.Getpid()) {
		t.Errorf("the lock file holds %q, want this process's number", raw)
	}
	unlock()
	unlock()
	if _, err := os.Stat(filepath.Join(dir, lockName)); err == nil {
		t.Error("unlock left the lock file")
	}
}

// A lock left by a process that has ended, or by this one before, is
// taken over at once.
func TestALeftLockIsTakenOver(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("no way to see whether a process runs here")
	}
	for _, pid := range []int{os.Getpid(), 1 << 30} {
		dir := t.TempDir()
		holdLock(t, dir, pid)
		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		unlock, err := lockFiles(ctx, dir)
		cancel()
		if err != nil {
			t.Fatalf("a lock left by %d: %v", pid, err)
		}
		unlock()
	}
	// And one older than any write takes, whoever has its number now.
	dir := t.TempDir()
	holdLock(t, dir, liveOther(t))
	old := time.Now().Add(-2 * lockStale)
	if err := os.Chtimes(filepath.Join(dir, lockName), old, old); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	unlock, err := lockFiles(ctx, dir)
	if err != nil {
		t.Fatalf("a stale lock: %v", err)
	}
	unlock()
}

// Within one process, a second write waits for the first, and stops
// waiting when its context ends.
func TestTheLockHoldsWithinAProcess(t *testing.T) {
	dir := t.TempDir()
	unlock, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()
	if _, err := lockFiles(ctx, t.TempDir()); !errors.Is(err, errLocked) {
		t.Fatalf("a second lock in this process: %v, want errLocked", err)
	}
	unlock()
	again, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	again()
}

// recordRelease reads the install again once it holds the lock, so an
// update another copy finished while it waited is not finished twice.
func TestRecordReleaseSkipsAnUpdateFinishedWhileItWaited(t *testing.T) {
	dir := t.TempDir()
	a := App{Name: "studio", Version: "v2.0.0"}
	exe := filepath.Join(dir, a.exe()+exeSuffix)
	if err := (&manifest{ID: a.id(), Version: "v1.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	was := finishUpdate
	var mu sync.Mutex
	calls := 0
	finishUpdate = func(App, string) error {
		mu.Lock()
		calls++
		mu.Unlock()
		return nil
	}
	t.Cleanup(func() { finishUpdate = was })

	unlock, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan struct{})
	go func() {
		recordRelease(a, exe)
		close(done)
	}()
	time.Sleep(100 * time.Millisecond)
	// The other copy finishes the update while recordRelease waits.
	if err := (&manifest{ID: a.id(), Version: "v2.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	unlock()
	<-done
	if calls != 0 {
		t.Errorf("recordRelease finished the update %d times after another copy had", calls)
	}

	// Where the install still names v1, it finishes it.
	if err := (&manifest{ID: a.id(), Version: "v1.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	recordRelease(a, exe)
	if calls != 1 {
		t.Errorf("recordRelease finished the update %d times, want once", calls)
	}
}

// What goes wrong as an update is finished reaches App.Logf, which a
// program with no console points at its own log.
func TestLogfHearsAFailedFinish(t *testing.T) {
	dir := t.TempDir()
	var heard []string
	a := App{Name: "studio", Version: "v2.0.0", Logf: func(format string, args ...any) {
		heard = append(heard, fmt.Sprintf(format, args...))
	}}
	exe := filepath.Join(dir, a.exe()+exeSuffix)
	if err := (&manifest{ID: a.id(), Version: "v1.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	was := finishUpdate
	finishUpdate = func(App, string) error { return errors.New("the file is in use") }
	t.Cleanup(func() { finishUpdate = was })

	recordRelease(a, exe)
	if len(heard) != 1 || !strings.Contains(heard[0], "finishing the update to v2.0.0: the file is in use") {
		t.Errorf("Logf heard %q, want the failed finish", heard)
	}
}

// A copy that starts while another writes the install does not wait
// long, and says so through App.Logf.
func TestLogfHearsAStartThatFindsTheInstallLocked(t *testing.T) {
	dir := t.TempDir()
	holdLock(t, dir, liveOther(t))
	var heard []string
	a := App{Name: "studio", Version: "v2.0.0", Logf: func(format string, args ...any) {
		heard = append(heard, fmt.Sprintf(format, args...))
	}}
	if err := (&manifest{ID: a.id(), Version: "v1.0.0"}).write(dir); err != nil {
		t.Fatal(err)
	}
	was := startLock
	startLock = 100 * time.Millisecond
	t.Cleanup(func() { startLock = was })

	readyInstall(a, filepath.Join(dir, a.exe()+exeSuffix), dir)
	if len(heard) != 1 || !strings.Contains(heard[0], errLocked.Error()) {
		t.Errorf("Logf heard %q, want the locked install", heard)
	}
}

// Without Logf, the lines go to the standard logger.
func TestLogfFallsBackToTheStandardLogger(t *testing.T) {
	var buf strings.Builder
	was, flags := log.Writer(), log.Flags()
	log.SetOutput(&buf)
	log.SetFlags(0)
	defer func() {
		log.SetOutput(was)
		log.SetFlags(flags)
	}()
	a := App{Name: "studio"}
	a.logf("install: %s", "a line")
	if got := buf.String(); got != "install: a line\n" {
		t.Errorf("the standard logger got %q", got)
	}
}

// The size the system lists leaves out what an update moved aside or has
// yet to put in place, the trial, and the lock.
func TestInstallSizeLeavesOutWhatGoesAtTheNextStart(t *testing.T) {
	dir := t.TempDir()
	kib := func(n int) []byte { return make([]byte, n*1024) }
	files := map[string][]byte{
		"studio.exe":               kib(10),
		"lib/engine.dll":           kib(5),
		"studio.exe.old":           kib(100),
		".studio.exe.123.old":      kib(100),
		"lib/engine.dll.old":       kib(100),
		"studio.exe.trial":         kib(100),
		"studio.exe.new":           kib(100),
		"lib/.engine.dll.4567.new": kib(100),
		lockName:                   kib(100),
	}
	for name, data := range files {
		p := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, data, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got := installSize(dir); got != 15 {
		t.Errorf("installSize = %d KiB, want 15", got)
	}
}
