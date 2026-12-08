package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

type newLinkMade struct{}

// What stands at a checkbox's end is at the end of its label and detail,
// from the top, on every frame as the row narrows: the detail wraps short
// of it, what goes below has the whole width under them, a click on it is
// its own, and the checkbox's own click stops short of it. End may change
// while the checkbox is in the tree.
func TestACheckboxEndStandsAtTheRowsEndAndLeavesBelowTheWholeWidth(t *testing.T) {
	c := NewCheckbox("One-time links")
	c.Detail = "For anyone, through the relay. Each lets one person in, once, within 15 minutes."
	c.OnChange = func(on bool, _ *gunim.UI) gunim.Intent { return flipped{on} }
	end := NewButton("New Link")
	end.OnClick = Sends(newLinkMade{})
	below := newSpot(2000, 30)
	c.Below, c.End = below, end
	fr := &frame{child: Column(c), size: geom.Sz(600, 400)}
	col := fr.child.(*Flex)
	col.Cross = CrossStretch
	w, run := stage(t, fr)
	run(1)
	u := stageUI(t, w, run)
	x := CheckSize.Default() + ControlGap.Default()
	gap := CheckEndGap.Default()
	check := func(what string) {
		t.Helper()
		cb, _ := u.Bounds(c)
		eb, ok := u.Bounds(end)
		if !ok {
			t.Fatalf("%s: the end is not in the tree", what)
		}
		if abs32(eb.Max.X-cb.Max.X) > 0.5 || abs32(eb.Min.Y-cb.Min.Y) > 0.5 {
			t.Fatalf("%s: the end is at %v in the checkbox %v, want it at its top right", what, eb, cb)
		}
		if room := eb.Min.X - gap - (cb.Min.X + x); c.detail.p.Size.W > room+0.5 {
			t.Fatalf("%s: the detail is %v wide, past the %v left before the end", what, c.detail.p.Size.W, room)
		}
		bb, _ := u.Bounds(below)
		if bb.Min.X-cb.Min.X != x || bb.Min.Y < eb.Max.Y || bb.Min.Y < cb.Min.Y+c.head {
			t.Fatalf("%s: what goes below is at %v, want it under the head and the end, lined up with the label", what, bb)
		}
		if abs32(bb.Size().W-(cb.Size().W-x)) > 0.5 {
			t.Fatalf("%s: what goes below is %v wide, want the whole %v under the label", what, bb.Size().W, cb.Size().W-x)
		}
	}
	check("at 600")
	for _, width := range []float32{520, 440, 360, 300} {
		fr.size = geom.Sz(width, 400)
		u.Invalidate()
		run(1)
		check(fmt.Sprintf("at %v", width))
	}
	eb, _ := u.Bounds(end)
	mid := eb.Center()
	click(w, mid.X, mid.Y)
	run(1)
	if got := sent(w); c.Checked() || len(got) != 1 || got[0] != (newLinkMade{}) {
		t.Fatalf("a click on the end sent %v and left the checkbox %v; want the button's alone", got, c.Checked())
	}
	// Just left of the end, in its gap, a click flips nothing either.
	click(w, eb.Min.X-gap/2, mid.Y)
	run(1)
	if got := sent(w); c.Checked() || len(got) != 0 {
		t.Fatalf("a click in the end's gap sent %v and left the checkbox %v", got, c.Checked())
	}
	cb, _ := u.Bounds(c)
	click(w, cb.Min.X+x+4, cb.Min.Y+c.row/2)
	run(1)
	if got := sent(w); !c.Checked() || len(got) != 1 || got[0] != (flipped{true}) {
		t.Fatalf("a click on the label sent %v and left the checkbox %v; want it ticked", got, c.Checked())
	}
	// Taken away, the end leaves the tree and the detail has the room.
	c.End = nil
	u.Invalidate()
	run(2)
	if _, ok := u.Bounds(end); ok {
		t.Fatal("with no End, the button is still in the tree")
	}
	if c.end != 0 {
		t.Fatalf("with no End, %v is kept for it", c.end)
	}
}
