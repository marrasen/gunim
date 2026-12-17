//go:build linux && !android

package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// restartEnv makes a copy of the test binary a program of its own, for
// TestAWholeRestart: "<how the old copy takes being asked to end> <the
// file it logs in>".
const restartEnv = "GUNIM_INSTALL_RESTART_TEST"

// restartWindows, set, lets TestAWholeRestart open its windows on the
// display there is. Without it the test opens none, so it never shows
// windows on the desktop of who runs it.
const restartWindows = "GUNIM_INSTALL_WINDOWS"

func TestMain(m *testing.M) {
	if v := os.Getenv(restartEnv); v != "" {
		how, log, _ := strings.Cut(v, " ")
		restartProgram(how, log)
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// restartProgram is the program of TestAWholeRestart: its first copy
// takes an update that is in place already, through the window where
// restartWindows is set, and the copy the restart starts says what it finds.
func restartProgram(how, log string) {
	closeWait, watchEvery, updatedFor = 300*time.Millisecond, 10*time.Millisecond, 50*time.Millisecond
	say := func(format string, args ...any) {
		f, err := os.OpenFile(log, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err != nil {
			panic(err)
		}
		_, _ = fmt.Fprintf(f, format+"\n", args...)
		_ = f.Close()
	}
	if how == "helper" {
		say("helper %d", os.Getpid())
		time.Sleep(time.Minute)
		return
	}
	self, err := os.Executable()
	if err != nil {
		panic(err)
	}
	a := App{Name: "studio", Version: "v2.0.0", NoDesktop: true,
		Dir:  func() (string, error) { return filepath.Dir(self), nil },
		Logf: func(format string, args ...any) { say("log "+format, args...) }}
	if how == "hangs" {
		a.RestartLimit = 600 * time.Millisecond
	}
	if how == "closed" {
		// The user closes the restart's window as it opens.
		restartShows = func(c gunim.Client) { say("window closed"); c.Leave() }
	}
	raw, _ := os.ReadFile(log)
	if !strings.Contains(string(raw), "old ") {
		a.Version = "v1.0.0"
		say("old %d", os.Getpid())
		if how == "hangs" {
			// A copy of itself it started, as for work of its own.
			helper := exec.CommandContext(context.Background(), self)
			helper.Env = append(os.Environ(), restartEnv+"=helper "+log)
			if err := helper.Start(); err != nil {
				panic(err)
			}
		}
		quit := make(chan struct{})
		asked := func() error { say("asked"); close(quit); return nil }
		if os.Getenv(restartWindows) != "" {
			go func() {
				err := gunim.Main(context.Background(), func(app *gunim.App) error {
					w, err := OpenUpdate(context.Background(), app, a, Update{Release: Release{Version: "v2.0.0"}, Ready: true, Quit: asked})
					if err != nil {
						return err
					}
					w.r.events <- func() { w.r.handle(updateNow{}) }
					select {}
				})
				say("no window: %v", err)
			}()
		} else {
			c, err := launchWatched(self, nil, Env+"="+restartPrefix+strconv.Itoa(os.Getpid()))
			if err != nil {
				panic(err)
			}
			if err := c.waits(self); err != nil {
				panic(err)
			}
			_ = asked()
		}
		<-quit
		if how == "hangs" {
			select {}
		}
		time.Sleep(500 * time.Millisecond) // as a program that has work to put away
		say("old ended")
		return
	}
	Run(a)
	// The program itself, started by the restart.
	for _, line := range strings.Split(string(raw), "\n") {
		who, pid, ok := strings.Cut(line, " ")
		if n, err := strconv.Atoi(pid); ok && err == nil {
			if alive, _ := watchProcess(n); alive() {
				say("%s still runs", who)
			}
		}
	}
	say("new runs")
}

// A whole restart, of processes: the old copy starts the new one, which
// waits for it to end, finishes the update and starts the program. One
// that hangs is ended at RestartLimit, with the copy of itself it
// started. Never do both run.
func TestAWholeRestart(t *testing.T) {
	for _, how := range []string{"ends", "closed", "hangs"} {
		t.Run(how, func(t *testing.T) {
			testHome(t)
			dir := t.TempDir()
			exe, log := filepath.Join(dir, "studio"), filepath.Join(t.TempDir(), "log")
			self, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			raw, err := os.ReadFile(self)
			if err != nil {
				t.Fatal(err)
			}
			if err = os.WriteFile(exe, raw, 0o755); err != nil {
				t.Fatal(err)
			}
			if err = (&manifest{ID: "studio", Version: "v1.0.0", Exe: "studio"}).write(dir); err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe)
			cmd.Env = append(os.Environ(), restartEnv+"="+how+" "+log)
			if os.Getenv(restartWindows) == "" {
				cmd.Env = append(cmd.Env, "DISPLAY=", "WAYLAND_DISPLAY=")
			}
			cmd.Stderr = os.Stderr
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			go func() { _ = cmd.Wait() }()
			t.Cleanup(func() {
				pids, _ := running(exe)
				for _, pid := range pids {
					_ = endProcess(pid, func() bool { return true })
				}
			})
			said := ""
			for end := time.Now().Add(30 * time.Second); !strings.Contains(said, "new runs") && !strings.Contains(said, "no window") && time.Now().Before(end); time.Sleep(20 * time.Millisecond) {
				raw, _ := os.ReadFile(log)
				said = string(raw)
			}
			if strings.Contains(said, "still runs") || !strings.HasSuffix(said, "new runs\n") || strings.Contains(said, "old ended") != (how != "hangs") ||
				strings.Contains(said, "window closed") != (how == "closed" && os.Getenv(restartWindows) != "") {
				t.Fatalf("the copies said:\n%s", said)
			}
			if strings.Index(said, "old ended") > strings.Index(said, "new runs") {
				t.Fatalf("the new copy ran before the old one had ended:\n%s", said)
			}
			m, err := readManifest(dir, "studio")
			if err != nil || m == nil || m.Version != "v2.0.0" {
				t.Fatalf("the install's record is %+v, %v", m, err)
			}
		})
	}
}

// testRestarter is a restarter whose program ends once gone is set.
func testRestarter(t *testing.T, a App, gone *atomic.Bool) *restarter {
	t.Helper()
	was := [4]time.Duration{updatedFor, watchEvery, closeWait, endAgain}
	updatedFor, watchEvery, endAgain = 10*time.Millisecond, 5*time.Millisecond, 10*time.Millisecond
	ctx, cancel := context.WithCancel(context.Background())
	r := &restarter{a: a, alive: func() bool { return !gone.Load() }, end: func() error { return errors.New("not set") }}
	t.Cleanup(func() {
		cancel()
		if r.done != nil {
			<-r.done
		}
		updatedFor, watchEvery, closeWait, endAgain = was[0], was[1], was[2], was[3]
	})
	r.start(ctx)
	return r
}

// The window of a restart shows how it goes, and closes once the program
// is up to date. Closed by the user before that, the new copy goes on
// waiting without it, and starts the program.
func TestARestartGoesOnWithoutItsWindow(t *testing.T) {
	for _, closes := range []bool{false, true} {
		t.Run(fmt.Sprint("closes ", closes), func(t *testing.T) {
			a := App{Name: "studio", Version: "v2.0.0"}
			var gone atomic.Bool
			r := testRestarter(t, a, &gone)
			w := gunimtest.New(t, geom.Sz(640, 600), &gunim.Box{})
			c, err := mountStage(w, &a, nil, accentFor(&a), r.scene())
			if err != nil {
				t.Fatal(err)
			}
			served := make(chan struct{})
			ctx, shut := context.WithCancel(t.Context())
			defer func() { shut(); <-served }()
			go func() { defer close(served); _ = r.serve(ctx, c) }()
			frames := func(until func() bool) {
				t.Helper()
				for end := time.Now().Add(5 * time.Second); !until(); {
					if time.Now().After(end) {
						t.Fatalf("waited five seconds, on %q", r.scene().Page)
					}
					w.Frame(time.Second / 60)
					time.Sleep(time.Millisecond)
				}
			}
			n := 0
			frames(func() bool { n++; return n > 40 })
			if page := r.scene().Page; page != pageRestarting {
				t.Fatalf("waiting, the window is on %q", page)
			}
			if closes {
				shut()
				<-served
				time.Sleep(50 * time.Millisecond)
				select {
				case <-r.done:
					t.Fatal("closing the window ended the wait")
				default:
				}
			}
			gone.Store(true)
			<-r.done
			if !r.free || r.scene().Page != pageUpdated {
				t.Fatalf("the program may start: %v, on %q", r.free, r.scene().Page)
			}
		})
	}
}

// The window of a restart that never opened keeps nothing from waiting,
// and an old copy that cannot be ended is waited for past the limit.
func TestARestartNeverStartsBesideTheOldCopy(t *testing.T) {
	var gone atomic.Bool
	var logs atomic.Int32
	a := App{Name: "studio", Version: "v2.0.0", RestartLimit: 10 * time.Millisecond,
		Logf: func(string, ...any) { logs.Add(1) }}
	r := testRestarter(t, a, &gone)
	time.Sleep(150 * time.Millisecond)
	select {
	case <-r.done:
		t.Fatal("it went on with the old copy running")
	default:
	}
	if logs.Load() != 1 {
		t.Fatalf("that it could not end the old copy was logged %d times", logs.Load())
	}
	gone.Store(true)
	<-r.done
	if !r.free {
		t.Fatal("the program may not start")
	}
}

// Only a copy of the program is ended for a restart.
func TestEndCopyLeavesOtherPrograms(t *testing.T) {
	other := exec.CommandContext(t.Context(), "sleep", "60")
	if err := other.Start(); err != nil {
		t.Skip(err)
	}
	t.Cleanup(func() { _ = other.Process.Kill(); _ = other.Wait() })
	alive, done := watchProcess(other.Process.Pid)
	defer done()
	self := filepath.Join(t.TempDir(), "studio")
	if err := endCopy(other.Process.Pid, self, alive); err == nil || !alive() {
		t.Fatalf("another program was ended (%v)", err)
	}
	for at, want := range map[string]bool{
		self: true, self + ".old": true, filepath.Join(filepath.Dir(self), ".studio.123.old"): true,
		self + "2": false, filepath.Join(t.TempDir(), "studio"): false, filepath.Join(filepath.Dir(self), ".other.123.old"): false,
	} {
		if got := copyOf(at, self); got != want {
			t.Errorf("copyOf(%s) = %v", at, got)
		}
	}
	copied := runStandIn(t, self)
	alive, done = watchProcess(copied.Process.Pid)
	defer done()
	until(t, func() bool { at, _ := programAt(copied.Process.Pid); return copyOf(at, self) })
	if err := endCopy(copied.Process.Pid, self, alive); err != nil {
		t.Fatal(err)
	}
	until(t, func() bool { return !alive() })
}

// A second copy started for the same restart leaves it to the first. A
// lock file left as the computer lost power holds nothing, whatever
// process has the number in it now.
func TestOneCopyWaitsForTheRestart(t *testing.T) {
	self := filepath.Join(t.TempDir(), "studio")
	if err := os.WriteFile(restartLock(self), []byte(strconv.Itoa(os.Getppid())), 0o644); err != nil {
		t.Fatal(err)
	}
	unlock, ok := lockRestart(self)
	if !ok {
		t.Fatal("a lock left behind keeps the restart from going on")
	}
	if _, second := lockRestart(self); second {
		t.Fatal("a second copy waits too")
	}
	clearRestart(self)
	if _, err := os.Stat(restartLock(self)); err != nil {
		t.Fatal("a lock that is held was taken away")
	}
	unlock()
	if _, err := os.Stat(restartLock(self)); err == nil {
		t.Fatal("the lock file stays")
	}
	if err := os.WriteFile(restartLock(self), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	clearRestart(self)
	if _, err := os.Stat(restartLock(self)); err == nil {
		t.Fatal("a lock file left behind stays")
	}
}

// readyUpdate is the window of a release in place, with what it told.
func readyUpdate(t *testing.T, quit func() error) (*gunim.Window, *updater, *[]error) {
	t.Helper()
	dir := t.TempDir()
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: "http://127.0.0.1:1"}, UpdateKey: testKey,
		Logf: func(string, ...any) {}}
	var failed []error
	w, r := offscreenUpdate(t, a, Update{Release: Release{Version: "v2.0.0"}, Ready: true, Quit: quit,
		Failed: func(err error) { failed = append(failed, err) }}, pageUpdate)
	return w, r, &failed
}

// A release that does not start leaves the program running, and the
// window says so: one that cannot be started, and one that ends at once.
func TestAReleaseThatDoesNotStartLeavesTheProgram(t *testing.T) {
	for name, start := range map[string]func() (*newCopy, error){
		"cannot start": func() (*newCopy, error) { return nil, os.ErrPermission },
		"ends at once": func() (*newCopy, error) {
			return launchWatched("/bin/false", nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			w, r, failed := readyUpdate(t, func() error { t.Error("the program was asked to end"); return nil })
			r.launch = func(string, []string, ...string) (*newCopy, error) { return start() }
			r.handle(updateNow{})
			until(t, func() bool { updateFrames(w, r, 1); return r.sc.Page == pageFailed })
			if len(*failed) != 1 || !errors.Is((*failed)[0], ErrNotStarted) || r.left || r.taken.Load() {
				t.Fatalf("told %v, left %v", *failed, r.left)
			}
		})
	}
}

// A program that will not end takes its new copy with it: that one would
// wait on, and start the program again whenever the user quits it.
func TestAProgramThatWillNotEndStopsItsNewCopy(t *testing.T) {
	w, r, failed := readyUpdate(t, func() error { return errors.New("unsaved work") })
	ended := 0
	r.launch = func(exe string, _ []string, _ ...string) (*newCopy, error) {
		return &newCopy{end: func() { ended++ }}, os.WriteFile(restartLock(exe), nil, 0o644)
	}
	r.handle(updateNow{})
	until(t, func() bool { updateFrames(w, r, 1); return r.sc.Page == pageFailed })
	if ended != 1 || len(*failed) != 1 || !errors.Is((*failed)[0], ErrNotEnded) {
		t.Fatalf("the new copy was ended %d times, told %v", ended, *failed)
	}
}

// While the program is busy the window says why and takes no press, and
// offers the update again once it is not. Busy since the download began,
// it does not restart.
func TestABusyProgramIsNotRestarted(t *testing.T) {
	w, r, _ := readyUpdate(t, func() error { return nil })
	why := "A disk is being written."
	r.u.Busy = func() string { return why }
	r.launch = func(string, []string, ...string) (*newCopy, error) {
		t.Error("a busy program was restarted")
		return nil, nil
	}
	r.handle(updateNow{})
	updateFrames(w, r, 3)
	if r.sc.Held != why || r.sc.Page != pageUpdate || r.taken.Load() {
		t.Fatalf("held by %q, on %q", r.sc.Held, r.sc.Page)
	}
	r.restart()
	updateFrames(w, r, 3)
	if r.sc.Page != pageUpdate {
		t.Fatalf("downloaded while busy, the window is on %q", r.sc.Page)
	}
	why = ""
	started := 0
	r.launch = func(string, []string, ...string) (*newCopy, error) { started++; return nil, nil }
	r.handle(updateNow{})
	until(t, func() bool { updateFrames(w, r, 1); return r.left })
	if started != 1 {
		t.Fatalf("started %d copies", started)
	}
}

// The program quitting while a release downloads stops the download, and
// puts nothing in place; Closed hears the window went.
func TestQuittingDuringADownload(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio")
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey}
	rel, _, err := Check(context.Background(), a)
	if err != nil {
		t.Fatal(err)
	}
	closed := make(chan struct{})
	_, r := offscreenUpdate(t, a, Update{Release: rel, Quit: func() error { return nil }, Closed: func() { close(closed) }}, pageUpdate)
	ctx, quit := context.WithCancel(context.Background())
	r.ctx = ctx
	r.launch = func(string, []string, ...string) (*newCopy, error) {
		t.Error("the release was started")
		return nil, nil
	}
	// The staging waits here, as a slow download does, until the program
	// has quit.
	stageMu.Lock()
	go func() { _ = r.serve() }()
	r.events <- func() { r.handle(updateNow{}) }
	until(t, func() bool { return (&UpdateWindow{r: r}).Working() })
	quit()
	<-closed
	stageMu.Unlock()
	time.Sleep(50 * time.Millisecond)
	if raw, _ := os.ReadFile(exe); string(raw) != "one" {
		t.Fatalf("the program holds %q", raw)
	}
	if (&UpdateWindow{r: r}).Working() {
		t.Fatal("a closed window says it works")
	}
}

