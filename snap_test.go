package gunim

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

var (
	snapBack = color.NRGBA{R: 17, G: 19, B: 24, A: 0xff}
	snapFill = color.NRGBA{R: 32, G: 36, B: 45, A: 0xff}
	snapRing = color.NRGBA{R: 50, G: 56, B: 68, A: 0xff}
)

// ringBox is a tab: a box filled snapFill with a 1 px ring of snapRing
// inside its edge, as CSS draws an inset box-shadow. It notes where it
// was drawn.
type ringBox struct {
	size geom.Size
	at   geom.Point
}

func (b *ringBox) Layout(c Constraints, _ Frame, _ Children) geom.Size { return c.Constrain(b.size) }
func (b *ringBox) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	b.at = p.Transform().Apply(geom.Point{})
	p.DrawRRect(paint.RRectOp{Rect: geom.Rect{Max: box.Point()}, Radius: 7, Fill: paint.Solid(snapFill),
		Inset: [2]paint.Shadow{{Spread: 1, Color: snapRing}}})
}

// slide fills the window snapBack and places its children down from
// (10, y), each under the one before, y a spring.
type slide struct{ y *anim.Float }

func newSlide(y float32) *slide { return &slide{y: anim.NewFloat(y)} }

func (s *slide) Step(dt time.Duration) bool { return s.y.Step(dt) }
func (s *slide) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	y := s.y.Value()
	for k := range kids.All {
		k.Place(geom.Pt(10, y))
		y += k.Layout(Constraints{Max: c.Max}).H
	}
	return c.Max
}
func (s *slide) Paint(p *paint.Painter, _ Frame, box geom.Size, kids Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(snapBack))
	for k := range kids.All {
		k.Paint(p)
	}
}

// slideStage mounts a slide at y holding kids, and runs it a few frames.
func slideStage(t *testing.T, y float32, kids ...Node) (*Window, *slide) {
	t.Helper()
	w := NewOffscreen(geom.Sz(200, 100), nil)
	s := newSlide(y)
	w.ui.Insert(w.ui.Root(), s)
	for _, k := range kids {
		w.ui.Insert(s, k)
	}
	run(w, 3)
	return w, s
}

// ringOp is the ring box's op in the window's last frame, in device pixels.
func ringOp(t *testing.T, w *Window) geom.Rect {
	t.Helper()
	for _, op := range w.mustOffscreen(t).Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Inset[0].Color == snapRing {
			sc := w.ui.w.dw.Scale()
			return geom.Rect{Min: r.Transform.Apply(r.Rect.Min).Mul(sc), Max: r.Transform.Apply(r.Rect.Max).Mul(sc)}
		}
	}
	t.Fatal("the frame drew no ring")
	return geom.Rect{}
}

// A 28 px tab centred in a 39 px bar is laid out at y 5.5. At rest it is
// drawn on whole pixels, as Chrome draws it: its 1 px ring covers one row
// at full strength, top and bottom, rather than two rows at half.
func TestARingCentredOnAHalfPixelCoversOneRow(t *testing.T) {
	tab := &ringBox{size: geom.Sz(100, 28)}
	w, _ := slideStage(t, (39.0-28)/2, tab)
	if got := ringOp(t, w); got != (geom.Rc(10, 6, 100, 28)) {
		t.Fatalf("the tab laid out at y 5.5 is drawn at %v, want on whole pixels at y 6", got)
	}
	img := pixelsOf(t, w)
	px := func(y int) color.RGBA { return img.RGBAAt(60, y) }
	want := func(c color.NRGBA) color.RGBA { return color.RGBA(c) }
	for _, c := range []struct {
		y    int
		want color.NRGBA
	}{{5, snapBack}, {6, snapRing}, {7, snapFill}, {32, snapFill}, {33, snapRing}, {34, snapBack}} {
		if got := px(c.y); !closeTo(got, want(c.want)) {
			t.Errorf("row %d is %v, want %v: the ring is one row at full strength", c.y, got, c.want)
		}
	}
}

