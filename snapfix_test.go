package gunim

import (
	"bytes"
	"image/color"
	"log"
	"testing"
	"time"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

var fracBlue = color.NRGBA{B: 0xff, A: 0xff}

// fracRow is a Steady node whose key never changes: a box 100 by 17.6,
// filled fracBlue. It counts its paints.
type fracRow struct{ painted int }

func (r *fracRow) SteadyKey(Frame) (any, bool)                         { return 1, true }
func (r *fracRow) Layout(c Constraints, _ Frame, _ Children) geom.Size { return geom.Sz(100, 17.6) }
func (r *fracRow) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	r.painted++
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(fracBlue))
}

// fracOp is where the window's last frame drew the fracBlue box, in the window.
func fracOp(t *testing.T, w *Window) geom.Rect {
	t.Helper()
	for _, op := range w.mustOffscreen(t).Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill == paint.Solid(fracBlue) {
			return geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
		}
	}
	t.Fatal("the frame drew no box")
	return geom.Rect{}
}

// steadyLogs runs fn with the steady check set to debug, and returns what it logged.
func steadyLogs(debug bool, fn func()) string {
	var logged bytes.Buffer
	was, wasOut := steadyDebug, log.Writer()
	steadyDebug = debug
	log.SetOutput(&logged)
	defer func() { steadyDebug = was; log.SetOutput(wasOut) }()
	fn()
	return logged.String()
}

// A Steady node moved from one place to another that snaps to the same
// pixel is drawn anew, since its far edge snaps from where it was laid
// out: laid at 10.25, 17.6 tall, it ends on 28, though at 9.75 it ended
// on 27.
func TestASteadyNodeMovedWithinAPixelIsDrawnAnew(t *testing.T) {
	for _, debug := range []bool{false, true} {
		var got geom.Rect
		logged := steadyLogs(debug, func() {
			w := newTestWindow()
			row := &fracRow{}
			h := &snapAt{at: geom.Pt(0, 9.75)}
			w.ui.Insert(w.ui.Root(), h)
			w.ui.Insert(h, row)
			run(w, 5)
			if r := fracOp(t, w); r.Min.Y != 10 || r.Max.Y != 27 {
				t.Errorf("laid at 9.75 the row is drawn over %v, want 10 to 27", r)
			}
			h.at = geom.Pt(0, 10.25)
			w.ui.Invalidate()
			run(w, 5)
			got = fracOp(t, w)
		})
		if got.Min.Y != 10 || got.Max.Y != 28 {
			t.Errorf("debug %v: laid at 10.25 the row is drawn over %v, want 10 to 28", debug, got)
		}
		if logged != "" {
			t.Errorf("debug %v: the steady check logged %q", debug, logged)
		}
	}
}

// A Steady node a spring moves, beside a playhead that keeps the window
// drawing, lands snapped and is carried snapped: its last step drew it
// at its fraction, and that run is never carried on.
func TestASteadyNodeLandingBesideAPlayheadIsCarriedSnapped(t *testing.T) {
	for _, debug := range []bool{false, true} {
		var got geom.Rect
		painted := 0
		logged := steadyLogs(debug, func() {
			row := &fracRow{}
			w, s := slideStage(t, 2, row)
			w.ui.Insert(w.ui.Root(), &ticker{})
			run(w, 5)
			s.y.Animate(30, anim.Spring{Response: 0.3, Damping: 1})
			run(w, 200)
			n := row.painted
			run(w, 10)
			got, painted = fracOp(t, w), row.painted-n
		})
		if got.Min.Y != 30 || got.Max.Y != 48 {
			t.Errorf("debug %v: landed at y 30, the row is drawn over %v, want 30 to 48", debug, got)
		}
		if !debug && painted != 0 {
			t.Errorf("at rest beside the playhead, the row was painted %d times in ten frames", painted)
		}
		if logged != "" {
			t.Errorf("debug %v: the steady check logged %q", debug, logged)
		}
	}
}

// fadeBox is a box 100.4 by 17.6 whose springs fade its colour while
// left counts down, as a button's hover does.
type fadeBox struct{ left int }

func (b *fadeBox) Step(time.Duration) bool {
	if b.left > 0 {
		b.left--
		return true
	}
	return false
}
func (b *fadeBox) Layout(c Constraints, _ Frame, _ Children) geom.Size { return geom.Sz(100.4, 17.6) }
func (b *fadeBox) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 4, paint.Solid(fracBlue))
}

