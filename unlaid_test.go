package gunim

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// lateHolder puts kid in the tree in its first layout, as a node that builds a part as it lays out, but lays out only
// the children its Children hold, which leave kid out until the next layout.
type lateHolder struct {
	kid  Node
	into bool
}

func (h *lateHolder) Layout(c Constraints, f Frame, kids Children) geom.Size {
	if !h.into {
		h.into = true
		f.UI().Insert(h, h.kid)
	}
	for k := range kids.All {
		k.Layout(Loose(c.Max))
		k.Place(geom.Pt(40, 30))
	}
	return c.Max
}

func (h *lateHolder) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// A node never laid out paints nothing: the frame that brings it without laying it out shows none of it, never at
// its parent's corner, and the next shows it where it is placed.
func TestANodeNeverLaidOutPaintsNothing(t *testing.T) {
	w := newWindow(driver.Offscreen(geom.Sz(200, 200)), nil)
	kid := &oneSpot{}
	h := &lateHolder{kid: kid}
	w.ui.Insert(w.ui.Root(), h)
	w.Frame(time.Second / 60)
	if r, ok := w.ui.Bounds(kid); ok {
		t.Fatalf("the frame that brought the node without laying it out painted it at %v", r)
	}
	w.ui.Invalidate()
	w.Frame(time.Second / 60)
	if r, ok := w.ui.Bounds(kid); !ok || r.Min != geom.Pt(40, 30) {
		t.Fatalf("laid out, the node painted at %v, %v; want at 40,30", r, ok)
	}
}

// oneSpot is a node 10 by 10.
type oneSpot struct{ _ int }

func (*oneSpot) Layout(c Constraints, _ Frame, _ Children) geom.Size {
	return c.Constrain(geom.Sz(10, 10))
}
func (*oneSpot) Paint(p *paint.Painter, _ Frame, s geom.Size, _ Children) {
	p.RRect(geom.Rect{Max: s.Point()}, 0, paint.Solid(paint.RGB(0, 0, 0)))
}
