package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
)

// The restart of a program into an update. Its new copy waits for the one
// it replaces to end, finishes the update and starts the program. The
// window only shows that: closed, or never opened, it changes nothing, as
// the program was asked to end already, and without the new copy the user
// would be left with none.

// newCopy is the copy of the program an update started.
type newCopy struct {
	// ended gets how it ended, once it has, and end ends it.
	ended <-chan error
	end   func()
}

// launch starts the program at exe with args, on its own, with env added
// to this program's environment.
func launch(exe string, args []string, env ...string) error {
	cmd := detached(exe, args, env...)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}

// launchWatched is [launch], and returns the copy it started.
func launchWatched(exe string, args []string, env ...string) (*newCopy, error) {
	cmd := detached(exe, args, env...)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	ended := make(chan error, 1)
	go func() { ended <- cmd.Wait() }()
	return &newCopy{ended: ended, end: func() { _ = cmd.Process.Kill() }}, nil
}

// startWait is how long a new copy is given to say it waits for the
// program, before the program is asked to end all the same.
var startWait = 10 * time.Second

// waits returns once the copy, of the program at exe, waits for this one
// to end, and an error when it ended before that.
func (c *newCopy) waits(exe string) error {
	if c == nil {
		return nil
	}
	over := time.After(startWait)
	t := time.NewTicker(20 * time.Millisecond)
	defer t.Stop()
	for {
		if _, err := os.Stat(restartLock(exe)); err == nil {
			return nil
		}
		select {
		case err := <-c.ended:
			if err != nil {
				return fmt.Errorf("%w: %w", ErrNotStarted, err)
			}
			// It left the restart to another copy, or is a program that
			// does not wait.
			return nil
		case <-over:
			return nil
		case <-t.C:
		}
	}
}

// stop ends the copy, for a program that goes on after all.
func (c *newCopy) stop() {
	if c != nil {
		c.end()
	}
}

// restarted is the run of the copy an update started in place of the
// program running as process pid: it waits until pid has ended, finishes
// the update, and starts the program as itself, showing it in the
// installer's window. It returns the exit status.
func restarted(a App, self string, pid int) int {
	unlock, ok := lockRestart(self)
	if !ok {
		// Another copy waits for the program already, as when the user
		// asked for the restart twice: it starts the program.
		return 0
	}
	defer unlock()
	alive, done := watchProcess(pid)
	defer done()
	dir, err := a.dir()
	r := &restarter{
		a: a, self: self, installed: err == nil && samePath(self, filepath.Join(dir, a.exe())),
		alive: alive, end: func() error { return endCopy(pid, self, alive) },
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	r.start(ctx)
	err = gunim.Main(ctx, func(app *gunim.App) error {
		sc := r.scene()
		c, err := openStage(app, &a, sc.say(sc.Words.Window), 600, sc)
		if err != nil {
			return err
		}
		if restartShows != nil {
			restartShows(c)
		}
		return r.serve(ctx, c)
	})
	if err != nil && !errors.Is(err, driver.ErrNoDriver) && !errors.Is(err, context.Canceled) {
		a.logf("install: the window of the restart: %v", err)
	}
	// Whatever became of the window, the program starts only once the one
	// before it has ended and the update is finished.
	<-r.done
	if !r.free || ctx.Err() != nil {
		return 0
	}
	var env []string
	if !r.installed {
		// A copy that is not installed runs as it is, with no installer.
		env = []string{Env + "=skip"}
	}
	// On Windows, another program, as a virus scanner, may hold the file
	// for a moment.
	for range launchTries {
		if err = launch(self, os.Args[1:], env...); err == nil {
			return 0
		}
		time.Sleep(launchEvery)
	}
	a.logf("install: starting %s: %v", self, err)
	return 1
}

// restartShows, when set, hears that the window of a restart has opened,
// as the tests close it.
var restartShows func(gunim.Client)

// How many times the new copy tries to start the program, and how far
// apart.
const (
	launchTries = 10
	launchEvery = 500 * time.Millisecond
)

// restarter waits for the program an update replaces to end, and finishes
// the update.
type restarter struct {
	a    App
	self string
	// installed says self is the installed program, whose update is
	// finished here.
	installed bool
	// alive reports whether the program still runs, and end ends it.
	alive func() bool
	end   func() error

	// done closes once the work has ended, and free says then that the
	// program has ended, and the new one may start.
	done chan struct{}
	free bool

	// sc is what the window shows, under mu, and changed hears that it
	// did. The work never waits for the window.
	mu      sync.Mutex
	sc      scene
	changed chan struct{}
}

var (
	// updatedFor is how long the window says the program is up to date
	// before it closes by itself.
	updatedFor = 1800 * time.Millisecond
	// endAgain is how long after a try to end the program the next one is.
	endAgain = 5 * time.Second
)

// start starts the work.
func (r *restarter) start(ctx context.Context) {
	r.sc = updateScene(&r.a, pageRestarting, "", r.a.Version)
	r.changed, r.done = make(chan struct{}, 1), make(chan struct{})
	go r.work(ctx)
}

func (r *restarter) scene() scene {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.sc
}

// set changes what the window shows.
func (r *restarter) set(change func(sc *scene)) {
	r.mu.Lock()
	change(&r.sc)
	r.mu.Unlock()
	select {
	case r.changed <- struct{}{}:
	default:
	}
}

func (r *restarter) work(ctx context.Context) {
	defer close(r.done)
	if !r.wait(ctx) {
		return
	}
	r.free = true
	if r.installed {
		r.set(func(sc *scene) {
			sc.Page, sc.Step, sc.Progress = pageWorking, "Finishing the update", 0
		})
		// Not stopped with ctx: half an update is worse than waiting for
		// the rest.
		err := adoptReporting(context.WithoutCancel(ctx), r.a, r.self, func(p Progress) {
			r.set(func(sc *scene) { sc.Progress = p.Done })
		})
		if err != nil {
			// The program is in place, and runs; its next start tries
			// again.
			r.a.logf("install: finishing the update to %s: %v", r.a.Version, err)
		}
	}
	r.set(func(sc *scene) { sc.Page, sc.Progress = pageUpdated, 1 })
}

// wait waits for the program to end, says so when it is slow to, and ends
// it past the App's RestartLimit. It reports false when ctx ended first.
func (r *restarter) wait(ctx context.Context) bool {
	t := time.NewTicker(watchEvery)
	defer t.Stop()
	slow := time.After(closeWait)
	var over <-chan time.Time
	if r.a.RestartLimit > 0 {
		over = time.After(r.a.RestartLimit)
	}
	said := ""
	for r.alive() {
		select {
		case <-ctx.Done():
			return false
		case <-slow:
			r.set(func(sc *scene) {
				if sc.Page == pageRestarting {
					sc.Page, sc.Running = pageRunning, 1
				}
			})
		case <-over:
			if err := r.end(); err != nil && err.Error() != said {
				said = err.Error()
				r.a.logf("install: ending the copy of %s the update replaces: %v", r.a.Name, err)
			}
			over = time.After(endAgain)
		case <-t.C:
		}
	}
	return true
}

// serve shows the work in the window c until it closes.
func (r *restarter) serve(ctx context.Context, c gunim.Client) error {
	var leave <-chan time.Time
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-r.changed:
			sc := r.scene()
			_ = c.Update("installer", sc)
			if sc.Page == pageUpdated && leave == nil {
				leave = time.After(updatedFor)
			}
		case <-leave:
			c.Leave()
		case ev, ok := <-c.Intents():
			if !ok {
				return nil
			}
			switch ev.Intent.(type) {
			case closed:
				c.Leave()
			case quitThem:
				r.quitOld(ctx)
			}
		}
	}
}

