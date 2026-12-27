package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// ScrollSpan is what a [BarView] shows of its content, for [ScrollBars].
type ScrollSpan struct {
	// Window is the part of the view's box that scrolls, in the view's own space. The bars run along its bottom and
	// its right edge. A grid with a header row and a column of names gives the box of its cells.
	Window geom.Rect
	// Content is the size of the whole content. A bar shows on each axis where the content is larger than Window.
	Content geom.Size
	// At is how far the content is scrolled right and down, from zero to Content less Window's size.
	At geom.Point
	// Ahead is how far the view still glides before it lands: where it is heading, less At. A press on a track pages
	// on from At plus Ahead, so presses made faster than the glide each move a full page. A view that jumps, or
	// stands still, leaves it zero, and the presses page on from where it stands.
	Ahead geom.Point
}

// A BarView is a view that scrolls itself, as a grid, a timeline or a map does. [ScrollBars] reads it on every frame
// and moves it.
type BarView interface {
	gunim.Node
	// ScrollSpan returns what the view shows of its content now.
	ScrollSpan() ScrollSpan
	// ScrollBarTo moves the view along axis to, kept inside its content. A drag of a thumb asks with a nil m, for the
	// view to jump there at once. A press on a track asks with m, the theme's [Quick], for the view to glide there.
	ScrollBarTo(axis Axis, to float32, m anim.Motion, u *gunim.UI)
}

// ScrollBars lays a [Scroll]'s bars over a view that scrolls itself on both axes, as a grid, a timeline or a map does.
//
// A bar runs along the bottom of the view's window while its content is wider than the window, and one down its right
// edge while the content is taller. Each looks and moves as a Scroll's bar does, from the same tokens: it fades in
// while the view moves or the pointer is over it, and out once both have stopped for a moment, to
// [ScrollbarRest]. The pointer on a bar widens its thumb and lays its track under it. A drag of the thumb scrolls the
// view with it, and a press on the track either side of the thumb pages toward the press.
//
// The bars take the mouse only on their strips, and a finger only on a thumb while they show; the view takes the
// pointer everywhere else. The wheel, a drag of the content and the keys are the view's own: a wheel turned over a
// bar goes on to the view.
type ScrollBars struct {
	view BarView
	fade barFade
	x, y scrollBar
	// over says the pointer is over the view.
	over bool
	// last is where the view was scrolled at the last step, once seen says there was one.
	last geom.Point
	seen bool
	// th and u are the window's live theme and UI, kept from Layout for Step.
	th *theme.Live
	u  *gunim.UI
}

// NewScrollBars returns bars over view.
func NewScrollBars(view BarView) *ScrollBars {
	return &ScrollBars{view: view, fade: newBarFade(), x: newScrollBar(true), y: newScrollBar(false)}
}

// View returns the view the bars lie over.
func (b *ScrollBars) View() BarView { return b.view }

// Children implements [gunim.Composite].
func (b *ScrollBars) Children() []gunim.Node { return []gunim.Node{b.view} }

// Layout implements [gunim.Node]: the view, as large as it asks to be, with the bars over it.
func (b *ScrollBars) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	b.th, b.u = f.Theme, f.UI()
	k := kids.At(0)
	size := k.Layout(c)
	k.Place(geom.Point{})
	return size
}

// spans returns where each bar runs and what it stands for. Where both show, each stops short of the corner the
// other's strip takes.
func (b *ScrollBars) spans() (x, y barSpan) {
	s := b.view.ScrollSpan()
	w, strip := s.Window, scrollStrip(b.th)
	view := w.Size()
	x = barSpan{view: view.W, content: s.Content.W, at: s.At.X, to: s.At.X + s.Ahead.X}
	y = barSpan{view: view.H, content: s.Content.H, at: s.At.Y, to: s.At.Y + s.Ahead.Y}
	xw, yh := view.W, view.H
	if y.scrolls() {
		xw -= strip
	}
	if x.scrolls() {
		yh -= strip
	}
	x.strip = geom.Rc(w.Min.X, w.Max.Y-strip, max(xw, 0), strip)
	y.strip = geom.Rc(w.Max.X-strip, w.Min.Y, strip, max(yh, 0))
	return x, y
}

