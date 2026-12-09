package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// canvas is a view that scrolls itself on both axes, as a grid of cells under a header row and beside a column of
// names: its window is its box less head on top and side at the left.
type canvas struct {
	content    geom.Size
	head, side float32
	x, y       *anim.Float
	box        geom.Size
	presses    int
	wheels     int
	// motions are the motions it was asked to move with, nil for a jump.
	motions []anim.Motion
	// noAhead leaves ScrollSpan's Ahead unset, as a view written before it was there.
	noAhead bool
}

// canvasInk is what the canvas fills its box with, to tell its ops from the bars'.
var canvasInk = color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}

func newCanvas(content geom.Size) *canvas {
	return &canvas{content: content, head: 30, side: 40, x: anim.NewFloat(0), y: anim.NewFloat(0)}
}

func (c *canvas) ScrollSpan() ScrollSpan {
	return ScrollSpan{Window: geom.Rc(c.side, c.head, c.box.W-c.side, c.box.H-c.head), Content: c.content,
		At: geom.Pt(c.x.Value(), c.y.Value()), Ahead: c.ahead()}
}

// ahead is how far the canvas still glides, or zero where it leaves Ahead unset.
func (c *canvas) ahead() geom.Point {
	if c.noAhead {
		return geom.Point{}
	}
	return geom.Pt(c.x.Target()-c.x.Value(), c.y.Target()-c.y.Value())
}

func (c *canvas) reach() geom.Point {
	w := c.ScrollSpan().Window.Size()
	return geom.Pt(max(c.content.W-w.W, 0), max(c.content.H-w.H, 0))
}

func (c *canvas) ScrollBarTo(axis Axis, to float32, m anim.Motion, _ *gunim.UI) {
	c.motions = append(c.motions, m)
	f, far := c.y, c.reach().Y
	if axis == Horizontal {
		f, far = c.x, c.reach().X
	}
	to = max(0, min(to, far))
	if m == nil {
		f.Jump(to)
		return
	}
	f.Animate(to, m)
}

func (c *canvas) Step(dt time.Duration) bool {
	x := c.x.Step(dt)
	y := c.y.Step(dt)
	return x || y
}

func (c *canvas) Handle(e input.Event, _ *gunim.UI) bool {
	switch e.(type) {
	case input.PointerDown:
		c.presses++
		return true
	case input.Scroll:
		c.wheels++
		return true
	case input.PointerMove, input.PointerUp:
		return true
	}
	return false
}

func (c *canvas) Layout(cs gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	c.box = cs.Max
	return cs.Max
}

func (c *canvas) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(canvasInk))
}

// stageBars mounts bars over a canvas of content in a 400 by 300 box, and returns them with the window and a
// function that runs frames. The canvas's window is 360 by 270, from (40, 30).
func stageBars(t *testing.T, content geom.Size) (*ScrollBars, *canvas, *gunim.Window, func(int)) {
	t.Helper()
	c := newCanvas(content)
	b := NewScrollBars(c)
	w, run := stage(t, &frame{child: b, size: geom.Sz(400, 300)})
	run(1)
	return b, c, w, run
}

// barOpsOf returns the ops the bars drew in the window's last frame: those after the canvas's fill.
func barOpsOf(w *gunim.Window) []*paint.RRectOp {
	var out []*paint.RRectOp
	seen := false
	for _, op := range w.Offscreen().Ops() {
		r, ok := op.(*paint.RRectOp)
		if !ok {
			continue
		}
		if r.Fill.Solid == canvasInk {
			seen = true
			continue
		}
		if seen {
			out = append(out, r)
		}
	}
	return out
}

