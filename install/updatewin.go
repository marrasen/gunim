package install

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/markdown"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// An update the user takes in the installer's window. The program
// running opens it with [ShowUpdate] when a newer release is out: what
// the releases since its own changed, and Update Now. The release
// downloads with its progress shown, and the program restarts into it.
// Its new copy starts first, with Env saying which process it replaces,
// and opens the same window: it waits for the program to end, finishes
// the update, says the program is up to date, and runs it. A program
// updated by itself, with no window, says so on its next start, and
// [ShowWhatsNew] shows what the update brought.

// The pages of an update.
const (
	pageUpdate     = "update"     // what's new, and update now?
	pageNotes      = "notes"      // what the last update brought
	pageRestarting = "restarting" // the program closes and starts again
	pageUpdated    = "updated"    // the new release runs
	pageAbout      = "about"      // the program, what its releases changed, and a check for updates
)

// restartPrefix starts Env's value for the copy an update starts in the
// place of the program running: "restart:<pid>", the process it waits
// for to end.
const restartPrefix = "restart:"

// updateHeight is how tall the window of an update is: taller than the
// installer's, for the notes.
const updateHeight = 660

// noteGap is the space between the line by an update's buttons and them.
var noteGap = theme.Length("install.note.gap", 12)

// Update is a newer release a program offers the user in the
// installer's window, as [App.Available] and [App.Updated] tell of one.
type Update struct {
	Release Release
	// Ready says the release is in place already, as App.Updated tells:
	// the window offers the restart into it alone.
	Ready bool
	// Exe is the program the release replaces: "" for the installed
	// one, or the path of a copy that is not installed and updates
	// itself where it is, as [StageTo] does.
	Exe string
	// Quit asks the program to end, for the restart into the release,
	// once its new copy has started; the new copy waits for it to end,
	// and says so. It runs on a goroutine of its own, and an error says
	// the program will not end. Nil, the window offers no restart, and
	// the release starts the next time the program does, as it does where
	// Quit fails: then the new copy is ended again.
	Quit func() error
	// Busy, when set, says why the program cannot restart now, in words
	// for the user, as "A disk is being written. Wait until it is done.",
	// and "" when it can. The window shows them, and offers neither the
	// update nor the restart meanwhile. It asks again several times a
	// second, and before the restart, so Busy must be quick.
	Busy func() string
	// Failed, when set, hears why the update did not go through, as the
	// window tells the user: [ErrUnsigned], [ErrMismatch],
	// [ErrNotStarted], [ErrNotEnded], or what a download failed with.
	// The user may try again in the window.
	Failed func(error)
	// Closed, when set, hears once that the window has closed, however it
	// did. Both run on a goroutine of the window's, and Failed may still
	// come after Closed, as when the user closes the window while the
	// program is asked to end.
	Closed func()
}

// ErrNotStarted is what an update fails with when the release it put in
// place did not start, and ErrNotEnded when the program would not end for
// it. The program goes on, and the release starts the next time it does.
var (
	ErrNotStarted = errors.New("install: the new release did not start")
	ErrNotEnded   = errors.New("install: the program did not end")
)

// UpdateWindow is the window of an update, open.
type UpdateWindow struct{ r *updater }

// ToFront brings the window to the front, as when the user asks for the
// update again.
func (w *UpdateWindow) ToFront() { w.r.c.ToFront() }

// Working reports whether the user has taken the update: it downloads, or
// the program restarts into it. Closing the window stops a download.
func (w *UpdateWindow) Working() bool { return w.r.taken.Load() }

// ShowUpdate opens the installer's window on app for u, in a's look,
// and serves it in the background until it closes or ctx ends: what the
// releases after this one changed, up to u's, and Update Now, or
// Restart Now for a release in place already. The release downloads
// with its progress shown, and then the program restarts into it.
func ShowUpdate(ctx context.Context, app *gunim.App, a App, u Update) error {
	_, err := OpenUpdate(ctx, app, a, u)
	return err
}

