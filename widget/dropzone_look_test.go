package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

type overSaid struct {
	key     any
	refused bool
	over    bool
}

// uploadStage holds a draggable on the left and, on the right, an Outlined zone whose one spot is its whole box:
// its top half takes drops and its bottom half refuses them. OnOver sends what it hears.
func uploadStage(t *testing.T) (w *gunim.Window, z *DropZone, run func(int)) {
	t.Helper()
	d := NewDraggable(&block{h: 50}, "cover.png")
	z = NewDropZone(&block{h: 300})
	z.Outlined = true
	z.Spot = func(e input.Drop, _ *gunim.UI) (DropSpot, bool) {
		return DropSpot{Key: "zone", Rect: geom.Rc(0, 0, 400, 300), Radius: 10, Refused: e.Pos.Y >= 150}, true
	}
	z.OnOver = func(s DropSpot, over bool, _ *gunim.UI) gunim.Intent { return overSaid{s.Key, s.Refused, over} }
	w, run = stage(t, &halves{left: d, right: z})
	return w, z, run
}

// ringOf returns the dashed ring among ops, or nil.
func ringOf(ops []paint.Op) *paint.RibbonOp {
	for _, op := range ops {
		if r, ok := op.(*paint.RibbonOp); ok {
			return r
		}
	}
	return nil
}

// ringInk is the colour of the ring's dashes.
func ringInk(r *paint.RibbonOp) color.NRGBA {
	for _, q := range r.Points {
		if q.Color.A > 0 {
			c := q.Color
			c.A = 0xff
			return c
		}
	}
	return color.NRGBA{}
}

// An Outlined zone shows its fill and a dashed ring at rest; a plain one draws nothing of its own.
func TestAnOutlinedZoneShowsADashedRingAtRest(t *testing.T) {
	z := NewDropZone(&block{h: 168})
	w, run := stage(t, &frame{child: z, size: geom.Sz(226, 168)})
	run(2)
	plain := w.Offscreen().Ops()
	do(t, w, func(u *gunim.UI) { z.Outlined = true; u.Invalidate() })
	run(2)
	ops := w.Offscreen().Ops()
	if len(ops) != len(plain)+2 {
		t.Fatalf("an outlined zone draws %d ops to a plain one's %d, want its fill and its ring more", len(ops), len(plain))
	}
	var fill *paint.RRectOp
	for _, r := range rrects(ops) {
		if r.Fill.Solid == DropZoneFill.Default() {
			fill = r
		}
	}
	if fill == nil || fill.Radius != DropZoneRadius.Default() || fill.Rect != geom.Rc(0, 0, 226, 168) {
		t.Errorf("the zone's fill is %+v, want DropZoneFill over its box, DropZoneRadius round", fill)
	}
	r := ringOf(ops)
	if r == nil || ringInk(r) != DropZoneEdge.Default() || r.Points[0].Width != DropZoneEdgeWidth.Default() {
		t.Fatalf("the zone's ring is %+v, want DropZoneEdge, DropZoneEdgeWidth wide", r)
	}
	n := 1 + quads([]paint.Op{r})
	if n > 300 {
		t.Errorf("the zone's look at rest draws %d quads, want few more than three a dash", n)
	}
	t.Logf("an outlined zone 226 by 168 draws %d quads at rest", n)
}

// On every frame as a drag comes over an Outlined zone, its ring moves from DropZoneEdge to the accent and its wash
// grows, with no step back, and no second ring is drawn over it; on every frame as it leaves they go back.
func TestAnOutlinedZonesRingTakesTheLightOnEveryFrame(t *testing.T) {
	w, _, run := uploadStage(t)
	run(2)
	accent := Accent.Default()
	far := func(c color.NRGBA) int {
		d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		return d(c.R, accent.R) + d(c.G, accent.G) + d(c.B, accent.B)
	}
	wash := func(ops []paint.Op) uint8 {
		var a uint8
		for _, r := range rrects(ops) {
			if c := r.Fill.Solid; c.R == accent.R && c.G == accent.G && c.B == accent.B {
				a = max(a, c.A)
			}
		}
		return a
	}
	lastFar, lastWash := far(ringInk(ringOf(w.Offscreen().Ops()))), wash(w.Offscreen().Ops())
	w.Input(input.PointerDown{Pos: geom.Pt(5, 10), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 10), Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(600, 50), Time: time.Now()})
	for i := range 30 {
		run(1)
		ops := w.Offscreen().Ops()
		rings := 0
		for _, op := range ops {
			if _, ok := op.(*paint.RibbonOp); ok {
				rings++
			}
		}
		if rings != 1 {
			t.Fatalf("frame %d of the drag coming over: %d rings, want the zone's own alone", i, rings)
		}
		f, a := far(ringInk(ringOf(ops))), wash(ops)
		if f > lastFar || a < lastWash {
			t.Fatalf("frame %d of the drag coming over: the ring went %d to %d from the accent, the wash %d to %d", i, lastFar, f, lastWash, a)
		}
		lastFar, lastWash = f, a
	}
	if lastFar > 3 || lastWash == 0 {
		t.Fatalf("over the zone, the ring is %d from the accent and the wash %d", lastFar, lastWash)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(200, 50), Time: time.Now()})
	for i := range 40 {
		run(1)
		f, a := far(ringInk(ringOf(w.Offscreen().Ops()))), wash(w.Offscreen().Ops())
		if f < lastFar || a > lastWash {
			t.Fatalf("frame %d of the drag leaving: the ring went %d to %d from the accent, the wash %d to %d", i, lastFar, f, lastWash, a)
		}
		lastFar, lastWash = f, a
	}
	if r := ringOf(w.Offscreen().Ops()); ringInk(r) != DropZoneEdge.Default() || lastWash != 0 {
		t.Fatalf("left, the ring is %v and the wash %d, want DropZoneEdge and none", ringInk(r), lastWash)
	}
}

// OnOver tells the child as a drag comes over, turns refused, turns taken again and leaves, and only then.
func TestOnOverTellsTheChildWhatIsOverIt(t *testing.T) {
	w, _, run := uploadStage(t)
	run(1)
	w.Input(input.PointerDown{Pos: geom.Pt(5, 10), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 10), Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(600, 50), Time: time.Now()})
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(610, 60), Time: time.Now()})
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(610, 200), Time: time.Now()})
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(610, 60), Time: time.Now()})
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(200, 60), Time: time.Now()})
	run(2)
	want := []gunim.Intent{
		overSaid{"zone", false, true}, overSaid{"zone", true, true}, overSaid{"zone", false, true}, overSaid{"zone", false, false},
	}
	got := sent(w)
	if len(got) != len(want) {
		t.Fatalf("OnOver said %v, want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("OnOver said %v, want %v", got, want)
		}
	}
}
