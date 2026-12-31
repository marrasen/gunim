package gunim

import (
	"math"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A TouchDragger is a node a finger drags, as a slider's thumb or a
// plot that pans does. A finger that presses one and moves goes on
// moving the pointer, as a mouse does, and a finger holding one still
// goes on holding it. A finger that presses anything else and moves
// scrolls what it came down on.
type TouchDragger interface {
	Node
	DragsTouch() bool
}

// A SidewaysDragger is a [TouchDragger] a finger drags only sideways, as a song's seek bar on a page that scrolls up
// and down. DragsSideways is asked as the finger leaves the slop: where it says so, a finger that has moved further up
// or down than sideways scrolls what it came down on instead, as a finger on anything else does.
type SidewaysDragger interface {
	TouchDragger
	DragsSideways() bool
}

// A LongPresser is a [TouchDragger] a finger held still long-presses, as a tab that drags and has a menu.
// LongPresses is asked as the finger has been held long enough: true calls the press off for a long press, and false
// leaves it holding what it drags, as a slider's thumb.
type LongPresser interface {
	TouchDragger
	LongPresses() bool
}

// Touch slop and long press, in logical pixels and time. A finger that
// moves further than touchSlop from where it went down has chosen between
// scrolling and dragging, and one held within it for longPress is a long
// press. How a finger flings is in fling.go.
const (
	touchSlop = 8
	longPress = 400 * time.Millisecond
	// speedSpan is the shortest gap between two samples of a finger's
	// speed. A sample closer to the one before counts not.
	speedSpan = 2 * time.Millisecond
	// heardLate is the least time a press waits after it is heard to be a
	// long press. A press heard late, behind a page busy for longer than a
	// long press, has used up its wait by its own time, but its lift may not
	// have come yet: a browser hands over a finger's lift only once the page
	// has taken its touch.
	heardLate = 150 * time.Millisecond
)

// touchPress follows a finger's press in a window: where it went down,
// whether its moves have chosen yet, whether it became a long press,
// and, for a scroll, where it was last and its samples for its speed, and
// how a fling it makes may add up with the one it landed on. at is
// when it went down, zero for a press with no time of its own or in a
// window that keeps time by its frames. stopLong stops the wait for a
// long press. ripe says the press has lasted as long as one, and frames
// how many frames are yet to be shown before it is. finger is what nodes
// know the finger by: 0 for the first.
type touchPress struct {
	root        *state
	finger      int
	start, last geom.Point
	at          time.Time
	chosen      bool
	scrolling   bool
	held        bool
	speed       speedTracker
	boost       *flingBoost
	// took is what took the finger's latest scroll, which keeps the rest
	// and its fling: see [UI.fingerScroll]. under is whether, when that
	// node was last seen, it lay under the point the finger landed on.
	took     *state
	under    bool
	stopLong func()
	ripe     bool
	frames   int
	// proven runs once the finger has pressed what it came down on: see
	// [UI.OncePressed].
	proven []func()
}

// touchEvent takes the events of a finger pressing with the primary
// button, and reports whether it dealt with ev itself; what it makes of
// them goes to handleRaw.
//
// Moves within the slop are held: the finger has not shown yet whether
// it drags or scrolls. Past it, a press on a [TouchDragger] goes on as
// a mouse's does. Any other press is let go at [input.Away], so a button
// under the finger does nothing, and each move after scrolls what the
// finger came down on by as far as the finger went, as a wheel would. A
// finger that lifts while scrolling flings: the scroll coasts on,
// slowing, over the frames that follow.
//
// A finger's press moves focus only as it lifts from a tap, and then only
// to a node that takes text, as on a phone: a finger that scrolls, or
// taps a button, leaves the keyboard in the text being written.
//
// A finger held within the slop for longPress, on anything but a
// TouchDragger dragging that is no [LongPresser], is a long press: its press is let go at Away
// and the secondary button goes down where it is, as for a right click,
// which opens a context menu; the device buzzes. The finger's moves go
// on as moves with the button held, as a text field takes to choose
// more words, and the button comes up as the finger lifts.
//
// How long the finger was held goes by the events' own times, so a frame
// that takes long to draw makes a tap behind it no long press, nor a long
// press a tap. What the finger did meanwhile may still be waiting as the
// time is up: see [UI.ripen]. A press heard late waits heardLate all the
// same, for a lift the platform hands over only after it.
func (u *UI) touchEvent(root *state, ev any) bool {
	switch e := ev.(type) {
	case input.PointerDown:
		at := u.touchTime(e.Time)
		boost := boostOn(u.fling, at)
		u.fling = nil
		if t := u.touch; t != nil && t.scrolling {
			u.endScroll(t, e.Time, true)
		}
		u.endTouch()
		if e.Touch && e.Button == input.ButtonPrimary {
			t := &touchPress{root: root, finger: u.finger, start: e.Pos, last: e.Pos, boost: boost}
			t.speed.add(at, e.Pos)
			wait := longPress
			if !u.stepped && !u.byFrames && !u.onHeld && !e.Time.IsZero() {
				t.at = e.Time
				wait = max(wait-max(0, u.timerClock().Sub(e.Time)), heardLate)
			}
			t.stopLong = u.After(wait, func(u *UI) { u.asFinger(t.finger, func() { u.ripen(t) }) })
			u.touch = t
		}
	case input.PointerMove:
		t := u.touch
		if !e.Touch || t == nil || t.root != root {
			return false
		}
		u.heldUntil(t, e.Time)
		if t.held {
			return false
		}
		if e.Earlier != nil {
			for _, s := range *e.Earlier {
				t.speed.add(s.Time, s.Pos)
			}
		}
		at := u.touchTime(e.Time)
		t.speed.add(at, e.Pos)
		if !t.chosen {
			d := e.Pos.Sub(t.start)
			if math.Hypot(float64(d.X), float64(d.Y)) <= touchSlop {
				return true
			}
			t.chosen = true
			t.stopLong()
			if u.dragsTouch() && !u.scrollsPast(d) {
				u.prove(t)
				return false
			}
			t.scrolling = true
			u.handleRaw(root, input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Mods: e.Mods, Touch: true, Time: e.Time})
			u.fingerGone(e.Time)
			t.boost = t.boost.began(at)
			// The scroll takes the way the finger went past the slop, as
			// Chrome's does: no jump for the slop, and none of the move
			// past it lost, which a quick flick's first move has much of.
			t.last = t.start.Add(d.Mul(touchSlop / float32(math.Hypot(float64(d.X), float64(d.Y)))))
		}
		if !t.scrolling {
			return false
		}
		delta := e.Pos.Sub(t.last)
		t.boost = t.boost.moved(delta, at)
		t.last = e.Pos
		u.handleRaw(root, input.Scroll{Pos: t.start, Delta: delta, Mods: e.Mods, Touch: true, Time: e.Time})
		return true
	case input.PointerUp:
		t := u.touch
		if t == nil || t.root != root || e.Button != input.ButtonPrimary {
			return false
		}
		if e.Touch && e.Pos != input.Away {
			u.heldUntil(t, e.Time)
		}
		u.endTouch()
		switch {
		case !e.Touch:
			return false
		case !t.scrolling && !t.held && e.Pos != input.Away:
			// A tap: focus moves now, where the finger came down, to text
			// it pressed.
			u.prove(t)
			if root == u.root {
				u.focusAt(t.start, true)
			}
			return false
		case t.held:
			u.handleRaw(root, input.PointerUp{Pos: e.Pos, Button: input.ButtonSecondary, Mods: e.Mods, Touch: true, Time: e.Time})
			return true
		case !t.scrolling:
			return false
		}
		u.endScroll(t, e.Time, e.Pos == input.Away)
		if e.Pos == input.Away {
			return true
		}
		at := u.touchTime(e.Time)
		v := t.speed.speed(at)
		v = geom.Pt(max(-flingMax, min(v.X, flingMax)), max(-flingMax, min(v.Y, flingMax)))
		if math.Abs(float64(v.X)) <= flingMin && math.Abs(float64(v.Y)) <= flingMin {
			return true
		}
		v = t.boost.lifted(v, at)
		u.fling = newFling(root, t.start, v, float64(u.w.dw.Scale()))
		u.fling.took, u.fling.under = t.took, u.landedIn(root, t.start, t.took, t.under)
		u.invalid = true
		return true
	}
	return false
}