// OpenUpdate is [ShowUpdate], and returns the window, for a program that
// brings it back rather than opening another.
func OpenUpdate(ctx context.Context, app *gunim.App, a App, u Update) (*UpdateWindow, error) {
	if err := a.check(); err != nil {
		return nil, err
	}
	if !supported {
		// No installer here to wait for the program to end: the
		// release starts the next time the program does.
		u.Quit = nil
	}
	sc := updateScene(&a, pageUpdate, a.Version, u.Release.Version)
	sc.Ready, sc.Restart = u.Ready, u.Quit != nil
	if u.Busy != nil && u.Quit != nil {
		sc.Held = u.Busy()
	}
	c, err := openStage(app, &a, sc.say(sc.Words.Window), updateHeight, sc)
	if err != nil {
		return nil, err
	}
	r := newUpdater(a, c, sc)
	r.u = u
	r.start(ctx, a.Version, u.Release.Version)
	return &UpdateWindow{r: r}, nil
}

// ShowWhatsNew opens a window on app, in a's look, with what the
// releases after version from changed, up to this one, as after an
// update, and serves it in the background until it closes or ctx ends.
func ShowWhatsNew(ctx context.Context, app *gunim.App, a App, from string) error {
	if err := a.check(); err != nil {
		return err
	}
	sc := updateScene(&a, pageNotes, from, a.Version)
	c, err := openStage(app, &a, sc.say(sc.Words.WhatsNewWindow), updateHeight, sc)
	if err != nil {
		return err
	}
	newUpdater(a, c, sc).start(ctx, from, a.Version)
	return nil
}

// About is how the window [ShowAbout] opens takes a newer release it
// finds: as [Update] does, by the program's Quit, and in place of Exe.
type About struct {
	Quit func() error
	Exe  string
	// Ready is the version of a release in place already, waiting for
	// the next start, as [App.Updated] told of it: found again, it is
	// offered for the restart alone, as [Update.Ready] does. A release
	// put in place on the installed program is noticed without it.
	Ready string
}

// ShowAbout opens a window on app about the program a describes, in the
// installer's look, and serves it in the background until it closes or
// ctx ends: its name, version and maker, what each of its releases
// changed, and Check for Updates. The check runs with the window open,
// and says how it went there; a newer release turns the window to it, to
// update now as [ShowUpdate] does.
func ShowAbout(ctx context.Context, app *gunim.App, a App, o About) error {
	if err := a.check(); err != nil {
		return err
	}
	sc := updateScene(&a, pageAbout, "", a.Version)
	sc.Description = a.Description
	c, err := openStage(app, &a, "About "+a.Name, updateHeight, sc)
	if err != nil {
		return err
	}
	r := newUpdater(a, c, sc)
	r.about = &o
	r.start(ctx, "", a.Version)
	return nil
}

// updatedFrom is the version the update finished as this program
// started replaced.
var updatedFrom string

// UpdatedFrom is the version an update replaced, on the first start of
// the release it put in place by itself, and "" otherwise: for a program
// to say it was updated, and offer [ShowWhatsNew]. An update taken
// through [ShowUpdate] showed what was new before it began, and says
// nothing here.
func UpdatedFrom() string { return updatedFrom }

// updateScene is the scene of an update's window on page, from version
// from to version to.
func updateScene(a *App, page, from, to string) scene {
	return scene{
		Name: a.Name, Version: a.said(to), Have: a.said(from), Words: a.updateSays(), Links: a.NotesLinks,
		Publisher: a.Publisher, Mode: Upgrade, Page: page, System: runtime.GOOS,
		Quit: a.Quit != nil, Updating: true, NotesLoading: page == pageUpdate || page == pageNotes,
	}
}

// updater is the application half of an update's window.
type updater struct {
	a      App
	u      Update
	c      gunim.Client
	sc     scene
	logged logged
	// ctx ends the window, and events are the work's reports, run on
	// serve's goroutine.
	ctx    context.Context
	events chan func()
	// working says the download runs, stopWork stops it, and leaving
	// that Close stopped it, and the window closes once it has.
	working, leaving bool
	// taken says the update runs, for [UpdateWindow.Working].
	taken    atomic.Bool
	stopWork context.CancelFunc
	// launch starts the new copy, and pid is this process; a test sets
	// them.
	launch func(exe string, args []string, env ...string) (*newCopy, error)
	// others counts the other copies of the program at exe running; see
	// otherCopies.
	others func(exe string) int
	pid    int
	// left says the window was left; a test reads it. gone closes once
	// serve has ended.
	left bool
	gone chan struct{}
	// about is how a newer release the page about the program finds is
	// taken, on that page.
	about *About
	// check asks for the newest release; a test sets it.
	check func(ctx context.Context, a App) (Release, bool, error)
}