// barAt returns the bar whose strip holds p, and its span, or nil.
func (b *ScrollBars) barAt(p geom.Point) (*scrollBar, barSpan) {
	x, y := b.spans()
	switch {
	case y.scrolls() && y.strip.Contains(p):
		return &b.y, y
	case x.scrolls() && x.strip.Contains(p):
		return &b.x, x
	}
	return nil, barSpan{}
}

// held returns the bar whose thumb a drag holds, and its span, or nil.
func (b *ScrollBars) held() (*scrollBar, barSpan) {
	x, y := b.spans()
	switch {
	case b.x.gripped:
		return &b.x, x
	case b.y.gripped:
		return &b.y, y
	}
	return nil, barSpan{}
}

// takes returns the bar that takes the pointer at p, by a finger or not, and its span, or nil. The mouse a bar takes on
// its whole strip. A finger drags the view, whose content runs under the strips: a bar takes it only while the bars
// show, and only along its thumb.
func (b *ScrollBars) takes(p geom.Point, finger bool) (*scrollBar, barSpan) {
	bar, s := b.barAt(p)
	if bar == nil || !finger {
		return bar, s
	}
	if !b.fade.shows(b.th) || !bar.onThumb(p, s, b.th) {
		return nil, barSpan{}
	}
	return bar, s
}

// ClaimsPointer implements [gunim.PointerClaimer]: a bar is the pointer's where takes says, over whatever the view
// draws under it, and so is the pointer while it drags a thumb.
func (b *ScrollBars) ClaimsPointer(p geom.Point) bool {
	if b.x.gripped || b.y.gripped {
		return true
	}
	bar, _ := b.takes(p, b.u.ByFinger())
	return bar != nil
}

// ScrollsAlong implements [gunim.WheelScroller]: as the view does.
func (b *ScrollBars) ScrollsAlong(delta geom.Point) bool {
	w, ok := b.view.(gunim.WheelScroller)
	return ok && w.ScrollsAlong(delta)
}

// DragsTouch implements [gunim.TouchDragger]: a finger on a thumb drags it.
func (b *ScrollBars) DragsTouch() bool { return b.x.gripped || b.y.gripped }

// hover widens the bar that takes the pointer at p, by a finger or not, and narrows the other.
func (b *ScrollBars) hover(p geom.Point, finger bool, u *gunim.UI) {
	bar, _ := b.takes(p, finger)
	b.x.setOn(bar == &b.x, u)
	b.y.setOn(bar == &b.y, u)
}

// move asks the view to move along bar's axis to.
func (b *ScrollBars) move(bar *scrollBar, to float32, m anim.Motion, u *gunim.UI) {
	axis := Vertical
	if bar.across {
		axis = Horizontal
	}
	b.view.ScrollBarTo(axis, to, m, u)
}

