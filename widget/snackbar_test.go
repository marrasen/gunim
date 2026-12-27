package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

type snackIntent struct{ name string }

// snackStage mounts snackbars over a plain page in a phone window, and returns them, the window, the UI's holder and
// a function that waits d in frames of 1/60 s.
func snackStage(t *testing.T, size geom.Size) (*Snackbars, *gunim.Window, *grab, func(time.Duration)) {
	t.Helper()
	s := NewSnackbars(NewLabel("page"))
	w, g, run := phoneStage(t, size, s)
	return s, w, g, func(d time.Duration) { run(max(int(d/(time.Second/60)), 1)) }
}

// A snackbar slides up over the page's bottom, stands for its time, and goes by itself, with no frames asked for
// while it stands still.
func TestASnackbarStandsForItsTimeAndGoes(t *testing.T) {
	s, _, g, wait := snackStage(t, geom.Sz(390, 700))
	s.Show(Snack{Text: "Note archived"}, g.ui)
	wait(time.Second / 2)
	if !s.Showing() || s.card == nil {
		t.Fatal("the snackbar did not show")
	}
	c := s.card.card
	if c.Max.Y > 700-SnackMargin.Get(g.ui.Theme())+1 || c.Max.Y < 600 {
		t.Errorf("card %v, want it at the page's bottom", c)
	}
	if c.Center().X < 194 || c.Center().X > 196 {
		t.Errorf("card %v, want it centred", c)
	}
	if d := s.WakeIn(); d <= 0 || d > SnackFor.Get(g.ui.Theme()) {
		t.Errorf("WakeIn %v while it stands, want the time left", d)
	}
	wait(3 * time.Second)
	if !s.Showing() {
		t.Error("the snackbar went before its time")
	}
	wait(2 * time.Second)
	if s.Showing() || s.card != nil {
		t.Error("the snackbar stayed past its time")
	}
}

// A snack shown while another stands waits until that one has gone.
func TestSnacksWaitTheirTurn(t *testing.T) {
	s, _, g, wait := snackStage(t, geom.Sz(390, 700))
	s.Show(Snack{Text: "one", For: time.Second}, g.ui)
	s.Show(Snack{Text: "two", For: time.Second}, g.ui)
	wait(time.Second / 2)
	if s.card == nil || s.card.snack.Text != "one" || s.Waiting() != 1 {
		t.Fatalf("showing %v with %d waiting, want one with one waiting", s.card, s.Waiting())
	}
	wait(time.Second + time.Second/2)
	if s.card == nil || s.card.snack.Text != "two" || s.Waiting() != 0 {
		t.Fatalf("after the first went, want two showing")
	}
	s.Dismiss(g.ui)
	wait(time.Second)
	if s.card != nil {
		t.Error("Dismiss left the snackbar")
	}
}

// The action runs its callback and takes the snackbar away; a program's key presses it too.
func TestASnackbarsActionSendsItsIntentAndGoes(t *testing.T) {
	s, w, g, wait := snackStage(t, geom.Sz(390, 700))
	var got []gunim.Intent
	s.Show(Snack{Text: "Deleted 2 items", Action: "Undo",
		OnAction: func(*gunim.UI) gunim.Intent { got = append(got, snackIntent{"undo"}); return nil }}, g.ui)
	wait(time.Second / 2)
	a := s.card.action
	if a == nil {
		t.Fatal("no action")
	}
	r, _ := g.ui.Bounds(a)
	tap(w, func(n int) { wait(time.Duration(n) * time.Second / 60) }, r.Center())
	if len(got) != 1 || got[0] != (snackIntent{"undo"}) {
		t.Fatalf("intents %v, want undo", got)
	}
	if s.Showing() {
		t.Error("the snackbar stayed after its action")
	}
	wait(time.Second)
	s.Show(Snack{Text: "Deleted 1 item", Action: "Undo",
		OnAction: func(*gunim.UI) gunim.Intent { got = append(got, snackIntent{"again"}); return nil }}, g.ui)
	wait(time.Second / 2)
	if !s.PressAction(g.ui) || len(got) != 2 || got[1] != (snackIntent{"again"}) {
		t.Errorf("PressAction: intents %v", got)
	}
	if s.PressAction(g.ui) {
		t.Error("PressAction pressed a snackbar on its way out")
	}
}

// A snackbar keeps above the keyboard on the screen.
func TestASnackbarKeepsAboveTheKeyboard(t *testing.T) {
	s, w, g, wait := snackStage(t, geom.Sz(390, 700))
	w.Offscreen().SetKeyboardCover(300)
	s.Show(Snack{Text: "Saved"}, g.ui)
	wait(time.Second / 2)
	if c := s.card.card; c.Max.Y > 400 {
		t.Errorf("card %v under a keyboard from 400", c)
	}
}

