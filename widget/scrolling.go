package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// barLinger is how long the scrollbar stays after the content stops
// moving, before it fades.
const barLinger = 800 * time.Millisecond

// flingDecay is how a fling slows: its velocity falls to a third in a
// third of a second, much as a finger's fling does on a phone.
var flingDecay = anim.Decay{Tau: 0.33}

// scrolling is the scrolling a [Scroll] and a [VirtualList] share: the
// offset, the wheel and the keys, dragging and flinging, the stretch
// at either end, and the bar.
//
// The wheel and the keys set a target, and a spring carries the
// content there. A drag moves the content with the pointer, and a
// release flings it on at the pointer's speed, slowing to a stop. Past
// either end a drag stretches, with less give the further it goes, and
// the content springs back on release; a fling that runs past an end
// carries on a little and springs back the same way.
//
// The bar shows while the content moves and while the pointer is over
// the widget, and fades a moment after both stop, to [ScrollbarRest]:
// hidden by default, or a thin, quiet thumb. The pointer on the bar
// widens the thumb, lights it in [ScrollbarHover] and lays a track
// under it; dragging the thumb scrolls with it, and a press on the
// track either side of the thumb pages toward the press.
//
// A finger the bar takes only while it shows, and only on its thumb:
// elsewhere on the strip a finger's press is the content's.
type scrolling struct {
	// DragScroll lets the pointer drag the content and fling it. A
	// press the content's own nodes take, such as a button's, is
	// theirs.
	DragScroll bool
	// NoFade keeps the content from fading where more of it lies past
	// the top or the bottom edge.
	NoFade bool
	// FastScroll turns the bar into a handle for a finger once the content is four views long or more, as a long
	// list's on a phone: [ScrollHandleLength] long whatever the content's length, so it never grows or shrinks as
	// more comes, and taken by a finger [ScrollHandleReach] in from the edge. A drag of the handle runs the view
	// through the whole content. A view with an index shows a tag beside the handle while a finger holds it, with
	// what the index says of the rows at the top of the view, and so does the mouse dragging the plain bar. The bar
	// turns into the handle, and back, while it is hidden, or else grows into it. A thumb held stays under the
	// pointer as the content grows or shrinks.
	FastScroll bool
	// tagOf, when set, says what the content at offset at is, as its letter or its day, for the tag beside the
	// handle. "" shows no tag.
	tagOf func(at float32) string
	tag   scrollTag
	// finger says the last press, move or scroll over the view was a finger's, for the handle.
	finger bool
	// gripPart is how far through the content, from 0 to 1, the thumb held stands.
	gripPart float32

	offset *anim.Float
	target float32
	// bars shows the bar while the content moves or the pointer is over
	// the widget, and fades it once both have stopped for barLinger.
	bars barFade
	// th is the window's live theme, kept from Layout for Step, which
	// has no frame. It is a handle to the live values, never a copy.
	th *theme.Live
	// u is the window's UI, kept from Layout for its clock.
	u *gunim.UI

	content, viewport, width float32
	// covered is how far up into the view from its bottom edge a keyboard on the screen reaches.
	covered float32

	// held is set while the pointer drags the content. grabY and
	// grabAt are where the drag started and the offset then, and
	// trail the latest pointer positions, for the fling's speed.
	held   bool
	grabY  float32
	grabAt float32
	trail  [8]sample
	trails int
	// flinging is set while the content coasts from a fling.
	flinging bool
	// jumped says the view was put somewhere at once, since the last
	// layout: bringing it back inside new content then jumps too.
	jumped bool
	// reach is where a reveal asked the view to go, past the end of the
	// content as it was then, and reaching says it still goes there: as
	// the content grows, as a fold opening at its end, the view follows
	// it down until it gets there, the content stops growing, or the
	// user scrolls.
	reach    float32
	reaching bool

	// over is set while the pointer is over the widget.
	over bool
	// claims, when set, says where the bar takes the pointer, in place of ClaimsPointer, as a press by a finger or
	// not: for a widget whose content may hold parts the strip must leave alone.
	claims func(p geom.Point, finger bool) bool
	// ybar is the bar down the right edge.
	ybar scrollBar
}