// Handle implements [gunim.Handler]: presses on the bars and drags of their thumbs. Moves, enter and leave it only
// watches, to light the bar under the pointer.
func (b *ScrollBars) Handle(e input.Event, u *gunim.UI) bool {
	th := u.Theme()
	switch e := e.(type) {
	case input.PointerEnter:
		b.over = true
		b.fade.show(th)
		b.hover(e.Pos, false, u)
		u.Invalidate()
	case input.PointerLeave:
		b.over = false
		b.x.setOn(false, u)
		b.y.setOn(false, u)
		u.Invalidate()
	case input.PointerMove:
		if bar, s := b.held(); bar != nil {
			if to, ok := bar.drag(e.Pos, s, th); ok {
				b.move(bar, to, nil, u)
			}
			u.Invalidate()
			return true
		}
		b.hover(e.Pos, e.Touch, u)
	case input.PointerDown:
		bar, s := b.takes(e.Pos, e.Touch)
		if bar == nil || e.Button != input.ButtonPrimary {
			return false
		}
		b.fade.show(th)
		if page := bar.press(e.Pos, s, th); page != 0 {
			b.move(bar, s.clamp(s.to+float32(page)*s.view*0.9), Quick.Get(th), u)
		}
		u.Invalidate()
		return true
	case input.Scroll:
		// The wheel over a bar is the view's, as it is everywhere else.
		if h, ok := b.view.(gunim.Handler); ok {
			if bar, _ := b.barAt(e.Pos); bar != nil {
				return h.Handle(e, u)
			}
		}
	case input.PointerUp:
		bar, _ := b.held()
		if bar == nil {
			return false
		}
		bar.gripped = false
		if b.over {
			b.hover(e.Pos, e.Touch, u)
		} else {
			bar.setOn(false, u)
		}
		u.Invalidate()
		return true
	}
	return false
}

// Step implements [gunim.Animator]: the bars show while the view moves, and fade once it has rested a moment.
func (b *ScrollBars) Step(dt time.Duration) bool {
	at := b.view.ScrollSpan().At
	if b.seen && at != b.last {
		b.fade.stirred(b.th, b.u)
	}
	b.last, b.seen = at, true
	kept := b.over || b.x.gripped || b.y.gripped
	fading := b.fade.step(dt, kept, b.th, b.u)
	x := b.x.step(dt)
	y := b.y.step(dt)
	return fading || x || y
}

// WakeIn implements [gunim.Waker]: the frame that fades the bars, once the view has rested for their linger.
func (b *ScrollBars) WakeIn() time.Duration { return b.fade.wakeIn(b.u) }

// Paint implements [gunim.Node]: the view, then the bars over it.
func (b *ScrollBars) Paint(p *paint.Painter, f gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
	x, y := b.spans()
	shown := b.fade.value()
	b.x.paint(p, f.Theme, x, shown)
	b.y.paint(p, f.Theme, y, shown)
}

// barFade is how far scroll bars show: they fade in while their view moves or the pointer is over it, and out once
// both have stopped for barLinger.
type barFade struct {
	shown *anim.Float
	// stillSince is when the view last moved, or the pointer left, zero while it moves or the pointer keeps the bars
	// up, and still the frames' time since then. The bars fade once either has reached barLinger, the window
	// sleeping meanwhile.
	stillSince time.Time
	still      time.Duration
}

func newBarFade() barFade { return barFade{shown: anim.NewFloat(0)} }

// show fades the bars in, and holds them while the view moves.
func (b *barFade) show(th *theme.Live) {
	b.shown.Animate(1, Quick.Get(th))
	b.stillSince, b.still = time.Time{}, 0
}

// stirred fades the bars in for a view that moved just now, and counts their linger from now: for a view that moves
// by its own springs, whose last step the bars may not see.
func (b *barFade) stirred(th *theme.Live, u *gunim.UI) {
	b.show(th)
	if u != nil {
		b.stillSince = u.Clock()
	}
}

// step steps the fade by dt. kept says the bars stay up, as while the content moves or the pointer is over it; once
// it is not, the bars linger and then fade. It reports whether the fade moves.
func (b *barFade) step(dt time.Duration, kept bool, th *theme.Live, u *gunim.UI) bool {
	switch {
	case kept:
		b.stillSince, b.still = time.Time{}, 0
	case b.shown.Target() > 0:
		// Before its first layout the widget has no window, and a nil UI's clock is the wall's: the frames alone
		// count until it has one.
		if b.stillSince.IsZero() && u != nil {
			b.stillSince = u.Clock()
		}
		b.still += dt
		if b.lingered(u) >= barLinger {
			b.shown.Animate(0, Settle.Get(th))
			b.stillSince, b.still = time.Time{}, 0
		}
	}
	return b.shown.Step(dt)
}

