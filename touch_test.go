package gunim

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// dragsTouch is a recorder a finger drags.
type dragsTouch struct{ recorder }

func (*dragsTouch) DragsTouch() bool { return true }

// touchStage opens a window holding n, and returns a finger on it.
func touchStage(t *testing.T, n Node) (w *Window, finger func(ev any)) {
	t.Helper()
	w = newWindow(driver.Offscreen(geom.Sz(400, 400)), nil)
	w.ui.Insert(w.ui.Root(), n)
	w.Frame(time.Second / 60)
	return w, func(ev any) { w.Input(ev) }
}

// swipe presses a finger at from, moves it in steps every 16 ms to to,
// starting at at, and lifts it, the last move held still for rest.
func swipe(finger func(any), from, to geom.Point, steps int, at time.Time, rest time.Duration) {
	finger(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	for i := 1; i <= steps; i++ {
		at = at.Add(16 * time.Millisecond)
		p := from.Add(to.Sub(from).Mul(float32(i) / float32(steps)))
		finger(input.PointerMove{Pos: p, Touch: true, Time: at})
	}
	at = at.Add(rest)
	finger(input.PointerUp{Pos: to, Button: input.ButtonPrimary, Touch: true, Time: at})
}

// scrolled sums the scroll events r heard, and counts them.
func scrolled(r *recorder) (sum geom.Point, n int) {
	for _, e := range r.events {
		if s, ok := e.(input.Scroll); ok {
			sum, n = sum.Add(s.Delta), n+1
		}
	}
	return sum, n
}

func TestATapStaysAClick(t *testing.T) {
	r := &recorder{}
	_, finger := touchStage(t, r)
	swipe(finger, geom.Pt(100, 100), geom.Pt(104, 103), 2, time.Now(), 0)
	var up *input.PointerUp
	for _, e := range r.events {
		switch e := e.(type) {
		case input.PointerUp:
			up = &e
		case input.Scroll:
			t.Fatal("a finger that stayed within the slop scrolled")
		}
	}
	if up == nil || up.Pos.X < 0 {
		t.Fatalf("the press was let go at %v, want where the finger lifted", up)
	}
}

// A finger has no hover: a node that takes a finger's press hears no enter as the finger lifts, so nothing stays
// lit under a finger that has gone.
func TestALiftedFingerEntersNothing(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	swipe(finger, geom.Pt(100, 100), geom.Pt(101, 100), 1, time.Now(), 0)
	w.Frame(time.Second / 60)
	for _, e := range r.events {
		if _, ok := e.(input.PointerEnter); ok {
			t.Fatalf("a tap sent the node it pressed %T, in %v", e, r.events)
		}
	}
}

func TestAFingerMovedScrollsWhatItCameDownOn(t *testing.T) {
	r := &recorder{}
	_, finger := touchStage(t, r)
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 100), 10, time.Now(), 200*time.Millisecond)
	moves, ups := 0, 0
	for _, e := range r.events {
		switch e := e.(type) {
		case input.PointerMove:
			moves++
		case input.PointerUp:
			ups++
			if e.Pos != input.Away {
				t.Fatalf("the press was let go at %v, want far away, so nothing under it acts", e.Pos)
			}
		case input.Scroll:
			if e.Pos != geom.Pt(100, 300) {
				t.Fatalf("a scroll went to %v, want where the finger came down", e.Pos)
			}
		}
	}
	sum, n := scrolled(r)
	if n == 0 || sum.Y > -150 || sum.Y < -200 {
		t.Fatalf("the finger scrolled %v in %d steps, want up by the 200 it moved less the slop", sum, n)
	}
	if ups != 1 || moves > 1 {
		t.Fatalf("the node heard %d moves and %d releases, want the press let go once and no drag", moves, ups)
	}
}

func TestAFingersReleaseSaysAFingerLifted(t *testing.T) {
	for _, to := range []geom.Point{geom.Pt(102, 300), geom.Pt(100, 100)} {
		r := &recorder{}
		_, finger := touchStage(t, r)
		swipe(finger, geom.Pt(100, 300), to, 10, time.Now(), 0)
		ups := 0
		for _, e := range r.events {
			if e, ok := e.(input.PointerUp); ok {
				ups++
				if !e.Touch {
					t.Fatalf("a finger moved to %v let go at %v with Touch false", to, e.Pos)
				}
			}
		}
		if ups != 1 {
			t.Fatalf("a finger moved to %v let go %d times", to, ups)
		}
	}
}

