package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// alertStage mounts a page in a window of size, opens d over it, and lets it arrive.
func alertStage(t *testing.T, size geom.Size, d *AlertDialog) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	w, g, run := phoneStage(t, size, Column(NewTextField(), alertPage()))
	g.ui.Insert(g.ui.Root(), d)
	run(40)
	return w, g, run
}

// The dialog fades and grows in, on every frame, and a tap on a button runs OnButton with its place and closes it.
func TestAnAlertDialogArrivesAndItsButtonsAnswer(t *testing.T) {
	d := deleteDialog()
	pressed := -1
	d.OnButton = func(i int, _ *gunim.UI) gunim.Intent {
		pressed = i
		return nil
	}
	w, g, run := phoneStage(t, geom.Sz(412, 700), alertPage())
	g.ui.Insert(g.ui.Root(), d)
	last := float32(0)
	for f := range 40 {
		run(1)
		v := d.in.Value()
		if f == 0 && v > 0.9 {
			t.Fatal("the dialog jumped in")
		}
		if v < last-1e-3 && last < 1 {
			t.Fatalf("frame %d: the dialog went back from %v to %v", f, last, v)
		}
		last = v
	}
	r, _ := g.ui.Bounds(d.buttons[1])
	tap(w, run, r.Center())
	run(40)
	if pressed != 1 {
		t.Fatalf("a tap on Delete ran OnButton(%d)", pressed)
	}
	if _, ok := g.ui.Bounds(d); ok {
		t.Fatal("the dialog stays after Delete")
	}
}

// Enter presses the main button; Escape and a tap on the shade cancel, and NoCancel keeps the tap from it.
func TestAnAlertDialogsKeysAndShade(t *testing.T) {
	for _, c := range []struct {
		name     string
		act      func(w *gunim.Window, run func(int))
		noCancel bool
		button   int
		dismiss  bool
	}{
		{"enter", func(w *gunim.Window, run func(int)) { key(w, run, input.KeyEnter, 0) }, false, 1, false},
		{"escape", func(w *gunim.Window, run func(int)) { key(w, run, input.KeyEscape, 0) }, false, -1, true},
		{"shade", func(w *gunim.Window, run func(int)) { tap(w, run, geom.Pt(200, 20)) }, false, -1, true},
		{"shade, no cancel", func(w *gunim.Window, run func(int)) { tap(w, run, geom.Pt(200, 20)) }, true, -1, false},
		{"escape, no cancel", func(w *gunim.Window, run func(int)) { key(w, run, input.KeyEscape, 0) }, true, -1, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			d, _ := renameDialog()
			d.NoCancel = c.noCancel
			pressed, dismissed := -1, false
			d.OnButton = func(i int, _ *gunim.UI) gunim.Intent {
				pressed = i
				return nil
			}
			d.OnDismiss = func(*gunim.UI) gunim.Intent {
				dismissed = true
				return nil
			}
			w, g, run := alertStage(t, geom.Sz(412, 700), d)
			c.act(w, run)
			run(40)
			if pressed != c.button || dismissed != c.dismiss {
				t.Fatalf("pressed %d and dismissed %v, want %d and %v", pressed, dismissed, c.button, c.dismiss)
			}
			_, open := g.ui.Bounds(d)
			if want := c.button < 0 && !c.dismiss; open != want {
				t.Fatalf("the dialog is open %v, want %v", open, want)
			}
		})
	}
}

// The field takes the keyboard first; with a red button and no field, Cancel takes it, so Enter's reflex takes
// nothing away, and the keyboard goes back to the page as the dialog closes.
func TestAnAlertDialogGivesTheKeyboardWhereItIsSafe(t *testing.T) {
	d, field := renameDialog()
	_, g, _ := alertStage(t, geom.Sz(412, 700), d)
	if g.ui.Focused() != gunim.Node(field) {
		t.Fatalf("the keyboard is on %T, want the field", g.ui.Focused())
	}
	del := deleteDialog()
	w, g, run := phoneStage(t, geom.Sz(412, 700), Column(NewTextField(), alertPage()))
	page := g.ui.Focused()
	g.ui.Insert(g.ui.Root(), del)
	run(40)
	if g.ui.Focused() != gunim.Node(del.buttons[0]) {
		t.Fatalf("the keyboard is on %T, want Cancel", g.ui.Focused())
	}
	key(w, run, input.KeyEscape, 0)
	run(40)
	if g.ui.Focused() != page {
		t.Fatalf("the keyboard went to %T, not back to the page", g.ui.Focused())
	}
}

