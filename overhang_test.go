package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// overhung is a recorder that draws past its box by in, as a slider's knob at the end of its track.
type overhung struct {
	recorder
	in geom.Insets
}

func (o *overhung) Overhang() geom.Insets { return o.in }

// ledge lays out a neighbour at x 0 to 40 and an overhung node at x 50 to 150, both from y 10 to 60, inside a group
// at x 0 to 300; with clip set it clips the overhung node to its box.
type ledge struct {
	clip bool
}

func (l *ledge) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	kids.At(0).Layout(Tight(geom.Sz(40, 50)))
	kids.At(0).Place(geom.Pt(0, 10))
	kids.At(1).Layout(Tight(geom.Sz(100, 50)))
	kids.At(1).Place(geom.Pt(50, 10))
	return geom.Sz(300, 100)
}

func (l *ledge) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	kids.At(0).Paint(p)
	if l.clip {
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rc(50, 10, 100, 50), Clip: true, Opacity: 1})()
	}
	kids.At(1).Paint(p)
}

// An Overhanger takes the pointer past its box where nothing but the nodes round it would, and a neighbour whose box
// holds the point keeps it: as CSS hit-tests a knob that overflows its slider.
func TestAnOverhangTakesThePointerWhereOnlyItsParentWould(t *testing.T) {
	w := newTestWindow()
	l := &ledge{}
	near, o := &recorder{}, &overhung{in: geom.Insets{Left: 12, Right: 6}}
	w.ui.Insert(w.ui.Root(), l)
	w.ui.Insert(l, near)
	w.ui.Insert(l, o)
	run(w, 2)
	cases := []struct {
		x, y float32
		want Node
		what string
	}{
		{45, 30, o, "in the gap between them, 5 px left of the box"},
		{39, 30, near, "inside the neighbour's box, inside the overhang too"},
		{37, 30, near, "inside the neighbour's box, past the overhang"},
		{153, 30, o, "3 px past the right end"},
		{157, 30, l, "7 px past the right end, past its 6 px overhang"},
		{45, 8, l, "above the box: the overhang reaches only to the sides"},
		{100, 30, o, "inside the box"},
	}
	for _, c := range cases {
		got := w.ui.hit(w.ui.root, geom.Pt(c.x, c.y))
		var n Node
		if got != nil {
			n = got.node
		}
		if n != c.want {
			t.Errorf("at %v,%v, %s, the pointer is over %T, want %T", c.x, c.y, c.what, n, c.want)
		}
	}
	press(w, 45, 30)
	if len(o.events) == 0 {
		t.Fatal("a press in the overhang reached no one")
	}
	if p := pressedAt(t, &o.recorder); p != geom.Pt(-5, 20) {
		t.Fatalf("the press came at %v in the node's space, want -5,20", p)
	}

	// A clip round the node cuts the overhang off, for input as for paint.
	l.clip = true
	w.ui.Invalidate()
	run(w, 2)
	if got := w.ui.hit(w.ui.root, geom.Pt(45, 30)); got != nil && got.node == o {
		t.Fatal("a clip round the node left its overhang taking the pointer")
	}
}