func newUpdater(a App, c gunim.Client, sc scene) *updater {
	return &updater{a: a, c: c, sc: sc, events: make(chan func(), 16), gone: make(chan struct{}), launch: launchWatched, others: otherCopies, pid: os.Getpid(), check: Check}
}

// start serves the window, and reads the notes of the releases after
// from up to to.
func (r *updater) start(ctx context.Context, from, to string) {
	r.ctx = ctx
	go func() { _ = r.serve() }()
	r.readNotes(from, to)
}

func (r *updater) show() {
	r.logged.log(r.a.logf, "update", r.sc)
	_ = r.c.Update("installer", r.sc)
}

func (r *updater) leave() {
	r.left = true
	r.c.Leave()
}

// send runs fn on serve's goroutine, unless the window has closed.
func (r *updater) send(fn func()) {
	select {
	case r.events <- fn:
	case <-r.ctx.Done():
	}
}

func (r *updater) serve() error {
	if r.u.Closed != nil {
		defer r.u.Closed()
	}
	defer close(r.gone)
	defer r.taken.Store(false)
	var look <-chan time.Time
	if r.u.Busy != nil {
		t := time.NewTicker(watchEvery)
		defer t.Stop()
		look = t.C
	}
	for {
		select {
		case <-look:
			if r.sc.Page == pageUpdate {
				r.held()
			}
		case <-r.ctx.Done():
			r.c.Leave()
			return r.ctx.Err()
		case fn := <-r.events:
			fn()
		case ev, ok := <-r.c.Intents():
			if !ok {
				if r.stopWork != nil {
					r.stopWork()
				}
				return nil
			}
			r.handle(ev.Intent)
		}
	}
}

// held asks whether the program can restart now, shows why not, and
// reports whether it cannot.
func (r *updater) held() bool {
	if r.u.Busy == nil || r.u.Quit == nil {
		return false
	}
	if why := r.u.Busy(); why != r.sc.Held {
		r.sc.Held = why
		r.show()
	}
	return r.sc.Held != ""
}

func (r *updater) handle(in gunim.Intent) {
	switch in := in.(type) {
	case closed:
		if r.working {
			if r.leaving {
				r.leave()
				return
			}
			r.leaving = true
			r.stopWork()
			r.sc.Step = "Stopping"
			r.show()
			return
		}
		r.leave()
	case updateNow:
		if r.working || r.sc.Page != pageUpdate || r.held() {
			return
		}
		// Other copies running would go on as the release before: the
		// user is told, and the next press goes ahead.
		if r.sc.Others == 0 {
			if n := r.others(r.target()); n > 0 {
				r.sc.Others = n
				r.show()
				return
			}
		}
		r.updateNow()
	case retried:
		r.sc.Page, r.sc.Problem = pageUpdate, ""
		r.show()
	case checkNow:
		if r.sc.Page != pageAbout || r.sc.Checking {
			return
		}
		r.checkNow()
	case markdown.Link:
		openLink(r.c, in.URL)
	}
}

// readNotes reads what the releases after from changed, up to to, in
// the background, and shows them.
func (r *updater) readNotes(from, to string) {
	go func() {
		notes, err := WhatsNew(r.ctx, r.a, from, to)
		r.send(func() {
			r.sc.NotesLoading = false
			if err != nil {
				r.sc.NotesErr = r.a.problem(err)
				r.note(&r.logged.notes, r.sc.NotesErr, "reading what's new", err)
			} else {
				r.sc.Notes = joinNotes(notes, r.a.said)
			}
			r.show()
		})
	}()
}

