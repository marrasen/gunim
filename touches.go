package gunim

import (
	"math"
	"slices"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A MultiToucher is a node of many controls drawn as one, such as a
// mixer, that several fingers press at once. While TakesTouches reports
// true, a finger that comes down on it as another holds it presses it as
// well, and the node tells them apart by the Finger of each
// [input.PointerDown], [input.PointerMove] and [input.PointerUp]. A node
// that is none hears one finger at a time: another that comes down on it
// meanwhile does nothing. It matters only in a window that takes touches:
// see [Client.TakeTouches].
type MultiToucher interface {
	Node
	TakesTouches() bool
}

// TakeTouches says whether every finger on a touch screen presses what is
// under it, as the first does, so two sliders move at once, or a button
// is tapped while another finger drags a slider. A node of its own hears
// its finger as a pointer that presses, moves and lifts, and needs do
// nothing for it; one that many fingers press is a [MultiToucher].
//
// Two fingers still pinch: where the first scrolls or pressed nothing, or
// where both come down over one node that zooms, a [PinchZoomer] or a
// [WheelZoomer], before the first drags.
//
// It turns [Client.TakeFingers] on and off with it, and returns its
// error, but nodes hear pointers, not [input.Finger]. On Windows it also
// makes the first finger a finger rather than the mouse: it scrolls what
// it doesn't drag, and held still it is a right click. It is safe from
// any goroutine.
func (c Client) TakeTouches(on bool) error {
	f, ok := c.w.dw.(driver.FingerTaker)
	if !ok {
		return driver.ErrNoFingers
	}
	was := c.w.ui.takesTouches.Swap(on)
	if err := f.TakeFingers(on); err != nil {
		c.w.ui.takesTouches.Store(was)
		return err
	}
	return nil
}

// touches are the fingers on a touch screen, in a window that takes
// touches. The first finger is the pointer, which the driver sends as
// one, and keeps its press where a mouse's is.
type touches struct {
	// down is every finger down, by the driver's id, the first as well.
	down map[int]*fingerPress
	// pinch is the two fingers pinching, or nil.
	pinch *touchPinch
	// spent says the first finger's press is over though it is still
	// down, as after a pinch.
	spent bool
}

// fingerPress is a finger down, and its press. The first finger's is
// empty: its press is the UI's own.
type fingerPress struct {
	root *state
	// finger is what nodes know it by: 0 for the first.
	finger int
	at     geom.Point
	// spent says it presses nothing more until it lifts.
	spent bool

	capture, fingerOn *state
	// taken is the button the finger presses capture with, and over says that press is over though the finger is down.
	taken buttons
	over  bool
	touch *touchPress
}

// heldAside is what a finger holds while another's press is handled in its place.
type heldAside struct {
	finger  int
	capture *state
	taken   buttons
	touch   bool
	// over says its press ended meanwhile.
	over bool
}

// touchPinch is the first finger and another pinching.
type touchPinch struct {
	root   *state
	other  *fingerPress
	first  geom.Point
	mid    geom.Point
	spread float32
}

// first returns the first finger, or nil once it has lifted.
func (t *touches) first() *fingerPress {
	for _, p := range t.down {
		if p.finger == 0 {
			return p
		}
	}
	return nil
}

// free returns the lowest number no finger down has, from 1.
func (t *touches) free() int {
	for n := 1; ; n++ {
		used := false
		for _, p := range t.down {
			used = used || p.finger == n
		}
		if !used {
			return n
		}
	}
}

// as runs fn with p's press in place of the first finger's, so what
// handles a press handles p's.
func (u *UI) as(p *fingerPress, fn func()) {
	if p.finger == u.finger {
		fn()
		return
	}
	finger, capture, on, touch, pointer, in := u.finger, u.capture, u.fingerOn, u.touch, u.pointer, u.pointerIn
	taken, byTouch, over := u.captureButtons, u.captureTouch, u.fingerSpent
	u.aside = append(u.aside, heldAside{finger: finger, capture: capture, taken: taken, touch: byTouch})
	u.finger, u.capture, u.fingerOn, u.touch, u.pointer = p.finger, p.capture, p.fingerOn, p.touch, p.at
	u.captureButtons, u.captureTouch, u.fingerSpent = p.taken, true, p.over
	fn()
	p.capture, p.fingerOn, p.touch = u.capture, u.fingerOn, u.touch
	p.taken, p.over = u.captureButtons, u.fingerSpent
	// What fn did may have taken the first finger's node out of the tree.
	last := u.aside[len(u.aside)-1]
	capture, over = last.capture, over || last.over
	u.aside = u.aside[:len(u.aside)-1]
	if on != nil && u.index[on.node] != on {
		on = nil
	}
	u.finger, u.capture, u.fingerOn, u.touch, u.pointer, u.pointerIn = finger, capture, on, touch, pointer, in
	u.captureButtons, u.captureTouch, u.fingerSpent = taken, byTouch, over
}

// asFinger is as for the finger nodes know as n, if it is still down.
func (u *UI) asFinger(n int, fn func()) {
	if n == u.finger {
		fn()
		return
	}
	for _, p := range u.hand.down {
		if p.finger == n {
			u.as(p, fn)
			return
		}
	}
}

// touchFinger takes a finger from the driver, in a window that takes
// touches. The first finger's own events only say that it is down: the
// driver sends it as the pointer too.
func (u *UI) touchFinger(root *state, e input.Finger) {
	ts := &u.hand
	p := ts.down[e.ID]
	switch e.Phase {
	case input.FingerDown:
		if p != nil {
			// Its lift was lost.
			u.liftFinger(e.ID, p, input.Away, e)
		}
		if ts.down == nil {
			ts.down = map[int]*fingerPress{}
		}
		if len(ts.down) == 0 {
			ts.down[e.ID] = &fingerPress{root: root, at: e.Pos}
			ts.spent = false
			return
		}
		p = &fingerPress{root: root, finger: ts.free(), at: e.Pos}
		ts.down[e.ID] = p
		switch {
		case ts.pinch != nil || u.pinch != nil:
			p.spent = true
		case u.pinchesWith(p):
			u.startTouchPinch(p, e)
		case u.drag != nil:
			// What is dragged may be let go anywhere, and nothing moves meanwhile.
			p.spent = true
		default:
			u.pressStopped = false
			u.as(p, func() {
				u.handleOn(root, input.PointerDown{Pos: e.Pos, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: e.Time})
				if u.pressStopped {
					// Another finger holds what it came down on.
					u.endTouch()
					p.spent = true
				}
			})
		}
	case input.FingerMove:
		if p == nil {
			return
		}
		p.at = e.Pos
		switch {
		case p.finger == 0:
		case ts.pinch != nil && ts.pinch.other == p:
			u.moveTouchPinch(e)
		case !p.spent:
			u.as(p, func() {
				u.handleOn(p.root, input.PointerMove{Pos: e.Pos, Touch: true, Time: e.Time, Earlier: e.Earlier})
			})
		}
	case input.FingerUp:
		if p != nil {
			u.liftFinger(e.ID, p, e.Pos, e)
		}
	}
}

// liftFinger lifts finger p, the driver's id, at pos.
func (u *UI) liftFinger(id int, p *fingerPress, pos geom.Point, e input.Finger) {
	ts := &u.hand
	switch {
	case p.finger == 0:
	case ts.pinch != nil && ts.pinch.other == p:
		u.endTouchPinch(e)
	case !p.spent:
		u.as(p, func() {
			u.handleOn(p.root, input.PointerUp{Pos: pos, Button: input.ButtonPrimary, Touch: true, Time: e.Time})
			u.fingerGone(e.Time)
		})
	}
	delete(ts.down, id)
}

// pinchesWith reports whether p, coming down, pinches with the first
// finger rather than presses.
func (u *UI) pinchesWith(p *fingerPress) bool {
	first := u.hand.first()
	if first == nil || first.root != p.root || u.hand.spent || u.drag != nil || len(u.hand.down) != 2 {
		return false
	}
	t := u.touch
	switch {
	case t == nil:
		return false
	case t.scrolling || u.capture == nil:
		return true
	case t.chosen:
		return false
	}
	z := u.zoomerAt(p.root, p.at)
	return z != nil && z == u.zoomerAt(p.root, t.start)
}

// zoomerAt returns the node at at, or the nearest around it, that zooms
// something of its own, or nil.
func (u *UI) zoomerAt(root *state, at geom.Point) *state {
	for s := u.hit(root, at); s != nil; s = s.parent {
		if z, ok := s.node.(PinchZoomer); ok && z.ZoomsWithPinch() {
			return s
		}
		if z, ok := s.node.(WheelZoomer); ok && z.ZoomsWithWheel() {
			return s
		}
	}
	return nil
}

// startTouchPinch calls the first finger's press off and pinches with p.
func (u *UI) startTouchPinch(p *fingerPress, e input.Finger) {
	first := u.hand.first()
	u.handleOn(p.root, input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: e.Time})
	u.fingerGone(e.Time)
	u.hand.spent, p.spent = true, true
	g := &touchPinch{root: p.root, other: p, first: first.at}
	g.mid, g.spread = between(g.first, p.at)
	u.hand.pinch = g
	u.handleRaw(p.root, input.Pinch{Pos: g.mid, Scale: 1, Phase: input.PinchStart, Time: e.Time})
}

