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
	// Its springs fade only its colour.
	defer p.Still()()
	p.RRect(geom.Rect{Max: box.Point()}, 4, paint.Solid(fracBlue))
}

// A colour fade moves nothing: drawn under Still, the box stays on the
// same whole pixels on every frame of it.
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

// springMover is a node at rest whose own spring moves what it draws: by a
// pushed slide, by a pushed scale about its middle, or as a shape placed
// from the spring's value.
type springMover struct {
	kind string
	v    *anim.Float
}

func (m *springMover) Step(dt time.Duration) bool { return m.v.Step(dt) }
func (m *springMover) Layout(c Constraints, _ Frame, _ Children) geom.Size {
	return geom.Sz(100.4, 17.6)
}
func (m *springMover) Paint(p *paint.Painter, _ Frame, box geom.Size, _ Children) {
	r := geom.Rect{Max: box.Point()}
	switch m.kind {
	case "slide":
		defer p.Push(paint.Translate(geom.Pt(m.v.Value(), 0)))()
	case "scale":
		defer p.Push(paint.Scale(m.v.Value(), r.Center()))()
	case "placed":
		r = geom.Rc(m.v.Value(), 2, 20, 10)
	}
	p.RRect(r, 0, paint.Solid(fracBlue))
}

// What a node's own spring moves glides: on every frame it moves, it is
// drawn exactly where the spring puts it, between pixels, and it lands
// with every edge on a whole pixel.
func TestWhatANodesSpringMovesGlidesAndLandsSnapped(t *testing.T) {
	for _, c := range []struct {
		kind     string
		from, to float32
		// left is where the shape's left edge is drawn with the spring at v.
		left func(v float32) float32
	}{
		{"slide", 0, 30.3, func(v float32) float32 { return 10 + v }},
		{"scale", 1, 0.9, func(v float32) float32 { return 10 + 50.2 - 50.2*v }},
		{"placed", 0, 40.3, func(v float32) float32 { return 10 + v }},
	} {
		m := &springMover{kind: c.kind, v: anim.NewFloat(c.from)}
		w, _ := slideStage(t, 2, m)
		m.v.Animate(c.to, anim.Spring{Response: 0.3, Damping: 1})
		between := 0
		for range 300 {
			run(w, 1)
			if !m.v.Active() {
				break
			}
			got := fracOp(t, w)
			if want := c.left(m.v.Value()); abs(got.Min.X-want) > 1e-3 {
				t.Fatalf("%s: moving, the shape's left edge is drawn at %v, want %v, where the spring puts it", c.kind, got.Min.X, want)
			}
			if got.Min.X != paint.Round(got.Min.X) {
				between++
			}
		}
		if between < 5 {
			t.Errorf("%s: the shape stood between pixels in %d frames of its glide", c.kind, between)
		}
		got := fracOp(t, w)
		for _, v := range []float32{got.Min.X, got.Min.Y, got.Max.X, got.Max.Y} {
			if v != paint.Round(v) {
				t.Errorf("%s: landed, the shape is drawn over %v, want every edge on a whole pixel", c.kind, got)
				break
			}
		}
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

// A popup anchored to a node's box meets the box where it is drawn: on
// whole pixels, though layout put its edges between them.
func TestAPopupMeetsItsOpenerWhereItIsDrawn(t *testing.T) {
	opener := &fracRow{}
	w, _ := slideStage(t, 2.4, opener)
	w.ui.OpenPopup(opener, newMenu(), PopupOptions{Anchor: geom.Rect{Max: geom.Pt(100, 17.6)}})
	run(w, 1)
	if len(w.ui.popups) != 1 || w.ui.popups[0].dw == nil {
		t.Fatal("the popup's window did not open")
	}
	drawn := fracOp(t, w)
	if got := popupWindow(t, w).Anchor(); got != drawn {
		t.Fatalf("the popup is anchored to %v, want %v, where the opener is drawn", got, drawn)
	}
}