// At a zoom of 2 the same tab lands on whole device pixels too.
func TestARingSnapsToDevicePixelsWhenZoomed(t *testing.T) {
	for _, z := range []float32{1.5, 2} {
		tab := &ringBox{size: geom.Sz(100, 28)}
		w, _ := slideStage(t, 5.3, tab)
		w.ui.SetZoom(z)
		run(w, 2)
		got := ringOp(t, w)
		for _, v := range []float32{got.Min.X, got.Min.Y, got.Max.X, got.Max.Y} {
			if v != float32(math.Floor(float64(v))) {
				t.Fatalf("zoomed %v, the tab is drawn at %v device pixels, want each edge on a whole one", z, got)
			}
		}
	}
}

// A node a spring moves is drawn where the spring puts it, to the fraction
// of a pixel, on every frame it moves, so it glides. It lands on the whole
// pixel nearest where it rests in the frame its spring lands, moved half a
// pixel at most: no whole-pixel hop at the end. A still node beside it
// stays on whole pixels all the while.
func TestAMovingNodeGlidesAndLandsSnapped(t *testing.T) {
	for _, c := range []struct {
		name   string
		motion anim.Motion
		to     float32
	}{
		{"a spring to a half pixel", anim.Spring{Response: 0.3, Damping: 1}, 30.5},
		{"a bouncy spring to a fraction", anim.Spring{Response: 0.3, Damping: 0.4}, 30.3},
		{"a spring to a whole pixel", anim.Spring{Response: 0.3, Damping: 1}, 30},
	} {
		tab := &ringBox{size: geom.Sz(100, 20)}
		w, s := slideStage(t, 2.5, tab)
		still := &ringBox{size: geom.Sz(40, 10)}
		hold := &snapAt{at: geom.Pt(150, 40.5)}
		w.ui.Insert(w.ui.Root(), hold)
		w.ui.Insert(hold, still)
		run(w, 2)
		if tab.at.Y != 3 || still.at.Y != 41 {
			t.Fatalf("%s: at rest the tab is drawn at y %v and the still box at %v, want 3 and 41", c.name, tab.at.Y, still.at.Y)
		}
		s.y.Animate(c.to, c.motion)
		was, glided, landed := tab.at.Y, false, false
		for i := range 300 {
			run(w, 1)
			want := s.y.Value()
			moving := w.ui.animating
			if !moving {
				want = paint.Round(want)
				landed = true
			}
			if tab.at.Y != want {
				t.Fatalf("%s, frame %d: the tab is drawn at y %v, want %v, moving %v", c.name, i, tab.at.Y, want, moving)
			}
			if want != paint.Round(want) {
				glided = true
			}
			if still.at.Y != 41 {
				t.Fatalf("%s, frame %d: the still box beside it is drawn at y %v, want 41", c.name, i, still.at.Y)
			}
			if landed {
				// Its last step, and half a pixel at most beyond it.
				if abs(tab.at.Y-was) > abs(c.to-was)+0.5 {
					t.Fatalf("%s: landing, the tab went from %v to %v", c.name, was, tab.at.Y)
				}
				break
			}
			was = tab.at.Y
		}
		if !glided || !landed {
			t.Fatalf("%s: glided %v, landed %v", c.name, glided, landed)
		}
		run(w, 3)
		if want := paint.Round(c.to); tab.at.Y != want {
			t.Fatalf("%s: at rest the tab is drawn at y %v, want %v", c.name, tab.at.Y, want)
		}
	}
}

// Moved by a spring with animation off, a node lands on whole pixels at once.
func TestAMovingNodeLandsSnappedWithAnimationOff(t *testing.T) {
	t.Cleanup(func() { anim.SetScale(1) })
	tab := &ringBox{size: geom.Sz(100, 20)}
	w, s := slideStage(t, 2, tab)
	s.y.Animate(40, anim.Spring{Response: 0.3, Damping: 1})
	run(w, 3)
	anim.SetScale(0)
	run(w, 1)
	if tab.at.Y != 40 {
		t.Fatalf("with animation turned off mid-glide the tab is drawn at y %v, want 40", tab.at.Y)
	}
	s.y.Animate(12.5, anim.Spring{Response: 0.3, Damping: 1})
	run(w, 1)
	if tab.at.Y != 13 {
		t.Fatalf("moved with animation off, the tab is drawn at y %v, want 13", tab.at.Y)
	}
}