// A bar shows on an axis only while the content is larger than the window that way, and runs along the window's
// edge, under the header and beside the names.
func TestScrollBarsShowOnlyOnAnAxisThatScrolls(t *testing.T) {
	b, _, w, run := stageBars(t, geom.Sz(2000, 200))
	w.Input(input.PointerMove{Pos: geom.Pt(200, 150), Time: time.Now()})
	run(30)
	x, y := b.spans()
	if !x.scrolls() || y.scrolls() {
		t.Fatalf("content 2000 by 200 in a window of 360 by 270 scrolls across %v and down %v", x.scrolls(), y.scrolls())
	}
	ops := barOpsOf(w)
	if len(ops) != 1 {
		t.Fatalf("the bars drew %d ops; want the one thumb along the bottom", len(ops))
	}
	thumb := ops[0].Rect
	if thumb.Min.X < 40-0.5 || thumb.Max.X > 400+0.5 || thumb.Max.Y > 300+0.5 || thumb.Min.Y < 300-scrollStrip(nil) {
		t.Fatalf("the thumb is at %v; want along the bottom of the window from x 40", thumb)
	}
	if want := float32(360 * 360 / 2000.0); math.Abs(float64(thumb.Size().W-want)) > 1 {
		t.Fatalf("the thumb is %v long for a view of 360 of 2000; want %v", thumb.Size().W, want)
	}
}

// Where both bars show, each stops short of the corner the other's strip takes.
func TestScrollBarsKeepOutOfEachOthersCorner(t *testing.T) {
	b, _, _, _ := stageBars(t, geom.Sz(2000, 1500))
	x, y := b.spans()
	if !x.scrolls() || !y.scrolls() {
		t.Fatal("content 2000 by 1500 does not scroll both ways")
	}
	if x.strip.Max.X > y.strip.Min.X+0.01 || y.strip.Max.Y > x.strip.Min.Y+0.01 {
		t.Fatalf("the strips overlap: across %v, down %v", x.strip, y.strip)
	}
	if y.strip.Min.Y != 30 || x.strip.Min.X != 40 {
		t.Fatalf("the strips start at %v and %v; want at the window's edges, 30 down and 40 across", y.strip.Min.Y, x.strip.Min.X)
	}
}