// With SignedNotes, the notes of a release no update key signed are left
// out.
func TestSignedNotes(t *testing.T) {
	srv := fakeGitHub(t,
		release{tag: "v1.2.0", notes: "twelve", files: map[string][]byte{asset("1.2.0"): []byte("c")}},
		release{tag: "v1.1.0", notes: "eleven", files: map[string][]byte{"elsewhere": []byte("b")}},
	)
	a := App{Name: "studio", Version: "v1.0.0", Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey, SignedNotes: true}
	read := func() []string {
		notes, err := WhatsNew(t.Context(), a, "v1.0.0", "v1.2.0")
		if err != nil {
			t.Fatal(err)
		}
		got := make([]string, 0, len(notes))
		for _, n := range notes {
			got = append(got, n.Version)
		}
		return got
	}
	if got := read(); !slices.Equal(got, []string{"v1.2.0"}) {
		t.Fatalf("the notes are those of %v", got)
	}
	a.UpdateKey = "AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA="
	if got := read(); len(got) != 0 {
		t.Fatalf("signed with another key, the notes are those of %v", got)
	}
}

// The App's own words take the place of the defaults, with their names
// put in, and the log keeps an error as it is.
func TestUpdateWords(t *testing.T) {
	a := App{Name: "studio", Version: "v1.0.0", RestartLimit: time.Minute}
	a.Words.Update = UpdateWords{Title: "{name} {version} is out, after {from}",
		Version: func(v string) string { return strings.TrimSuffix(strings.TrimPrefix(v, "v"), ".0") },
		Problem: func(err error) string {
			if errors.Is(err, ErrUnsigned) {
				return "Not ours."
			}
			return ""
		}}
	sc := updateScene(&a, pageUpdate, "v1.0.0", "v2.0.0")
	if got := sc.say(sc.Words.Title); got != "studio 2.0 is out, after 1.0" {
		t.Errorf("the title is %q", got)
	}
	if got := sc.say(sc.Words.Update); got != "Update Now" {
		t.Errorf("the button says %q", got)
	}
	if !strings.Contains(sc.Words.RunningText, "still closing") {
		t.Errorf("with a limit, a slow copy is said to be %q", sc.Words.RunningText)
	}
	if got := a.problem(unsigned("x")) + a.problem(errors.New("y")); got != "Not ours.y" {
		t.Errorf("the problems say %q", got)
	}
	var logs []string
	a.Logf = func(f string, args ...any) { logs = append(logs, fmt.Sprintf(f, args...)) }
	_, r := offscreenUpdate(t, a, Update{}, pageUpdate)
	r.failed(unsigned("the raw reason"))
	if !slices.Equal(logs, []string{"update: the raw reason"}) || r.sc.Problem != "Not ours." {
		t.Errorf("logged %q, and said %q", logs, r.sc.Problem)
	}
}