// OncePressed runs fn once the press being handled presses what is under it, for a node that acts on presses others
// take, as an [Overhearer]: at once for a mouse's, and for a finger's as it lifts from a tap, has been held for a long
// press, or drags what it came down on. A finger that goes on to scroll, or whose press is called off, never runs it,
// and neither does a node gone by then.
func (u *UI) OncePressed(fn func(u *UI)) {
	t := u.touch
	if t == nil || t.chosen {
		fn(u)
		return
	}
	s := u.current
	t.proven = append(t.proven, func() {
		if s == nil || u.index[s.node] == s && !s.leaving() {
			u.hear(s, func() { fn(u) })
		}
	})
}

// prove runs what waits for t to press what it came down on.
func (u *UI) prove(t *touchPress) {
	fns := t.proven
	t.proven = nil
	for _, fn := range fns {
		fn()
	}
}

// endTouch forgets the finger pressing, and stops its wait for a long
// press.
func (u *UI) endTouch() {
	if t := u.touch; t != nil {
		t.stopLong()
		u.touch = nil
	}
}

// dragsTouch reports whether the node the press went to drags by touch
// now.
func (u *UI) dragsTouch() bool {
	if c := u.capture; c != nil {
		if d, ok := c.node.(TouchDragger); ok && d.DragsTouch() {
			return true
		}
	}
	return false
}