type sample struct {
	y float32
	t time.Time
}

func newScrolling() scrolling {
	return scrolling{offset: anim.NewFloat(0), bars: newBarFade(), ybar: newScrollBar(false), tag: newScrollTag()}
}

// Offset returns how far the content is scrolled right now.
func (s *scrolling) Offset() float32 { return s.offset.Value() }

// JumpTo puts the view at y at once, for content that is new rather
// than moved, as another list shown in the same place.
func (s *scrolling) JumpTo(y float32) { s.jumpToY(y) }

// jumpToY puts the view at y at once, for content that is new rather
// than moved: a folder opened in a table, whose rows would otherwise
// glide in from wherever the last folder was scrolled to.
func (s *scrolling) jumpToY(y float32) {
	s.flinging, s.reaching = false, false
	s.target = max(0, y)
	s.offset.Jump(s.target)
	s.jumped = true
}

// ScrollTo sets the target offset, clamped to the content, and carries
// the content there with motion. The bar shows only where the view
// moves: a page that puts its view back where it already stands, or a
// reveal of what shows already at an end, leaves it hidden, so a
// finger at the edge presses what lies there.
func (s *scrolling) ScrollTo(y float32, motion anim.Motion) {
	s.flinging, s.reaching = false, false
	s.target = s.clamp(y)
	moves := abs32(s.target-s.offset.Value()) >= 0.5 || abs32(s.target-s.offset.Target()) >= 0.5
	s.offset.Retarget(s.target, motion)
	if moves {
		s.showBar()
	}
}

func (s *scrolling) showBar() { s.bars.show(s.th) }

// end returns the largest offset: far enough to bring the content's end above a keyboard over the view.
func (s *scrolling) end() float32 { return max(0, s.content-s.shown()) }

// shown is the height of the view a keyboard on the screen leaves in sight.
func (s *scrolling) shown() float32 { return max(0, s.viewport-s.covered) }

func (s *scrolling) clamp(y float32) float32 { return max(0, min(y, s.end())) }

// part is how far through the content, from 0 to 1, offset y is.
func (s *scrolling) part(y float32) float32 {
	if end := s.end(); end > 0 {
		return min(max(y/end, 0), 1)
	}
	return 0
}

// stretch returns the offset a drag to y shows: y itself inside the
// content, and past an end, a part of the way there, less the further
// it goes.
func (s *scrolling) stretch(y float32) float32 {
	give := func(over float32) float32 {
		d := max(s.viewport, 1) * 0.55
		return d * (1 - 1/(over/d+1))
	}
	switch {
	case y < 0:
		return -give(-y)
	case y > s.end():
		return s.end() + give(y-s.end())
	}
	return y
}

// Step implements [gunim.Animator] for the widget. A fling that runs
// past an end springs back to it, keeping its speed, and once the
// content has rested for a moment the bar fades.
func (s *scrolling) Step(dt time.Duration) bool {
	moving := s.offset.Step(dt)
	if s.flinging {
		at := s.offset.Value()
		switch {
		case !moving:
			s.flinging = false
			s.target = s.clamp(at)
		case at < 0 || at > s.end():
			s.flinging = false
			s.target = s.clamp(at)
			s.offset.Retarget(s.target, Settle.Get(s.th))
		}
	}
	// The pointer keeps the bar up without drawing frames; the linger
	// counts from when it leaves.
	// The linger is counted by the clock, and the window sleeps through
	// it: WakeIn asks for the frame that fades the bar.
	kept := moving || s.held || s.over || s.ybar.gripped
	s.fitHandle()
	barMoving := s.bars.step(dt, kept, s.th, s.u)
	wideMoving := s.ybar.step(dt)
	tagMoving := s.stepTag(dt)
	return moving || barMoving || wideMoving || tagMoving
}

// WakeIn implements [gunim.Waker]: the frame that fades the bar, once
// it has stayed barLinger.
func (s *scrolling) WakeIn() time.Duration { return s.bars.wakeIn(s.u) }

// scrollable reports whether the content is taller than the view.
func (s *scrolling) scrollable() bool { return s.content > s.shown() }