// checkNow asks for the newest release, with the window open, and says
// how it went there; a newer one turns the window to it.
func (r *updater) checkNow() {
	r.sc.Checking, r.sc.Trouble, r.sc.Status = true, false, "Checking for updates…"
	r.show()
	check := r.check
	go func() {
		rel, newer, err := check(r.ctx, r.a)
		r.send(func() {
			r.sc.Checking = false
			switch {
			case err != nil:
				r.sc.Trouble, r.sc.Status = true, "Couldn't check: "+r.a.problem(err)
			case newer && r.about != nil:
				r.found(rel)
				return
			case !IsRelease(r.a.Version):
				r.sc.Status = "The newest release is " + strings.TrimPrefix(rel.Version, "v") + "; this build is none."
			default:
				r.sc.Status = r.a.Name + " is up to date."
			}
			r.show()
		})
	}()
}

// found turns the window to the newer release rel, to update now.
func (r *updater) found(rel Release) {
	r.u = Update{Release: rel, Quit: r.about.Quit, Exe: r.about.Exe, Ready: r.inPlace(rel)}
	if !supported {
		r.u.Quit = nil
	}
	r.sc.Page, r.sc.Status = pageUpdate, ""
	r.sc.Have, r.sc.Version = r.a.said(r.a.Version), r.a.said(rel.Version)
	r.sc.Ready, r.sc.Restart = r.u.Ready, r.u.Quit != nil
	r.sc.NotesLoading, r.sc.Notes, r.sc.NotesErr = true, "", ""
	r.show()
	r.readNotes(r.a.Version, rel.Version)
}

// inPlace reports whether rel waits in place already for the next
// start: as the program said, or, for the installed one, as the trial
// the update left beside it says, or the install, which a start of rel
// finished while this program still ran. Stage refuses such a release.
func (r *updater) inPlace(rel Release) bool {
	if r.about.Ready != "" && r.about.Ready == rel.Version {
		return true
	}
	if r.about.Exe != "" {
		return false
	}
	dir, err := r.a.dir()
	if err != nil {
		return false
	}
	if m, err := readManifest(dir, r.a.id()); err == nil && m != nil && !newerThanInstalled(rel, m.Version) {
		return true
	}
	t, ok := readTrial(filepath.Join(dir, r.a.exe()))
	return ok && t.Version == rel.Version
}

// joinNotes is the notes of releases, newest first, as one document,
// each under its version, as said says it.
func joinNotes(notes []ReleaseNotes, said func(string) string) string {
	var b strings.Builder
	for i, n := range notes {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString("## " + said(n.Version) + "\n\n")
		if body := strings.TrimSpace(n.Notes); body != "" {
			b.WriteString(body)
		} else {
			b.WriteString("_No notes._")
		}
	}
	return b.String()
}

// updateNow downloads the release and puts it in place, showing how far
// it has got, and then restarts into it.
func (r *updater) updateNow() {
	r.taken.Store(true)
	if r.u.Ready {
		r.restart()
		return
	}
	ctx, stop := context.WithCancel(r.ctx)
	r.working, r.leaving, r.stopWork = true, false, stop
	r.sc.Page, r.sc.Step, r.sc.Progress, r.sc.Problem = pageWorking, "Starting", 0, ""
	r.show()
	go func() {
		defer stop()
		report := func(p Progress) {
			r.send(func() {
				if r.working && !r.leaving {
					r.sc.Step, r.sc.Progress = p.Step, p.Done
					r.show()
				}
			})
		}
		var err error
		if r.u.Exe == "" {
			err = stageReporting(ctx, r.a, r.u.Release, report)
		} else {
			err = stageToReporting(ctx, r.a, r.u.Release, r.u.Exe, report)
		}
		r.send(func() {
			r.working = false
			switch {
			case r.leaving:
				r.leave()
			case err != nil:
				r.failed(err)
			default:
				r.u.Ready, r.sc.Ready = true, true
				r.sc.Progress = 1
				r.restart()
			}
		})
	}()
}

// target is the program the update replaces.
func (r *updater) target() string {
	if r.u.Exe != "" {
		return r.u.Exe
	}
	dir, err := r.a.dir()
	if err != nil {
		return ""
	}
	return filepath.Join(dir, r.a.exe())
}