// A finger's swipe sideways sends a snackbar away to that side; a short one lets it settle back.
func TestASwipeSendsASnackbarAway(t *testing.T) {
	s, w, g, wait := snackStage(t, geom.Sz(390, 700))
	run := func(n int) { wait(time.Duration(n) * time.Second / 60) }
	s.Show(Snack{Text: "Note archived", For: 10 * time.Second}, g.ui)
	wait(time.Second / 2)
	mid := s.card.card.Center()
	fingerDrag(w, run, mid, mid.Add(geom.Pt(30, 0)), 6, time.Second/5, time.Second/5)
	wait(time.Second / 2)
	if !s.Showing() || s.card.dx.Value() > 1 {
		t.Fatalf("a short swipe: showing %v, aside %v", s.Showing(), s.card.dx.Value())
	}
	// Not so far that the card leaves the point the finger landed on, where the swipe's end goes.
	fingerDrag(w, run, mid, mid.Add(geom.Pt(-180, 0)), 8, time.Second/5, time.Second/5)
	if s.Showing() {
		t.Error("a long swipe left the snackbar")
	}
	if s.card != nil && s.card.dx.Target() >= 0 {
		t.Errorf("swiped left, it goes to %v", s.card.dx.Target())
	}
	wait(time.Second)
	if s.card != nil {
		t.Error("the swiped snackbar stayed")
	}
}

// A snackbar takes no keyboard focus as it shows, and a screen reader hears it as a status, its words once. While one
// reads the window, a snackbar with an action stands until it is used or sent away, and one without stands twice as
// long.
func TestASnackbarIsAStatusAndStandsLongerForAScreenReader(t *testing.T) {
	s, w, g, wait := snackStage(t, geom.Sz(390, 700))
	w.Offscreen().ListenForAccess()
	if !g.ui.ScreenReader() {
		t.Fatal("ScreenReader is false while the window is read")
	}
	s.Show(Snack{Text: "Note archived", Action: "Undo", For: time.Second}, g.ui)
	wait(time.Second / 2)
	if f := g.ui.Focused(); f != nil {
		t.Errorf("focus went to %T", f)
	}
	w.Frame(time.Second / 60)
	heard := 0
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Name == "Note archived" {
			heard++
			if n.Role != access.RoleStatus {
				t.Errorf("the words are heard as %v too", n.Role)
			}
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(w.Offscreen().AccessTree().Root)
	if heard != 1 {
		t.Errorf("a screen reader meets the words %d times, want once", heard)
	}
	wait(time.Minute)
	if !s.Showing() {
		t.Fatal("the snackbar with an action went by itself while a screen reader reads")
	}
	s.Dismiss(g.ui)
	wait(time.Second)
	s.Show(Snack{Text: "Saved", For: time.Second}, g.ui)
	wait(time.Second + time.Second/2)
	if !s.Showing() {
		t.Error("the snackbar went after its own time while a screen reader reads")
	}
	wait(time.Second)
	if s.Showing() {
		t.Error("the snackbar stayed past twice its time")
	}
}

// A press on the action that begins before the time runs out counts, held past it, with a finger and with the
// mouse.
func TestAPressOnASnackbarsActionThatBeganInTimeCounts(t *testing.T) {
	for _, finger := range []bool{true, false} {
		s, w, g, wait := snackStage(t, geom.Sz(390, 700))
		undos := 0
		s.Show(Snack{Text: "Deleted", Action: "Undo", For: time.Second,
			OnAction: func(*gunim.UI) gunim.Intent { undos++; return nil }}, g.ui)
		wait(time.Second - time.Second/10)
		r, _ := g.ui.Bounds(s.card.action)
		p := r.Center()
		if finger {
			touchDown(w, p)
		} else {
			w.Input(input.PointerMove{Pos: p})
			w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1})
		}
		wait(time.Second / 4)
		if finger {
			touchUp(w, p)
		} else {
			w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary})
		}
		wait(time.Second / 30)
		if undos != 1 {
			t.Errorf("finger %v: Undo ran %d times", finger, undos)
		}
	}
}

// Dismiss sends the snackbar away at once, with a press held on its action: the press, let go, runs nothing, and the
// snack waiting shows.
func TestDismissSendsASnackbarAwayWithAPressHeld(t *testing.T) {
	for _, finger := range []bool{true, false} {
		s, w, g, wait := snackStage(t, geom.Sz(390, 700))
		undos := 0
		s.Show(Snack{Text: "Deleted", Action: "Undo", OnAction: func(*gunim.UI) gunim.Intent { undos++; return nil }}, g.ui)
		s.Show(Snack{Text: "Saved"}, g.ui)
		wait(time.Second / 2)
		r, _ := g.ui.Bounds(s.card.action)
		p := r.Center()
		if finger {
			touchDown(w, p)
		} else {
			w.Input(input.PointerMove{Pos: p})
			w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1})
		}
		wait(time.Second / 10)
		s.Dismiss(g.ui)
		if finger {
			touchUp(w, p)
		} else {
			w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary})
		}
		wait(time.Second)
		if undos != 0 || s.card == nil || s.card.snack.Text != "Saved" {
			t.Errorf("finger %v: Undo ran %d times, and the card shows %+v", finger, undos, s.card)
		}
	}
}