// The program hears that it would not end for the update, with the
// window closed by then too.
func TestAFailureIsToldWithTheWindowClosed(t *testing.T) {
	asked, answer := make(chan struct{}), make(chan struct{})
	_, r, _ := readyUpdate(t, func() error { close(asked); <-answer; return errors.New("unsaved work") })
	told := make(chan error, 1)
	r.u.Failed = func(err error) { told <- err }
	r.launch = func(string, []string, ...string) (*newCopy, error) { return nil, nil }
	ctx, shut := context.WithCancel(t.Context())
	r.ctx = ctx
	go func() { _ = r.serve() }()
	r.events <- func() { r.handle(updateNow{}) }
	<-asked
	shut()
	<-r.gone
	close(answer)
	if err := <-told; !errors.Is(err, ErrNotEnded) {
		t.Fatalf("told %v", err)
	}
}

// Notes past the limit are left out, the oldest first.
func TestNotesLimit(t *testing.T) {
	notes := []ReleaseNotes{{Version: "v3", Notes: "1234"}, {Version: "v2", Notes: "5678"}, {Version: "v1", Notes: "9"}}
	for limit, want := range map[int]int{0: 3, 3: 0, 4: 1, 8: 2, 9: 3} {
		if got := limitNotes(notes, limit); len(got) != want {
			t.Errorf("%d bytes give %d releases, want %d", limit, len(got), want)
		}
	}
}