func TestAFingerDragsWhatDragsByTouch(t *testing.T) {
	d := &dragsTouch{}
	_, finger := touchStage(t, d)
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 100), 10, time.Now(), 0)
	moves := 0
	for _, e := range d.events {
		switch e := e.(type) {
		case input.PointerMove:
			moves++
		case input.Scroll:
			t.Fatal("a finger on a touch dragger scrolled")
		case input.PointerUp:
			if e.Pos != geom.Pt(100, 100) {
				t.Fatalf("the drag ended at %v, want where the finger lifted", e.Pos)
			}
		}
	}
	if moves < 5 {
		t.Fatalf("the dragger heard %d moves, want the finger's moves past the slop", moves)
	}
}

// dragsSideways is a recorder a finger drags only sideways.
type dragsSideways struct{ dragsTouch }

func (*dragsSideways) DragsSideways() bool { return true }

// A finger on a node that drags only sideways drags it sideways, and scrolls what it came down on up and down, as a
// song's seek bar on a page that scrolls.
func TestASidewaysDraggerLetsAFingerScrollUpAndDown(t *testing.T) {
	d := &dragsSideways{}
	_, finger := touchStage(t, d)
	swipe(finger, geom.Pt(100, 300), geom.Pt(110, 100), 10, time.Now(), 0)
	if sum, n := scrolled(&d.recorder); n == 0 || sum.Y > -150 {
		t.Fatalf("a finger moved up on a sideways dragger scrolled %v in %d steps, want up by what it moved", sum, n)
	}
	d.events = nil
	swipe(finger, geom.Pt(100, 300), geom.Pt(300, 290), 10, time.Now(), 0)
	moves := 0
	for _, e := range d.events {
		switch e.(type) {
		case input.PointerMove:
			moves++
		case input.Scroll:
			t.Fatal("a finger moved sideways on a sideways dragger scrolled")
		}
	}
	if moves < 5 {
		t.Fatalf("the sideways dragger heard %d moves, want the finger's moves past the slop", moves)
	}
}

func TestAFlickCoastsAndStops(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 200), 5, time.Now(), 0)
	_, during := scrolled(r)
	for range 10 {
		w.Frame(time.Second / 60)
	}
	_, after := scrolled(r)
	if after <= during {
		t.Fatal("the scroll stopped as the finger lifted, want it to coast on")
	}
	for range 300 {
		w.Frame(time.Second / 60)
	}
	_, settled := scrolled(r)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	if _, later := scrolled(r); later != settled {
		t.Fatal("the fling never stopped")
	}
	// A finger pressing again stops a fling at once.
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 200), 5, time.Now(), 0)
	finger(input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	_, pressed := scrolled(r)
	w.Frame(time.Second / 60)
	if _, next := scrolled(r); next != pressed {
		t.Fatal("the fling went on under a finger pressing again")
	}
}