// On a short screen with the keyboard up, the dialog stands above the keyboard, its words cut to the room left.
func TestAnAlertDialogStaysAboveTheKeyboard(t *testing.T) {
	d, _ := renameDialog()
	w, g, run := alertStage(t, geom.Sz(412, 560), d)
	w.Offscreen().SetKeyboardCover(280)
	run(40)
	r, _ := g.ui.Bounds(d)
	th := g.ui.Theme()
	if bottom := r.Min.Y + d.panel.Max.Y; bottom > 560-280-AlertMargin.Get(th)+0.5 {
		t.Fatalf("the panel's foot stands at %v, under the keyboard's top at %v", bottom, 560-280)
	}
	b, _ := g.ui.Bounds(d.buttons[1])
	if b.Max.Y > 560-280 {
		t.Fatalf("Rename is at %v, under the keyboard", b)
	}
}

// The buttons stand side by side where they fit, and stack, the main one on top, where they don't, as with large
// text.
func TestAnAlertDialogsButtonsStackWhereTheyDontFit(t *testing.T) {
	d := deleteDialog()
	_, g, _ := alertStage(t, geom.Sz(412, 700), d)
	if d.Stacked() {
		t.Fatal("two short buttons stack in a phone's width")
	}
	a, _ := g.ui.Bounds(d.buttons[0])
	b, _ := g.ui.Bounds(d.buttons[1])
	if a.Max.X > b.Min.X || abs32(a.Min.Y-b.Min.Y) > 0.5 {
		t.Fatalf("Cancel at %v and Delete at %v are not side by side, Delete at the end", a, b)
	}
	big := deleteDialog()
	w, g2, run := phoneStage(t, geom.Sz(412, 700), alertPage())
	w.RegisterTheme(theme.ScaleText(Light().With(Touch()...), 2))
	if err := w.Client().SetTheme("light"); err != nil {
		t.Fatal(err)
	}
	g2.ui.Insert(g2.ui.Root(), big)
	run(60)
	if !big.Stacked() {
		t.Fatal("the buttons stand side by side with text twice its size")
	}
	a, _ = g2.ui.Bounds(big.buttons[0])
	b, _ = g2.ui.Bounds(big.buttons[1])
	if b.Max.Y > a.Min.Y {
		t.Fatalf("Delete at %v stands under Cancel at %v", b, a)
	}
	if r, _ := g2.ui.Bounds(big); big.panel.Max.Y+r.Min.Y > 700 {
		t.Fatal("the large dialog runs off the screen")
	}
}

// The red button's words, and every button's, read at 4.5:1 on its fill, in every theme.
func TestAnAlertDialogsRedButtonReads(t *testing.T) {
	for _, th := range []theme.Theme{Dark(), Light(), Dark().With(Touch()...), Light().With(Touch()...),
		ForLook(Dark(), contrastLook)} {
		live := theme.NewLive(th)
		if r := paint.ContrastRatio(ButtonStrongInk.Get(live), ButtonDangerFill.Get(live)); r < 4.5 {
			t.Errorf("%s: Delete reads at %.2f:1", th.Name, r)
		}
		if r := paint.ContrastRatio(Accent.Get(live), DialogFill.Get(live)); r < 4.5 {
			t.Errorf("%s: Cancel reads at %.2f:1 on the panel", th.Name, r)
		}
	}
}

// With StayOpen a press leaves the dialog open, and a busy button takes no press and shows its spinner.
func TestABusyAlertDialogButtonWaits(t *testing.T) {
	d, _ := renameDialog()
	d.StayOpen = true
	presses := 0
	d.OnButton = func(i int, u *gunim.UI) gunim.Intent {
		presses++
		d.SetBusy(i, true, u)
		return nil
	}
	w, g, run := alertStage(t, geom.Sz(412, 700), d)
	r, _ := g.ui.Bounds(d.buttons[1])
	tap(w, run, r.Center())
	run(5)
	tap(w, run, r.Center())
	run(5)
	if presses != 1 || !d.Busy(1) {
		t.Fatalf("two taps ran %d presses, busy %v", presses, d.Busy(1))
	}
	s, ok := g.ui.Bounds(d.spin[1])
	if !ok || s.Max.X > r.Min.X || s.Min.Y < r.Min.Y-1 {
		t.Fatalf("the spinner stands at %v beside Rename at %v", s, r)
	}
	d.SetBusy(1, false, g.ui)
	d.Close(g.ui)
	run(40)
	if _, ok := g.ui.Bounds(d); ok {
		t.Fatal("Close left the dialog")
	}
}

// A screen reader hears a modal dialog named by its title and described by its words, and each button by its
// label.
func TestAScreenReaderHearsAnAlertDialog(t *testing.T) {
	d := deleteDialog()
	w, _, run := alertStage(t, geom.Sz(412, 700), d)
	w.Offscreen().ListenForAccess()
	run(3)
	tree := w.Offscreen().AccessTree()
	n := find(tree.Root, access.RoleDialog, "Delete 2 items?")
	if n == nil || n.Description == "" {
		t.Fatalf("no dialog with its words:\n%s", treeText(tree.Root))
	}
	for _, name := range []string{"Cancel", "Delete"} {
		if find(n, access.RoleButton, name) == nil {
			t.Fatalf("no button %q in the dialog:\n%s", name, treeText(tree.Root))
		}
	}
}