// ClaimsPointer implements [gunim.PointerClaimer]: the bar, over whatever content lies under it, where onBar says it
// takes the press in hand.
func (s *scrolling) ClaimsPointer(p geom.Point) bool { return s.onBar(p, s.u.ByFinger()) }

// onStrip reports whether p lies on the strip along the right edge that the bar takes the mouse in, or the bar's
// thumb is held.
func (s *scrolling) onStrip(p geom.Point, finger bool) bool {
	if s.ybar.gripped {
		return true
	}
	if !s.scrollable() || s.th == nil {
		return false
	}
	strip := scrollStrip(s.th)
	if finger {
		// A handle reaches a finger a finger's width in from the edge; the mouse keeps the strip.
		strip = max(strip, ScrollHandleReach.Get(s.th)*s.ybar.handled())
	}
	return p.X >= s.width-strip
}

// barTakes reports whether the bar takes the pointer at p, by a finger or not. The mouse it takes on the whole strip.
// A finger scrolls by dragging the content, and on a phone the content runs to the edge, under the strip: the bar
// takes a finger only while it shows, along its thumb, or while it holds the thumb.
func (s *scrolling) barTakes(p geom.Point, finger bool) bool {
	if !s.onStrip(p, finger) {
		return false
	}
	if !finger || s.ybar.gripped {
		return true
	}
	return s.bars.shows(s.th) && s.ybar.onThumb(p, s.span(s.th), s.th)
}

// scrollStrip is how wide the strip along the right edge is that the pointer takes for the bar, and that the track
// fills: the widest thumb with its inset on both sides.
func scrollStrip(th *theme.Live) float32 {
	return ScrollbarGrabWidth.Get(th) + 2*ScrollbarInset.Get(th)
}

// DragsTouch implements [gunim.TouchDragger] for the widgets that
// scroll: a finger on the bar's thumb drags it, and anywhere else
// scrolls the content.
func (s *scrolling) DragsTouch() bool { return s.ybar.gripped }

// span returns where the bar runs, down the strip along the right edge,
// and what it stands for.
func (s *scrolling) span(th *theme.Live) barSpan {
	strip := scrollStrip(th)
	return barSpan{strip: geom.Rc(s.width-strip, 0, strip, s.viewport), view: s.viewport, content: s.content,
		at: s.offset.Value(), to: s.base()}
}

// onBar reports whether the bar takes the pointer at p, by a finger or not.
func (s *scrolling) onBar(p geom.Point, finger bool) bool {
	if s.claims != nil {
		return s.claims(p, finger)
	}
	return s.barTakes(p, finger)
}

// barEvent follows the pointer over the widget and takes what is aimed
// at the bar: presses on it and drags of its thumb. It reports whether
// it took e. Other moves, enter and leave it only watches.
func (s *scrolling) barEvent(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerMove:
		s.finger = e.Touch
	case input.PointerDown:
		s.finger = e.Touch
	case input.Scroll:
		s.finger = e.Touch
	}
	s.fitHandle()
	switch e := e.(type) {
	case input.PointerEnter:
		s.over = true
		s.showBar()
		s.ybar.setOn(s.onBar(e.Pos, false), u)
		u.Invalidate()
	case input.PointerLeave:
		s.over = false
		s.ybar.setOn(false, u)
		u.Invalidate()
	case input.PointerMove:
		if s.ybar.gripped {
			if to, ok := s.ybar.drag(e.Pos, s.span(u.Theme()), u.Theme()); ok {
				s.target = to
				s.offset.Jump(s.target)
				s.gripPart = s.part(to)
			}
			u.Invalidate()
			return true
		}
		// A move only passes over the bar: a drag of the content, or
		// the widget's own, goes on under it.
		s.ybar.setOn(s.onBar(e.Pos, e.Touch), u)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary || !s.onBar(e.Pos, e.Touch) {
			return false
		}
		s.flinging = false
		s.showBar()
		switch s.ybar.press(e.Pos, s.span(u.Theme()), u.Theme()) {
		case -1:
			s.ScrollTo(s.base()-s.viewport*0.9, Quick.Get(u.Theme()))
		case 1:
			s.ScrollTo(s.base()+s.viewport*0.9, Quick.Get(u.Theme()))
		default:
			s.reaching = false
			s.target = s.ybar.grabAt
			s.offset.Jump(s.ybar.grabAt)
			s.gripPart = s.part(s.ybar.grabAt)
		}
		u.Invalidate()
		return true
	case input.PointerUp:
		if !s.ybar.gripped {
			return false
		}
		s.ybar.gripped = false
		s.ybar.setOn(s.over && s.onBar(e.Pos, e.Touch), u)
		return true
	}
	return false
}

