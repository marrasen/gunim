package gunim

import (
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// fingerEvent takes a finger from the driver, in a window that takes
// them: its FingerDown goes to the node under it, or
// the nearest around it that takes it, and the rest of that finger to
// the same node, wherever it goes meanwhile, as a pointer's press does.
func (u *UI) fingerEvent(root *state, e input.Finger) {
	if e.Phase == input.FingerDown {
		// A driver gives an id out again once its finger lifts, so a
		// finger still held under it had its lift lost: it lifts first.
		if old := u.fingers[e.ID]; old != nil {
			delete(u.fingers, e.ID)
			u.deliver(old, input.Finger{ID: e.ID, Pos: input.Away, Phase: input.FingerUp, Time: e.Time})
		}
		took := u.dispatchAt(root, e.Pos, func(local geom.Point) input.Event {
			return input.Finger{ID: e.ID, Pos: local, Phase: e.Phase, Time: e.Time}
		})
		if took != nil {
			if u.fingers == nil {
				u.fingers = map[int]*state{}
			}
			u.fingers[e.ID] = took
		}
		return
	}
	s := u.fingers[e.ID]
	if e.Phase == input.FingerUp {
		delete(u.fingers, e.ID)
	}
	if s == nil {
		return
	}
	pos := e.Pos
	if pos != input.Away {
		pos = u.localHeld(s, pos)
	}
	u.deliver(s, input.Finger{ID: e.ID, Pos: pos, Phase: e.Phase, Time: e.Time})
}

// padFingerEvent takes a touchpad's finger from the driver, in a window
// that takes them: its FingerDown goes to the node under the pointer, or
// the nearest around it that takes it, and failing those, as with the
// pointer away, to the focused node or the nearest around it that takes
// it, and failing those to where the pointer was last, or the root; the
// rest of that finger goes to the same node. A finger has no
// place in the window, so the event goes as it came.
func (u *UI) padFingerEvent(root *state, e input.PadFinger) {
	if e.Phase == input.FingerDown {
		if old := u.padFingers[e.ID]; old != nil {
			delete(u.padFingers, e.ID)
			u.deliver(old, input.PadFinger{ID: e.ID, Pos: e.Pos, Pad: e.Pad, Phase: input.FingerUp, Time: e.Time})
		}
		var took *state
		under := func() *state { return u.dispatchAt(root, u.pointer, func(geom.Point) input.Event { return e }) }
		if u.pointerIn {
			took = under()
		}
		if took == nil && u.focus != nil && u.focus.within(root) {
			took = u.takerFrom(u.focus, e)
		}
		if took == nil && !u.pointerIn {
			// Nothing focused takes it: where the pointer was last does,
			// or the window's root.
			if took = under(); took == nil {
				took = u.takerFrom(root, e)
			}
		}
		if took != nil {
			if u.padFingers == nil {
				u.padFingers = map[int]*state{}
			}
			u.padFingers[e.ID] = took
		}
		return
	}
	s := u.padFingers[e.ID]
	if e.Phase == input.FingerUp {
		delete(u.padFingers, e.ID)
	}
	if s != nil {
		u.deliver(s, e)
	}
}

// takerFrom offers e to s and then to each of its ancestors, and
// returns the one that took it, or nil.
func (u *UI) takerFrom(s *state, e input.Event) *state {
	for ; s != nil; s = s.parent {
		if h, ok := s.node.(Handler); ok {
			var took bool
			u.on(s, func() { took = h.Handle(e, u) })
			if took {
				return s
			}
		}
	}
	return nil
}

// holdsFinger reports whether s took a finger that is still down.
func (u *UI) holdsFinger(s *state) bool {
	for _, to := range u.fingers {
		if to == s {
			return true
		}
	}
	return false
}

// loseFingers lets the fingers that went to s, or a node inside it,
// which is leaving the tree, go nowhere more.
func (u *UI) loseFingers(s *state) {
	for id, to := range u.fingers {
		if to.within(s) {
			delete(u.fingers, id)
		}
	}
	for id, to := range u.padFingers {
		if to.within(s) {
			delete(u.padFingers, id)
		}
	}
}
