//go:build linux && !android

package install

import (
	"context"
	"errors"
	"image/color"
	"os"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/widget"
)

// offscreen runs the installer's window on s offscreen, its work's
// reports handled between frames, as serve would.
type offscreen struct {
	t *testing.T
	w *gunim.Window
	r *runner
}

func openOffscreen(t *testing.T, s *Session) *offscreen {
	t.Helper()
	w := gunimtest.New(t, geom.Sz(640, 600), &gunim.Box{})
	r, err := attach(w, s, nil, accentFor(&s.App))
	if err != nil {
		t.Fatal(err)
	}
	o := &offscreen{t: t, w: w, r: r}
	o.frames(10)
	return o
}

// frames draws n frames, taking the work's reports between them.
func (o *offscreen) frames(n int) {
	for range n {
		for more := true; more; {
			select {
			case fn := <-o.r.events:
				fn()
			default:
				more = false
			}
		}
		o.w.Frame(time.Second / 60)
	}
}

// until draws frames until the scene is on page, or fails after 30
// seconds. The work runs on goroutines of its own and syncs files to
// the disk, which on a loaded machine takes seconds.
func (o *offscreen) until(page string) {
	o.t.Helper()
	for deadline := time.Now().Add(30 * time.Second); time.Now().Before(deadline); {
		if o.r.sc.Page == page {
			o.frames(60)
			return
		}
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	o.t.Fatalf("the installer is on %q, not %q (problem %q)", o.r.sc.Page, page, o.r.sc.Problem)
}

// The window takes an install from the welcome to done, with the ring
// and the pages crossing over, and an uninstall from asking to
// removed; what it shows is the scene the work made.
func TestWindowInstallsAndRemoves(t *testing.T) {
	leastWork = 0
	t.Cleanup(func() { leastWork = 1600 * time.Millisecond })
	_, program := testHome(t)
	a := testApp()
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	if o.r.sc.Page != pageWelcome || len(o.r.sc.Offers) != 5 {
		t.Fatalf("opened on %q with %d offers", o.r.sc.Page, len(o.r.sc.Offers))
	}
	ctx := t.Context()
	o.r.handle(ctx, started{Picks: map[string]bool{PickDesktop: true}})
	if o.r.sc.Page != pageWorking {
		t.Fatalf("pressing Install went to %q", o.r.sc.Page)
	}
	o.until(pageDone)
	if _, err := os.Stat(s.Exe); err != nil {
		t.Fatal("done, and the program is not installed:", err)
	}
	o.r.handle(ctx, opened{})
	if s.next != nextOpen {
		t.Error("Open did not leave the installed program to start")
	}

	gone, err := sessionFor(a, program, true)
	if err != nil {
		t.Fatal(err)
	}
	o = openOffscreen(t, gone)
	if o.r.sc.Page != pageRemove {
		t.Fatalf("uninstall opened on %q", o.r.sc.Page)
	}
	o.r.handle(ctx, removed{})
	o.until(pageRemoved)
	if _, err := os.Stat(s.Exe); err == nil {
		t.Fatal("removed, and the program is still there")
	}
}

// A failure shows, and Try Again goes back to the choices.
func TestWindowFailsAndGoesBack(t *testing.T) {
	leastWork = 0
	t.Cleanup(func() { leastWork = 1600 * time.Millisecond })
	_, program := testHome(t)
	a := testApp()
	a.Installed = func(context.Context, Installation) error { return os.ErrPermission }
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	o.r.handle(t.Context(), started{})
	o.until(pageFailed)
	if o.r.sc.Problem == "" {
		t.Error("the failure says nothing")
	}
	o.r.handle(t.Context(), retried{})
	o.until(pageWelcome)
}

// What the two halves say to each other would survive a socket.
func TestWire(t *testing.T) {
	if err := gunim.CheckWire(
		scene{Name: "x", Offers: []Offer{{Key: "k", Label: "l", On: true}}, Mode: Upgrade, Progress: 0.5},
		started{Picks: map[string]bool{"a": true}}, opened{}, ranHere{}, closed{}, retried{}, quitThem{}, removed{Data: true},
	); err != nil {
		t.Fatal(err)
	}
}

// installedOnce installs testApp, and returns a session to install it
// over itself, as a second download does.
func installedOnce(t *testing.T, a App) *Session {
	t.Helper()
	_, program := testHome(t)
	first, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := first.Install(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// fastWatch makes the installer look for closed copies often, and wait
// little for one asked to close.
func fastWatch(t *testing.T) {
	was, wasClose, wasWork := watchEvery, closeWait, leastWork
	watchEvery, closeWait, leastWork = 5*time.Millisecond, 200*time.Millisecond, 0
	t.Cleanup(func() { watchEvery, closeWait, leastWork = was, wasClose, wasWork })
}

// A copy running holds the install up until it closes, and the install
// then goes on by itself.
func TestTheInstallWaitsForTheProgramToClose(t *testing.T) {
	fastWatch(t)
	s := installedOnce(t, testApp())
	o := openOffscreen(t, s)
	var open atomic.Bool
	open.Store(true)
	o.r.running = func() []int {
		if open.Load() {
			return []int{42}
		}
		return nil
	}
	o.r.handle(t.Context(), started{})
	o.until(pageRunning)
	open.Store(false)
	o.until(pageDone)
}

// Asked to, the program closes, with the ring turning meanwhile, and
// the install goes on; one that will not close is said to have stayed.
func TestCloseTheProgramFromTheInstaller(t *testing.T) {
	fastWatch(t)
	var open atomic.Bool
	open.Store(true)
	a := testApp()
	a.Quit = func(context.Context) error { open.Store(false); return nil }
	s := installedOnce(t, a)
	o := openOffscreen(t, s)
	o.r.running = func() []int {
		if open.Load() {
			return []int{42}
		}
		return nil
	}
	o.r.handle(t.Context(), started{})
	o.until(pageRunning)
	o.r.handle(t.Context(), quitThem{})
	if o.r.sc.Page != pageClosing {
		t.Fatalf("asked to close it, the installer is on %q", o.r.sc.Page)
	}
	o.until(pageDone)

	// One that stays open.
	stubborn := testApp()
	stubborn.Quit = func(context.Context) error { return nil }
	s = installedOnce(t, stubborn)
	o = openOffscreen(t, s)
	o.r.running = func() []int { return []int{42} }
	o.r.handle(t.Context(), started{})
	o.until(pageRunning)
	o.r.handle(t.Context(), quitThem{})
	o.until(pageRunning)
	if o.r.sc.Problem == "" {
		t.Fatal("a program that didn't close is not said to have stayed")
	}
	// Cancel still closes the window, and nothing was installed over it.
	o.r.handle(t.Context(), closed{})
	if !o.r.left || o.r.working {
		t.Errorf("Cancel left the window %v, working %v", o.r.left, o.r.working)
	}
}

// Close while the program is set up stops the hook: every frame until
// it has stopped says so, and the window then says the program is
// installed, with its setup undone, in place of closing on it.
func TestCloseStopsTheSetUp(t *testing.T) {
	fastWatch(t)
	_, program := testHome(t)
	a := testApp()
	stopped := make(chan struct{})
	a.Installed = func(ctx context.Context, _ Installation) error {
		<-ctx.Done()
		close(stopped)
		return ctx.Err()
	}
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	o.r.handle(t.Context(), started{})
	for o.r.sc.Step != "Setting it up" {
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	o.r.handle(t.Context(), closed{})
	for i := 0; o.r.working; i++ {
		if i > 2000 {
			t.Fatal("Close did not stop the setup")
		}
		if o.r.sc.Page != pageWorking || o.r.sc.Step != "Stopping" {
			t.Fatalf("frame %d after Close: page %q, step %q; want the work stopping", i, o.r.sc.Page, o.r.sc.Step)
		}
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	<-stopped
	o.until(pageFailed)
	if o.r.left || !strings.Contains(o.r.sc.Problem, "installed") {
		t.Errorf("stopped in its setup, the window left %v, saying %q", o.r.left, o.r.sc.Problem)
	}
}

// Close while an uninstall's hook runs, before anything is taken away,
// stops it, and the window closes once it has stopped.
func TestCloseStopsTheUninstall(t *testing.T) {
	fastWatch(t)
	_, program := testHome(t)
	a := testApp()
	waiting := make(chan struct{})
	a.Uninstalling = func(ctx context.Context, _ Installation) error {
		close(waiting)
		<-ctx.Done()
		return ctx.Err()
	}
	first, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = first.Install(context.Background(), nil, nil); err != nil {
		t.Fatal(err)
	}
	s, err := sessionFor(a, program, true)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	o.r.handle(t.Context(), removed{})
	<-waiting
	o.r.handle(t.Context(), closed{})
	for i := 0; !o.r.left; i++ {
		if i > 2000 {
			t.Fatal("Close did not stop the uninstall")
		}
		if o.r.sc.Page != pageWorking || o.r.sc.Step != "Stopping" {
			t.Fatalf("frame %d after Close: page %q, step %q; want the work stopping", i, o.r.sc.Page, o.r.sc.Step)
		}
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	if _, err = os.Stat(s.Exe); err != nil {
		t.Error("an uninstall stopped before it began took the program:", err)
	}
}

// A hook that will not stop holds the window only until Close is
// pressed again.
func TestASecondCloseLeavesAtOnce(t *testing.T) {
	fastWatch(t)
	_, program := testHome(t)
	a := testApp()
	release := make(chan struct{})
	t.Cleanup(func() { close(release) })
	a.Installed = func(context.Context, Installation) error { <-release; return nil }
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	o.r.handle(t.Context(), started{})
	for o.r.sc.Step != "Setting it up" {
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	o.r.handle(t.Context(), closed{})
	o.frames(5)
	if o.r.left {
		t.Fatal("one Close left the window before the work stopped")
	}
	o.r.handle(t.Context(), closed{})
	if !o.r.left {
		t.Fatal("a second Close did not leave the window")
	}
}

// Close pressed as the work ends, as when the program closed and the
// install went on by itself just before Cancel: what was done shows.
func TestCloseAfterTheWorkEndedShowsWhatWasDone(t *testing.T) {
	fastWatch(t)
	_, program := testHome(t)
	s, err := sessionFor(testApp(), program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	o.r.handle(t.Context(), started{})
	<-o.r.finished
	o.r.handle(t.Context(), closed{})
	o.until(pageDone)
	if o.r.left {
		t.Error("the window closed on an install that was done, saying nothing")
	}
}

// A late answer to an earlier ask to close says nothing of the ask now.
func TestAnEarlierAskToCloseStaysQuiet(t *testing.T) {
	fastWatch(t)
	var open atomic.Bool
	open.Store(true)
	first := make(chan struct{})
	second := make(chan struct{})
	t.Cleanup(func() { close(second) })
	var asks atomic.Int32
	a := testApp()
	a.Quit = func(ctx context.Context) error {
		if asks.Add(1) == 1 {
			<-first
			return errors.New("no answer")
		}
		<-second
		return nil
	}
	var fails atomic.Bool
	a.Installed = func(context.Context, Installation) error {
		if fails.Swap(false) {
			return os.ErrPermission
		}
		return nil
	}
	s := installedOnce(t, a)
	fails.Store(true)
	o := openOffscreen(t, s)
	o.r.running = func() []int {
		if open.Load() {
			return []int{42}
		}
		return nil
	}
	ctx := t.Context()
	o.r.handle(ctx, started{})
	o.until(pageRunning)
	o.r.handle(ctx, quitThem{})
	open.Store(false)
	o.until(pageFailed)
	o.r.handle(ctx, retried{})
	open.Store(true)
	o.r.handle(ctx, started{})
	o.until(pageRunning)
	o.r.handle(ctx, quitThem{})
	close(first)
	for i := range 100 {
		o.frames(1)
		time.Sleep(time.Millisecond)
		if o.r.sc.Page != pageClosing || o.r.sc.Problem != "" {
			t.Fatalf("frame %d after the first ask's late answer: page %q, problem %q", i, o.r.sc.Page, o.r.sc.Problem)
		}
	}
}

// Interrupted, as by Ctrl+C, the window waits for the work to stop
// before serve returns, and says it was interrupted.
func TestAnInterruptWaitsForTheWork(t *testing.T) {
	fastWatch(t)
	_, program := testHome(t)
	a := testApp()
	a.Installed = func(ctx context.Context, _ Installation) error {
		<-ctx.Done()
		time.Sleep(50 * time.Millisecond)
		return ctx.Err()
	}
	s, err := sessionFor(a, program, false)
	if err != nil {
		t.Fatal(err)
	}
	o := openOffscreen(t, s)
	ctx, cancel := context.WithCancel(t.Context())
	o.r.handle(ctx, started{})
	for o.r.sc.Step != "Setting it up" {
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	cancel()
	if err := o.r.serve(ctx); !errors.Is(err, context.Canceled) {
		t.Errorf("interrupted, serve returned %v", err)
	}
	select {
	case <-o.r.finished:
	default:
		t.Error("serve returned with the work still running")
	}
}

// attach registers the installer's views with w, shows s's first page
// there, and returns the application half, ready to serve.
func attach(w *gunim.Window, s *Session, img *paint.Image, accent color.NRGBA) (*runner, error) {
	sc := firstScene(s)
	c, err := mountStage(w, &s.App, img, accent, sc)
	if err != nil {
		return nil, err
	}
	return &runner{s: s, c: c, sc: sc, events: make(chan func(), 16)}, nil
}

// An install over a program that ran starts the new one by itself, with
// the app's own words on the way; one over a program that did not run,
// and an uninstall, leave that to the user.
func TestReopensTheProgramItClosed(t *testing.T) {
	fastWatch(t)
	was := reopenAfter
	reopenAfter = 10 * time.Millisecond
	t.Cleanup(func() { reopenAfter = was })
	// Long, as the program here goes as soon as it is asked.
	closeWait = 10 * time.Second
	plainRights(t)
	var open atomic.Bool
	busy := errors.New("a copy is being written")
	a := testApp()
	a.Reopen = true
	a.Words.Running = "Quit {name}: {count} of it."
	a.Words.NotClosed = func(err error) string {
		if err == nil {
			return "Still there."
		}
		return "Not yet: " + err.Error()
	}
	a.Quit = func(context.Context) error {
		if busy != nil {
			return busy
		}
		open.Store(false)
		return nil
	}
	start := func(running bool) *offscreen {
		open.Store(running)
		o := openOffscreen(t, installedOnce(t, a))
		o.r.running = func() []int {
			if open.Load() {
				return []int{42}
			}
			return nil
		}
		o.r.handle(t.Context(), started{})
		return o
	}

	o := start(true)
	o.until(pageRunning)
	if sc := o.r.sc; sc.RunningWords != a.Words.Running {
		t.Errorf("the running page says %q", sc.RunningWords)
	}
	o.r.handle(t.Context(), quitThem{})
	o.until(pageRunning)
	if o.r.sc.Problem != "Not yet: a copy is being written" {
		t.Errorf("the refusal is said as %q", o.r.sc.Problem)
	}
	if got, want := o.labels(), []string{"Studio Deluxe is running", "Not yet: a copy is being written"}; !slices.Equal(got, want) {
		t.Errorf("after the refusal the window says %q, not %q", got, want)
	}
	busy = nil
	o.r.handle(t.Context(), quitThem{})
	o.until(pageDone)
	for deadline := time.Now().Add(10 * time.Second); !o.r.left && time.Now().Before(deadline); {
		o.frames(1)
		time.Sleep(time.Millisecond)
	}
	if !o.r.left || o.r.s.next != nextOpen {
		t.Errorf("after the install, the window left %v, next %v", o.r.left, o.r.s.next)
	}

	o = start(false)
	o.until(pageDone)
	time.Sleep(5 * reopenAfter)
	o.frames(5)
	if o.r.left || o.r.sc.Reopen || o.r.s.next == nextOpen {
		t.Error("a program that did not run was started by itself")
	}
}

// Closing the window while it says the program starts opens the program
// all the same.
func TestClosingTheLastPageStillReopens(t *testing.T) {
	fastWatch(t)
	plainRights(t)
	a := testApp()
	a.Reopen = true
	var open atomic.Bool
	open.Store(true)
	o := openOffscreen(t, installedOnce(t, a))
	o.r.running = func() []int {
		if open.Load() {
			return []int{42}
		}
		return nil
	}
	was := reopenAfter
	reopenAfter = time.Hour
	t.Cleanup(func() { reopenAfter = was })
	o.r.handle(t.Context(), started{})
	o.until(pageRunning)
	open.Store(false)
	o.until(pageDone)
	o.r.handle(t.Context(), closed{})
	if !o.r.left || o.r.s.next != nextOpen {
		t.Errorf("closed, the window left %v, next %v", o.r.left, o.r.s.next)
	}
}

// A program that refuses to close at once has its reason shown, also
// where the window has drawn nothing of the page between.
func TestShowsARefusalThatComesAtOnce(t *testing.T) {
	fastWatch(t)
	a := testApp()
	a.Quit = func(context.Context) error { return errors.New("a copy is being written") }
	o := openOffscreen(t, installedOnce(t, a))
	o.r.running = func() []int { return []int{42} }
	o.r.handle(t.Context(), started{})
	o.until(pageRunning)
	o.r.handle(t.Context(), quitThem{})
	for o.r.quitting {
		(<-o.r.events)()
	}
	o.frames(60)
	if got := o.labels(); !slices.Contains(got, "It didn't close: a copy is being written") {
		t.Errorf("the window does not say why the program stays, only %q", got)
	}
}

// pageLook asks for the stage the window shows, for a test to read.
type pageLook struct{ see func(*stage) }

// labels are the texts on the page the window shows.
func (o *offscreen) labels() []string {
	o.t.Helper()
	var said []string
	seen := false
	gunim.RegisterPatch(o.w, "gunim.install", func(st *stage, l pageLook, _ *gunim.UI) { l.see(st) })
	if err := o.r.c.Patch("installer", pageLook{see: func(st *stage) {
		seen = true
		for _, n := range st.page.items {
			if l, ok := n.(*widget.Label); ok {
				said = append(said, l.Text)
			}
		}
	}}); err != nil {
		o.t.Fatal(err)
	}
	o.frames(1)
	if !seen {
		o.t.Fatal("the window shows no stage")
	}
	return said
}

// plainRights has the installer run with a user's rights for one test,
// also where the tests run as root.
func plainRights(t *testing.T) {
	was := isElevated
	isElevated = func() bool { return false }
	t.Cleanup(func() { isElevated = was })
}

// The program does not start by itself where a copy runs again already,
// or where it would get an administrator's rights.
func TestReopenStartsNothingItShouldNot(t *testing.T) {
	fastWatch(t)
	plainRights(t)
	was := reopenAfter
	reopenAfter = time.Hour
	t.Cleanup(func() { reopenAfter = was })
	a := testApp()
	a.Reopen = true
	a.Words.Starts = "{name} comes back."
	for _, admin := range []bool{false, true} {
		isElevated = func() bool { return admin }
		var open atomic.Bool
		open.Store(true)
		o := openOffscreen(t, installedOnce(t, a))
		o.r.running = func() []int {
			if open.Load() {
				return []int{42}
			}
			return nil
		}
		o.r.handle(t.Context(), started{})
		o.until(pageRunning)
		open.Store(false)
		o.until(pageDone)
		if o.r.sc.Reopen == admin {
			t.Errorf("as administrator %v, the program starts by itself: %v", admin, o.r.sc.Reopen)
		}
		if got := slices.Contains(o.labels(), "Studio Deluxe comes back."); got == admin {
			t.Errorf("as administrator %v, the window says it starts: %v", admin, got)
		}
		open.Store(true)
		o.r.handle(t.Context(), closed{})
		if !o.r.left || o.r.s.next == nextOpen {
			t.Errorf("as administrator %v, with a copy running, the window left %v, next %v", admin, o.r.left, o.r.s.next)
		}
	}
}

// A Quit that never returns is given up, and one under way ends as the
// user closes the window.
func TestAQuitHasAnEnd(t *testing.T) {
	fastWatch(t)
	was := quitLimit
	t.Cleanup(func() { quitLimit = was })
	for _, leave := range []bool{false, true} {
		quitLimit = 20 * time.Millisecond
		if leave {
			quitLimit = time.Hour
		}
		asked, ended := make(chan struct{}), make(chan struct{})
		a := testApp()
		a.Words.NotClosed = func(error) string { return "" }
		a.Quit = func(ctx context.Context) error {
			close(asked)
			<-ctx.Done()
			close(ended)
			if !leave {
				select {} // faulty: it hears of the end, and stays
			}
			return ctx.Err()
		}
		o := openOffscreen(t, installedOnce(t, a))
		o.r.running = func() []int { return []int{42} }
		o.r.handle(t.Context(), started{})
		o.until(pageRunning)
		o.r.handle(t.Context(), quitThem{})
		<-asked
		if leave {
			o.r.handle(t.Context(), closed{})
		} else {
			o.until(pageRunning)
			if got := o.labels(); !slices.Contains(got, "It didn't close: context deadline exceeded") {
				t.Errorf("after a Quit that hangs, the window says %q", got)
			}
		}
		select {
		case <-ended:
		case <-time.After(10 * time.Second):
			t.Fatalf("closed %v, Quit's context did not end", leave)
		}
	}
}

// A reason too long for the page is cut.
func TestALongReasonIsCut(t *testing.T) {
	if s := "Short, and\nin two lines."; cutReason(s) != s {
		t.Errorf("a short reason became %q", cutReason(s))
	}
	if got := cutReason(strings.Repeat("ord ", 1000)); len(got) > reasonLines*reasonWidth+len("…") || !strings.HasSuffix(got, "ord…") {
		t.Errorf("a long reason became %d bytes: %q", len(got), got)
	}
	if got := cutReason(strings.Repeat("line\n", 30)); strings.Count(got, "\n") != reasonLines-1 {
		t.Errorf("a reason of many lines became %q", got)
	}
}
