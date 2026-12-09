package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// spaced is a control staged by spaceStage.
type spaced struct {
	w    *gunim.Window
	run  func(int)
	node gunim.Node
	ctl  *Control
	u    *gunim.UI
	// acts counts the callbacks the control has run so far.
	acts func() int
}

// spaceStage stages the control c makes with every On… callback counted and the keyboard on it.
func spaceStage(t *testing.T, c keyPressable) spaced {
	t.Helper()
	node, ctl := c.node()
	calls := 0
	listen(node, &calls)
	w, run := stage(t, &frame{child: Column(node, NewButton("After")), size: geom.Sz(400, 300)})
	tab(w, run, 0)
	run(30)
	u := stageUI(t, w, run)
	calls = 0
	return spaced{w: w, run: run, node: node, ctl: ctl, u: u, acts: func() int { return calls }}
}

// The window losing the keyboard while Space is down on a control lets the press go: nothing acts on any frame, and
// the squash springs back. The drivers let go of every key held as the window loses the keyboard, so the release
// may come after it, or never. Before the fix, the release that followed acted, as Alt+Tab away from a Delete
// button with Space down deleted, and with no release the squash stayed in.
func TestAWindowLosingTheKeyboardLetsSpaceGo(t *testing.T) {
	for _, c := range pressedByKeys {
		for _, how := range []string{"let go after", "never let go"} {
			st := spaceStage(t, c)
			w, run, ctl, acts := st.w, st.run, st.ctl, st.acts
			w.Input(input.KeyPress{Key: input.KeySpace})
			run(30)
			if s := ctl.squash.Value(); s < 0.99 {
				t.Fatalf("%s: Space down 30 frames, the squash is %v, want it held in", c.name, s)
			}
			w.Input(driver.WindowFocus{Focused: false})
			if how == "let go after" {
				w.Input(input.KeyRelease{Key: input.KeySpace})
			}
			last := ctl.squash.Value()
			for i := range 60 {
				run(1)
				if n := acts(); n != 0 {
					t.Fatalf("%s, %s: frame %d after the window lost the keyboard, the control acted %d times; want none",
						c.name, how, i, n)
				}
				if s := ctl.squash.Value(); s > last+0.05 {
					t.Fatalf("%s, %s: frame %d after the window lost the keyboard, the squash went from %v to %v; "+
						"want it springing back", c.name, how, i, last, s)
				}
				last = ctl.squash.Value()
			}
			w.Input(driver.WindowFocus{Focused: true})
			for i := range 30 {
				run(1)
				if n := acts(); n != 0 {
					t.Fatalf("%s, %s: frame %d after the window got the keyboard back, the control acted %d times",
						c.name, how, i, n)
				}
				if s := ctl.squash.Value(); s > 0.01 || ctl.squash.Active() {
					t.Fatalf("%s, %s: frame %d after the window got the keyboard back, the squash is %v; want it at rest",
						c.name, how, i, s)
				}
			}
		}
	}
}

// One gesture acts once: a click, Enter or a screen reader's press while Space is down acts, and Space let go after
// it acts no more. On every frame the count stays at one, and the squash ends at rest. Before the fix, Space let go
// acted a second time.
func TestAControlActingAnotherWayEndsTheSpacePress(t *testing.T) {
	for _, c := range pressedByKeys {
		for _, how := range []string{"click", "Enter", "screen reader"} {
			if how == "Enter" && !slices.Contains(c.keys, input.KeyEnter) {
				continue
			}
			st := spaceStage(t, c)
			w, run, node, ctl, u, acts := st.w, st.run, st.node, st.ctl, st.u, st.acts
			w.Input(input.KeyPress{Key: input.KeySpace})
			run(5)
			switch how {
			case "click":
				target := node
				if s, ok := node.(*Section); ok {
					target = s.head
				}
				box, ok := u.Bounds(target)
				if !ok {
					t.Fatalf("%s: not laid out", c.name)
				}
				at := box.Center()
				click(w, at.X, at.Y)
			case "Enter":
				w.Input(input.KeyPress{Key: input.KeyEnter})
				w.Input(input.KeyRelease{Key: input.KeyEnter})
			case "screen reader":
				actor, ok := node.(gunim.AccessActor)
				if s, isSection := node.(*Section); isSection {
					actor, ok = s.head, true
				}
				if !ok || !actor.AccessAct(access.Request{Action: access.ActionPress}, u) {
					t.Fatalf("%s took no screen reader's press", c.name)
				}
			}
			run(1)
			if n := acts(); n != 1 {
				t.Fatalf("%s, %s with Space down: acted %d times, want once", c.name, how, n)
			}
			w.Input(input.KeyRelease{Key: input.KeySpace})
			for i := range 60 {
				run(1)
				if n := acts(); n != 1 {
					t.Fatalf("%s, %s with Space down, frame %d after Space came up: acted %d times, want once",
						c.name, how, i, n)
				}
			}
			if s := ctl.squash.Value(); s > 0.01 || ctl.squash.Active() {
				t.Fatalf("%s, %s with Space down: settled, the squash is %v; want it at rest", c.name, how, s)
			}
		}
	}
}

// opensOnSpace is a control that opens or chooses on Space as a button does, staged with the keyboard on it: done
// says whether it has.
type opensOnSpace struct {
	name  string
	stage func(t *testing.T) (w *gunim.Window, run func(int), done func() bool)
}

func opensOnSpaceCases() []opensOnSpace {
	return []opensOnSpace{
		{"drop-down", func(t *testing.T) (*gunim.Window, func(int), func() bool) {
			d := NewDropdown([]MenuItem{{Label: "One"}, {Label: "Two"}})
			w, run := stage(t, &frame{child: Column(d), size: geom.Sz(400, 300)})
			tab(w, run, 0)
			run(30)
			return w, run, d.IsOpen
		}},
		{"colour button", func(t *testing.T) (*gunim.Window, func(int), func() bool) {
			b := NewColorButton(color.NRGBA{B: 0xff, A: 0xff})
			w, run := stage(t, &frame{child: Column(b), size: geom.Sz(400, 300)})
			tab(w, run, 0)
			run(30)
			return w, run, b.IsOpen
		}},
		{"bottom bar", func(t *testing.T) (*gunim.Window, func(int), func() bool) {
			b, _, w, g, run := placesStage(t, geom.Sz(390, 800))
			g.ui.Focus(b.strip)
			run(1)
			w.Input(input.KeyPress{Key: input.KeyRight})
			run(30)
			return w, run, func() bool { return b.selected == 1 }
		}},
	}
}

// A drop-down, a colour button and a bottom bar open or choose on Space as it comes back up, as a button acts: on
// every frame Space is down, nothing has happened, and the frame it is let go it has. Before the fix, they acted as
// Space went down.
func TestSpaceOpensAsItComesUp(t *testing.T) {
	for _, c := range opensOnSpaceCases() {
		w, run, done := c.stage(t)
		if done() {
			t.Fatalf("%s: done before any key", c.name)
		}
		w.Input(input.KeyPress{Key: input.KeySpace})
		for i := range 20 {
			run(1)
			if done() {
				t.Fatalf("%s: frame %d with Space down, it has acted; want it to wait for Space to come up", c.name, i)
			}
			w.Input(input.KeyPress{Key: input.KeySpace, Repeat: true})
		}
		w.Input(input.KeyRelease{Key: input.KeySpace})
		run(1)
		if !done() {
			t.Fatalf("%s: Space let go, and it has not acted", c.name)
		}
	}
}