// scrollsPast reports whether a finger that moved by d past the slop scrolls past the node its press went to, which
// drags by touch: one that drags only sideways, and d goes more up or down than sideways.
func (u *UI) scrollsPast(d geom.Point) bool {
	s, ok := u.capture.node.(SidewaysDragger)
	return ok && s.DragsSideways() && math.Abs(float64(d.Y)) > math.Abs(float64(d.X))
}

// longPresses reports whether the node the press went to, which drags by touch, takes a long press now.
func (u *UI) longPresses() bool {
	l, ok := u.capture.node.(LongPresser)
	return ok && l.LongPresses()
}

// ripen notes that t has lasted as long as a long press. A window with a
// driver that runs on its own waits until the frame that found so has been
// shown, with the ones before it, by when the platform has handed over
// what the finger did up to then, as a browser does only between frames;
// and then until that has been handled. See [Window.waitTouch].
func (u *UI) ripen(t *touchPress) {
	if t.finger != 0 || t.at.IsZero() || u.stepped || u.byFrames || u.onHeld {
		u.longPress(t)
		return
	}
	t.ripe, t.frames = true, u.w.unshown+1
}

// heldUntil turns t into a long press where the finger was still held
// within the slop at now, by the events' times, and that is long enough.
func (u *UI) heldUntil(t *touchPress, now time.Time) {
	if !t.at.IsZero() && now.Sub(t.at) >= longPress {
		u.longPress(t)
	}
}

// longPress turns t into a long press, if the finger still presses
// within the slop and what it pressed is not dragging.
func (u *UI) longPress(t *touchPress) {
	if u.touch != t || t.chosen || u.dragsTouch() && !u.longPresses() {
		return
	}
	t.chosen, t.held = true, true
	u.prove(t)
	now := u.timerClock()
	u.handleRaw(t.root, input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: now})
	u.handleRaw(t.root, input.PointerDown{Pos: t.start, Button: input.ButtonSecondary, Clicks: 1, Touch: true, Time: now})
	if b, ok := u.windowOf(t.root).(driver.Buzzer); ok {
		b.Buzz()
	}
}

// stepFling scrolls a fling on by dt, along its spline, and reports
// whether it coasts on.
func (u *UI) stepFling(dt time.Duration) bool {
	f := u.fling
	if f == nil || dt <= 0 {
		return f != nil
	}
	d, on := f.step(dt)
	d, f.owed = d.Add(f.owed), geom.Point{}
	if d != (geom.Point{}) {
		// The last step goes where the others went, so the fling is
		// let go only after it.
		u.handleRaw(f.root, input.Scroll{Pos: f.at, Delta: d, Touch: true, Fling: true, Time: u.now})
	}
	if !on && f.owed == (geom.Point{}) && u.fling == f {
		u.fling = nil
	}
	return d != (geom.Point{}) || on || f.owed != (geom.Point{})
}

// endScroll hands on the end of t's scroll, at now. off says the finger didn't lift: see [input.ScrollEnd.Off].
func (u *UI) endScroll(t *touchPress, now time.Time, off bool) {
	was := u.ending
	u.ending = t
	defer func() { u.ending = was }()
	u.handleRaw(t.root, input.ScrollEnd{Pos: t.start, Time: now, Off: off})
}

// touchTime returns t, a finger's event's own time, or the clock's time
// for an event with none.
func (u *UI) touchTime(t time.Time) time.Time {
	if t.IsZero() {
		return u.timerClock()
	}
	return t
}
