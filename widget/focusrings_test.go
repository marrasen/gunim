package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

func TestFocusRingsCountsTheRingsDrawnInFull(t *testing.T) {
	for _, th := range []theme.Theme{Dark(), Light()} {
		live := theme.NewLive(th)
		var p paint.Painter
		FocusRing(&p, geom.Rc(0, 0, 40, 20), 4, 1, live)
		// One fading in, and a ring of another colour.
		FocusRing(&p, geom.Rc(50, 0, 40, 20), 4, 0.5, live)
		p.RRectStroke(geom.Rc(0, 30, 40, 20), 4, paint.Fill{}, paint.Stroke{Width: 2, Color: Ink.Get(live)})
		if n := FocusRings(p.Ops(), live); n != 1 {
			t.Errorf("in the %s theme FocusRings counts %d rings, want 1", th.Name, n)
		}
		if n := FocusRings(p.Ops(), nil); n != 1 {
			t.Errorf("in the %s theme FocusRings with no theme counts %d rings, want 1", th.Name, n)
		}
	}
}

func TestFocusRingsFindsTheRingOfTheButtonTabbedTo(t *testing.T) {
	a, b := NewButton("Keep"), NewButton("Drop")
	w, run := stage(t, Row(a, b))
	run(1)
	if n := FocusRings(w.Offscreen().Ops(), theme.NewLive(Dark())); n != 0 {
		t.Fatalf("before Tab the window draws %d focus rings, want none", n)
	}
	key(w, run, input.KeyTab, 0)
	run(60)
	if n := FocusRings(w.Offscreen().Ops(), theme.NewLive(Dark())); n != 1 {
		t.Fatalf("after Tab the window draws %d focus rings, want 1", n)
	}
	if n := FocusRings(w.Offscreen().Ops(), nil); n != 1 {
		t.Fatalf("after Tab the window draws %d focus rings by no theme, want 1", n)
	}
}