// wakeIn is how long until the frame that fades the bars, or zero for none.
func (b *barFade) wakeIn(u *gunim.UI) time.Duration {
	if b.stillSince.IsZero() || b.shown.Target() <= 0 {
		return 0
	}
	return max(barLinger-b.lingered(u), time.Millisecond)
}

// lingered is how long the bars have stayed since the view was still: the frames' time, or the clock's where the
// window slept through it.
func (b *barFade) lingered(u *gunim.UI) time.Duration {
	if b.stillSince.IsZero() || u == nil {
		return b.still
	}
	return max(b.still, u.Clock().Sub(b.stillSince))
}

// value is how far the bars show, from 0 to 1.
func (b *barFade) value() float32 { return min(max(b.shown.Value(), 0), 1) }

// shows reports whether the bars can be seen: faded in at least half way, or kept at rest in a colour that shows.
func (b *barFade) shows(th *theme.Live) bool {
	return b.value() >= 0.5 || (th != nil && ScrollbarRest.Get(th).A > 0)
}

// barSpan is where a scroll bar runs and what it stands for: the strip it takes the pointer in and lays its track
// over, how long the view and the content are along it, and how far the content is scrolled.
type barSpan struct {
	strip             geom.Rect
	view, content, at float32
	// to is where at is heading.
	to float32
}

// end returns the furthest the content scrolls.
func (s barSpan) end() float32 { return max(0, s.content-s.view) }

// scrolls reports whether the content is longer than the view.
func (s barSpan) scrolls() bool { return s.content > s.view }

// clamp keeps v between the content's ends.
func (s barSpan) clamp(v float32) float32 { return max(0, min(v, s.end())) }

// scrollBar is one scroll bar: the thumb that stands for the view, and the track it runs in. The pointer on the
// bar's strip widens the thumb and lays the track under it. A drag of the thumb scrolls with it, and a press on the
// track either side of the thumb pages toward the press.
type scrollBar struct {
	// across says the bar runs along the bottom edge; else it runs down the right edge.
	across bool
	// wide grows the bar from 0 to 1 while the pointer is on it.
	wide *anim.Float
	// on is set while the pointer is on the bar's strip, and gripped while it drags the thumb: grab is how far into
	// the thumb, along it, the pointer took it, and grabAt where the content was scrolled then.
	on, gripped  bool
	grab, grabAt float32
	// fast turns the bar into a handle, from 0 to 1, for a view with [Scroll.FastScroll]. It stays 0 elsewhere.
	fast *anim.Float
}

func newScrollBar(across bool) scrollBar {
	return scrollBar{across: across, wide: anim.NewFloat(0), fast: anim.NewFloat(0)}
}

// handled is how far the bar has turned into a handle, from 0 to 1.
func (b *scrollBar) handled() float32 { return min(max(b.fast.Value(), 0), 1) }

// along returns how far along the bar p lies.
func (b *scrollBar) along(p geom.Point) float32 {
	if b.across {
		return p.X
	}
	return p.Y
}

// length returns how long r is along the bar.
func (b *scrollBar) length(r geom.Rect) float32 {
	if b.across {
		return r.Size().W
	}
	return r.Size().H
}

// width returns the thumb's width now, between its resting width and the width it grows to under the pointer.
func (b *scrollBar) width(th *theme.Live) float32 {
	rest, grab := ScrollbarWidth.Get(th), ScrollbarGrabWidth.Get(th)
	// The spring may swing a little past either end; the bar keeps between its two widths.
	wide := min(max(b.wide.Value(), 0), 1)
	bar := rest + (grab-rest)*wide
	if f := b.handled(); f > 0 {
		hw := ScrollHandleWidth.Get(th)
		return lerp(bar, hw+(grab-rest)*wide, f)
	}
	return bar
}

