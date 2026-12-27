package widget

import (
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// fingerFlick scrolls the view under p by dy with a finger, as a drag on a phone's screen does.
func fingerFlick(w *gunim.Window, p geom.Point, dy float32) {
	w.Input(input.Scroll{Pos: p, Delta: geom.Pt(0, -dy), Touch: true, Time: time.Now()})
}

// handleList is a list of n rows 40 high in a view 300 by 400, with FastScroll, and each row's index its tens.
func handleList(t *testing.T, n int) (w *gunim.Window, l *VirtualList, run func(int)) {
	t.Helper()
	w, l, run, _ = newPressList(t)
	l.FastScroll = true
	l.Index = func(k Key) string {
		i, _ := strconv.Atoi(string(k))
		return strconv.Itoa(i / 10 * 10)
	}
	if n != 200 {
		if err := w.Client().Update("v", shownKeys{keys(n)}); err != nil {
			t.Fatal(err)
		}
	}
	run(2)
	return w, l, run
}

// sameLength reports whether a and b are within a hundredth of each other.
func sameLength(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }

// thumbOf is where a view's bar is drawn now.
func thumbOf(s *scrolling) geom.Rect { return s.ybar.thumb(s.span(s.th), s.th) }

// A long list scrolled by a finger shows a handle of one length, from its first frame in sight: it never grows,
// shrinks or blinks as it comes.
func TestALongListShowsAFingerAHandleOfOneLength(t *testing.T) {
	w, l, run := handleList(t, 200)
	want := ScrollHandleLength.Default()
	for i := range 40 {
		fingerFlick(w, geom.Pt(100, 200), 30)
		run(1)
		th := thumbOf(&l.scrolling)
		if l.bars.value() > 0.01 && !sameLength(th.Size().H, want) {
			t.Fatalf("frame %d: the bar shows at %v, %v long; want a handle %v long", i, l.bars.value(), th.Size().H, want)
		}
	}
	if l.bars.value() < 0.99 {
		t.Fatalf("a finger's scroll left the bar at %v, want shown", l.bars.value())
	}
	// It fades out as a bar does, and stays a handle while it does.
	for i := range 120 {
		run(1)
		if h := thumbOf(&l.scrolling).Size().H; !sameLength(h, want) {
			t.Fatalf("frame %d of the fade: the handle is %v long, want %v", i, h, want)
		}
	}
	if l.bars.value() > 0.01 {
		t.Fatalf("the handle still shows at %v after the list rested", l.bars.value())
	}
}

// A finger takes the handle a finger's width in from the edge, though the handle is drawn narrow, and a drag of it
// runs the list through all its rows, with a tag beside it that says what the rows at the top are.
func TestAFingerDragsTheHandleAndSeesWhereItIs(t *testing.T) {
	w, l, run := handleList(t, 200)
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(10)
	th := thumbOf(&l.scrolling)
	if th.Size().W > 12 {
		t.Fatalf("the handle is drawn %v wide; want it narrow", th.Size().W)
	}
	grab := geom.Pt(300-40, th.Center().Y)
	if grab.X >= 300-scrollStrip(l.th) {
		// The finger must be off the thin bar's strip, for the test to say anything.
		t.Fatalf("setup: %v is on the thin bar's strip", grab)
	}
	touchDown(w, grab)
	run(1)
	if !l.ybar.gripped {
		t.Fatalf("a finger 40 in from the edge, level with the handle, didn't take it")
	}
	at := l.Offset()
	w.Input(input.PointerMove{Pos: geom.Pt(grab.X, 200), Touch: true, Time: time.Now()})
	run(20)
	if l.Offset() <= at+1000 {
		t.Fatalf("a drag of the handle to the middle moved the list from %v to %v; want far", at, l.Offset())
	}
	if l.tag.shown.Value() < 0.99 {
		t.Fatalf("the tag shows at %v while the finger holds the handle", l.tag.shown.Value())
	}
	if want := l.indexAt(l.Offset()); l.tag.words != want || want == "" {
		t.Fatalf("the tag says %q; want %q, of the row at the top", l.tag.words, want)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(grab.X, 400), Touch: true, Time: time.Now()})
	run(2)
	if l.Offset() < l.end()-0.5 || l.tag.words != "190" {
		t.Fatalf("a drag of the handle to the foot put the list at %v of %v, the tag saying %q; want the end, 190",
			l.Offset(), l.end(), l.tag.words)
	}
	touchUp(w, geom.Pt(grab.X, 400))
	run(60)
	if l.ybar.gripped || l.tag.shown.Value() > 0.01 {
		t.Fatalf("let go, the handle is held %v and the tag shows at %v", l.ybar.gripped, l.tag.shown.Value())
	}
}

