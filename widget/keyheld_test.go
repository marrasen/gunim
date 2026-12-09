package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// keyHeld is a widget that acts on keys, staged with the keyboard on it: acts counts what it has done so far, the
// callbacks it ran and the intents it sent.
type keyHeld struct {
	name  string
	stage func(t *testing.T) (w *gunim.Window, run func(int), acts func() int)
	keys  []input.Key
}

// heldOnStage stages n with every On… callback counted, and Tab puts the keyboard on it.
func heldOnStage(n gunim.Node) func(t *testing.T) (*gunim.Window, func(int), func() int) {
	return func(t *testing.T) (*gunim.Window, func(int), func() int) {
		calls := 0
		listen(n, &calls)
		w, run := stage(t, &frame{child: Column(n), size: geom.Sz(400, 300)})
		tab(w, run, 0)
		run(30)
		calls = 0
		sent(w)
		intents := 0
		return w, run, func() int {
			intents += len(sent(w))
			return calls + intents
		}
	}
}

var spaceEnter = []input.Key{input.KeySpace, input.KeyEnter}

// keysHeld lists the widgets that act on Space or Enter.
func keysHeld() []keyHeld {
	cases := []keyHeld{
		{"button", heldOnStage(NewButton("Save")), spaceEnter},
		{"icon button", heldOnStage(NewIconButton(nil, "Refresh")), spaceEnter},
		{"checkbox", heldOnStage(NewCheckbox("Wrap")), spaceEnter},
		{"switch", heldOnStage(NewSwitch("Wi-Fi")), spaceEnter},
		{"status switch", heldOnStage(NewStatusSwitch("Sync")), spaceEnter},
		{"link", heldOnStage(NewLink("Show more")), spaceEnter},
		{"section", heldOnStage(NewSection("Advanced", NewLabel("Body"), false)), spaceEnter},
		{"drop-down", heldOnStage(NewDropdown([]MenuItem{{Label: "One"}, {Label: "Two"}})), spaceEnter},
		{"menu button", heldOnStage(NewMenuButton("Sort", []MenuItem{{Label: "Name"}, {Label: "Date"}})), spaceEnter},
		{"nav list", heldOnStage(NewNavList(navPages()...)), spaceEnter},
		{"text field", heldOnStage(NewTextField()), []input.Key{input.KeyEnter}},
		{"number field", heldOnStage(NewNumberField(0, 10)), []input.Key{input.KeyEnter}},
		{"list", func(t *testing.T) (*gunim.Window, func(int), func() int) {
			w, _, _, run, _ := newKeyedList(t, 5)
			tab(w, run, 0)
			tab(w, run, 0)
			w.Input(input.KeyPress{Key: input.KeyDown})
			run(30)
			sent(w)
			n := 0
			return w, run, func() int { n += len(sent(w)); return n }
		}, spaceEnter},
		{"tree", func(t *testing.T) (*gunim.Window, func(int), func() int) {
			w, _, run, _ := newTreeStage(t)
			w.Input(input.KeyPress{Key: input.KeyDown})
			run(30)
			sent(w)
			n := 0
			return w, run, func() int { n += len(sent(w)); return n }
		}, spaceEnter},
	}
	return cases
}

// A key held down on a widget acts as often as a tap of it does, never more, on every frame it is held, and once
// more at most as it is let go. Before the fix, Space held on a checkbox or a switch flipped it on every repeat.
func TestAHeldKeyActsOnce(t *testing.T) {
	for _, c := range keysHeld() {
		for _, k := range c.keys {
			w, run, acts := c.stage(t)
			w.Input(input.KeyPress{Key: k})
			w.Input(input.KeyRelease{Key: k})
			run(30)
			tapped := acts()

			w, run, acts = c.stage(t)
			w.Input(input.KeyPress{Key: k})
			run(1)
			for i := range 40 {
				w.Input(input.KeyPress{Key: k, Repeat: true})
				run(1)
				if n := acts(); n > tapped {
					t.Errorf("%s, %v held, repeat %d: acted %d times, and a tap acts %d", c.name, k, i, n, tapped)
					break
				}
			}
			w.Input(input.KeyRelease{Key: k})
			run(30)
			if n := acts(); n != tapped {
				t.Errorf("%s, %v held and let go: acted %d times, and a tap acts %d", c.name, k, n, tapped)
			}
		}
	}
}