// handle takes the bar, the wheel, the keys, and, with DragScroll,
// drags.
func (s *scrolling) handle(e input.Event, u *gunim.UI) bool {
	if s.barEvent(e, u) {
		return true
	}
	th := u.Theme()
	var to float32
	switch e := e.(type) {
	case input.PointerDown:
		if !s.DragScroll || e.Button != input.ButtonPrimary {
			return false
		}
		s.held, s.flinging = true, false
		s.grabY, s.grabAt = e.Pos.Y, s.offset.Value()
		s.trails = 0
		s.track(e.Pos.Y, e.Time)
		s.offset.Jump(s.grabAt)
		s.showBar()
		return true
	case input.PointerMove:
		if !s.held {
			return false
		}
		s.track(e.Pos.Y, e.Time)
		s.offset.Jump(s.stretch(s.grabAt + s.grabY - e.Pos.Y))
		s.showBar()
		u.Invalidate()
		return true
	case input.PointerUp:
		if !s.held {
			return false
		}
		s.held = false
		s.release(th, e.Time)
		u.Invalidate()
		return true
	case input.Scroll:
		to = s.base() - e.Delta.Y
		if e.Touch {
			// A finger's scroll, and its fling, move the content with
			// the finger, on the frame the finger moved: a spring after
			// it would leave the content behind it.
			if s.clamp(to) == s.base() {
				return false
			}
			s.flinging, s.reaching = false, false
			s.target = s.clamp(to)
			s.offset.Jump(s.target)
			s.showBar()
			u.Invalidate()
			return true
		}
	case input.KeyPress:
		switch e.Key {
		case input.KeyUp:
			to = s.base() - ScrollLine.Get(th)
		case input.KeyDown:
			to = s.base() + ScrollLine.Get(th)
		case input.KeyPageUp:
			to = s.base() - s.viewport*0.9
		case input.KeyPageDown:
			to = s.base() + s.viewport*0.9
		case input.KeyHome:
			to = 0
		case input.KeyEnd:
			to = s.content
		default:
			return false
		}
	default:
		return false
	}
	// At an end, the event is for whatever scrolls outside.
	if s.clamp(to) == s.base() {
		return false
	}
	s.ScrollTo(to, Quick.Get(th))
	u.Invalidate()
	return true
}

// ScrollsAlong implements [gunim.WheelScroller]: true for a wheel turned up or down while the content is taller
// than the view.
func (s *scrolling) ScrollsAlong(delta geom.Point) bool { return delta.Y != 0 && s.scrollable() }

// edgeScroll scrolls for a drag held at p, in the widget's space, over
// a frame of dt, and returns how far the content moved. It scrolls as
// [gunim.EdgeSpeed] says.
func (s *scrolling) edgeScroll(p geom.Point, dt time.Duration, u *gunim.UI) geom.Point {
	if s.held || s.end() <= 0 {
		return geom.Point{}
	}
	v := gunim.EdgeSpeed(p.Y, 0, s.viewport)
	if v == 0 {
		return geom.Point{}
	}
	// A frame after a pause covers the pause; the scroll picks up from
	// where it was.
	secs := float32(min(dt, 50*time.Millisecond).Seconds())
	from := s.offset.Value()
	to := s.clamp(from + v*secs)
	if to == from {
		return geom.Point{}
	}
	s.flinging = false
	s.target, s.reaching = to, false
	s.offset.Jump(to)
	s.showBar()
	u.Invalidate()
	return geom.Pt(0, from-to)
}

// base is the offset the wheel and the keys count from: the target, or
// where a fling has got to.
func (s *scrolling) base() float32 {
	if s.flinging {
		return s.clamp(s.offset.Value())
	}
	return s.target
}

