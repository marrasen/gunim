package install

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

// lockHelper names the environment variable that makes the test binary
// a helper that takes the lock, and lockHelperDir the folder it locks.
const (
	lockHelper    = "GUNIM_TEST_LOCK_HELPER"
	lockHelperDir = "GUNIM_TEST_LOCK_DIR"
)

// TestHelperLock is not a test: run as a child of the tests below, it
// takes the lock as another copy of the program would.
func TestHelperLock(t *testing.T) {
	dir := os.Getenv(lockHelperDir)
	switch os.Getenv(lockHelper) {
	case "write":
		if err := writeUnderLock(dir, 30); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(0)
	case "hold":
		if _, err := lockFiles(context.Background(), dir); err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		fmt.Println("held")
		time.Sleep(time.Minute)
		os.Exit(2)
	default:
		t.Skip("run only by the tests of the lock")
	}
}

// lockChild starts the test binary as a helper that takes the lock on
// dir as mode says.
func lockChild(t *testing.T, mode, dir string) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^TestHelperLock$", "-test.count=1") //nolint:noctx
	cmd.Env = append(os.Environ(), lockHelper+"="+mode, lockHelperDir+"="+dir)
	cmd.Stderr = os.Stderr
	return cmd
}

// writeUnderLock takes the lock on dir n times, and each time writes a
// marker that says who is inside, and checks nobody else came in.
func writeUnderLock(dir string, n int) error {
	marker := filepath.Join(dir, "inside")
	me := strconv.Itoa(os.Getpid())
	for range n {
		unlock, err := lockFiles(context.Background(), dir)
		if err != nil {
			return err
		}
		if raw, err := os.ReadFile(marker); err == nil {
			unlock()
			return fmt.Errorf("process %s is inside the lock with %s", raw, me)
		}
		if err := os.WriteFile(marker, []byte(me), 0o644); err != nil {
			unlock()
			return err
		}
		time.Sleep(2 * time.Millisecond)
		raw, err := os.ReadFile(marker)
		if err != nil || string(raw) != me {
			unlock()
			return fmt.Errorf("process %s came inside the lock with %s", raw, me)
		}
		err = os.Remove(marker)
		unlock()
		if err != nil {
			return err
		}
	}
	return nil
}

// Copies of the program take the lock on one folder in turn: no two are
// inside at once.
func TestTheLockHoldsAcrossProcesses(t *testing.T) {
	was := lockEvery
	lockEvery = 2 * time.Millisecond
	t.Cleanup(func() { lockEvery = was })
	dir := t.TempDir()
	children := make([]*exec.Cmd, 0, 3)
	for range 3 {
		cmd := lockChild(t, "write", dir)
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		children = append(children, cmd)
	}
	if err := writeUnderLock(dir, 30); err != nil {
		t.Error(err)
	}
	for _, cmd := range children {
		if err := cmd.Wait(); err != nil {
			t.Errorf("a child: %v", err)
		}
	}
}

// The lock of a process that ends while it holds it goes with it, so
// the next write takes it at once.
func TestTheLockGoesWithItsProcess(t *testing.T) {
	dir := t.TempDir()
	cmd := lockChild(t, "hold", dir)
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	line, err := bufio.NewReader(out).ReadString('\n')
	if err != nil || line != "held\n" {
		t.Fatalf("the child said %q: %v", line, err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	if unlock, err := lockFiles(ctx, dir); !errors.Is(err, errLocked) {
		if unlock != nil {
			unlock()
		}
		t.Fatalf("lockFiles while another process holds it: %v, want errLocked", err)
	}
	if err := cmd.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	_ = cmd.Wait()
	ctx, cancel = context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	unlock, err := lockFiles(ctx, dir)
	if err != nil {
		t.Fatalf("lockFiles once the holder was killed: %v", err)
	}
	unlock()
	unlock()
}

// An uninstall takes the lock file away while it holds the lock. A
// write that waited on it then locks the one in the folder, not the one
// taken away.
func TestALockTakenAwayIsLockedAgain(t *testing.T) {
	dir := t.TempDir()
	l, err := lockInstall(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	// What another process that waits has open.
	f, held, err := tryLock(filepath.Join(dir, lockName))
	if err != nil || held {
		t.Fatalf("tryLock on a held lock: %v, %v", held, err)
	}
	l.remove()
	if _, err := os.Stat(filepath.Join(dir, lockName)); err == nil {
		t.Error("remove left the lock file")
	}
	if held, err := lockFile(f); err != nil || !held {
		t.Fatalf("the waiter's lock once it was let go: %v, %v", held, err)
	}
	if sameFile(f, filepath.Join(dir, lockName)) {
		t.Error("the waiter takes the file taken away for the lock")
	}
	_ = unlockFile(f)
	_ = f.Close()
	unlock, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, lockName)); err != nil {
		t.Errorf("the lock file is not in the folder: %v", err)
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
	unlock, err := lockFiles(context.Background(), dir)
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()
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
