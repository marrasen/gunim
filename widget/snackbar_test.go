package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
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
	fingerDrag(w, run, mid, mid.Add(geom.Pt(-200, 0)), 8, time.Second/5, time.Second/5)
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

// A snackbar takes no keyboard focus as it shows, and a screen reader hears it as a status; while one reads the
// window, it stands twice as long.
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
	var found bool
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Role == access.RoleStatus && n.Name == "Note archived" {
			found = true
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	w.Frame(time.Second / 60)
	walk(w.Offscreen().AccessTree().Root)
	if !found {
		t.Error("no status named by the snack's words")
	}
	wait(time.Second)
	if !s.Showing() {
		t.Error("the snackbar went after its own time while a screen reader reads")
	}
	wait(time.Second)
	if s.Showing() {
		t.Error("the snackbar stayed past twice its time")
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