// Snapping never builds up down a tree: each node lands on the whole pixel
// nearest where layout put it in the window, wherever its parent landed.
func TestNestedNodesSnapFromWhereLayoutPutThem(t *testing.T) {
	inner := &ringBox{size: geom.Sz(20, 10)}
	outer := &snapAt{at: geom.Pt(0.4, 0.4)}
	w, _ := slideStage(t, 5.4, outer)
	w.ui.Insert(outer, inner)
	run(w, 2)
	// Layout puts the inner box at 10.4 across and 5.8 down: 10 and 6.
	if inner.at != geom.Pt(10, 6) {
		t.Fatalf("the inner box is drawn at %v, want (10, 6)", inner.at)
	}
	// Its far edge, laid out at 30.4 and 15.8, ends on 30 and 16, where
	// what follows it starts.
	if got := ringOp(t, w); got != (geom.Rc(10, 6, 20, 10)) {
		t.Fatalf("the inner box is drawn over %v, want (10, 6) to (30, 16)", got)
	}
	if r, ok := w.ui.Bounds(inner); !ok || r != (geom.Rc(10, 6, 20, 10)) {
		t.Fatalf("the inner box's bounds are %v, want as drawn, (10, 6) to (30, 16)", r)
	}
}

// A Steady subtree at a half pixel is carried from frame to frame while
// nothing in it moves, with the same snapped ops, as something else in the
// window animates.
func TestASteadySubtreeOnAHalfPixelIsCarriedSnapped(t *testing.T) {
	for _, debug := range []bool{false, true} {
		was := steadyDebug
		steadyDebug = debug
		row := &steadyRow{key: 1, ok: true, colour: rowBlue}
		w := newTestWindow()
		leaf := &steadyLeaf{}
		h := &snapAt{at: geom.Pt(0.5, 10.5)}
		w.ui.Insert(w.ui.Root(), h)
		w.ui.Insert(h, row)
		w.ui.Insert(row, leaf)
		w.ui.Insert(w.ui.Root(), &ticker{})
		run(w, 10)
		first := rowOps(t, w)
		painted, leafPainted := row.painted, leaf.painted
		run(w, 10)
		steadyDebug = was
		if !debug && (row.painted != painted || leaf.painted != leafPainted) {
			t.Fatalf("ten frames at rest, the row was painted %d times more and its child %d", row.painted-painted, leaf.painted-leafPainted)
		}
		if got := rowOps(t, w); got != first {
			t.Fatalf("debug %v: the carried row is drawn at %v, first at %v", debug, got, first)
		}
		if first[0].Min != geom.Pt(1, 11) || first[1].Min != geom.Pt(11, 21) {
			t.Fatalf("debug %v: the row and its child are drawn at %v, want on whole pixels from (1, 11)", debug, first)
		}
	}
}

// rowOps is where the window's last frame drew the steadyRow's box and its
// leaf's, in the window.
func rowOps(t *testing.T, w *Window) (got [2]geom.Rect) {
	t.Helper()
	n := 0
	for _, op := range w.mustOffscreen(t).Ops() {
		r, ok := op.(*paint.RRectOp)
		if !ok || (r.Fill != paint.Solid(rowBlue) && r.Fill != paint.Solid(color.NRGBA{G: 0xff, A: 0xff})) {
			continue
		}
		if n < 2 {
			got[n] = geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
		}
		n++
	}
	if n != 2 {
		t.Fatalf("the frame drew %d of the row's boxes, want 2", n)
	}
	return got
}

// snapAt places its children at at, as laid out within the room it has.
type snapAt struct{ at geom.Point }

func (h *snapAt) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	for k := range kids.All {
		k.Layout(Constraints{Max: c.Max})
		k.Place(h.at)
	}
	return c.Max
}
func (h *snapAt) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

func abs(v float32) float32 { return max(v, -v) }