// moveTouchPinch goes on with the pinch from where its fingers are.
func (u *UI) moveTouchPinch(e input.Finger) {
	g := u.hand.pinch
	mid, spread := between(g.first, g.other.at)
	scale := float32(1)
	if g.spread > 0 && spread > 0 {
		scale = spread / g.spread
	}
	delta := mid.Sub(g.mid)
	g.mid, g.spread = mid, spread
	u.handleRaw(g.root, input.Pinch{Pos: mid, Delta: delta, Scale: scale, Phase: input.PinchMove, Time: e.Time})
}

func (u *UI) endTouchPinch(e input.Finger) {
	g := u.hand.pinch
	u.hand.pinch = nil
	u.handleRaw(g.root, input.Pinch{Pos: g.mid, Scale: 1, Phase: input.PinchEnd, Time: e.Time})
}

// between returns the point midway between a and b, and how far apart
// they are.
func between(a, b geom.Point) (mid geom.Point, apart float32) {
	return a.Add(b).Mul(0.5), float32(math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y)))
}

// spentTouch takes the first finger's pointer while its press is over:
// it moves a pinch, or does nothing until it lifts.
func (u *UI) spentTouch(ev any) bool {
	ts := &u.hand
	if u.finger != 0 || !ts.spent {
		return false
	}
	switch e := ev.(type) {
	case input.PointerMove:
		if !e.Touch {
			return false
		}
		if first := ts.first(); first != nil {
			first.at = e.Pos
		}
		if ts.pinch != nil {
			ts.pinch.first = e.Pos
			u.moveTouchPinch(input.Finger{Time: e.Time})
		}
		return true
	case input.PointerUp:
		if !e.Touch {
			return false
		}
		if ts.pinch != nil {
			u.endTouchPinch(input.Finger{Time: e.Time})
		}
		ts.spent = false
		return true
	case input.PointerDown:
		ts.spent = false
	}
	return false
}

