package widget

import (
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