// Once the snackbar goes with the keyboard on its action, the keyboard goes back to where it was.
func TestTheKeyboardGoesBackAsASnackbarGoes(t *testing.T) {
	field := NewTextField()
	s := NewSnackbars(Column(field))
	w, g, run := phoneStage(t, geom.Sz(390, 700), s)
	g.ui.Focus(field)
	run(1)
	s.Show(Snack{Text: "Deleted", Action: "Undo"}, g.ui)
	run(30)
	key(w, run, input.KeyTab, 0)
	if g.ui.Focused() != gunim.Node(s.card.action) {
		t.Fatalf("Tab went to %v, not Undo", g.ui.Focused())
	}
	key(w, run, input.KeyEnter, 0)
	run(30)
	if g.ui.Focused() != gunim.Node(field) {
		t.Errorf("the keyboard went to %v, not back to the field", g.ui.Focused())
	}
}

// A notice shown while another stands cuts that one to SnackMin from when it came, and shows next.
func TestANewSnackCutsTheOneShowing(t *testing.T) {
	s, _, g, wait := snackStage(t, geom.Sz(390, 700))
	s.Show(Snack{Text: "one", For: time.Minute}, g.ui)
	wait(time.Second / 4)
	s.Show(Snack{Text: "two", For: time.Minute}, g.ui)
	wait(SnackMin.Get(g.ui.Theme()) + time.Second)
	if s.card == nil || s.card.snack.Text != "two" {
		t.Fatalf("showing %v, want two", s.card)
	}
}

// Lift follows the card in, so a floating button can stand above it, and goes back to 0 as it leaves.
func TestSnackbarsLiftFollowsTheCard(t *testing.T) {
	s, w, g, wait := snackStage(t, geom.Sz(390, 700))
	w.Offscreen().SetKeyboardCover(300)
	if s.Lift() != 0 {
		t.Fatalf("lift %v with no card", s.Lift())
	}
	s.Show(Snack{Text: "Saved", For: time.Second}, g.ui)
	wait(time.Second / 2)
	c := s.card.card
	if want := 400 - c.Min.Y; abs32(s.Lift()-want) > 1 {
		t.Errorf("lift %v, want %v up from the keyboard", s.Lift(), want)
	}
	wait(2 * time.Second)
	if s.Lift() != 0 {
		t.Errorf("lift %v once the card went", s.Lift())
	}
}

// Its parts take a nil UI.
func TestSnackbarsTakeANilUI(t *testing.T) {
	s := NewSnackbars(NewLabel("page"))
	s.Show(Snack{Text: "x"}, nil)
	s.Dismiss(nil)
	if s.PressAction(nil) {
		t.Error("PressAction with nothing showing")
	}
	var u *gunim.UI
	if u.ScreenReader() {
		t.Error("a nil UI has a screen reader")
	}
}

// A snackbar stands on while the keyboard is on its action, and goes a while after the keyboard leaves.
func TestASnackbarStandsWhileItsActionHasTheKeyboard(t *testing.T) {
	s, _, g, wait := snackStage(t, geom.Sz(390, 700))
	s.Show(Snack{Text: "Deleted 2 items", Action: "Undo", For: time.Second}, g.ui)
	wait(time.Second / 4)
	g.ui.Focus(s.card.action)
	wait(3 * time.Second)
	if !s.Showing() {
		t.Fatal("the snackbar went while its action had the keyboard")
	}
	g.ui.Focus(nil)
	wait(snackHold + time.Second/2)
	if s.Showing() {
		t.Error("the snackbar stayed after the keyboard left")
	}
}

// A quick swipe that lands near the card's edge and slides the card from under where it landed still ends: the card
// goes, or comes back to its place, and never stays aside.
func TestASwipeFromNearTheEdgeEnds(t *testing.T) {
	for dist := float32(90); dist <= 140; dist += 10 {
		s, w, g, wait := snackStage(t, geom.Sz(390, 700))
		run := func(n int) { wait(time.Duration(n) * time.Second / 60) }
		s.Show(Snack{Text: "Note archived", For: 10 * time.Second}, g.ui)
		wait(time.Second / 2)
		c := s.card
		at := geom.Pt(c.card.Min.X+60, c.card.Center().Y)
		fingerDrag(w, run, at, at.Add(geom.Pt(dist, 0)), 8, time.Duration(dist)*time.Millisecond*8/9, 0)
		wait(time.Second)
		if s.Showing() && abs32(c.dx.Value()) > 0.5 {
			t.Errorf("a swipe of %v from 60 in left the card %v aside", dist, c.dx.Value())
		}
	}
}