// The handle keeps its length as many more rows come while it shows.
func TestTheHandleKeepsItsLengthAsRowsCome(t *testing.T) {
	w, l, run := handleList(t, 200)
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(5)
	want := ScrollHandleLength.Default()
	for i, n := range []int{400, 1000, 3000} {
		if err := w.Client().Update("v", shownKeys{keys(n)}); err != nil {
			t.Fatal(err)
		}
		fingerFlick(w, geom.Pt(100, 200), 30)
		for f := range 5 {
			run(1)
			if h := thumbOf(&l.scrolling).Size().H; !sameLength(h, want) {
				t.Fatalf("step %d, frame %d, with %d rows: the handle is %v long, want %v", i, f, n, h, want)
			}
		}
	}
}

// A list of under four views, and a list by the mouse, keep the thin bar. The mouse over a handle that shows turns it
// back by degrees, never from one frame to the next.
func TestTheHandleIsForALongListAndAFinger(t *testing.T) {
	w, l, run := handleList(t, 30)
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(5)
	if l.ybar.handled() != 0 {
		t.Fatalf("a list of three views turned the bar %v into a handle", l.ybar.handled())
	}
	w, l, run = handleList(t, 200)
	w.Input(input.Scroll{Pos: geom.Pt(100, 200), Delta: geom.Pt(0, -40), Time: time.Now()})
	run(5)
	if l.ybar.handled() != 0 {
		t.Fatalf("the wheel turned the bar %v into a handle", l.ybar.handled())
	}
	// The bar shows, so it grows into the handle.
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(30)
	if l.ybar.handled() < 0.99 {
		t.Fatalf("a finger's scroll turned the bar only %v into a handle", l.ybar.handled())
	}
	w.Input(input.PointerMove{Pos: geom.Pt(100, 200), Time: time.Now()})
	last, between := thumbOf(&l.scrolling).Size().H, false
	for f := range 30 {
		run(1)
		h := thumbOf(&l.scrolling).Size().H
		if d := last - h; d > ScrollHandleLength.Default()/2 {
			t.Fatalf("frame %d: the thumb went from %v to %v long at once", f, last, h)
		}
		if h > ScrollbarMinLength.Default()+0.5 && h < ScrollHandleLength.Default()-0.5 {
			between = true
		}
		last = h
	}
	if l.ybar.handled() > 0.01 || !between {
		t.Fatalf("the mouse left the bar %v a handle, passing between the two %v", l.ybar.handled(), between)
	}
}

// A grid says what its first tile at the top of the view is, beside its handle.
func TestAGridsHandleSaysWhereItIs(t *testing.T) {
	g, w, run := tileStage(t, 2000)
	g.FastScroll = true
	g.Index = func(i int) string { return "T" + strconv.Itoa(i) }
	fingerFlick(w, geom.Pt(100, 150), 30)
	run(10)
	th := thumbOf(&g.scrolling)
	if !sameLength(th.Size().H, ScrollHandleLength.Default()) {
		t.Fatalf("a grid of 2,000 tiles scrolled by a finger shows a thumb %v long", th.Size().H)
	}
	touchDown(w, geom.Pt(400-20, th.Center().Y))
	run(1)
	w.Input(input.PointerMove{Pos: geom.Pt(400-20, 150), Touch: true, Time: time.Now()})
	run(20)
	r, _ := g.lay.rowAt(g.Offset())
	if want := "T" + strconv.Itoa(g.lay.rowFirst(r)); !g.ybar.gripped || g.tag.words != want || g.Offset() < 1000 {
		t.Fatalf("a drag of the grid's handle held it %v, put the grid at %v and the tag says %q; want held, far, %q",
			g.ybar.gripped, g.Offset(), g.tag.words, want)
	}
	touchUp(w, geom.Pt(400-20, 150))
}

