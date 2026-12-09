package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// foldStage is a plain Fold between two buttons, a checkbox in its body, open, in an offscreen window.
type foldStage struct {
	w             *gunim.Window
	run           func(int)
	u             *gunim.UI
	fold          *Fold
	before, after *Button
	tick          *Checkbox
}

func stageFold(t *testing.T) *foldStage {
	t.Helper()
	st := &foldStage{before: NewButton("Before"), after: NewButton("After"), tick: NewCheckbox("Inside")}
	st.fold = NewFold(st.tick, true)
	st.w, st.run = stage(t, &frame{child: Column(st.before, st.fold, st.after), size: geom.Sz(400, 300)})
	st.run(2)
	st.u = stageUI(t, st.w, st.run)
	return st
}

// shut shuts the fold as the program does.
func (st *foldStage) shut(t *testing.T) {
	t.Helper()
	gunim.RegisterPatch(st.w, "stage", func(_ gunim.Node, _ foldShut, u *gunim.UI) { st.fold.SetOpen(false, u) })
	if err := st.w.Client().Patch("stage", foldShut{}); err != nil {
		t.Fatal(err)
	}
}

type foldShut struct{}

// inside reports whether the keyboard is in the fold's body.
func (st *foldStage) inside() bool { return st.u.HasFocus(st.fold) }

// Shutting a plain Fold with the keyboard in its body moves the keyboard to the place before the fold, as Shift+Tab
// would take it, before the next frame paints and before the next key; Space then reaches the button before, and the
// checkbox in the body stays as it was.
func TestTheKeyboardLeavesAFoldAsItShuts(t *testing.T) {
	st := stageFold(t)
	if !st.u.Focus(st.tick) {
		t.Fatal("the checkbox in the open fold takes no keyboard")
	}
	st.run(1)
	st.shut(t)
	st.run(1)
	for i := range 40 {
		if st.inside() {
			t.Fatalf("frame %d of the shut: the keyboard is on %T in the fold", i, st.u.Focused())
		}
		if f := st.u.Focused(); f != gunim.Node(st.before) {
			t.Fatalf("frame %d of the shut: the keyboard is on %T, want the button before the fold", i, f)
		}
		st.run(1)
	}
	clicks := 0
	st.before.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	key(st.w, st.run, input.KeySpace, 0)
	if st.tick.Checked() || clicks != 1 {
		t.Fatalf("Space after the shut flipped the checkbox %v and clicked the button before %d times; want only the button",
			st.tick.Checked(), clicks)
	}
}

// A key pressed in the same moment the fold starts to shut, before any frame, goes to the place before the fold.
func TestAKeyAsAFoldShutsMissesItsBody(t *testing.T) {
	st := stageFold(t)
	st.u.Focus(st.tick)
	st.run(1)
	gunim.RegisterPatch(st.w, "stage", func(_ gunim.Node, _ foldShut, u *gunim.UI) {
		st.fold.SetOpen(false, u)
		u.Type(input.KeyPress{Key: input.KeySpace})
		u.Type(input.KeyRelease{Key: input.KeySpace})
	})
	if err := st.w.Client().Patch("stage", foldShut{}); err != nil {
		t.Fatal(err)
	}
	st.run(1)
	if st.tick.Checked() {
		t.Fatal("Space typed as the fold started to shut flipped the checkbox in its body")
	}
}

// Tab and Shift+Tab pass a plain Fold by from its first frame of shutting to its last, and a click on the part of the
// body still showing gives it no keyboard: on every frame of the glide, with a new window for each, and on every
// frame after.
func TestTabAndAClickPassAShuttingFoldBy(t *testing.T) {
	glide := 0
	{
		st := stageFold(t)
		st.shut(t)
		for st.fold.Shown() > 0.001 {
			st.run(1)
			glide++
			if glide > 120 {
				t.Fatal("the fold is still open two seconds after it was shut")
			}
		}
	}
	for at := range glide {
		for _, how := range []string{"Tab", "Shift+Tab", "click"} {
			st := stageFold(t)
			box, ok := st.u.Bounds(st.tick)
			if !ok {
				t.Fatal("the checkbox in the open fold is not drawn")
			}
			switch how {
			case "Tab":
				st.u.Focus(st.before)
			case "Shift+Tab":
				st.u.Focus(st.after)
			}
			st.run(1)
			st.shut(t)
			st.run(1 + at)
			want := gunim.Node(st.before)
			switch how {
			case "Tab":
				tab(st.w, st.run, 0)
				want = st.after
			case "Shift+Tab":
				tab(st.w, st.run, input.ModShift)
			case "click":
				if fb, _ := st.u.Bounds(st.fold); fb.Max.Y <= box.Min.Y+2 {
					continue
				}
				click(st.w, box.Min.X+4, box.Min.Y+2)
				st.run(1)
				want = st.u.Focused()
			}
			for i := range 30 {
				if st.inside() {
					t.Fatalf("%s on frame %d of the shut, frame %d after: the keyboard is in the fold", how, at, i)
				}
				if f := st.u.Focused(); f != want {
					t.Fatalf("%s on frame %d of the shut, frame %d after: the keyboard is on %T, want %T", how, at, i, f, want)
				}
				st.run(1)
			}
		}
	}
}

// A fold first in the window, with the keyboard in its body, sends the keyboard nowhere as it shuts, on every frame
// of the shut: never round to the window's last control. Before the fix, the keyboard wrapped round to the button
// after the fold, the last control, as Shift+Tab from the first control does.
func TestAFoldFirstInTheWindowSendsTheKeyboardNowhereAsItShuts(t *testing.T) {
	tick, after := NewCheckbox("Inside"), NewButton("After")
	fold := NewFold(tick, true)
	w, run := stage(t, &frame{child: Column(fold, after), size: geom.Sz(400, 300)})
	run(2)
	u := stageUI(t, w, run)
	if !u.Focus(tick) {
		t.Fatal("the checkbox in the open fold takes no keyboard")
	}
	run(1)
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ foldShut, u *gunim.UI) { fold.SetOpen(false, u) })
	if err := w.Client().Patch("stage", foldShut{}); err != nil {
		t.Fatal(err)
	}
	for i := range 40 {
		run(1)
		if f := u.Focused(); f != nil {
			t.Fatalf("frame %d of the shut: the keyboard is on %T, want it nowhere", i, f)
		}
	}
}