// A colour fade moves nothing: the box stays on the same whole pixels on
// every frame of it.
func TestAColourFadeKeepsTheBoxSnapped(t *testing.T) {
	b := &fadeBox{}
	w, _ := slideStage(t, 2, b)
	want := fracOp(t, w)
	if want != (geom.Rect{Min: geom.Pt(10, 2), Max: geom.Pt(110, 20)}) {
		t.Fatalf("at rest the box is drawn over %v, want (10, 2) to (110, 20)", want)
	}
	b.left = 8
	for i := range 12 {
		run(w, 1)
		if got := fracOp(t, w); got != want {
			t.Fatalf("frame %d of the fade: the box is drawn over %v, want %v", i, got, want)
		}
	}
}

// A part a node's own springs move is drawn to the fraction of a pixel
// with Unsnap, while the rest of the node stays snapped.
type partGlider struct{ x *anim.Float }

func (g *partGlider) Step(dt time.Duration) bool { return g.x.Step(dt) }
func (g *partGlider) Layout(c Constraints, _ Frame, _ Children) geom.Size {
	return geom.Sz(100.4, 17.6)
}
func (g *partGlider) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(fracBlue))
	if g.x.Active() {
		defer p.Unsnap()()
	}
	p.RRect(geom.Rc(g.x.Value(), 2, 20, 10), 0, paint.Solid(snapRing))
}

func TestAPartUnsnappedGlidesInASnappedNode(t *testing.T) {
	g := &partGlider{x: anim.NewFloat(0)}
	w, _ := slideStage(t, 2, g)
	part := func() geom.Rect {
		for _, op := range w.mustOffscreen(t).Ops() {
			if r, ok := op.(*paint.RRectOp); ok && r.Fill == paint.Solid(snapRing) {
				return geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
			}
		}
		t.Fatal("no part drawn")
		return geom.Rect{}
	}
	g.x.Animate(40.3, anim.Spring{Response: 0.3, Damping: 1})
	glided := false
	for range 300 {
		run(w, 1)
		if fracOp(t, w) != (geom.Rect{Min: geom.Pt(10, 2), Max: geom.Pt(110, 20)}) {
			t.Fatalf("as its part glides, the box is drawn over %v", fracOp(t, w))
		}
		if !g.x.Active() {
			break
		}
		if got, want := part().Min.X, 10+g.x.Value(); got != want {
			t.Fatalf("gliding, the part is drawn at x %v, want %v", got, want)
		}
		glided = glided || part().Min.X != paint.Round(part().Min.X)
	}
	if !glided {
		t.Fatal("the part never stood between pixels")
	}
	if got := part().Min.X; got != 50 {
		t.Fatalf("at rest the part is drawn at x %v, want 50", got)
	}
}

// A node takes the pointer, and tells assistive technology it stands,
// over the box it is drawn over: laid at y 10.6, 17.6 tall, from 11 to 28.
func TestANodeTakesThePointerWhereItIsDrawn(t *testing.T) {
	row := &fracRow{}
	w := newTestWindow()
	h := &snapAt{at: geom.Pt(0, 10.6)}
	w.ui.Insert(w.ui.Root(), h)
	w.ui.Insert(h, row)
	run(w, 3)
	if r := fracOp(t, w); r.Min.Y != 11 || r.Max.Y != 28 {
		t.Fatalf("the row is drawn over %v, want 11 to 28", r)
	}
	rs := w.ui.index[row]
	for _, c := range []struct {
		y  float32
		in bool
	}{{10.8, false}, {11.1, true}, {27.9, true}, {28.3, false}} {
		hit := w.ui.hit(w.ui.root, geom.Pt(50, c.y))
		if got := hit != nil && hit.within(rs); got != c.in {
			t.Errorf("at y %v the pointer is on the row %v, want %v", c.y, got, c.in)
		}
	}
	if b := w.ui.accessNode(rs, access.Info{}).Bounds; b.Min.Y != 11 || b.Max.Y != 28 {
		t.Errorf("assistive technology is told the row stands over %v, want 11 to 28", b)
	}
}

// clipBox clips what it draws to its box, and fills the box.
type clipBox struct{}

func (clipBox) Layout(c Constraints, _ Frame, _ Children) geom.Size { return geom.Sz(100, 17.6) }
func (clipBox) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(fracBlue))
}

// A clip on a node's box ends where the box is drawn to, so it shaves
// nothing off it.
func TestAClipOnABoxEndsWhereTheBoxDoes(t *testing.T) {
	w, _ := slideStage(t, 10.4, clipBox{})
	box := fracOp(t, w)
	for _, op := range w.mustOffscreen(t).Ops() {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			b := l.Opts.Bounds
			got := geom.Rect{Min: l.Transform.Apply(b.Min), Max: l.Transform.Apply(b.Max)}
			if got != box {
				t.Fatalf("the clip covers %v, the box is drawn over %v", got, box)
			}
			return
		}
	}
	t.Fatal("no clip drawn")
}