// othersLine says other copies of the program are running, which the
// update would leave on the release before.
func othersLine(sc scene) string {
	if sc.Others == 1 {
		return sc.say(sc.Words.OtherCopy)
	}
	return strings.ReplaceAll(sc.say(sc.Words.OtherCopies), "{count}", strconv.Itoa(sc.Others))
}

// restart starts the release put in place, which waits for this
// program to end, and asks the program to end once the release runs.
// Without a way to end it, the window says the release starts next time;
// while the program is busy, it waits for the user to ask again.
func (r *updater) restart() {
	if r.u.Quit == nil || r.held() {
		r.taken.Store(false)
		r.sc.Page = pageUpdate
		r.show()
		return
	}
	exe := r.target()
	r.sc.Page = pageRestarting
	r.show()
	clearRestart(exe)
	started, err := r.launch(exe, os.Args[1:], Env+"="+restartPrefix+strconv.Itoa(r.pid))
	if err != nil {
		r.failed(fmt.Errorf("%w: %w", ErrNotStarted, err))
		return
	}
	quit := r.u.Quit
	go func() {
		// The program ends only once the release runs and waits for it:
		// one that cannot start would leave the user with neither.
		err := started.waits(exe)
		if err == nil {
			if err = quit(); err != nil {
				// Left to wait, it would start the program again whenever
				// the user next quits it, or end it at RestartLimit.
				started.stop()
				err = fmt.Errorf("%w: %w", ErrNotEnded, err)
			}
		}
		select {
		case <-r.gone:
			// The user closed the window meanwhile: the program hears all
			// the same.
			if err != nil {
				r.a.logf("update: %v", err)
				if r.u.Failed != nil {
					r.u.Failed(err)
				}
			}
			return
		default:
		}
		r.send(func() {
			if err != nil {
				r.failed(err)
				return
			}
			r.leave()
		})
	}()
}

// failed shows err, in the program's words, and tells the program.
func (r *updater) failed(err error) {
	r.taken.Store(false)
	r.sc.Page, r.sc.Problem = pageFailed, r.a.problem(err)
	r.note(&r.logged.problem, r.sc.Problem, "", err)
	r.show()
	if r.u.Failed != nil {
		r.u.Failed(err)
	}
}

// note logs err as it is where the window says it in the program's own
// words, shown, and keeps show from logging those.
func (r *updater) note(logged *string, shown, what string, err error) {
	if shown == err.Error() {
		return
	}
	if what != "" {
		what += ": "
	}
	r.a.logf("update: %s%v", what, err)
	*logged = shown
}

// openLink opens the web page at addr, a link in the notes, in the
// browser: https alone.
func openLink(c gunim.Client, addr string) {
	if u, err := url.Parse(addr); err != nil || u.Scheme != "https" {
		return
	}
	go func() { _ = c.OpenLink(addr) }()
}

// restartPID is the process an update's new copy replaces, from Env's
// value, and false when the value says no such thing.
func restartPID(env string) (int, bool) {
	v, ok := strings.CutPrefix(env, restartPrefix)
	if !ok {
		return 0, false
	}
	pid, err := strconv.Atoi(v)
	return pid, err == nil && pid > 0
}

// notesBox is the card that holds what an update changed: a line while
// the notes are read, and then the notes, scrolling.
type notesBox struct {
	card *widget.Card
	// of is what the card shows, so it changes only when that does.
	of string
}

func newNotesBox(sc scene) *notesBox {
	b := &notesBox{}
	b.set(sc)
	return b
}

// state is what of sc the box shows.
func notesState(sc scene) string {
	switch {
	case sc.NotesLoading:
		return "loading"
	case sc.NotesErr != "":
		return "err:" + sc.NotesErr
	}
	return "notes:" + sc.Notes
}

func (b *notesBox) set(sc scene) {
	b.of = notesState(sc)
	var in gunim.Node
	switch {
	case sc.NotesLoading:
		in = center(soft(sc.say(sc.Words.ReadingNotes)))
	case sc.NotesErr != "":
		l := soft(strings.ReplaceAll(sc.say(sc.Words.NotesFailed), "{problem}", sc.NotesErr))
		l.Color = failInk
		in = l
	case strings.TrimSpace(sc.Notes) == "":
		in = center(soft(sc.say(sc.Words.NoNotes)))
	default:
		v := markdown.New(sc.Notes)
		v.Links = sc.Links
		sv := widget.NewScroll(v)
		// The bar would lie over the ends of the lines.
		sv.Gutter = true
		in = sv
	}
	b.card = widget.NewCard(in)
}

