package gunim

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// measurer measures its child at the constraints first, then lays it out
// at the second, as a row measures a child it then stretches.
type measurer struct{ first, then Constraints }

func (m *measurer) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	for k := range kids.All {
		k.Measure(m.first)
		k.Layout(m.then)
		k.Place(geom.Pt(5, 5))
	}
	return c.Max
}

func (m *measurer) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// twenty places its children one under another, each 20 tall.
type twenty struct{}

func (twenty) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	var y float32
	for k := range kids.All {
		s := k.Layout(Constraints{Min: geom.Sz(c.Min.W, 20), Max: geom.Sz(c.Max.W, 20)})
		k.Place(geom.Pt(0, y))
		y += s.H
	}
	return c.Constrain(geom.Sz(c.Max.W, y))
}

func (twenty) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// A child measured and then laid out, at the same constraints or others,
// is laid out in full: every node in its subtree is laid out this frame,
// at its place, and takes a press there.
func TestAMeasuredChildIsLaidOutInFull(t *testing.T) {
	loose := Constraints{Max: geom.Sz(100, 0)}
	for name, m := range map[string]*measurer{
		"the same constraints": {first: loose, then: loose},
		"other constraints":    {first: loose, then: Tight(geom.Sz(100, 60))},
	} {
		w := newTestWindow()
		col := twenty{}
		a, b := &steadyLeaf{}, &steadyLeaf{}
		w.ui.Insert(w.ui.Root(), m)
		w.ui.Insert(m, col)
		w.ui.Insert(col, a)
		w.ui.Insert(col, b)
		for range 3 {
			w.Frame(time.Second / 60)
		}
		var walk func(s *state)
		walk = func(s *state) {
			if s.laid != w.ui.seq {
				t.Errorf("%s: a %T was last laid out in frame %d, the frame is %d", name, s.node, s.laid, w.ui.seq)
			}
			for _, k := range s.kids {
				walk(k)
			}
		}
		walk(w.ui.index[m])
		if hit := w.ui.hit(w.ui.root, geom.Pt(10, 30)); hit == nil || hit.node != b {
			t.Errorf("%s: a press on the second leaf reached %v", name, hit)
		}
	}
}
