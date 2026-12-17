//go:build linux && !android

package install

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
)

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

// A program that restarts itself is asked to once the release is in
// place, and nothing is started here. The window closes as it returns.
func TestTheProgramRestartsItself(t *testing.T) {
	w, r, failed := readyUpdate(t, nil)
	r.launch = func(string, []string, ...string) (func(), error) {
		t.Error("a copy was started")
		return nil, nil
	}
	asked, answer := make(chan struct{}), make(chan error)
	r.u.Restart = func() error { asked <- struct{}{}; return <-answer }
	r.handle(updateNow{})
	<-asked
	updateFrames(w, r, 3)
	if r.sc.Page != pageRestarting || !r.taken.Load() || r.left {
		t.Fatalf("restarting, the window is on %q", r.sc.Page)
	}
	// It could not: the program goes on, and the window offers the restart
	// again, with why.
	answer <- errors.New("no such file")
	until(t, func() bool { updateFrames(w, r, 1); return r.sc.Page == pageUpdate })
	if len(*failed) != 1 || r.sc.Problem != "no such file" || !r.sc.Ready || r.taken.Load() {
		t.Fatalf("told %v, and the window says %q", *failed, r.sc.Problem)
	}
	r.handle(updateNow{})
	<-asked
	answer <- nil
	until(t, func() bool { updateFrames(w, r, 1); return r.left })
	if len(*failed) != 1 || r.sc.Problem != "" {
		t.Fatalf("told %v, and the window says %q", *failed, r.sc.Problem)
	}
}

// A program that will not end takes its new copy with it: that one would
// wait on, and start the program again whenever the user quits it.
func TestAProgramThatWillNotEndStopsItsNewCopy(t *testing.T) {
	w, r, failed := readyUpdate(t, func() error { return errors.New("unsaved work") })
	pid := 0
	r.launch = func(string, []string, ...string) (func(), error) {
		p, err := launchProcess("/bin/sleep", []string{"60"})
		if err != nil {
			return nil, err
		}
		pid = p.Pid
		return func() { _ = p.Kill(); _, _ = p.Wait() }, nil
	}
	r.handle(updateNow{})
	until(t, func() bool { updateFrames(w, r, 1); return r.sc.Page == pageFailed })
	if alive, _ := watchProcess(pid); alive() || len(*failed) != 1 || r.sc.Problem != "studio didn't close: unsaved work" {
		t.Fatalf("the window says %q, told %v", r.sc.Problem, *failed)
	}
}

// The page about the program passes its hooks on to the release it finds.
func TestAboutHasTheHooksOfAnUpdate(t *testing.T) {
	dir := t.TempDir()
	a := App{Name: "studio", Version: "v1.0.0", Dir: func() (string, error) { return dir, nil },
		Updates: GitHub{Repo: "marrasen/studio", API: "http://127.0.0.1:1"}, UpdateKey: testKey, Logf: func(string, ...any) {}}
	w, r := offscreenUpdate(t, a, Update{}, pageAbout)
	r.about = &About{Ready: "v2.0.0", Restart: func() error { t.Error("restarted while busy"); return nil },
		Busy: func() string { return "Busy." }}
	r.found(Release{Version: "v2.0.0"})
	updateFrames(w, r, 2)
	r.handle(updateNow{})
	updateFrames(w, r, 2)
	if r.sc.Held != "Busy." || !r.sc.Restart || !r.sc.Ready {
		t.Fatalf("held by %q, restarts %v, ready %v", r.sc.Held, r.sc.Restart, r.sc.Ready)
	}
}

// While the program is busy the window says why and takes no press, and
// offers the update again once it is not. Busy since the download began,
// it does not restart.
func TestABusyProgramIsNotRestarted(t *testing.T) {
	w, r, _ := readyUpdate(t, func() error { return nil })
	why := "A disk is being written."
	r.u.Busy = func() string { return why }
	r.launch = func(string, []string, ...string) (func(), error) {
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
	r.launch = func(string, []string, ...string) (func(), error) { started++; return nil, nil }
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
	r.launch = func(string, []string, ...string) (func(), error) {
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
	a := App{Name: "studio", Version: "v1.0.0"}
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
	if got := a.problem(unsigned("x")) + a.problem(errors.New("y")); got != "Not ours.y" {
		t.Errorf("the problems say %q", got)
	}
	var logs []string
	a.Logf = func(f string, args ...any) { logs = append(logs, fmt.Sprintf(f, args...)) }
	_, r := offscreenUpdate(t, a, Update{}, pageUpdate)
	r.failedOn(pageFailed, unsigned("the raw reason"))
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
	r.launch = func(string, []string, ...string) (func(), error) { return func() {}, nil }
	ctx, shut := context.WithCancel(t.Context())
	r.ctx = ctx
	gone := make(chan struct{})
	go func() { defer close(gone); _ = r.serve() }()
	r.events <- func() { r.handle(updateNow{}) }
	<-asked
	shut()
	<-gone
	close(answer)
	if err := <-told; err == nil || !strings.Contains(err.Error(), "unsaved work") {
		t.Fatalf("told %v", err)
	}
}

// Notes past the limit are left out, the oldest first, and the newest is
// cut when it alone is longer.
func TestNotesLimit(t *testing.T) {
	notes := []ReleaseNotes{{Version: "v3", Notes: "12å"}, {Version: "v2", Notes: "5678"}, {Version: "v1", Notes: "9"}}
	for limit, want := range map[int]string{0: "12å 5678 9", 3: "12", 4: "12å", 8: "12å 5678", 9: "12å 5678 9"} {
		var got []string
		for _, n := range limitNotes(notes, limit) {
			got = append(got, n.Notes)
		}
		if s := strings.Join(got, " "); s != want {
			t.Errorf("%d bytes give %q, want %q", limit, s, want)
		}
	}
	// A source that lists no other releases is held to it too.
	a := App{Name: "studio", Version: "v1.0.0", Updates: oneRelease{Version: "v2.0.0", Notes: "12345"}, NotesLimit: 3}
	if got, err := WhatsNew(t.Context(), a, "v1.0.0", "v2.0.0"); err != nil || len(got) != 1 || got[0].Notes != "123" {
		t.Errorf("a source with one release gives %+v, %v", got, err)
	}
}

// oneRelease is a source with only a newest release.
type oneRelease Release

func (o oneRelease) Latest(context.Context) (Release, error) { return Release(o), nil }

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
