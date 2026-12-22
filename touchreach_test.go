package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// reaching is a recorder a finger takes from beside it.
type reaching struct {
	recorder
	in geom.Insets
}

func (r *reaching) TouchReach() geom.Insets { return r.in }

// A finger's press beside a TouchReacher reaches it, the nearer of two, and the mouse's doesn't.
func TestAFingerReachesANodeBesideIt(t *testing.T) {
	w := newTestWindow()
	l := &ledge{}
	near, far := &reaching{in: geom.Uniform(9)}, &reaching{in: geom.Uniform(9)}
	w.ui.Insert(w.ui.Root(), l)
	w.ui.Insert(l, near)
	w.ui.Insert(l, far)
	run(w, 2)
	for _, c := range []struct {
		x, y  float32
		touch bool
		want  Node
	}{
		{43, 30, true, near},
		{47, 30, true, far},
		{39, 30, true, near},
		{155, 30, true, far},
		{162, 30, true, l},
		{47, 30, false, l},
		{155, 30, false, l},
	} {
		var got Node
		w.ui.byFinger = isTouch(input.PointerDown{Touch: c.touch})
		if s := w.ui.hit(w.ui.root, geom.Pt(c.x, c.y)); s != nil {
			got = s.node
		}
		w.ui.byFinger = false
		if got != c.want {
			t.Errorf("at %g,%g, touch %v: %T, not %T", c.x, c.y, c.touch, got, c.want)
		}
	}
}