// show shows sc's notes, when they changed.
func (b *notesBox) show(sc scene, u *gunim.UI) {
	if notesState(sc) != b.of {
		old := b.card
		b.set(sc)
		u.Remove(old)
		u.Insert(b, b.card)
	}
}

// Children implements [gunim.Composite].
func (b *notesBox) Children() []gunim.Node { return []gunim.Node{b.card} }

// Layout implements [gunim.Node].
func (b *notesBox) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	k.Layout(gunim.Tight(c.Max))
	k.Place(geom.Point{})
	return c.Max
}

// Paint implements [gunim.Node].
func (b *notesBox) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// updatePage fills p, a page of an update, as sc says.
func updatePage(p *page, sc scene) {
	switch sc.Page {
	case pageUpdate:
		w := sc.Words
		title, sub := w.Title, w.Subtitle
		if sc.Ready {
			title, sub = w.ReadyTitle, ""
			if !sc.Restart {
				sub = w.ReadyLater
			}
		}
		heading(p, sc.say(title), sc.say(sub))
		if sc.Others > 0 {
			// Updated, they would go on as the release before.
			l := say(p, othersLine(sc))
			l.Color = failInk
		}
		p.notes = newNotesBox(sc)
		p.fill = p.notes
		p.add(20, p.notes)
		if sc.Ready && !sc.Restart {
			p.foot = footer(nil, closeButton(w.Close))
			break
		}
		act := widget.NewButton(w.Update)
		if sc.Ready {
			act.Label = w.Restart
		}
		if sc.Others > 0 {
			act.Label = w.Anyway
		}
		act.Label = sc.say(act.Label)
		act.Kind = widget.ButtonPrimary
		act.Disabled = sc.Held != ""
		act.OnClick = widget.Sends(updateNow{})
		foot := footer(closeButton(w.Later), act)
		// What the press does, or why it cannot be pressed now, stands by
		// the buttons.
		line := sc.Held
		if line == "" && sc.Restart {
			line = sc.say(w.Note)
		}
		if line != "" {
			l := soft(line)
			if sc.Held != "" {
				l.Color = failInk
			}
			col := widget.Column(l, foot)
			col.Cross = widget.CrossStretch
			col.Gap = noteGap
			foot = col
		}
		p.foot = foot
	case pageAbout:
		heading(p, sc.Name, versionLine(sc))
		if sc.Description != "" {
			say(p, sc.Description)
		}
		p.notes = newNotesBox(sc)
		p.fill = p.notes
		p.add(20, p.notes)
		status := soft(sc.Status)
		status.Size = smallSize
		status.Align = text.AlignStart
		if sc.Trouble {
			status.Color = failInk
		}
		p.status, p.trouble = status, sc.Trouble
		check := widget.NewButton("Check for Updates")
		check.OnClick = widget.Sends(checkNow{})
		check.Disabled = sc.Checking
		p.check = check
		done := closeButton("Close")
		done.Kind = widget.ButtonPrimary
		p.foot = footer(status, check, done)
	case pageNotes:
		sub := sc.Words.WhatsNewVersion
		if sc.Have != "" {
			sub = sc.Words.WhatsNewSubtitle
		}
		heading(p, sc.say(sc.Words.WhatsNewTitle), sc.say(sub))
		p.notes = newNotesBox(sc)
		p.fill = p.notes
		p.add(20, p.notes)
		p.foot = footer(nil, closeButton(sc.Words.Close))
	case pageRestarting:
		heading(p, sc.say(sc.Words.Restarting), "")
		say(p, sc.say(sc.Words.RestartingText))
		p.foot = footer(closeButton(sc.Words.Hide))
	case pageUpdated:
		// It opens by itself in a moment: a button to open it sooner
		// would only race it.
		heading(p, sc.say(sc.Words.Updated), sc.say(sc.Words.UpdatedSubtitle))
		say(p, sc.say(sc.Words.UpdatedText))
	}
}