// heldByOther reports whether another finger than the one pressing now
// holds s, and s takes no more than one.
func (u *UI) heldByOther(s *state) bool {
	if m, ok := s.node.(MultiToucher); ok && m.TakesTouches() {
		return false
	}
	for _, c := range u.aside {
		if c.capture == s {
			return true
		}
	}
	for _, p := range u.hand.down {
		if p.finger != u.finger && p.capture == s {
			return true
		}
	}
	return false
}

// loseTouches ends the presses of the other fingers that hold s, or a
// node inside it, which is leaving the tree. The nodes held hear them
// let go at [input.Away].
func (u *UI) loseTouches(s *state) {
	var lost []heldAside
	for i := range u.aside {
		h := &u.aside[i]
		if h.capture == nil || !h.capture.within(s) {
			continue
		}
		lost = append(lost, *h)
		h.capture = nil
		if h.touch {
			h.over = true
		} else {
			u.spent |= h.taken
		}
	}
	for _, p := range u.hand.down {
		if p.capture != nil && p.capture.within(s) {
			if p.finger != u.finger && !slices.ContainsFunc(u.aside, func(h heldAside) bool { return h.finger == p.finger }) {
				lost = append(lost, heldAside{finger: p.finger, capture: p.capture, taken: p.taken, touch: true})
				p.over = true
			}
			p.capture = nil
		}
		if p.fingerOn != nil && p.fingerOn.within(s) {
			p.fingerOn = nil
		}
	}
	for _, h := range lost {
		if u.drag == nil || u.drag.source != h.capture {
			u.callOff(h.capture, h.taken, h.touch, h.finger)
		}
	}
}

// touchHolds reports whether a finger beyond the first holds a node.
func (u *UI) touchHolds() bool {
	for _, p := range u.hand.down {
		if p.capture != nil {
			return true
		}
	}
	return false
}