// thumb returns the part of the bar that stands for the view, in s's space: as long as the view is of the content,
// and no shorter than [ScrollbarMinLength] or twice its width, at the strip's outer edge.
func (b *scrollBar) thumb(s barSpan, th *theme.Live) geom.Rect {
	w := b.width(th)
	room := b.length(s.strip)
	n := room
	if s.content > 0 {
		n = min(room, max(room*s.view/s.content, 2*w, ScrollbarMinLength.Get(th)))
	}
	if f := b.handled(); f > 0 {
		// A handle keeps one length, whatever the content's.
		n = lerp(n, min(room, ScrollHandleLength.Get(th)), f)
	}
	var off float32
	if end := s.end(); end > 0 {
		off = (room - n) * s.clamp(s.at) / end
	}
	inset := ScrollbarInset.Get(th)
	if b.across {
		return geom.Rc(s.strip.Min.X+off, s.strip.Max.Y-w-inset, n, w)
	}
	return geom.Rc(s.strip.Max.X-w-inset, s.strip.Min.Y+off, w, n)
}

// setOn notes whether the pointer is on the bar, and grows or shrinks the bar to match.
func (b *scrollBar) setOn(on bool, u *gunim.UI) {
	b.on = on
	var to float32
	if on || b.gripped {
		to = 1
	}
	if b.wide.Target() != to {
		b.wide.Animate(to, Quick.Get(u.Theme()))
		u.Invalidate()
	}
}

// onThumb reports whether p lies across from the thumb for s: inside the thumb's run along the bar, wherever it is
// across the strip.
func (b *scrollBar) onThumb(p geom.Point, s barSpan, th *theme.Live) bool {
	thumb := b.thumb(s, th)
	at := b.along(p)
	return at >= b.along(thumb.Min) && at < b.along(thumb.Max)
}

// press takes a press at p on the bar: -1 for one before the thumb, which pages back, 1 for one after it, which pages
// on, and 0 for one on the thumb, which grips it.
func (b *scrollBar) press(p geom.Point, s barSpan, th *theme.Live) int {
	thumb := b.thumb(s, th)
	at := b.along(p)
	lo, hi := b.along(thumb.Min), b.along(thumb.Max)
	switch {
	case at < lo:
		return -1
	case at >= hi:
		return 1
	}
	b.gripped = true
	b.grab, b.grabAt = at-lo, s.clamp(s.at)
	return 0
}

// drag returns where a drag of the thumb to p scrolls the content, and false where the thumb has no room to move. It
// goes by where the thumb is to stand, with the pointer as far into it as it took it, so the thumb stays under the
// pointer however the content's length changed since.
func (b *scrollBar) drag(p geom.Point, s barSpan, th *theme.Live) (float32, bool) {
	span := b.length(s.strip) - b.length(b.thumb(s, th))
	if span <= 0 {
		return 0, false
	}
	top := b.along(p) - b.grab - b.along(s.strip.Min)
	return s.clamp(top / span * s.end()), true
}

// step steps the bar's width, and its turn into a handle.
func (b *scrollBar) step(dt time.Duration) bool {
	wide := b.wide.Step(dt)
	return b.fast.Step(dt) || wide
}

// paint draws the bar for s, shown as far as shown: the thumb, one rounded rectangle, which fades between its rest
// and its shown colour and lights and widens under the pointer, and the track under it while the pointer is on the
// bar.
func (b *scrollBar) paint(p *paint.Painter, th *theme.Live, s barSpan, shown float32) {
	if !s.scrolls() {
		return
	}
	wide := min(max(b.wide.Value(), 0), 1)
	if wide > 0 {
		paintTrackAlong(p, th, s.strip, wide, b.across)
	}
	col := blendColor(blendColor(ScrollbarRest.Get(th), ScrollbarColor.Get(th), shown), ScrollbarHover.Get(th), wide)
	if col.A == 0 {
		return
	}
	w := b.width(th)
	p.RRect(b.thumb(s, th), w/2, paint.Solid(col))
}
