package widget

import (
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// stageProgress mounts p, with the keyboard, in an offscreen window of 1000 by 600, runs it till it stands, and
// returns the window, its UI and a function that runs frames.
func stageProgress(t *testing.T, p *ProgressDialog) (*gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	w := gunimtest.New(t, geom.Sz(1000, 600), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "busy", func(struct{}) gunim.Node { return p }, nil)
	c := w.Client()
	if err := c.Mount(gunim.Root, "busy", "busy", nil); err != nil {
		t.Fatal(err)
	}
	if err := c.Focus("busy"); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(1)
	u := viewUI(t, w, "busy", run)
	run(90)
	return w, u, run
}

// pressKey presses k on the window and lets it go.
func pressKey(w *gunim.Window, k input.Key) {
	w.Input(input.KeyPress{Key: k})
	w.Input(input.KeyRelease{Key: k})
}

// A progress dialog says what the work is doing, as a busy modal dialog for a screen reader, with the keyboard on
// itself. Its bar runs indeterminate till the app gives a share, then starts there at once and glides to each share
// after. Enter does nothing; the app closes it.
func TestAProgressDialogShowsTheWorkTillTheAppClosesIt(t *testing.T) {
	p := NewProgressDialog("Opening the song")
	p.OnDismiss = Sends("cancelled")
	p.SetStatus("Starting the plugins", nil)
	w, u, run := stageProgress(t, p)
	info := p.Access()
	if info.Role != access.RoleDialog || !info.State.Has(access.StateModal) || !info.State.Has(access.StateBusy) ||
		info.Description != "Starting the plugins" || info.Name != "Opening the song" {
		t.Fatalf("a screen reader hears %+v; want a busy modal dialog named by its title, the status its description", info)
	}
	if u.Focused() != gunim.Node(p) {
		t.Fatalf("the keyboard is on %T; want the dialog itself, so a key pressed out of habit stops nothing", u.Focused())
	}
	if p.Value() != -1 || !p.bar.Indeterminate {
		t.Fatalf("before any share the bar is at %v, indeterminate %v; want unknown", p.Value(), p.bar.Indeterminate)
	}
	p.SetValue(0.3, u)
	if p.bar.Shown() != 0.3 {
		t.Fatalf("the first share shows at %v; want 0.3 at once, with no glide up from empty", p.bar.Shown())
	}
	p.SetValue(0.6, u)
	p.SetCount("3 of 12", u)
	prev := p.bar.Shown()
	for range 60 {
		run(1)
		now := p.bar.Shown()
		if now < prev-0.001 {
			t.Fatalf("the bar went back from %v to %v on its way to 0.6", prev, now)
		}
		prev = now
	}
	if prev < 0.599 || p.Count() != "3 of 12" {
		t.Fatalf("the bar came to %v, the count %q; want 0.6 and 3 of 12", prev, p.Count())
	}
	for _, k := range []input.Key{input.KeyEnter, input.KeyKPEnter} {
		pressKey(w, k)
		run(30)
		if u.Presence(p) != gunim.Present || len(sentNow(w)) != 0 {
			t.Fatalf("%v stopped the work: the dialog is %v", k, u.Presence(p))
		}
	}
	p.Close(u)
	run(1)
	if u.Presence(p) != gunim.Exiting {
		t.Fatalf("closed by the app, the dialog is %v; want leaving", u.Presence(p))
	}
	run(120)
	if _, ok := u.Bounds(p); ok || len(sentNow(w)) != 0 {
		t.Fatal("closed by the app, the dialog is still there, or sent something")
	}
}

// Escape, as a phone's Back, and Cancel stop the work, with OnDismiss's intent.
func TestEscapeAndCancelStopTheWork(t *testing.T) {
	for _, how := range []string{"escape", "cancel"} {
		t.Run(how, func(t *testing.T) {
			p := NewProgressDialog("Exporting")
			p.OnDismiss = Sends("cancelled")
			w, u, run := stageProgress(t, p)
			if how == "escape" {
				pressKey(w, input.KeyEscape)
			} else {
				pressKey(w, input.KeyTab)
				run(1)
				if u.Focused() != gunim.Node(p.Cancel()) {
					t.Fatalf("Tab took the keyboard to %T; want Cancel", u.Focused())
				}
				pressKey(w, input.KeySpace)
				run(30)
			}
			run(1)
			if got := sentNow(w); len(got) != 1 || got[0] != "cancelled" || u.Presence(p) != gunim.Exiting {
				t.Fatalf("sent %v, the dialog %v; want cancelled, leaving", got, u.Presence(p))
			}
		})
	}
}

// With NoCancel there is no Cancel, and Escape does nothing.
func TestAProgressDialogWithNoCancelCannotBeLeft(t *testing.T) {
	p := NewProgressDialog("Saving")
	p.NoCancel = true
	p.OnDismiss = Sends("cancelled")
	w, u, run := stageProgress(t, p)
	if bs := p.Buttons(); len(bs) != 0 {
		t.Fatalf("the dialog shows %d buttons; want none", len(bs))
	}
	pressKey(w, input.KeyEscape)
	pressKey(w, input.KeyEnter)
	run(30)
	if got := sentNow(w); len(got) != 0 || u.Presence(p) != gunim.Present {
		t.Fatalf("sent %v, the dialog %v; want it to stay", got, u.Presence(p))
	}
}

// SetProblem turns the dialog to say what went wrong: it is no longer busy, the panel's height glides to the problem's
// on every frame, and the buttons the app names answer it, Enter the first.
func TestAProgressDialogTurnsToSayWhatWentWrong(t *testing.T) {
	p := NewProgressDialog("Opening the song")
	p.SetStatus("Starting the plugins", nil)
	p.OnAccept, p.OnDismiss = Sends("again"), Sends("leave")
	w, u, run := stageProgress(t, p)
	from := p.height
	p.SetProblem("A plugin would not start.",
		"Reverb 2 stopped as it started. Open the song without it, and it stays off till you turn it on again. "+
			"Or try once more, in case it was the computer being busy.", u)
	p.SetButtons("Try again", "Open without it")
	p.SetButtonShown(p.OK(), true, u)
	info := p.Access()
	if info.State.Has(access.StateBusy) || info.Description != "A plugin would not start." || p.Problem() == "" {
		t.Fatalf("saying what went wrong, a screen reader hears %+v", info)
	}
	heights := make([]float32, 0, 90)
	for range 90 {
		run(1)
		heights = append(heights, p.height)
	}
	to := heights[len(heights)-1]
	if to <= from+10 {
		t.Fatalf("the panel stood %v tall and came to %v; want it taller for the problem's words", from, to)
	}
	prev := from
	for frame, h := range heights {
		if h < prev-0.5 && prev < to {
			t.Fatalf("frame %d: the panel shrank from %v to %v on its way to %v", frame, prev, h, to)
		}
		if h > to*1.05 {
			t.Fatalf("frame %d: the panel swung to %v, past %v", frame, h, to)
		}
		if frame == 0 && h-from > 0.6*(to-from) {
			t.Fatalf("the panel jumped from %v to %v of %v on the first frame", from, h, to)
		}
		prev = h
	}
	pressKey(w, input.KeyEnter)
	run(1)
	if got := sentNow(w); len(got) != 1 || got[0] != "again" {
		t.Fatalf("Enter sent %v; want the first answer", got)
	}
}

// heardThen checks that a screen reader heard want, and nothing else, since before, and then runs n frames of w,
// checking on each that it hears nothing more and that check passes.
func heardThen(t *testing.T, w *gunim.Window, step string, before, n int, check func(frame int), want ...string) {
	t.Helper()
	if got := w.Offscreen().Announced()[before:]; strings.Join(got, "|") != strings.Join(want, "|") {
		t.Fatalf("%s: heard %q, want %q", step, got, want)
	}
	for i := range n {
		was := len(w.Offscreen().Announced())
		w.Frame(time.Second / 60)
		if got := w.Offscreen().Announced()[was:]; len(got) != 0 {
			t.Fatalf("%s, frame %d: heard %q, want nothing more", step, i, got)
		}
		check(i)
	}
}

// A screen reader hears a progress dialog busy while the work runs, with no line of the engine's own, and then how
// the work ended, once, in the dialog's words: done as the app closes it, the problem and the help as the work fails,
// and cancelled as the user cancels it, by Escape or by Cancel. Closing a failed dialog says nothing more.
func TestAScreenReaderHearsHowTheWorkEnds(t *testing.T) {
	for _, end := range []string{"done", "failed", "escape", "cancel"} {
		t.Run(end, func(t *testing.T) {
			p := NewProgressDialog("Exporting")
			p.OnDismiss = Sends("cancelled")
			p.SetStatus("Writing the mix", nil)
			w, u, run := stageProgress(t, p)
			w.Offscreen().ListenForAccess()
			reads := func(step string, busy, there bool) func(int) {
				return func(frame int) {
					t.Helper()
					n := find(w.Offscreen().AccessTree().Root, access.RoleDialog, "Exporting")
					switch {
					case !there:
					case n == nil:
						t.Fatalf("%s, frame %d: a screen reader finds no dialog", step, frame)
					case n.State.Has(access.StateBusy) != busy:
						t.Fatalf("%s, frame %d: the dialog reads %+v, want busy %v", step, frame, n, busy)
					}
				}
			}
			heardThen(t, w, "working", len(w.Offscreen().Announced()), 30, reads("working", true, true))
			before := len(w.Offscreen().Announced())
			switch end {
			case "done":
				p.Close(u)
				heardThen(t, w, "closed", before, 120, reads("closed", true, false), "Exporting, done")
			case "failed":
				p.SetProblem("The disk is full", "Free some room and try again.", u)
				heardThen(t, w, "failed", before, 60, reads("failed", false, true),
					"The disk is full. Free some room and try again.")
				before = len(w.Offscreen().Announced())
				pressKey(w, input.KeyEscape)
				heardThen(t, w, "left after failing", before, 120, reads("left", false, false))
			case "escape":
				pressKey(w, input.KeyEscape)
				heardThen(t, w, "cancelled", before, 120, reads("cancelled", true, false), "Exporting, cancelled")
			case "cancel":
				pressKey(w, input.KeyTab)
				run(1)
				before = len(w.Offscreen().Announced())
				pressKey(w, input.KeySpace)
				heardThen(t, w, "cancelled", before, 120, reads("cancelled", true, false), "Exporting, cancelled")
			}
			if _, ok := u.Bounds(p); ok {
				t.Fatal("the dialog is still there")
			}
		})
	}
}

// The setters work on a dialog not yet mounted, given a nil UI or a live one, and it opens showing what they set.
// Once it starts to close they do nothing, through its fade and after.
func TestAProgressDialogsSettersWaitForItAndStopAfter(t *testing.T) {
	t.Run("before", func(t *testing.T) {
		w := gunimtest.New(t, geom.Sz(1000, 600), nil)
		w.PaintWhenLooked(false)
		p := NewProgressDialog("Opening the song")
		gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return NewLabel("A page") }, nil)
		gunim.RegisterView(w, "busy", func(struct{}) gunim.Node { return p }, nil)
		c := w.Client()
		if err := c.Mount(gunim.Root, "page", "page", nil); err != nil {
			t.Fatal(err)
		}
		run := func(n int) {
			for range n {
				w.Frame(time.Second / 60)
			}
		}
		run(1)
		u := viewUI(t, w, "page", run)
		p.SetStatus("Starting the plugins", u)
		p.SetCount("1 of 3", u)
		p.SetValue(0.5, u)
		p.SetProblem("A plugin would not start.", "Open the song without it.", u)
		if got := w.Offscreen().Announced(); len(got) != 0 {
			t.Fatalf("a dialog not yet open had a screen reader hear %q", got)
		}
		if err := c.Mount(gunim.Root, "busy", "busy", nil); err != nil {
			t.Fatal(err)
		}
		run(1)
		if !p.failing() || p.Problem() != "A plugin would not start." || p.Status() != "Starting the plugins" ||
			p.Count() != "1 of 3" || p.Value() != 0.5 {
			t.Fatalf("opened showing problem %q, status %q, count %q, value %v; want what the setters set",
				p.Problem(), p.Status(), p.Count(), p.Value())
		}
		if !u.Holds(p.failed) || u.Holds(p.working) {
			t.Fatal("the dialog opened with the work under way in it; want the problem alone")
		}
	})
	for _, how := range []string{"closed", "cancelled"} {
		t.Run(how, func(t *testing.T) {
			p := NewProgressDialog("Exporting")
			p.SetStatus("Writing the mix", nil)
			p.SetValue(0.25, nil)
			w, u, run := stageProgress(t, p)
			if how == "closed" {
				p.Close(u)
			} else {
				pressKey(w, input.KeyEscape)
			}
			before := len(w.Offscreen().Announced())
			for frame := range 150 {
				p.SetStatus("Writing the stems", u)
				p.SetCount("2 of 2", u)
				p.SetValue(0.75, u)
				p.SetProblem("The disk is full.", "Free some room.", u)
				p.Close(u)
				if p.Status() != "Writing the mix" || p.Count() != "" || p.Value() != 0.25 || p.failing() {
					t.Fatalf("frame %d: the setters changed a dialog that is %s: status %q, count %q, value %v, "+
						"failing %v", frame, how, p.Status(), p.Count(), p.Value(), p.failing())
				}
				if got := w.Offscreen().Announced()[before:]; len(got) != 0 {
					t.Fatalf("frame %d: a dialog that is %s had a screen reader hear %q", frame, how, got)
				}
				run(1)
			}
			if _, ok := u.Bounds(p); ok {
				t.Fatal("the dialog is still there")
			}
		})
	}
}

// Once the work has failed, Escape closes the dialog through OnDismiss, as in any Dialog, with NoCancel and only OK
// showing too.
func TestEscapeClosesAFailedDialog(t *testing.T) {
	p := NewProgressDialog("Saving")
	p.NoCancel = true
	p.OnAccept, p.OnDismiss = Sends("ok"), Sends("left")
	w, u, run := stageProgress(t, p)
	p.SetProblem("The disk is full.", "", u)
	p.SetButtonShown(p.OK(), true, u)
	run(60)
	if bs := p.Buttons(); len(bs) != 1 || bs[0] != gunim.Node(p.OK()) {
		t.Fatalf("the failed dialog shows %d buttons; want OK alone", len(bs))
	}
	pressKey(w, input.KeyEscape)
	run(1)
	if got := sentNow(w); len(got) != 1 || got[0] != "left" || u.Presence(p) != gunim.Exiting {
		t.Fatalf("Escape sent %v, the dialog %v; want left, leaving", got, u.Presence(p))
	}
}