func TestAFingerHeldStillIsALongPress(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	at := time.Now()
	finger(input.PointerDown{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	finger(input.PointerMove{Pos: geom.Pt(103, 102), Touch: true, Time: at.Add(100 * time.Millisecond)})
	for range 40 {
		w.Frame(time.Second / 60)
	}
	var downs []input.PointerDown
	for _, e := range r.events {
		if d, ok := e.(input.PointerDown); ok {
			downs = append(downs, d)
		}
	}
	if len(downs) != 2 || downs[1].Button != input.ButtonSecondary || downs[1].Pos != geom.Pt(100, 100) {
		t.Fatalf("a finger held still pressed %+v, want the secondary button after the primary", downs)
	}
	// Moves go on with the button held, and the lift lets it go.
	finger(input.PointerMove{Pos: geom.Pt(160, 100), Touch: true, Time: time.Now()})
	finger(input.PointerUp{Pos: geom.Pt(160, 100), Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	var moved, up bool
	for _, e := range r.events {
		switch e := e.(type) {
		case input.PointerMove:
			moved = moved || e.Pos == geom.Pt(160, 100)
		case input.PointerUp:
			up = up || e.Button == input.ButtonSecondary && e.Pos == geom.Pt(160, 100)
		case input.Scroll:
			t.Fatal("a long press scrolled")
		}
	}
	if !moved || !up {
		t.Fatalf("after the long press the node heard the move %v and the release %v, want both", moved, up)
	}
}

func TestAFingerHoldingADragStillStaysADrag(t *testing.T) {
	// A handle or a thumb held still is a drag paused, and stays one.
	d := &dragsTouch{}
	w, finger := touchStage(t, d)
	finger(input.PointerDown{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	for range 40 {
		w.Frame(time.Second / 60)
	}
	for _, e := range d.events {
		if p, ok := e.(input.PointerDown); ok && p.Button == input.ButtonSecondary {
			t.Fatal("a finger holding a drag still became a long press")
		}
	}
}

// button is a focusable node that takes no text, as a button is.
type button struct {
	recorder
	size geom.Size
}

func (b *button) Layout(Constraints, Frame, Children) geom.Size { return b.size }
func (*button) Focusable() bool                                 { return true }

// stack lays its children out top to bottom.
type stack struct{ kids []Node }

func (s *stack) Children() []Node { return s.kids }
func (s *stack) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	var y float32
	for k := range kids.All {
		sz := k.Layout(Loose(c.Max))
		k.Place(geom.Pt(0, y))
		y += sz.H
	}
	return c.Max
}
func (s *stack) Paint(p *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

func TestAFingerMovesFocusOnlyToTextItTaps(t *testing.T) {
	// field at the top, a button under it, and another field under that.
	field := &box{size: geom.Sz(400, 100)}
	btn := &button{size: geom.Sz(400, 100)}
	other := &box{size: geom.Sz(400, 100)}
	w, finger := touchStage(t, &stack{kids: []Node{field, btn, other}})
	w.ui.Focus(field)
	tap := func(p geom.Point) {
		finger(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
		finger(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	}
	tap(geom.Pt(50, 150))
	if w.ui.Focused() != field {
		t.Fatalf("a tap on a button took the focus to %v, want it left in the field", w.ui.Focused())
	}
	swipe(finger, geom.Pt(50, 250), geom.Pt(50, 120), 5, time.Now(), 0)
	if w.ui.Focused() != field {
		t.Fatal("a finger scrolling moved the focus")
	}
	finger(input.PointerDown{Pos: geom.Pt(50, 250), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	if w.ui.Focused() != field {
		t.Fatal("the focus moved as the finger came down, before it showed a tap")
	}
	finger(input.PointerUp{Pos: geom.Pt(50, 250), Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	if w.ui.Focused() != other {
		t.Fatalf("a tap on the other field left the focus at %v, want the other field", w.ui.Focused())
	}
	// A mouse moves focus as ever.
	finger(input.PointerDown{Pos: geom.Pt(50, 150), Button: input.ButtonPrimary, Clicks: 1})
	if w.ui.Focused() != btn {
		t.Fatalf("a click on the button left the focus at %v, want the button", w.ui.Focused())
	}
}

func TestAFingerLightsNothingAsItPasses(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	finger(input.PointerMove{Pos: geom.Pt(100, 100), Touch: true, Time: time.Now()})
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 100), 5, time.Now(), 0)
	for range 5 {
		w.Frame(time.Second / 60)
	}
	for _, e := range r.events {
		if _, ok := e.(input.PointerEnter); ok {
			t.Fatal("a finger lit the node it passed over, as a mouse's hover does")
		}
	}
	// A mouse lights it as ever.
	finger(input.PointerMove{Pos: geom.Pt(100, 100), Time: time.Now()})
	if !r.got(input.PointerEnter{}) {
		t.Fatal("the mouse moving over the node did not light it")
	}
}

func TestAFingersScrollSaysAFingerScrolled(t *testing.T) {
	// A slow drag, and a quick one that flings on after the finger lifts.
	for _, rest := range []time.Duration{200 * time.Millisecond, 0} {
		r := &recorder{}
		ui, finger := touchStage(t, r)
		swipe(finger, geom.Pt(100, 300), geom.Pt(100, 100), 10, time.Now(), rest)
		for range 30 {
			ui.Frame(16 * time.Millisecond)
		}
		_, n := scrolled(r)
		if n == 0 {
			t.Fatal("the finger scrolled nothing")
		}
		for _, e := range r.events {
			if s, ok := e.(input.Scroll); ok && !s.Touch {
				t.Fatalf("a finger's scroll (rest %v) came with Touch false: %+v", rest, s)
			}
		}
	}
}

// A node that follows moves, to light what is under the pointer, hears when a finger
// has gone, or it would stay lit.
func TestANodeAFingerMovedOverHearsItGo(t *testing.T) {
	left := func(r *recorder) (n int) {
		for _, e := range r.events {
			if _, ok := e.(input.PointerLeave); ok {
				n++
			}
		}
		return n
	}
	r := &recorder{}
	_, finger := touchStage(t, r)
	// A tap: the driver moves, presses, lets go and leaves.
	at := time.Now()
	finger(input.PointerMove{Pos: geom.Pt(100, 100), Touch: true, Time: at})
	if left(r) != 0 {
		t.Fatal("it heard the finger go before it had")
	}
	finger(input.PointerDown{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	finger(input.PointerUp{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary, Touch: true, Time: at})
	finger(input.PointerLeave{Time: at})
	if left(r) != 1 {
		t.Fatalf("after a tap it heard the finger go %d times", left(r))
	}
	// A scroll: it hears as the scroll starts, once.
	finger(input.PointerMove{Pos: geom.Pt(100, 300), Touch: true, Time: at})
	swipe(finger, geom.Pt(100, 300), geom.Pt(100, 100), 5, at, 0)
	finger(input.PointerLeave{Time: at})
	if left(r) != 2 {
		t.Fatalf("after a scroll it heard the finger go %d times in all", left(r))
	}
	// A mouse resting on it keeps it lit.
	finger(input.PointerMove{Pos: geom.Pt(100, 100), Time: at})
	r.events = nil
	finger(input.PointerMove{Pos: geom.Pt(100, 100), Touch: true, Time: at})
	if left(r) != 0 {
		t.Fatal("a finger's move told it the mouse had gone")
	}
}

// As a finger lifts, a busy browser hands over its last moves together, the last a
// pixel or two back the way it came. That is wobble, and the fling goes on the way
// the finger went.
func TestAWobbleAsAFingerLiftsTurnsNoFlingBack(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	at := time.Now()
	finger(input.PointerDown{Pos: geom.Pt(100, 300), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	y := float32(300)
	for range 10 {
		at = at.Add(16 * time.Millisecond)
		y -= 20
		finger(input.PointerMove{Pos: geom.Pt(100, y), Touch: true, Time: at})
	}
	for _, step := range []struct {
		back float32
		gap  time.Duration
	}{{3, 100 * time.Microsecond}, {2, 100 * time.Microsecond}} {
		at = at.Add(step.gap)
		y += step.back
		finger(input.PointerMove{Pos: geom.Pt(100, y), Touch: true, Time: at})
	}
	finger(input.PointerUp{Pos: geom.Pt(100, y), Button: input.ButtonPrimary, Touch: true, Time: at})
	r.events = nil
	for f := range 30 {
		w.Frame(time.Second / 60)
		for _, e := range r.events {
			if s, ok := e.(input.Scroll); ok && s.Delta.Y > 0 {
				t.Fatalf("frame %d: a fling up went back down by %v", f, s.Delta.Y)
			}
		}
		r.events = nil
	}
}

// tapped is a node that says on a channel what a finger does to it, and whose layout waits
// on hold, while that is set, to stand for a frame that takes long.
type tapped struct {
	recorder
	events chan input.Event
	hold   atomic.Pointer[chan struct{}]
	laying chan struct{}
}

func (h *tapped) Handle(e input.Event, _ *UI) bool {
	switch e.(type) {
	case input.PointerDown, input.PointerUp, input.Scroll:
		h.events <- e
	}
	return true
}

func (h *tapped) Layout(c Constraints, _ Frame, _ Children) geom.Size {
	if hold := h.hold.Swap(nil); hold != nil {
		h.laying <- struct{}{}
		<-*hold
	}
	return c.Max
}

// queueWindow is an offscreen window that queues its input, as a platform's does, and shows each frame a millisecond
// after it is drawn.
type queueWindow struct {
	*driver.OffscreenWindow
	in    chan any
	shown chan driver.Frame
	// turn runs as the system has a turn, just before a frame is shown.
	turn atomic.Pointer[func()]
}

func (w *queueWindow) Input() <-chan any              { return w.in }
func (w *queueWindow) Presented() <-chan driver.Frame { return w.shown }
func (w *queueWindow) Post(ev any)                    { w.in <- ev }

func (w *queueWindow) Present(ops []paint.Op, damage []geom.Rect) error {
	time.AfterFunc(time.Millisecond, func() {
		if turn := w.turn.Load(); turn != nil {
			(*turn)()
		}
		w.shown <- driver.Frame{Shown: time.Now()}
	})
	return w.OffscreenWindow.Present(ops, damage)
}

// touchLoop runs a window's own loop.
func touchLoop(t *testing.T) (h *tapped, d *queueWindow) {
	t.Helper()
	h = &tapped{events: make(chan input.Event, 100), laying: make(chan struct{})}
	d = &queueWindow{OffscreenWindow: driver.Offscreen(geom.Sz(400, 400)), in: make(chan any, 100), shown: make(chan driver.Frame, 100)}
	w := newWindow(d, nil)
	w.ui.Insert(w.ui.Root(), h)
	go w.loop()
	waitFor(t, func() bool { return w.Stats().Frames > 0 }, "the first frame")
	t.Cleanup(w.Close)
	return h, d
}

// next is the next thing a finger did to h, and nil after a while with nothing.
func (h *tapped) next(t *testing.T) input.Event {
	t.Helper()
	select {
	case e := <-h.events:
		return e
	case <-time.After(5 * time.Second):
		t.Fatal("the node heard nothing more")
		return nil
	}
}

// TestATapBehindASlowFrameStaysATap: a finger lifts 80 ms after it came down, and the window hears of it only once
// a frame of more than a long press is drawn, and the next one too, as a browser may hand it over.
func TestATapBehindASlowFrameStaysATap(t *testing.T) {
	for _, turns := range []int32{1, 2} {
		h, d := touchLoop(t)
		hold := make(chan struct{})
		h.hold.Store(&hold)
		at := time.Now()
		d.Post(input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
		<-h.laying
		time.Sleep(longPress + 50*time.Millisecond)
		var turn atomic.Int32
		lift := func() {
			if turn.Add(1) == turns {
				d.Post(input.PointerUp{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Touch: true, Time: at.Add(80 * time.Millisecond)})
			}
		}
		d.turn.Store(&lift)
		close(hold)
		if e, ok := h.next(t).(input.PointerDown); !ok || e.Button != input.ButtonPrimary {
			t.Fatalf("the node heard %#v first, want the press", e)
		}
		if e, ok := h.next(t).(input.PointerUp); !ok || e.Button != input.ButtonPrimary || e.Pos == input.Away {
			t.Fatalf("lifted as the frame %d after was shown, the node heard %#v next, want the press let go where it was", turns, e)
		}
	}
}

// TestATapHeardLateWhoseLiftComesAfterIsATap: a press heard long after the finger came down, as behind a page busy
// for longer than a long press, with its lift a little after it, as a browser hands over a lift only once the page has
// taken the touch, is a tap: the lift's own time says the finger came up at once.
func TestATapHeardLateWhoseLiftComesAfterIsATap(t *testing.T) {
	for _, after := range []time.Duration{0, 5 * time.Millisecond, 20 * time.Millisecond, 60 * time.Millisecond} {
		h, d := touchLoop(t)
		at := time.Now().Add(-time.Second)
		d.Post(input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
		if e, ok := h.next(t).(input.PointerDown); !ok || e.Button != input.ButtonPrimary {
			t.Fatalf("the node heard %#v first, want the press", e)
		}
		time.Sleep(after)
		d.Post(input.PointerUp{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Touch: true, Time: at.Add(80 * time.Millisecond)})
		if e, ok := h.next(t).(input.PointerUp); !ok || e.Button != input.ButtonPrimary || e.Pos == input.Away {
			t.Errorf("with the lift %v after the press was heard, the node heard %#v next, want the press let go where it was", after, e)
		}
	}
}

// TestAFingerHeldHeardLateIsALongPress: with nothing more heard of it, it is a long press once heardLate is over.
func TestAFingerHeldHeardLateIsALongPress(t *testing.T) {
	h, d := touchLoop(t)
	d.Post(input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now().Add(-time.Second)})
	h.next(t)
	heard := time.Now()
	if e, ok := h.next(t).(input.PointerUp); !ok || e.Pos != input.Away {
		t.Fatalf("the node heard %#v, want the press let go away from it", e)
	}
	if e, ok := h.next(t).(input.PointerDown); !ok || e.Button != input.ButtonSecondary {
		t.Fatalf("the node heard %#v, want the secondary button", e)
	}
	if took := time.Since(heard); took < heardLate-20*time.Millisecond || took > longPress {
		t.Errorf("it came %v after the press was heard, want about %v", took, heardLate)
	}
}

// TestAPressGoesByTheEventsTimes: whatever the window hears late, it was what the finger did.
func TestAPressGoesByTheEventsTimes(t *testing.T) {
	at := time.Now().Add(-2 * time.Second)
	down := input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at}
	up := func(d time.Duration) any {
		return input.PointerUp{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Touch: true, Time: at.Add(d)}
	}
	move := func(x float32, d time.Duration) any {
		return input.PointerMove{Pos: geom.Pt(x, 50), Touch: true, Time: at.Add(d)}
	}
	for _, c := range []struct {
		name string
		then []any
		long bool
	}{
		{"a tap", []any{up(100 * time.Millisecond)}, false},
		{"a tap as long as can be", []any{up(longPress - time.Millisecond)}, false},
		{"a long press", []any{up(longPress)}, true},
		{"a scroll", []any{move(90, 100*time.Millisecond), move(120, 600*time.Millisecond), up(700 * time.Millisecond)}, false},
		{"a long press that then moves", []any{move(90, 600*time.Millisecond), up(700 * time.Millisecond)}, true},
		{"a long press that trembles", []any{move(52, 100*time.Millisecond), move(51, 500*time.Millisecond), up(700 * time.Millisecond)}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			h, d := touchLoop(t)
			hold := make(chan struct{})
			h.hold.Store(&hold)
			d.Post(down)
			<-h.laying
			for _, ev := range c.then {
				d.Post(ev)
			}
			close(hold)
			h.next(t)
			long := false
			for {
				switch e := h.next(t).(type) {
				case input.PointerDown:
					long = long || e.Button == input.ButtonSecondary
					continue
				case input.PointerUp:
					if e.Pos == input.Away {
						continue
					}
				case input.Scroll:
				}
				break
			}
			if long != c.long {
				t.Errorf("a long press: %v, want %v", long, c.long)
			}
		})
	}
}

// TestAFingerHeldInAWindowsOwnLoopIsALongPress: with nothing more heard of it.
func TestAFingerHeldInAWindowsOwnLoopIsALongPress(t *testing.T) {
	h, d := touchLoop(t)
	at := time.Now()
	d.Post(input.PointerDown{Pos: geom.Pt(50, 50), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	h.next(t)
	if e, ok := h.next(t).(input.PointerUp); !ok || e.Pos != input.Away {
		t.Fatalf("the node heard %#v, want the press let go away from it", e)
	}
	if e, ok := h.next(t).(input.PointerDown); !ok || e.Button != input.ButtonSecondary {
		t.Fatalf("the node heard %#v, want the secondary button", e)
	}
	if took := time.Since(at); took < longPress-20*time.Millisecond {
		t.Errorf("it came %v after the press, want %v", took, longPress)
	}
}
