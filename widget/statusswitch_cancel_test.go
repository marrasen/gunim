package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// A press on a status switch that CancelPress ends flips nothing as it is let go, by the pointer, a finger or Space:
// no OnChange, no sound, no intent. The knob springs back from the frame of the cancel, and a finger's light fades.
// A press after it flips the switch as ever.
func TestAStatusSwitchsPressCancelledFlipsNothingAsItIsLetGo(t *testing.T) {
	for _, way := range []string{"mouse", "finger", "space"} {
		s, w, u, run := stageStatus(t, 1, theme.Theme{})
		flips := 0
		s.OnChange = func(on bool, u *gunim.UI) gunim.Intent { flips++; return flipped{on} }
		r, ok := u.Bounds(s)
		if !ok {
			t.Fatal("the switch was drawn nowhere")
		}
		at := r.Center()
		if way == "space" {
			u.Focus(s)
			run(10)
		}
		heard := listens(w)
		down := func() {
			switch way {
			case "space":
				w.Input(input.KeyPress{Key: input.KeySpace})
			default:
				w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: way == "finger", Time: time.Now()})
			}
		}
		up := func() {
			switch way {
			case "space":
				w.Input(input.KeyRelease{Key: input.KeySpace})
			default:
				w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: way == "finger", Time: time.Now()})
			}
		}
		down()
		// Long enough to squash; a finger held longer would be a long press.
		run(12)
		pressed := s.squash.Value()
		if pressed < 0.5 {
			t.Fatalf("%s: the press squashed the switch to %v only, so this shows nothing", way, pressed)
		}
		s.CancelPress(u)
		// Every frame on: coming back from the squash within a frame or two of its own way in, never pressed past
		// all the way, and back within the frames run.
		back := false
		for f := range 40 {
			run(1)
			v := s.squash.Value()
			if v > 1.05 || f >= 3 && v > pressed {
				t.Fatalf("%s, frame %d after the cancel: squashed to %v, from %v", way, f, v, pressed)
			}
			back = back || v < 0.05
		}
		if !back {
			t.Errorf("%s: the switch is still squashed at %v 40 frames after the cancel", way, s.squash.Value())
		}
		if way == "finger" {
			if v := s.touch.shine.Value(); v > 0.01 {
				t.Errorf("finger: the press's light still shines at %v after the cancel", v)
			}
		}
		up()
		run(10)
		if flips > 0 || !s.Checked() {
			t.Errorf("%s: the press let go of after the cancel flipped the switch %d times", way, flips)
		}
		if got := heard.take(); len(got) > 0 {
			t.Errorf("%s: the press let go of after the cancel played %v", way, got)
		}
		if got := sent(w); len(got) > 0 {
			t.Errorf("%s: the press let go of after the cancel sent %v", way, got)
		}
		// A press after the cancel acts.
		down()
		run(2)
		up()
		run(10)
		if flips != 1 {
			t.Errorf("%s: a press after the cancel flipped the switch %d times, want once", way, flips)
		}
	}
}

// CancelPress with nothing pressed changes nothing: a click after it flips the switch, once.
func TestAStatusSwitchWithNoPressTakesCancelPressAsNothing(t *testing.T) {
	s, w, u, run := stageStatus(t, 1, theme.Theme{})
	flips := 0
	s.OnChange = func(on bool, u *gunim.UI) gunim.Intent { flips++; return nil }
	s.CancelPress(u)
	run(5)
	r, _ := u.Bounds(s)
	click(w, r.Center().X, r.Center().Y)
	run(5)
	if flips != 1 {
		t.Fatalf("a click after a cancel with nothing pressed flipped the switch %d times, want once", flips)
	}
}
