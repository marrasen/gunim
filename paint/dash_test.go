package paint

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
)

// dashes counts the dashes along a dashed outline's ribbon: the runs of
// points that show some colour.
func dashes(pts []RibbonPoint) int {
	n, in := 0, false
	for _, q := range pts {
		on := q.Color.A > 0
		if on && !in {
			n++
		}
		in = on
	}
	return n
}

// onEdge reports whether q lies on the middle line of r's edge, its
// corners rad round, to a hundredth of a pixel.
func onEdge(q geom.Point, r geom.Rect, rad float32) bool {
	cx := min(max(q.X, r.Min.X+rad), r.Max.X-rad)
	cy := min(max(q.Y, r.Min.Y+rad), r.Max.Y-rad)
	dx, dy := q.X-cx, q.Y-cy
	d := float32(math.Hypot(float64(dx), float64(dy)))
	inside := q.X > r.Min.X+rad && q.X < r.Max.X-rad && q.Y > r.Min.Y+rad && q.Y < r.Max.Y-rad
	return !inside && math.Abs(float64(d-rad)) < 0.01
}

// A dashed outline is the shape's fill and one ribbon round its edge, in
// the stroke's colour and width, its ends in a gap. A whole number of
// dashes fits round it, near the length asked for: a 226 by 168 box with
// corners 10 round is 750.6 px round, 75 dashes and gaps of 6 and 4.
func TestADashedOutlineIsOneRibbonOfEvenDashes(t *testing.T) {
	var p Painter
	p.Reset()
	r := geom.Rc(0.75, 0.75, 224.5, 166.5)
	ink := color.NRGBA{R: 0x50, G: 0x58, B: 0x66, A: 0xff}
	p.RRectStroke(r, 9.25, Solid(color.NRGBA{R: 0x1a, A: 0xff}), Stroke{Width: 1.5, Color: ink, Dash: 6, Gap: 4})
	ops := p.Ops()
	if len(ops) != 2 {
		t.Fatalf("a dashed outline over a fill recorded %d ops, want the fill and one ribbon", len(ops))
	}
	if f, ok := ops[0].(*RRectOp); !ok || f.Stroke != (Stroke{}) {
		t.Fatalf("the first op is %#v, want the fill with no stroke", ops[0])
	}
	rb, ok := ops[1].(*RibbonOp)
	if !ok {
		t.Fatalf("the outline is a %T, want a ribbon", ops[1])
	}
	pts := rb.Points
	if pts[0].Color.A != 0 || pts[len(pts)-1].Color.A != 0 {
		t.Errorf("the outline's ends show alpha %d and %d, want both in a gap", pts[0].Color.A, pts[len(pts)-1].Color.A)
	}
	if d := pts[0].At.Sub(pts[len(pts)-1].At); math.Hypot(float64(d.X), float64(d.Y)) > 1e-3 {
		t.Errorf("the outline starts at %v and ends at %v, want it closed", pts[0].At, pts[len(pts)-1].At)
	}
	round := float64(2*(r.Size().W+r.Size().H-4*9.25)) + 2*math.Pi*9.25
	if got, want := dashes(pts), int(math.Round(round/10)); got != want {
		t.Errorf("the outline has %d dashes, want %d", got, want)
	}
	for _, q := range pts {
		if !onEdge(q.At, r, 9.25) {
			t.Fatalf("a point at %v lies off the box's edge", q.At)
		}
		if q.Width != 1.5 || q.Color.A > 0 && (q.Color.R != ink.R || q.Color.G != ink.G || q.Color.B != ink.B) {
			t.Fatalf("a point is %+v, want the stroke's colour 1.5 wide", q)
		}
	}
	// Each dash is about 6 long, with a gap of about 4 after it.
	on, last, start := false, pts[0].At, float32(0)
	var along float32
	for _, q := range pts[1:] {
		d := q.At.Sub(last)
		along += float32(math.Hypot(float64(d.X), float64(d.Y)))
		last = q.At
		if q.Color.A == 0xff && !on {
			on, start = true, along
		}
		if q.Color.A < 0xff && on {
			on = false
			if l := along - start; l < 4.5 || l > 6 {
				t.Fatalf("a dash shows whole over %v px, want about 5, its ends fading over the 6", l)
			}
		}
	}
	if len(pts) > 400 {
		t.Errorf("the outline has %d points, want few more than four a dash", len(pts))
	}
}