// The real renderer draws the handle and its tag in their colours, upright and lying down, light and dark, with a
// letter and with a month in the tag. GUNIM_SHOTS=dir saves the pictures.
func TestTheHandleAndItsTagDrawInTheirColours(t *testing.T) {
	monthNames := []string{"December 2026", "November 2026", "October 2026", "September 2026", "August 2026"}
	for _, light := range []bool{false, true} {
		for _, size := range []geom.Size{geom.Sz(412, 915), geom.Sz(915, 412)} {
			for _, months := range []bool{false, true} {
				look, what := "dark", "letter"
				th := Dark().With(Touch()...)
				if light {
					look, th = "light", Light().With(Touch()...)
				}
				if months {
					what = "month"
				}
				name := "handle-" + what + "-" + strconv.Itoa(int(size.W)) + "x" + strconv.Itoa(int(size.H)) + "-" + look
				t.Run(name, func(t *testing.T) {
					w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, Root: NewSurface(), Theme: th})
					l := NewVirtualList(func(k Key) gunim.Node {
						i, _ := strconv.Atoi(string(k))
						return NewPad(NewLabel("Row " + string(rune('A'+i*26/500)) + " " + string(k)))
					})
					l.FastScroll = true
					l.Index = func(k Key) string {
						i, _ := strconv.Atoi(string(k))
						if months {
							return monthNames[i*len(monthNames)/500]
						}
						return string(rune('A' + i*26/500))
					}
					g := &grab{child: l}
					gunim.RegisterView(w, "list", func(struct{}) gunim.Node { return g },
						func(gunim.Node, struct{}, *gunim.UI) {})
					if err := w.Client().Mount(gunim.Root, "list", "list", struct{}{}); err != nil {
						t.Fatal(err)
					}
					w.TimeByFrames(true)
					run := func(n int) {
						for range n {
							w.Frame(time.Second / 60)
						}
					}
					run(1)
					l.SetKeys(keys(500), g.ui)
					run(2)
					fingerFlick(w, geom.Pt(100, 200), 30)
					run(10)
					handle := thumbOf(&l.scrolling)
					at := geom.Pt(size.W-20, handle.Center().Y)
					touchDown(w, at)
					run(1)
					w.Input(input.PointerMove{Pos: geom.Pt(at.X, size.H*0.45), Touch: true, Time: time.Now()})
					run(30)
					img := gunimtest.Pixels(t, w)
					phoneShot(t, name+".png", img)
					live := theme.NewLive(th)
					th := thumbOf(&l.scrolling)
					tag := geom.Pt(th.Min.X-ScrollTagGap.Get(live)-4, th.Center().Y)
					if c := img.At(int(tag.X), int(tag.Y)); !colourNear(c, ScrollTagFill.Get(live), 8) {
						t.Fatalf("the tag's edge at %v is %v, want %v", tag, c, ScrollTagFill.Get(live))
					}
					if c := img.At(int(th.Center().X), int(th.Center().Y)); !colourNear(c, ScrollbarHover.Get(live), 40) &&
						colourNear(c, Background.Get(live), 8) {
						t.Fatalf("the handle at %v is %v, the ground's colour", th.Center(), c)
					}
					touchUp(w, geom.Pt(at.X, size.H*0.45))
				})
			}
		}
	}
}

