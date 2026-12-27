package widget

import (
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// wideRow is a pressRow as wide as it may be, as a row of a phone's list runs to the screen's edge.
type wideRow struct{ pressRow }

func (r *wideRow) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return geom.Sz(c.Max.W, r.h)
}

// fingerOnBar checks a view's bar on the strip down its right edge, at x: a finger there reaches the content under
// it while the bar is hidden, and while it shows everywhere off its thumb, and grips the thumb it is on. The mouse
// takes the whole strip, the bar hidden or not. thumb returns where the thumb is, and gripped whether it is held.
func fingerOnBar(t *testing.T, w *gunim.Window, run func(int), x float32, presses *int, offset func() float32,
	shown func() float32, thumb func() geom.Rect, gripped func() bool) {
	t.Helper()
	run(120)
	if shown() > 0.01 {
		t.Fatalf("setup: the bar shows, at %v", shown())
	}
	at := offset()
	tap(w, run, geom.Pt(x, 200))
	tap(w, run, geom.Pt(x, thumb().Center().Y))
	run(2)
	if *presses != 2 || offset() != at || gripped() {
		t.Fatalf("a finger on the hidden bar's strip and thumb made %d presses on the content, the view going from "+
			"%v to %v; want 2, the view still", *presses, at, offset())
	}
	w.Input(input.Scroll{Pos: geom.Pt(100, 200), Delta: geom.Pt(0, -40)})
	run(30)
	if shown() < 0.99 {
		t.Fatalf("setup: the wheel left the bar at %v", shown())
	}
	th := thumb()
	off := float32(350)
	if th.Max.Y > 300 {
		off = 20
	}
	at = offset()
	tap(w, run, geom.Pt(x, off))
	run(2)
	if *presses != 3 || math.Abs(float64(offset()-at)) > 0.5 {
		t.Fatalf("a finger off the shown bar's thumb made %d presses on the content, the view going from %v to %v; "+
			"want 3, the view still", *presses, at, offset())
	}
	w.Input(input.Scroll{Pos: geom.Pt(100, 200), Delta: geom.Pt(0, -40)})
	run(5)
	th = thumb()
	touchDown(w, geom.Pt(x, th.Center().Y))
	run(1)
	if !gripped() || *presses != 3 {
		t.Fatalf("a finger on the shown bar's thumb gripped it %v, and made %d presses; want gripped, 3",
			gripped(), *presses)
	}
	touchUp(w, geom.Pt(x, th.Center().Y))
	run(120)
	if gripped() || shown() > 0.01 {
		t.Fatalf("setup: the bar is gripped %v, and shows at %v", gripped(), shown())
	}
	at = offset()
	w.Input(input.PointerMove{Pos: geom.Pt(x, 350), Time: time.Now()})
	run(1)
	press(w, geom.Pt(x, 350), 1, 0)
	run(60)
	if *presses != 3 || offset() <= at {
		t.Fatalf("the mouse on the strip made %d presses on the content, the view going from %v to %v; want 3, "+
			"the view paged on", *presses, at, offset())
	}
}

// A finger takes a list's bar only while it shows, and only on its thumb: on a phone the rows run under the strip.
func TestAFingerReachesAListsRowsUnderItsBar(t *testing.T) {
	w, l, run, presses := newPressList(t)
	fingerOnBar(t, w, run, 298, presses, l.Offset, l.bars.value,
		func() geom.Rect { return l.ybar.thumb(l.span(l.th), l.th) }, func() bool { return l.ybar.gripped })
}

// A Scroll's bar takes a finger as a list's does.
func TestAFingerReachesAScrollsContentUnderItsBar(t *testing.T) {
	presses := new(int)
	s := NewScroll(&wideRow{pressRow{block: block{h: 4000}, presses: presses}})
	w, run := stage(t, &frame{child: s, size: geom.Sz(300, 400)})
	run(2)
	fingerOnBar(t, w, run, 298, presses, s.Offset, s.bars.value,
		func() geom.Rect { return s.ybar.thumb(s.span(s.th), s.th) }, func() bool { return s.ybar.gripped })
}

// A theme that keeps the bar at rest shows it always: a finger on its thumb grips it then, and off it reaches the
// content.
func TestAFingerGripsABarThatRestsInSight(t *testing.T) {
	presses := new(int)
	s := NewScroll(&wideRow{pressRow{block: block{h: 4000}, presses: presses}})
	w, run := stageLook(t, &frame{child: s, size: geom.Sz(300, 400)}, Dark().With(theme.Set(ScrollbarRest, Ink.Default())), 1)
	run(120)
	if s.bars.value() > 0.01 {
		t.Fatalf("setup: the bar is faded in, at %v", s.bars.value())
	}
	th := s.ybar.thumb(s.span(s.th), s.th)
	touchDown(w, geom.Pt(298, th.Center().Y))
	run(1)
	if !s.ybar.gripped || *presses != 0 {
		t.Fatalf("a finger on the thumb at rest gripped it %v, and made %d presses; want gripped, none",
			s.ybar.gripped, *presses)
	}
	touchUp(w, geom.Pt(298, th.Center().Y))
	run(2)
	tap(w, run, geom.Pt(298, th.Max.Y+100))
	if *presses != 1 {
		t.Fatalf("a finger off the thumb at rest made %d presses, want 1", *presses)
	}
}