// quitOld asks the program to end once more, as the user asked.
func (r *restarter) quitOld(ctx context.Context) {
	if r.a.Quit == nil || r.scene().Page != pageRunning {
		return
	}
	r.set(func(sc *scene) { sc.Page, sc.Problem = pageRestarting, "" })
	go func() {
		if err := r.a.Quit(ctx); err != nil {
			r.set(func(sc *scene) {
				if sc.Page == pageRestarting {
					sc.Page, sc.Problem = pageRunning, "It didn't close: "+r.a.problem(err)
				}
			})
		}
	}()
}

// endWait is how long a process ended at once is given to go.
const endWait = 2 * time.Second

// endCopy ends the process pid, the copy of the program at self that an
// update replaces, and the copies of itself it started, which go first:
// where one cannot be ended, pid is left running, and so waited for. A
// process that is not a copy of the program is never ended.
func endCopy(pid int, self string, alive func() bool) error {
	if !alive() {
		return nil
	}
	if at, ok := programAt(pid); !ok || !copyOf(at, self) {
		return fmt.Errorf("process %d is not a copy of %s", pid, self)
	}
	for _, kid := range childrenOf(pid) {
		if kid == os.Getpid() {
			continue
		}
		runs, done := watchProcess(kid)
		at, ok := programAt(kid)
		if !ok || !copyOf(at, self) {
			done()
			continue
		}
		err := endProcess(kid, runs)
		for over := time.Now().Add(endWait); err == nil && runs(); time.Sleep(10 * time.Millisecond) {
			if time.Now().After(over) {
				err = errors.New("it did not end")
			}
		}
		done()
		if err != nil {
			return fmt.Errorf("process %d, which it started: %w", kid, err)
		}
	}
	return endProcess(pid, alive)
}

// copyOf reports whether the program file at is the program at self, or
// one an update moved aside from there; see moveAside.
func copyOf(at, self string) bool {
	at, self = resolve(at), resolve(self)
	if samePath(at, self) || samePath(at, self+".old") {
		return true
	}
	base := filepath.Base(at)
	return samePath(filepath.Dir(at), filepath.Dir(self)) &&
		strings.HasPrefix(base, "."+filepath.Base(self)+".") && strings.HasSuffix(base, ".old")
}

// restartLock is the file a copy that waits for the program at exe to end
// holds a lock on. It is there only while one does, but for one left as
// the computer lost power.
func restartLock(exe string) string { return exe + ".restarting" }

// clearRestart takes away a lock file left behind for the program at exe,
// so that one there says a new copy waits.
func clearRestart(exe string) {
	if f, held, err := tryLock(restartLock(exe), false); err == nil {
		if held {
			_ = os.Remove(restartLock(exe))
			_ = unlockFile(f)
		}
		_ = f.Close()
	}
}

// lockRestart keeps other copies an update starts for the program at
// self from waiting for it too, and reports false when one does already;
// unlock lets the next one. The lock is the system's, which goes when its
// process does, so a file left behind says nothing of who holds it.
func lockRestart(self string) (unlock func(), ok bool) {
	path := restartLock(self)
	for range 10 {
		f, held, err := tryLock(path, true)
		switch {
		case err != nil && !openBusy(err):
			// It cannot be kept: the restart goes on, unguarded.
			return func() {}, true
		case err != nil:
		case held && sameFile(f, path):
			return func() {
				_ = os.Remove(path)
				_ = unlockFile(f)
				_ = f.Close()
			}, true
		default:
			_ = f.Close()
		}
		time.Sleep(20 * time.Millisecond)
	}
	return nil, false
}