// A thumb held stays under the finger as the list grows under it, and a small move then moves the list a little: the
// handle, and the plain bar held by the mouse.
func TestAHeldThumbStaysUnderThePointerAsTheListGrows(t *testing.T) {
	for _, finger := range []bool{true, false} {
		w, l, run := handleList(t, 200)
		x := float32(300 - 20)
		if finger {
			fingerFlick(w, geom.Pt(100, 200), 30)
		} else {
			l.FastScroll = false
			x = 298
			w.Input(input.PointerMove{Pos: geom.Pt(x, 20), Time: time.Now()})
		}
		run(10)
		th := thumbOf(&l.scrolling)
		grab := th.Center().Y
		down := func(p geom.Point) {
			if finger {
				touchDown(w, p)
				return
			}
			w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		}
		move := func(p geom.Point) { w.Input(input.PointerMove{Pos: p, Touch: finger, Time: time.Now()}) }
		down(geom.Pt(x, grab))
		run(1)
		move(geom.Pt(x, 200))
		run(2)
		if !l.ybar.gripped {
			t.Fatalf("finger %v: the thumb isn't held", finger)
		}
		if err := w.Client().Update("v", shownKeys{keys(3000)}); err != nil {
			t.Fatal(err)
		}
		for range 5 {
			run(1)
			if c := thumbOf(&l.scrolling).Center().Y; c < 198 || c > 202 {
				t.Fatalf("finger %v, the list growing: the thumb's middle is at %v, the pointer at 200", finger, c)
			}
		}
		under := func(what string, y float32) {
			t.Helper()
			if c := thumbOf(&l.scrolling).Center().Y; c < y-1 || c > y+1 {
				t.Fatalf("finger %v, %s: the thumb's middle is at %v, the pointer at %v", finger, what, c, y)
			}
		}
		under("the list grown to 3,000 rows", 200)
		part := func() float32 { return l.Offset() / l.end() }
		at := part()
		move(geom.Pt(x, 202))
		run(2)
		under("2 px on", 202)
		// The list's length still settles as its new rows come; the part of the way through it moves by 2 px of
		// the thumb's travel.
		if d := part() - at; d < 0 || d > 0.01 {
			t.Fatalf("finger %v: 2 px moved the list %v of the way through it", finger, d)
		}
		w.Input(input.PointerUp{Pos: geom.Pt(x, 202), Button: input.ButtonPrimary, Touch: finger, Time: time.Now()})
		run(2)
	}
}

// A finger takes a grid's handle where it stands over the grid's top block.
func TestAFingerTakesAGridsHandleOverItsTopBlock(t *testing.T) {
	g, w, run := tileStage(t, 2000)
	g.FastScroll = true
	g.SetTop(&block{h: 200}, nil)
	run(2)
	fingerFlick(w, geom.Pt(100, 250), 20)
	run(5)
	th := thumbOf(&g.scrolling)
	if th.Max.Y > 200-g.Offset() {
		t.Fatalf("setup: the handle at %v doesn't lie over the block, the grid at %v", th, g.Offset())
	}
	touchDown(w, geom.Pt(400-20, th.Center().Y))
	run(1)
	if !g.ybar.gripped {
		t.Fatal("a finger on the handle over the top block didn't take it")
	}
	touchUp(w, geom.Pt(400-20, th.Center().Y))
}

// The mouse keeps the thin strip while the handle turns back: a click 40 px in from the edge reaches the row.
func TestTheMouseKeepsTheThinStrip(t *testing.T) {
	w, l, run, presses := newPressList(t)
	l.FastScroll = true
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(3)
	if l.ybar.handled() < 0.99 {
		t.Fatalf("setup: the bar is %v a handle", l.ybar.handled())
	}
	at, was := l.Offset(), *presses
	p := geom.Pt(300-40, 200)
	w.Input(input.PointerMove{Pos: p, Time: time.Now()})
	press(w, p, 1, 0)
	run(2)
	if *presses != was+1 || l.Offset() != at {
		t.Fatalf("a click 40 px in from the edge pressed the row %d times and moved the list from %v to %v",
			*presses-was, at, l.Offset())
	}
}