// Enter acts on a control as it goes down, and Space as it comes back up, as on Windows and in a browser: on every
// frame Space is held the control has not acted, and the frame it is let go it has, once. The keyboard leaving while
// Space is down lets the press go: nothing acts, and the squash springs back.
func TestSpaceActsAsItComesUpAndEnterAsItGoesDown(t *testing.T) {
	for _, c := range pressedByKeys {
		for _, k := range c.keys {
			node, ctl := c.node()
			calls := 0
			listen(node, &calls)
			w, run := stage(t, &frame{child: Column(node, NewButton("After")), size: geom.Sz(400, 300)})
			tab(w, run, 0)
			run(30)
			calls = 0
			sent(w)
			w.Input(input.KeyPress{Key: k})
			if k != input.KeySpace {
				run(1)
				if calls != 1 {
					t.Fatalf("%s: %v going down acted %d times, want once", c.name, k, calls)
				}
				continue
			}
			for i := range 20 {
				run(1)
				if calls != 0 {
					t.Fatalf("%s: frame %d with Space down, the control has acted %d times, want none yet", c.name, i, calls)
				}
				if ctl.squash.Value() < 0.5 && i > 4 {
					t.Fatalf("%s: frame %d with Space down, the squash is %v, want it held in", c.name, i, ctl.squash.Value())
				}
			}
			w.Input(input.KeyRelease{Key: k})
			run(1)
			if calls != 1 {
				t.Fatalf("%s: Space let go acted %d times, want once", c.name, calls)
			}

			// Down again, and the keyboard leaves before it comes up.
			w.Input(input.KeyPress{Key: k})
			run(5)
			tab(w, run, 0)
			w.Input(input.KeyRelease{Key: k})
			run(60)
			if calls != 1 {
				t.Fatalf("%s: Space let go after the keyboard left acted %d times, want none more", c.name, calls-1)
			}
			if s := ctl.squash.Value(); s > 0.01 || ctl.squash.Active() {
				t.Fatalf("%s: the keyboard gone with Space down, the squash is %v, moving %v; want it back at rest",
					c.name, s, ctl.squash.Active())
			}
		}
	}
}

// A screen reader's press squashes the control as a key does, and it springs back, on every frame.
func TestAScreenReadersPressSquashesTheControl(t *testing.T) {
	for _, c := range pressedByKeys {
		node, ctl := c.node()
		actor, ok := node.(gunim.AccessActor)
		if !ok {
			if s, isSection := node.(*Section); isSection {
				actor = s.head
			} else {
				t.Fatalf("%s takes no screen reader's press", c.name)
			}
		}
		w, run := stage(t, &frame{child: node, size: geom.Sz(240, 120)})
		run(30)
		u := stageUI(t, w, run)
		if !actor.AccessAct(access.Request{Action: access.ActionPress}, u) {
			t.Fatalf("%s took no screen reader's press", c.name)
		}
		deepest, first := float32(0), -1
		for i := range 90 {
			run(1)
			s := ctl.squash.Value()
			if s > 0.05 && first < 0 {
				first = i
			}
			deepest = max(deepest, s)
		}
		if first < 0 || first > 2 || deepest < 0.5 {
			t.Fatalf("%s: a screen reader's press squashed it from frame %d, as deep as %v; want a press that shows at once",
				c.name, first, deepest)
		}
		if s := ctl.squash.Value(); s > 0.01 || ctl.squash.Active() {
			t.Fatalf("%s: 90 frames after a screen reader's press the squash is %v; want it back at rest", c.name, s)
		}
	}
}

// A danger button with a label fades into its quiet look as it turns Ghost, and back as it stops, on every frame,
// as a change of Kind does. Before the fix, it switched in one frame.
func TestAGhostDangerButtonFadesIntoItsLook(t *testing.T) {
	b := NewButton("Delete")
	b.Kind = ButtonDanger
	w, run := stage(t, &frame{child: b, size: geom.Sz(240, 120)})
	run(60)
	for _, ghost := range []bool{true, false} {
		gunim.RegisterPatch(w, "stage", func(_ gunim.Node, g ghostSet, u *gunim.UI) { b.Ghost = g.on; u.Invalidate() })
		if err := w.Client().Patch("stage", ghostSet{ghost}); err != nil {
			t.Fatal(err)
		}
		run(1)
		want := map[bool]ButtonKind{true: ButtonQuietDanger, false: ButtonDanger}[ghost]
		if b.is != want {
			t.Fatalf("Ghost %v: the button heads for look %d, want %d", ghost, b.is, want)
		}
		last := b.tone.Value()
		if last > 0.2 {
			t.Fatalf("Ghost %v: one frame in, the look is %v of the way there; want it gliding", ghost, last)
		}
		for i := range 40 {
			run(1)
			v := b.tone.Value()
			if v < last || v > 1 || v-last > 0.25 {
				t.Fatalf("Ghost %v, frame %d: the look went from %v to %v of the way", ghost, i, last, v)
			}
			last = v
		}
		if last != 1 {
			t.Fatalf("Ghost %v: settled, the look is %v of the way there", ghost, last)
		}
	}
}

type ghostSet struct{ on bool }
