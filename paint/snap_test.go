package paint

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
)

// snapped records r with p as it stands, with an outline stroke wide, and
// returns the rectangle the op holds, in device pixels at scale.
func snapped(p *Painter, r geom.Rect, stroke, scale float32) geom.Rect {
	if stroke > 0 {
		p.RRectStroke(r, 4, Solid(color.NRGBA{A: 0xff}), Stroke{Width: stroke, Color: color.NRGBA{A: 0xff}})
	} else {
		p.RRect(r, 4, Solid(color.NRGBA{A: 0xff}))
	}
	op := p.Ops()[len(p.Ops())-1].(*RRectOp)
	return geom.Rect{Min: op.Transform.Apply(op.Rect.Min).Mul(scale), Max: op.Transform.Apply(op.Rect.Max).Mul(scale)}
}

func whole(v float32) bool { return v == float32(math.Floor(float64(v))) }

// With snapping set, a rounded rectangle's edges land on the device pixels
// nearest where they were asked for, and its outline's outside edges do.
func TestARoundedRectangleSnapsItsEdgesToDevicePixels(t *testing.T) {
	for _, c := range []struct {
		name          string
		scale, stroke float32
		at            Transform
		r             geom.Rect
		want          geom.Rect
	}{
		{"a tab on a half pixel", 1, 0, Translate(geom.Pt(10, 5.5)), geom.Rc(0, 0, 100, 28), geom.Rc(10, 6, 100, 28)},
		{"a box of a fractional size", 1, 0, Translate(geom.Pt(0, 5.4)), geom.Rc(0, 0, 20, 10.3), geom.Rect{Min: geom.Pt(0, 5), Max: geom.Pt(20, 16)}},
		{"at a scale of 2", 2, 0, Translate(geom.Pt(10.3, 5.2)), geom.Rc(0, 0, 20, 10), geom.Rc(21, 10, 40, 20)},
		{"at a scale of 1.5", 1.5, 0, Translate(geom.Pt(10.3, 5.3)), geom.Rc(0, 0, 20, 10), geom.Rect{Min: geom.Pt(15, 8), Max: geom.Pt(45, 23)}},
		{"under a scale", 1, 0, Scale(1.25, geom.Point{}), geom.Rc(2, 2, 20, 10), geom.Rect{Min: geom.Pt(3, 3), Max: geom.Pt(28, 15)}},
		// The outline's outside, drawn from 5.3 to 26.3, snaps to 5 and 26, so the 1 px stroke along its
		// middle covers rows 5 and 25 whole.
		{"a 1 px outline", 1, 1, Translate(geom.Pt(0, 0.3)), geom.Rc(0, 5.5, 20, 20), geom.Rect{Min: geom.Pt(0.5, 5.5), Max: geom.Pt(20.5, 25.5)}},
	} {
		var p Painter
		p.Reset()
		p.Push(c.at)
		p.SetSnap(Snap{Scale: c.scale})
		got := snapped(&p, c.r, c.stroke, c.scale)
		want := c.want
		if c.stroke > 0 {
			want = geom.Rect{Min: want.Min.Mul(c.scale), Max: want.Max.Mul(c.scale)}
		}
		if got != want {
			t.Errorf("%s: drawn over %v, want %v", c.name, got, want)
		}
		if c.stroke == 0 && !(whole(got.Min.X) && whole(got.Min.Y) && whole(got.Max.X) && whole(got.Max.Y)) {
			t.Errorf("%s: drawn over %v, want every edge on a whole device pixel", c.name, got)
		}
	}
}

// A shape drawn shifted onto whole pixels snaps its far edge from where
// layout put it, so a box of a fractional size ends on the pixel the box
// after it starts on.
func TestAShiftedRoundedRectangleSnapsFromWhereItWasLaidOut(t *testing.T) {
	var p Painter
	p.Reset()
	// Laid out at y 5.4, 10.3 tall, the box is drawn moved up 0.4 onto y 5.
	p.Push(Translate(geom.Pt(0, 5)))
	p.SetSnap(Snap{Scale: 1, Shift: geom.Pt(0, -0.4)})
	got := snapped(&p, geom.Rc(0, 0, 20, 10.3), 0, 1)
	// It ends at 15.7 as laid out: on 16, where the box after it starts.
	if want := (geom.Rect{Min: geom.Pt(0, 5), Max: geom.Pt(20, 16)}); got != want {
		t.Fatalf("drawn over %v, want %v", got, want)
	}
}

// A shape that snapping can't keep whole stays as it was asked for: a side
// under a pixel across, a turned shape, and any shape with snapping off.
func TestARoundedRectangleSnapsOnlyWhereItCan(t *testing.T) {
	for _, c := range []struct {
		name  string
		snap  Snap
		at    Transform
		r     geom.Rect
		check func(got geom.Rect) bool
	}{
		{"a hairline", Snap{Scale: 1}, Translate(geom.Pt(0, 5.3)), geom.Rc(0.2, 0, 20, 0.5),
			func(g geom.Rect) bool { return g == geom.Rect{Min: geom.Pt(0.2, 5.3), Max: geom.Pt(20.2, 5.8)} }},
		{"turned", Snap{Scale: 1}, Rotate(0.3, geom.Point{}), geom.Rc(0.5, 0.5, 20, 10),
			func(g geom.Rect) bool { return true }},
		{"snapping off", Snap{}, Translate(geom.Pt(0, 5.5)), geom.Rc(0, 0, 20, 10),
			func(g geom.Rect) bool { return g == geom.Rc(0, 5.5, 20, 10) }},
	} {
		var p Painter
		p.Reset()
		p.Push(c.at)
		p.SetSnap(c.snap)
		p.RRect(c.r, 0, Solid(color.NRGBA{A: 0xff}))
		op := p.Ops()[0].(*RRectOp)
		if c.name == "turned" && op.Rect != c.r {
			t.Errorf("turned, the shape was moved to %v from %v", op.Rect, c.r)
		}
		got := geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)}
		if !c.check(got) {
			t.Errorf("%s: drawn over %v", c.name, got)
		}
	}
}