// track records where the pointer is, for the fling's speed.
func (s *scrolling) track(y float32, t time.Time) {
	if t.IsZero() {
		t = s.u.Clock()
	}
	copy(s.trail[1:], s.trail[:len(s.trail)-1])
	s.trail[0] = sample{y, t}
	s.trails = min(s.trails+1, len(s.trail))
}

// speed returns how fast the pointer moved over the last tenth of a
// second, in pixels a second down the screen, or zero when it had come
// to rest before letting go at at. A zero at means now.
func (s *scrolling) speed(at time.Time) float32 {
	if s.trails < 2 {
		return 0
	}
	last := s.trail[0]
	first := last
	for _, p := range s.trail[1:s.trails] {
		if last.t.Sub(p.t) > 100*time.Millisecond {
			break
		}
		first = p
	}
	if at.IsZero() {
		at = s.u.Clock()
	}
	dt := last.t.Sub(first.t).Seconds()
	if dt <= 0 || at.Sub(last.t) > 100*time.Millisecond {
		return 0
	}
	return float32(float64(last.y-first.y) / dt)
}

// release ends a drag let go at t: flinging on at the pointer's speed, or
// springing back from past an end.
func (s *scrolling) release(th *theme.Live, t time.Time) {
	at := s.offset.Value()
	v := -s.speed(t)
	if at < 0 || at > s.end() || math.Abs(float64(v)) < 50 {
		s.target = s.clamp(at)
		s.offset.Retarget(s.target, Settle.Get(th))
		return
	}
	s.flinging = true
	anim.Fling(s.offset, v, flingDecay)
}

// shift moves the content by d along with everything aimed at it: the
// target, a drag's grip and a motion in flight. It is for content
// that moved under the view, such as rows measured above it, and
// leaves what is on screen where it is.
func (s *scrolling) shift(d float32) {
	s.target += d
	s.reach += d
	s.grabAt += d
	anim.Shift(s.offset, d)
}

// reveal scrolls just far enough to bring r, in the widget's own
// space (from the top of the view, not of the content), fully into
// view, with a little room around it. For a box in the content, use
// revealContent.
func (s *scrolling) reveal(r geom.Rect, u *gunim.UI) {
	// r is where the view shows it now, at the offset the spring has
	// reached.
	s.revealContent(r.Add(geom.Pt(0, s.offset.Value())), u)
}

// revealContent is reveal for r in the content's space, measured from
// its top rather than from the top of the view. It counts from where
// the view is going, not where it is on the way: a reveal while a
// scroll still moves keeps to the place that scroll lands.
func (s *scrolling) revealContent(r geom.Rect, u *gunim.UI) {
	const room = 8
	switch {
	case r.Min.Y < s.target:
		s.ScrollTo(r.Min.Y-room, Quick.Get(u.Theme()))
	case r.Max.Y > s.target+s.shown():
		y := r.Max.Y - s.shown() + room
		s.ScrollTo(y, Quick.Get(u.Theme()))
		if y > s.target {
			// Past the end as it is now: followed as the content grows.
			s.reach, s.reaching = y, true
		}
	}
}

// fit takes the content's height and the view's size from a layout,
// and brings the offset back inside when the content has shrunk under
// it.
func (s *scrolling) fit(content float32, view geom.Size, f gunim.Frame) {
	s.th, s.u = f.Theme, f.UI()
	grew := content > s.content
	s.content, s.viewport, s.width = content, view.H, view.W
	if s.ybar.gripped {
		// A thumb held stays under the pointer as the content grows or shrinks, and as rows above are measured: the
		// view keeps the part of the way through the content the thumb stands at.
		if t := s.clamp(s.gripPart * s.end()); t != s.offset.Value() {
			s.target = t
			s.offset.Jump(t)
		}
		s.reaching = false
		return
	}
	if s.held || s.flinging {
		s.reaching = false
		return
	}
	if s.reaching {
		// Following a reveal down as the content grows to it.
		if t := s.clamp(s.reach); t > s.target {
			s.target = t
			s.offset.Retarget(t, Quick.Get(s.th))
		}
		if s.target >= s.reach || (!grew && !s.offset.Active()) {
			s.reaching = false
		}
	}
	if t := s.clamp(s.target); t != s.target {
		s.target = t
		if s.jumped {
			s.offset.Jump(t)
		} else {
			s.offset.Animate(t, Settle.Get(s.th))
		}
	}
	s.jumped = false
}