// The mouse dragging the plain bar of a list with FastScroll and an index shows the tag, which asks the index only
// as the view moves.
func TestTheMouseDraggingTheBarShowsTheTag(t *testing.T) {
	w, l, run := handleList(t, 200)
	asked := 0
	index := l.Index
	l.Index = func(k Key) string { asked++; return index(k) }
	w.Input(input.PointerMove{Pos: geom.Pt(298, 20), Time: time.Now()})
	run(10)
	th := thumbOf(&l.scrolling)
	w.Input(input.PointerDown{Pos: geom.Pt(298, th.Center().Y), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	run(1)
	w.Input(input.PointerMove{Pos: geom.Pt(298, 200), Time: time.Now()})
	run(20)
	if l.tag.shown.Value() < 0.99 || l.tag.words != l.indexAt(l.Offset()) {
		t.Fatalf("the mouse dragging the bar shows the tag at %v, saying %q", l.tag.shown.Value(), l.tag.words)
	}
	was := asked
	run(20)
	if asked != was {
		t.Fatalf("the view standing still, the index was asked %d more times", asked-was)
	}
	w.Input(input.PointerUp{Pos: geom.Pt(298, 200), Button: input.ButtonPrimary, Time: time.Now()})
	run(2)
}

// The tag keeps inside a narrow view, with a month and a year in it.
func TestTheTagKeepsInsideANarrowView(t *testing.T) {
	w, l, run, _ := newPressListSized(t, geom.Sz(200, 400))
	l.FastScroll = true
	l.Index = func(Key) string { return "September 2026" }
	run(2)
	fingerFlick(w, geom.Pt(100, 200), 30)
	run(10)
	th := thumbOf(&l.scrolling)
	touchDown(w, geom.Pt(200-20, th.Center().Y))
	run(1)
	w.Input(input.PointerMove{Pos: geom.Pt(200-20, 200), Touch: true, Time: time.Now()})
	run(20)
	box, _, ok := l.tagBox(l.th)
	if !ok || box.Min.X < 0 || box.Max.X > thumbOf(&l.scrolling).Min.X {
		t.Fatalf("in a view 200 wide the tag stands at %v (%v), the handle at %v", box, ok, thumbOf(&l.scrolling))
	}
	touchUp(w, geom.Pt(200-20, 200))
}

// newPressListSized is newPressList in a window of size.
func newPressListSized(t *testing.T, size geom.Size) (w *gunim.Window, list *VirtualList, run func(int), presses *int) {
	t.Helper()
	presses = new(int)
	list = NewVirtualList(func(k Key) gunim.Node { return &pressRow{block: block{key: k, h: 40}, presses: presses} })
	w = gunimtest.New(t, size, nil)
	gunim.RegisterView(w, "v", func(shownKeys) gunim.Node { return list },
		func(_ gunim.Node, s shownKeys, u *gunim.UI) { list.SetKeys(s.Keys, u) })
	if err := w.Client().Mount(gunim.Root, "v", "v", shownKeys{keys(200)}); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, list, run, presses
}

// tallContent is h tall, and as wide as it may be.
type tallContent struct{ h float32 }

func (b *tallContent) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return geom.Sz(c.Max.W, b.h)
}

func (*tallContent) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

// A Scroll's handle says where it is too, with Index asked for the child's place at the top of the view, the room
// above the child left out.
func TestAScrollsHandleSaysWhereItIs(t *testing.T) {
	s := NewScroll(&tallContent{h: 20_000})
	s.Padding = theme.Fixed(geom.Insets{Top: 50})
	s.FastScroll = true
	s.Index = func(at float32) string { return "Y" + strconv.Itoa(int(at/1000)) }
	w, run := stage(t, &frame{child: s, size: geom.Sz(400, 300)})
	run(2)
	fingerFlick(w, geom.Pt(100, 150), 30)
	run(10)
	th := thumbOf(&s.scrolling)
	if !sameLength(th.Size().H, ScrollHandleLength.Default()) {
		t.Fatalf("a Scroll of 20,000 scrolled by a finger shows a thumb %v long", th.Size().H)
	}
	touchDown(w, geom.Pt(400-20, th.Center().Y))
	run(1)
	w.Input(input.PointerMove{Pos: geom.Pt(400-20, 150), Touch: true, Time: time.Now()})
	run(20)
	if want := "Y" + strconv.Itoa(int((s.Offset()-50)/1000)); !s.ybar.gripped || s.tag.words != want || s.Offset() < 5000 {
		t.Fatalf("a drag of the Scroll's handle held it %v, put it at %v and the tag says %q; want held, far, %q",
			s.ybar.gripped, s.Offset(), s.tag.words, want)
	}
	touchUp(w, geom.Pt(400-20, 150))
}