// Only a straight side snaps: a circle stays where it was asked for, and a
// pill snaps its flat top and bottom, not its round ends.
func TestOnlyAStraightSideSnaps(t *testing.T) {
	for _, c := range []struct {
		name   string
		r      geom.Rect
		radius float32
		want   geom.Rect
	}{
		{"a dot", geom.Rc(10.3, 5.3, 6, 6), 3, geom.Rc(10.3, 5.3, 6, 6)},
		{"a dot with a larger radius", geom.Rc(10.3, 5.3, 6, 6), 40, geom.Rc(10.3, 5.3, 6, 6)},
		{"a pill", geom.Rc(10.3, 5.3, 40, 12), 6, geom.Rc(10.3, 5, 40, 12)},
		{"a standing pill", geom.Rc(10.3, 5.3, 12, 40), 6, geom.Rc(10, 5.3, 12, 40)},
	} {
		var p Painter
		p.Reset()
		p.SetSnap(Snap{Scale: 1})
		p.RRect(c.r, c.radius, Solid(color.NRGBA{A: 0xff}))
		if got := p.Ops()[0].(*RRectOp).Rect; got != c.want {
			t.Errorf("%s: drawn over %v, want %v", c.name, got, c.want)
		}
	}
}

// A new frame starts with snapping off, for the engine to set.
func TestResetTurnsSnappingOff(t *testing.T) {
	var p Painter
	p.Reset()
	p.SetSnap(Snap{Scale: 2, Shift: geom.Pt(0.5, 0)})
	p.Reset()
	if s := p.Snap(); s != (Snap{}) {
		t.Fatalf("after Reset the painter snaps %v", s)
	}
}

// Round rounds halves up, the same way across the page, and leaves what
// can't be rounded as it is.
func TestRoundRoundsHalvesUp(t *testing.T) {
	for _, c := range [][2]float32{
		{5.5, 6}, {5.49, 5}, {-0.5, 0}, {-0.51, -1}, {-1.5, -1}, {0, 0}, {-3, -3}, {1e9, 1e9}, {-1e9, -1e9},
		{8388607.5, 8388608},
	} {
		if got := Round(c[0]); got != c[1] {
			t.Errorf("Round(%v) is %v, want %v", c[0], got, c[1])
		}
	}
	if nan := float32(math.NaN()); Round(nan) == Round(nan) {
		t.Error("Round of NaN is a number")
	}
}

// While a node's springs move, StillY snaps a shape's top and bottom and
// leaves its sides at the fraction, so a line that slides sideways keeps
// its rows; StillX does the same across. Still snaps all four, and each
// gives back what was in force before it.
func TestStillYSnapsOnlyTheTopAndBottom(t *testing.T) {
	var p Painter
	p.Reset()
	p.Push(Translate(geom.Pt(10.25, 5.25)))
	p.SetSnap(Snap{Scale: 1.5, Glide: true})
	r := geom.Rc(0.3, 30.5, 40, 10)
	free := snapped(&p, r, 0, 1.5)
	if whole(free.Min.X) || whole(free.Min.Y) {
		t.Fatalf("gliding, the line is drawn over %v, want it at the fraction", free)
	}
	for _, c := range []struct {
		name         string
		still        func() func()
		wantX, wantY bool
	}{{"StillY", p.StillY, false, true}, {"StillX", p.StillX, true, false}, {"Still", p.Still, true, true}} {
		end := c.still()
		got := snapped(&p, r, 0, 1.5)
		end()
		if x := whole(got.Min.X) && whole(got.Max.X); x != c.wantX {
			t.Errorf("%s: drawn from x %v to %v, want sides on whole pixels %v", c.name, got.Min.X, got.Max.X, c.wantX)
		}
		if y := whole(got.Min.Y) && whole(got.Max.Y); y != c.wantY {
			t.Errorf("%s: drawn from y %v to %v, want top and bottom on whole pixels %v", c.name, got.Min.Y, got.Max.Y, c.wantY)
		}
		if !c.wantX && got.Min.X != free.Min.X {
			t.Errorf("%s: the sides moved from %v to %v", c.name, free.Min.X, got.Min.X)
		}
		if again := snapped(&p, r, 0, 1.5); again != free {
			t.Errorf("after %s ends the line is drawn over %v, want %v as before", c.name, again, free)
		}
	}
	// Nested, the inner one ends first and the outer one holds.
	endY := p.StillY()
	endAll := p.Still()
	endAll()
	if got := snapped(&p, r, 0, 1.5); whole(got.Min.X) || !whole(got.Min.Y) {
		t.Errorf("back inside StillY the line is drawn over %v", got)
	}
	endY()
}