// A release the program was told of goes in by itself once the user
// chooses that, and its wait counts from when it was told.
func TestAReleaseToldOfGoesInOnceTheUserChoosesThat(t *testing.T) {
	was := updateEvery
	updateEvery = 5 * time.Millisecond
	t.Cleanup(func() { updateEvery = was })
	dir := t.TempDir()
	exe := filepath.Join(dir, "studio")
	if err := os.WriteFile(exe, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := (&manifest{ID: "studio", Version: "v1.0.0", Exe: "studio", Updates: UpdatesNotify}).write(dir); err != nil {
		t.Fatal(err)
	}
	srv := fakeGitHub(t, release{tag: "v2.0.0", files: map[string][]byte{asset("2.0.0"): []byte("two")}})
	told, placed := make(chan Release, 100), make(chan Release, 100)
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: srv.URL}, UpdateKey: testKey,
		UpdateFirst: time.Millisecond, UpdateAge: time.Millisecond,
		Available: func(r Release) { told <- r }, Updated: func(r Release) { placed <- r }}
	ctx, stop := context.WithCancel(t.Context())
	ended := make(chan struct{})
	go func() { defer close(ended); keepUpToDate(ctx, a) }()
	defer func() { stop(); <-ended }()
	<-told
	if _, err := os.Stat(seenPath(exe)); err != nil {
		t.Errorf("when the release was first seen is not kept: %v", err)
	}
	time.Sleep(50 * time.Millisecond)
	if len(told) != 0 || len(placed) != 0 {
		t.Fatalf("told of %d more times, and %d put in place", len(told), len(placed))
	}
	if err := SetUpdates(a, UpdatesInstall); err != nil {
		t.Fatal(err)
	}
	select {
	case r := <-placed:
		if r.Version != "v2.0.0" {
			t.Fatalf("put %s in place", r.Version)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the release it was told of never went in")
	}
	time.Sleep(50 * time.Millisecond)
	if len(placed) != 0 {
		t.Error("it went in again")
	}
}