// A dashed stroke through DrawRRect draws as RRectStroke's does, and a
// stroke with no dash stays one op.
func TestDrawRRectDashesAsRRectStrokeDoes(t *testing.T) {
	var a, b Painter
	a.Reset()
	b.Reset()
	s := Stroke{Width: 1, Color: color.NRGBA{A: 0xff}, Dash: 4}
	a.RRectStroke(geom.Rc(0, 0, 50, 30), 6, Fill{}, s)
	b.DrawRRect(RRectOp{Rect: geom.Rc(0, 0, 50, 30), Radius: 6, Stroke: s})
	ra, ok1 := a.Ops()[len(a.Ops())-1].(*RibbonOp)
	rb, ok2 := b.Ops()[len(b.Ops())-1].(*RibbonOp)
	if !ok1 || !ok2 || !sameRibbon(ra, rb) {
		t.Fatalf("DrawRRect's dashed outline differs from RRectStroke's")
	}
	if dashes(ra.Points) != int(math.Round((2*(50+30-24)+2*math.Pi*6)/8)) {
		t.Errorf("a zero gap is not as long as the dash: %d dashes", dashes(ra.Points))
	}
	var c Painter
	c.Reset()
	c.RRectStroke(geom.Rc(0, 0, 50, 30), 6, Fill{}, Stroke{Width: 1, Color: color.NRGBA{A: 0xff}})
	if len(c.Ops()) != 1 {
		t.Fatalf("a solid stroke recorded %d ops, want one", len(c.Ops()))
	}
}

// A dashed outline drawn every frame allocates nothing once warm.
func TestADashedOutlineAllocatesNothing(t *testing.T) {
	var p Painter
	s := Stroke{Width: 1.5, Color: color.NRGBA{A: 0xff}, Dash: 6, Gap: 4}
	frame := func() {
		p.Reset()
		p.RRectStroke(geom.Rc(0, 0, 226, 168), 10, Fill{}, s)
	}
	for range 3 {
		frame()
	}
	if n := testing.AllocsPerRun(20, frame); n > 0 {
		t.Fatalf("a dashed outline allocates %v times a frame", n)
	}
}

// A dash too short to see is drawn as a dash and gap 2 device pixels long together, both grown alike: a box 100 by
// 50 with dashes of 0.01 and of a millionth of a pixel draws as one with dashes of 1, about 150 dashes, where it once
// drew 58 302 points. At a scale of 2 the floor is 1 logical pixel, and a dash longer than the outline is one dash.
func TestATinyDashIsDrawnAtTwoDevicePixels(t *testing.T) {
	ribbon := func(p *Painter) *RibbonOp {
		t.Helper()
		ops := p.Ops()
		r, ok := ops[len(ops)-1].(*RibbonOp)
		if !ok {
			t.Fatalf("the outline is a %T, want a ribbon", ops[len(ops)-1])
		}
		return r
	}
	box := geom.Rc(0, 0, 100, 50)
	round := 2.0 * (100 + 50)
	for _, d := range []float32{0.01, 1e-6} {
		var p Painter
		p.Reset()
		p.RRectStroke(box, 0, Fill{}, Stroke{Width: 1, Color: color.NRGBA{A: 0xff}, Dash: d, Gap: d})
		r := ribbon(&p)
		if got, want := dashes(r.Points), int(math.Round(round/2)); got != want {
			t.Errorf("dashes of %v draw %d dashes, want %d, 2 px a dash and gap", d, got, want)
		}
		if len(r.Points) > 700 {
			t.Errorf("dashes of %v draw %d points, want few more than four a dash", d, len(r.Points))
		}
	}
	var p Painter
	p.Reset()
	p.SetSnap(Snap{Scale: 2})
	p.RRectStroke(box, 0, Fill{}, Stroke{Width: 1, Color: color.NRGBA{A: 0xff}, Dash: 0.01})
	if got, want := dashes(ribbon(&p).Points), int(math.Round(round/1)); got != want {
		t.Errorf("at a scale of 2 tiny dashes draw %d dashes, want %d, a logical pixel a dash and gap", got, want)
	}
	p.Reset()
	p.RRectStroke(box, 0, Fill{}, Stroke{Width: 1, Color: color.NRGBA{A: 0xff}, Dash: float32(math.Inf(1))})
	if got := dashes(ribbon(&p).Points); got != 1 {
		t.Errorf("an endless dash draws %d dashes, want one", got)
	}
}