// layer opens the layer the content draws in, over r: clipped to it, and fading toward its top and bottom edges where
// more content lies past them. It returns what closes the layer.
func (s *scrolling) layer(p *paint.Painter, r geom.Rect, th *theme.Live) func() {
	return p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true, Fade: s.fade(th)})
}

// layerUnder is layer for content with a header held at its top, when held: the header is the top's edge, and the
// content fades at the foot alone, so the header shows whole.
func (s *scrolling) layerUnder(p *paint.Painter, r geom.Rect, th *theme.Live, held bool) func() {
	fade := s.fade(th)
	if held {
		fade.Top = 0
	}
	return p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true, Fade: fade})
}

// fade is how far in from the top and the bottom edge the content fades: by the length of the first stretch of what
// lies past each edge, up to [ScrollFade].
func (s *scrolling) fade(th *theme.Live) geom.Insets {
	if s.NoFade || !s.scrollable() {
		return geom.Insets{}
	}
	at, fade := s.offset.Value(), ScrollFade.Get(th)
	return geom.Insets{Top: fadeFor(at, fade), Bottom: fadeFor(s.end()-at, fade)}
}

// fadeFor is how far in from an edge content fades with some of it lying past the edge: none with nothing past it,
// growing to fade as the first stretch of what lies past it comes by.
func fadeFor(past, fade float32) float32 { return max(0, min(past, fade)) }

// paintBar draws the bar: the thumb, one rounded rectangle, which fades
// between its rest and its shown colour and lights and widens under the
// pointer, and the track under it while the pointer is on the bar.
func (s *scrolling) paintBar(p *paint.Painter, f gunim.Frame) {
	s.ybar.paint(p, f.Theme, s.span(f.Theme), s.bars.value())
	s.paintTag(p, f.Theme)
}

// paintTrack draws a scroll bar's track down r, faded to shown of it: [ScrollbarTrack] with [ScrollbarTrackEdge] down
// its left side, toward the content.
func paintTrack(p *paint.Painter, th *theme.Live, r geom.Rect, shown float32) {
	paintTrackAlong(p, th, r, shown, false)
}

// paintTrackAlong draws a scroll bar's track over r, faded to shown of it: [ScrollbarTrack] with [ScrollbarTrackEdge]
// along its side toward the content: the top of a bar across, and the left side of a bar down.
func paintTrackAlong(p *paint.Painter, th *theme.Live, r geom.Rect, shown float32, across bool) {
	if track := fadeColor(ScrollbarTrack.Get(th), shown); track.A > 0 {
		p.RRect(r, 0, paint.Solid(track))
	}
	edge := geom.Rc(r.Min.X, r.Min.Y, 1, r.Size().H)
	if across {
		edge = geom.Rc(r.Min.X, r.Min.Y, r.Size().W, 1)
	}
	if c := fadeColor(ScrollbarTrackEdge.Get(th), shown); c.A > 0 {
		p.RRect(edge, 0, paint.Solid(c))
	}
}

// fadeColor is c with its alpha taken down to t of it, for t from 0 to 1.
func fadeColor(c color.NRGBA, t float32) color.NRGBA {
	c.A = uint8(float32(c.A)*t + 0.5)
	return c
}

// blendColor blends from a toward b by t, from 0 to 1, as one paints over the other: a clear end takes the other's
// hue, so a fade from clear never darkens on the way as a blend of each channel would.
func blendColor(a, b color.NRGBA, t float32) color.NRGBA {
	switch {
	case t <= 0:
		return a
	case t >= 1:
		return b
	}
	aa, ba := float32(a.A)*(1-t), float32(b.A)*t
	alpha := aa + ba
	if alpha <= 0 {
		return color.NRGBA{}
	}
	mix := func(x, y uint8) uint8 { return uint8((float32(x)*aa+float32(y)*ba)/alpha + 0.5) }
	return color.NRGBA{R: mix(a.R, b.R), G: mix(a.G, b.G), B: mix(a.B, b.B), A: uint8(alpha + 0.5)}
}