// From a view scrolled half way, dragging the thumb down moves the view with it on every frame, by the content's
// share of each pixel, and stops at the end. The press reaches the view under the bar on no frame.
func TestDraggingAThumbOfScrollBarsMovesTheViewEveryFrame(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	end := c.reach().Y
	c.y.Jump(end / 2)
	run(2)
	_, y := b.spans()
	thumb := b.y.thumb(y, nil)
	grip := geom.Pt(y.strip.Min.X+y.strip.Size().W/2, thumb.Min.Y+thumb.Size().H/2)
	w.Input(input.PointerMove{Pos: grip, Time: time.Now()})
	run(20)
	if !b.y.on || b.y.wide.Value() < 0.99 {
		t.Fatalf("the pointer on the bar left it narrow: on %v, wide %v", b.y.on, b.y.wide.Value())
	}
	_, y = b.spans()
	span := y.strip.Size().H - b.y.thumb(y, nil).Size().H
	w.Input(input.PointerDown{Pos: grip, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	from := c.y.Value()
	for d := float32(4); d <= 200; d += 4 {
		w.Input(input.PointerMove{Pos: grip.Add(geom.Pt(0, d)), Time: time.Now()})
		run(1)
		want := min(from+d*end/span, end)
		if got := c.y.Value(); math.Abs(float64(got-want)) > 0.5 {
			t.Fatalf("dragged %v down, the view is at %v; want %v", d, got, want)
		}
		if c.x.Value() != 0 {
			t.Fatalf("a drag down moved the view across to %v", c.x.Value())
		}
	}
	if c.y.Value() != end {
		t.Fatalf("dragged far past the end, the view stopped at %v; want %v", c.y.Value(), end)
	}
	w.Input(input.PointerUp{Pos: grip.Add(geom.Pt(0, 200)), Button: input.ButtonPrimary, Time: time.Now()})
	run(1)
	if c.presses != 0 {
		t.Fatalf("%d presses on the bar reached the view", c.presses)
	}
	for _, m := range c.motions {
		if m != nil {
			t.Fatal("a drag of the thumb asked the view to glide; want it to jump with the pointer")
		}
	}
	// A press off the bars is the view's.
	click(w, 200, 150)
	run(1)
	if c.presses != 1 {
		t.Fatalf("a press on the view reached it %d times", c.presses)
	}
}

// A press on the track past the thumb pages the view on by most of a window, gliding there on every frame.
func TestAPressOnATrackOfScrollBarsPages(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	x, _ := b.spans()
	at := geom.Pt(x.strip.Max.X-4, x.strip.Min.Y+x.strip.Size().H/2)
	w.Input(input.PointerMove{Pos: at, Time: time.Now()})
	run(1)
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
	want := float32(360 * 0.9)
	if len(c.motions) != 1 || c.motions[0] == nil || c.x.Target() != want {
		t.Fatalf("a press past the thumb asked %d moves, to %v; want one glide to %v", len(c.motions), c.x.Target(), want)
	}
	prev := c.x.Value()
	for range 40 {
		run(1)
		now := c.x.Value()
		// It may swing a little past the page and settle back.
		if now < prev-0.01 && prev < want || now-prev > want*0.6 || now > want*1.05 {
			t.Fatalf("the page went from %v to %v in a frame", prev, now)
		}
		prev = now
	}
	if math.Abs(float64(prev-want)) > 0.5 || c.y.Value() != 0 || c.presses != 0 {
		t.Fatalf("paged to %v, %v, with %d presses on the view; want %v, 0 and none", prev, c.y.Value(), c.presses, want)
	}
}

// Presses on a track made faster than the view glides each page on from where the view is heading, so two quick
// presses move two full pages.
func TestQuickPressesOnATrackOfScrollBarsPageFromWhereTheViewHeads(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	x, _ := b.spans()
	at := geom.Pt(x.strip.Max.X-4, x.strip.Min.Y+x.strip.Size().H/2)
	w.Input(input.PointerMove{Pos: at, Time: time.Now()})
	run(1)
	page := float32(360 * 0.9)
	for i := range 2 {
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
		if want := page * float32(i+1); c.x.Target() != want {
			t.Fatalf("press %d heads the view to %v; want %v", i+1, c.x.Target(), want)
		}
		run(2)
		if i == 0 && c.x.Value() >= page {
			t.Fatalf("the first page had landed, at %v, before the second press", c.x.Value())
		}
	}
	run(60)
	if math.Abs(float64(c.x.Value()-2*page)) > 0.5 {
		t.Fatalf("two pages came to %v; want %v", c.x.Value(), 2*page)
	}
}

// A view that leaves Ahead unset pages on from where it stands: scrolled part way, two presses on the track, each after
// the glide lands, page it two pages on from there, on every frame, with no jump back toward the top.
func TestPressesOnATrackPageAViewWithNoAheadFromWhereItStands(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	c.noAhead = true
	c.x.Jump(500)
	run(1)
	x, _ := b.spans()
	at := geom.Pt(x.strip.Max.X-4, x.strip.Min.Y+x.strip.Size().H/2)
	w.Input(input.PointerMove{Pos: at, Time: time.Now()})
	run(1)
	page := float32(360 * 0.9)
	for i := range 2 {
		from := 500 + page*float32(i)
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
		want := from + page
		if c.x.Target() != want {
			t.Fatalf("press %d heads the view to %v; want %v, a page on from %v", i+1, c.x.Target(), want, from)
		}
		for frame := range 60 {
			run(1)
			if v := c.x.Value(); v < from-0.5 || v > want+0.05*page {
				t.Fatalf("press %d, frame %d: the view is at %v; want it between %v and %v", i+1, frame, v, from, want)
			}
		}
		if v := c.x.Value(); math.Abs(float64(v-want)) > 0.5 {
			t.Fatalf("press %d: the view came to %v; want %v", i+1, v, want)
		}
	}
}

// A view that glides by its own springs, as by its wheel, brings the bars up on the frame it moves, keeps them while it
// moves, and lets them fade once it has rested a moment, the window sleeping meanwhile.
func TestScrollBarsShowWhileTheViewMovesAndFadeAfter(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	u := stageUI(t, w, run)
	run(10)
	if b.fade.shown.Value() != 0 {
		t.Fatalf("the bars show at %v before anything moved", b.fade.shown.Value())
	}
	c.y.Animate(400, Quick.Get(nil))
	u.Invalidate()
	prev := float32(0)
	for frame := 0; c.y.Active(); frame++ {
		if frame > 120 {
			t.Fatal("the view still glides two seconds on")
		}
		run(1)
		now := b.fade.value()
		if now < prev-0.001 {
			t.Fatalf("the bars faded from %v to %v while the view moved", prev, now)
		}
		prev = now
	}
	if prev < 0.99 {
		t.Fatalf("the bars are at %v as the view comes to rest; want shown", prev)
	}
	run(1)
	if b.Step(0) || b.WakeIn() <= 0 {
		t.Fatalf("lingering, the bars draw %v and ask to wake in %v; want asleep till their fade", b.Step(0), b.WakeIn())
	}
	run(int(barLinger/(time.Second/60)) + 60)
	if v := b.fade.shown.Value(); v > 0.01 {
		t.Fatalf("the bars are at %v a second after the view stopped; want gone", v)
	}
}

// A view that jumps, as one set from outside, brings the bars up too, and they fade after their linger, though no
// spring of the view moved.
func TestScrollBarsShowWhenTheViewJumps(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	u := stageUI(t, w, run)
	c.x.Jump(300)
	u.Invalidate()
	run(20)
	if v := b.fade.shown.Value(); v < 0.99 {
		t.Fatalf("the view jumped and the bars are at %v; want shown", v)
	}
	if b.WakeIn() <= 0 {
		t.Fatal("the bars ask for no frame to fade in")
	}
	run(int(barLinger/(time.Second/60)) + 60)
	if v := b.fade.shown.Value(); v > 0.01 {
		t.Fatalf("the bars are at %v a second after the jump; want gone", v)
	}
}

// With the pointer on a bar and both bars showing, the bars draw a handful of quads: the track, its edge and its
// thumb, and the other thumb.
func TestScrollBarsDrawAFewQuads(t *testing.T) {
	b, _, w, run := stageBars(t, geom.Sz(2000, 1500))
	_, y := b.spans()
	w.Input(input.PointerMove{Pos: geom.Pt(y.strip.Min.X+5, y.strip.Min.Y+50), Time: time.Now()})
	run(30)
	if n := len(barOpsOf(w)); n > 4 {
		t.Fatalf("the bars drew %d ops; want 4 at most", n)
	}
	for _, op := range barOpsOf(w) {
		if r := op.Rect; r.Min.X < 0 || r.Min.Y < 0 || r.Max.X > 400 || r.Max.Y > 300 {
			t.Fatalf("a bar drew at %v, outside the box", op.Rect)
		}
	}
}

// A wheel turned over a bar scrolls the view, as it does everywhere else over it.
func TestAWheelOverScrollBarsGoesToTheView(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 1500))
	x, y := b.spans()
	for _, at := range []geom.Point{y.strip.Center(), x.strip.Center(), geom.Pt(200, 150)} {
		w.Input(input.PointerMove{Pos: at, Time: time.Now()})
		w.Input(input.Scroll{Pos: at, Delta: geom.Pt(0, -40), Time: time.Now()})
		run(1)
	}
	if c.wheels != 3 {
		t.Fatalf("the view heard %d of 3 turns of the wheel, two of them over the bars", c.wheels)
	}
}
