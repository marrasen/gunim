package gunim

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// oneHolder holds one child, and notes what its Children said at its last layout and paint.
type oneHolder struct {
	child   Node
	len     int
	node    Node
	present Presence
	laid    geom.Size
	painted bool
}

func (h *oneHolder) Children() []Node { return []Node{h.child} }

func (h *oneHolder) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	h.len = kids.Len()
	k := kids.At(0)
	h.node, h.present = k.Node(), k.Presence()
	h.laid = k.Layout(Constraints{Min: geom.Sz(3, 4), Max: c.Max})
	k.Place(geom.Pt(1, 1))
	if m := k.Measure(Constraints{Min: geom.Sz(3, 4), Max: c.Max}); m != h.laid {
		panic("measure and layout disagree")
	}
	grew, shrank := k.SizeMoved()
	if h.node == nil && (k.Size() != geom.Size{} || grew != geom.Size{} || shrank != geom.Size{}) {
		panic("an empty child has a size")
	}
	if kids.At(-1).Node() != nil || kids.At(kids.Len()).Node() != nil {
		panic("At outside the list gave a node")
	}
	if kids.Of(h.child).Node() != h.node || kids.Of(&oneHolder{}).Node() != nil {
		panic("Of gave the wrong child")
	}
	return c.Max
}

func (h *oneHolder) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	kids.At(0).Paint(p)
	h.painted = true
}

// Children.At past the end gives an empty child, which a one-child node can lay out, place, measure and paint once its
// child has left the tree; Len counts only the children there.
func TestAnEmptyChildStandsInForOneThatLeft(t *testing.T) {
	w := newTestWindow()
	defer w.Close()
	panel := newFadePanel()
	h := &oneHolder{child: panel}
	w.ui.Insert(w.ui.Root(), h)
	run(w, 60)
	if h.len != 1 || h.node != panel || h.present != Present {
		t.Fatalf("settled, the oneHolder saw %d children, the first %v and %v", h.len, h.node, h.present)
	}
	w.ui.Remove(panel)
	run(w, 1)
	if h.len != 1 || h.present != Exiting {
		t.Fatalf("exiting, the oneHolder saw %d children, the first %v", h.len, h.present)
	}
	run(w, 120)
	if inTree(w.ui, panel) {
		t.Fatal("two seconds after Remove the panel is still in the tree")
	}
	h.painted = false
	w.ui.Invalidate()
	run(w, 1)
	if h.len != 0 || h.node != nil || h.present != Exiting {
		t.Fatalf("once the child left, the oneHolder saw %d children, the first %v and %v", h.len, h.node, h.present)
	}
	if h.laid != geom.Sz(3, 4) {
		t.Fatalf("an empty child laid out at %v, want the constraints' least, 3×4", h.laid)
	}
	if !h.painted {
		t.Fatal("the oneHolder was not painted after its child left")
	}
}