// ScrollBars take a finger only while they show, and only on a thumb, along either bar; the mouse on their whole
// strips.
func TestAFingerReachesTheViewUnderScrollBars(t *testing.T) {
	b, c, w, run := stageBars(t, geom.Sz(2000, 2000))
	run(120)
	if b.fade.value() > 0.01 {
		t.Fatalf("setup: the bars show, at %v", b.fade.value())
	}
	x, y := b.spans()
	right, bottom := y.strip.Center().X, x.strip.Center().Y
	tap(w, run, geom.Pt(right, 150))
	tap(w, run, geom.Pt(200, bottom))
	tap(w, run, geom.Pt(right, b.y.thumb(y, b.th).Center().Y))
	tap(w, run, geom.Pt(b.x.thumb(x, b.th).Center().X, bottom))
	if c.presses != 4 || b.x.gripped || b.y.gripped {
		t.Fatalf("fingers on the hidden bars' strips and thumbs made %d presses on the view; want 4", c.presses)
	}
	c.y.Jump(100)
	run(20)
	if b.fade.value() < 0.99 {
		t.Fatalf("setup: the view moving left the bars at %v", b.fade.value())
	}
	x, y = b.spans()
	ty, tx := b.y.thumb(y, b.th), b.x.thumb(x, b.th)
	tap(w, run, geom.Pt(right, ty.Max.Y+60))
	tap(w, run, geom.Pt(tx.Max.X+60, bottom))
	if c.presses != 6 || b.x.gripped || b.y.gripped {
		t.Fatalf("fingers off the shown thumbs made %d presses on the view; want 6", c.presses)
	}
	touchDown(w, geom.Pt(right, ty.Center().Y))
	run(1)
	if !b.y.gripped || c.presses != 6 {
		t.Fatalf("a finger on the down bar's thumb gripped it %v, and made %d presses; want gripped, 6",
			b.y.gripped, c.presses)
	}
	touchUp(w, geom.Pt(right, ty.Center().Y))
	run(1)
	touchDown(w, geom.Pt(tx.Center().X, bottom))
	run(1)
	if !b.x.gripped || c.presses != 6 {
		t.Fatalf("a finger on the across bar's thumb gripped it %v, and made %d presses; want gripped, 6",
			b.x.gripped, c.presses)
	}
	touchUp(w, geom.Pt(tx.Center().X, bottom))
	run(120)
	w.Input(input.PointerMove{Pos: geom.Pt(right, 250), Time: time.Now()})
	run(1)
	press(w, geom.Pt(right, 250), 1, 0)
	run(60)
	if c.presses != 6 || c.y.Value() <= 100 {
		t.Fatalf("the mouse on the down bar's strip made %d presses on the view, which went to %v; want 6, paged on",
			c.presses, c.y.Value())
	}
}

// A finger on the right edge of a long menu, its bar hidden, picks the row there, which runs under the bar's strip.
func TestAFingerPicksAMenusRowUnderItsBar(t *testing.T) {
	d, m, run := newLongPicker(t, 0)
	run(120)
	if m.scroll.bars.value() > 0.01 {
		t.Fatalf("setup: the bar shows, at %v", m.scroll.bars.value())
	}
	at := geom.Pt(m.card.Max.X-2, m.card.Center().Y)
	want := m.rowAt(at)
	if want <= 0 {
		t.Fatalf("setup: row %d lies at the card's right edge", want)
	}
	now := time.Now()
	d.popup.Input(input.PointerMove{Pos: at, Touch: true, Time: now})
	d.popup.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: now})
	run(1)
	d.popup.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: true, Time: now})
	run(2)
	if d.Selected() != want || m.scroll.Offset() != 0 {
		t.Fatalf("a finger on row %d at the card's edge picked %d, the menu scrolled to %v; want it picked, still",
			want, d.Selected(), m.scroll.Offset())
	}
}

// A page that puts its view back where it already stands, as one built again does, or reveals what shows already at
// the end, leaves the bar hidden, and a finger on the right edge presses what lies there, where the thumb would be. A
// ScrollTo that moves the view shows the bar.
func TestPuttingAViewWhereItStandsLeavesTheBarHidden(t *testing.T) {
	presses := new(int)
	s := NewScroll(&wideRow{pressRow{block: block{h: 4000}, presses: presses}})
	s.JumpTo(1500)
	w, run := stage(t, &frame{child: s, size: geom.Sz(300, 400)})
	run(2)
	u := stageUI(t, w, run)
	s.ScrollTo(1500, Quick.Get(u.Theme()))
	run(1)
	thumb := s.ybar.thumb(s.span(s.th), s.th)
	if s.bars.value() > 0.01 || s.bars.shown.Target() > 0 {
		t.Fatalf("the view put back where it stood showed the bar, at %v", s.bars.value())
	}
	tap(w, run, geom.Pt(298, thumb.Center().Y))
	if *presses != 1 || s.ybar.gripped {
		t.Fatalf("a finger where the hidden thumb lies made %d presses, gripped %v; want 1, not gripped", *presses,
			s.ybar.gripped)
	}
	s.JumpTo(3600)
	run(2)
	s.Reveal(geom.Rc(0, 300, 10, 200), u)
	run(1)
	if s.Offset() != 3600 || s.bars.shown.Target() > 0 {
		t.Fatalf("a reveal at the end moved the view to %v, and showed the bar %v", s.Offset(), s.bars.shown.Target())
	}
	s.ScrollTo(2000, Quick.Get(u.Theme()))
	run(10)
	if s.bars.value() < 0.5 {
		t.Fatalf("a ScrollTo that moved the view left the bar at %v, want it shown", s.bars.value())
	}
}
