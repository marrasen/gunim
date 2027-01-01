package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

var (
	// SwipeAwayReach is how far down, as a share of its height, a [SwipeAway]'s child must be dragged to go away as it
	// is let go. A shorter drag springs back, unless it was flung down.
	SwipeAwayReach = theme.Number("swipeaway.reach", 0.4)
	// SwipeAwayDismiss names a screen reader's action that sends a [SwipeAway]'s child away, as a swipe does.
	SwipeAwayDismiss = theme.Choice("swipeaway.dismiss", "Dismiss")
)

// swipeAwayFling is the speed, in logical pixels a second, past which a drag let go goes on the way it was going: down
// and away, or back up.
const swipeAwayFling = 800

// swipeAwaySlop is how far, in logical pixels, the mouse moves down from where it pressed before it drags. A press let
// go within it stays a click on what it pressed. A finger's slop is the engine's own.
const swipeAwaySlop = 8

// SwipeAway holds a node that a swipe down sends away, as a music player's bar at the foot of a page. The child
// follows a finger or the mouse dragged down, and springs back as it is let go short of [SwipeAwayReach] of its
// height. A drag called off, by the system or by a second finger, springs back too ([input.ScrollEnd.Off]). Let go
// past it, or flung down, it slides on down out of sight, OnDismiss runs, and the room it took closes
// up, so what lies after it in a [Flex] moves with it. A gone SwipeAway takes no room and no pointer, its child keeps
// its state, and the keyboard leaves it. SetGone brings the child back: the room opens and the child slides up into
// it.
//
// A press within the slop is the child's: a tap on a button in it presses the button. A finger or the mouse that goes
// on down drags the child instead, and the button it began on does nothing. Only a drag that starts down moves it; one
// that starts up or sideways is left to what lies round it, as a page that scrolls. With less motion it goes and comes
// back at once.
//
// With Sideways set, it holds a row of a list that a swipe to either side sends away, as a song swiped out of a queue:
// the child follows a drag that starts sideways, left or right, goes on out the side it was swiped to, and then its
// room closes up. A drag that starts up or down is left to what lies round it, so a list scrolls, and so is a press
// that something inside the child takes and drags, as a grip that lifts the row.
//
// It takes no keys of its own: give the program's own way to close what it holds, such as a close button. A screen
// reader hears a group named Label, with Close and Dismiss ([SwipeAwayDismiss]), which send the child away as a swipe
// does. Gone, it says nothing to a screen reader.
type SwipeAway struct {
	anim.Group
	// Label names the group for a screen reader.
	Label string
	// Disabled holds the child in place: no drag moves it, and a screen reader is offered nothing.
	Disabled bool
	// OnDismiss runs as a swipe or a screen reader sends the child away. SetGone runs nothing.
	OnDismiss func(u *gunim.UI) gunim.Intent
	// Sideways sends the child away by a swipe to either side, not down. Set it before the first layout.
	Sideways bool

	child gunim.Node
	// dy is how far the child stands from its place: down, or with Sideways to the right, above zero, or the left,
	// below. room is how much of the child's height the box takes, from 0 to 1.
	dy, room *anim.Float
	gone     bool
	// side is where a Sideways child goes away: 1 to the right, -1 to the left.
	side float32
	// h and w are the child's height and width, and box the size laid out, from the last layout; grew is how far the
	// last step opened the room.
	h, w float32
	box  geom.Size
	grew float32
	// drag follows the child dragged: by a finger's scrolls, or by the mouse from press, at in window space, once it
	// has gone past the slop. from is where the pointer was, along the way the child moves, in the node's space, when dy
	// was 0, once started is set. flung says a finger's drag
	// just ended, so the fling after it is the SwipeAway's and goes no further.
	drag struct {
		on, mouse, pressed, flung, started bool
		at                                 geom.Point
		from                               float32
		trail                              anim.Trail
	}
	// live is the window's live theme, kept from Layout for Access, which has no frame.
	live *theme.Live
	// laid is set by the first layout; a state set before it shows at once.
	laid bool
}

// NewSwipeAway returns a SwipeAway of child, in place.
func NewSwipeAway(child gunim.Node) *SwipeAway {
	s := &SwipeAway{child: child, dy: anim.NewFloat(0), room: anim.NewFloat(1), side: 1}
	s.Add(s.dy, s.room)
	return s
}

// Gone reports whether the child is sent away, or on its way.
func (s *SwipeAway) Gone() bool { return s.gone }

// SetGone sends the child away or brings it back, and sends no intent. Once the SwipeAway is laid out it glides;
// before that, or with a nil u, it jumps.
func (s *SwipeAway) SetGone(gone bool, u *gunim.UI) {
	if gone == s.gone {
		return
	}
	s.endDrag()
	s.gone = gone
	if !s.laid || u == nil {
		s.jump()
		return
	}
	s.glide(u.Theme())
	u.Invalidate()
}

// away is where the child stands gone: its height down, or with Sideways its width out to the side it went.
func (s *SwipeAway) away() float32 {
	if s.Sideways {
		return s.side * s.w
	}
	return s.h
}

// along is p's part along the way the child moves: down, or with Sideways across.
func (s *SwipeAway) along(p geom.Point) float32 {
	if s.Sideways {
		return p.X
	}
	return p.Y
}

// startsOurWay says a move of d starts the way the child moves: down, or with Sideways to either side, more than
// across it.
func (s *SwipeAway) startsOurWay(d geom.Point) bool {
	if s.Sideways {
		return abs32(d.X) > abs32(d.Y)
	}
	return d.Y > abs32(d.X)
}

// jump puts the springs where the state has them, at once.
func (s *SwipeAway) jump() {
	if s.gone {
		s.dy.Jump(s.away())
		s.room.Jump(0)
		return
	}
	s.dy.Jump(0)
	s.room.Jump(1)
}

// glide sends the springs on to where the state has them, keeping their speed.
func (s *SwipeAway) glide(th *theme.Live) {
	m := Settle.Get(th)
	if s.gone {
		s.dy.Retarget(s.away(), m)
		s.room.Retarget(0, m)
		return
	}
	s.dy.Retarget(0, m)
	s.room.Retarget(1, m)
}

// dismiss sends the child away for the user and runs OnDismiss.
func (s *SwipeAway) dismiss(u *gunim.UI) {
	if s.gone {
		return
	}
	s.gone = true
	s.endDrag()
	if !s.laid {
		s.jump()
	} else {
		s.glide(u.Theme())
	}
	u.Invalidate()
	act0(u, s, gunim.CueClose, s.OnDismiss)
}

// endDrag forgets a drag under way.
func (s *SwipeAway) endDrag() { s.drag.on, s.drag.mouse, s.drag.pressed = false, false, false }

// Shown implements [Partial]: how much of its room the SwipeAway takes, so a [Flex] with PartGaps closes the gap
// beside it as it goes.
func (s *SwipeAway) Shown() float32 { return min(max(s.room.Value(), 0), 1) }

// Closing implements [gunim.Closer]: a SwipeAway gone, or going, is out of the keyboard's order, and the keyboard
// leaves it.
func (s *SwipeAway) Closing() bool { return s.gone }

// Step implements [gunim.Animator].
func (s *SwipeAway) Step(dt time.Duration) bool {
	was := s.Shown()
	moving := s.Group.Step(dt)
	s.grew = s.Shown() - was
	return moving
}

// SizeMoved implements [gunim.SizeMover]: what lies after it moves with its room as it closes and opens.
func (s *SwipeAway) SizeMoved() geom.Size { return geom.Sz(0, s.grew*s.h) }

// Children implements [gunim.Composite].
func (s *SwipeAway) Children() []gunim.Node { return []gunim.Node{s.child} }

// Layout implements [gunim.Node]: as wide as the child, and as tall as the share of it the room takes, the child at
// its top and dy down from there.
func (s *SwipeAway) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	size := k.Layout(gunim.Constraints{Min: geom.Sz(c.Min.W, 0), Max: geom.Sz(c.Max.W, c.Max.H)})
	first := !s.laid
	s.h, s.w, s.laid, s.live = size.H, size.W, true, f.Theme
	if first || s.gone && !s.dy.Active() && !s.room.Active() {
		// A state set before the first layout, or a child that changed size while gone, stands where it is meant to.
		s.jump()
	} else if s.gone && s.dy.Target() != s.away() {
		s.dy.Retarget(s.away(), Settle.Get(f.Theme))
	}
	if s.Sideways {
		k.Place(geom.Pt(s.dy.Value(), 0))
	} else {
		k.Place(geom.Pt(0, s.dy.Value()))
	}
	s.box = c.Constrain(geom.Sz(size.W, size.H*s.Shown()))
	return s.box
}

// Covers implements [gunim.Shaped]: the box takes the pointer while it takes room.
func (s *SwipeAway) Covers(p geom.Point) bool {
	return s.box.H > 0.5 && p.X >= 0 && p.X < s.box.W && p.Y >= 0 && p.Y < s.box.H
}

// Paint implements [gunim.Node]: the child, clipped to the box while it moves.
func (s *SwipeAway) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, kids gunim.Children) {
	if box.H < 0.001 || !s.Sideways && s.dy.Value() >= s.h-0.001 && s.h > 0 || s.Sideways && abs32(s.dy.Value()) >= s.w-0.001 && s.w > 0 {
		return
	}
	if s.dy.Value() == 0 && s.Shown() > 0.999 {
		kids.At(0).Paint(p)
		return
	}
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
	kids.At(0).Paint(p)
}

// Overhear implements [gunim.Overhearer]: a mouse's press in the SwipeAway, wherever it goes, is watched, and once it
// moves past the slop the way the child moves, the SwipeAway takes it from the child and drags.
func (s *SwipeAway) Overhear(e input.Event, u *gunim.UI) {
	switch e := e.(type) {
	case input.PointerDown:
		s.drag.flung = false
		s.drag.pressed = !e.Touch && e.Button == input.ButtonPrimary && !s.Disabled && !s.gone && !s.drag.on
		s.drag.at = e.Pos
	case input.PointerMove:
		if !s.drag.pressed || s.drag.on || e.Touch {
			return
		}
		d := e.Pos.Sub(s.drag.at)
		if max(abs32(d.X), abs32(d.Y)) < swipeAwaySlop {
			return
		}
		s.drag.pressed = false
		if !s.startsOurWay(d) || !u.TakePointer(s) {
			return
		}
		s.drag.on, s.drag.mouse = true, true
		s.drag.started = false
		s.drag.trail = anim.Trail{}
	}
}

// Handle implements [gunim.Handler]: a finger's scrolls the way the child moves, or the mouse it took, drag the child.
func (s *SwipeAway) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerDown:
		// A mouse's press nothing inside takes is the SwipeAway's, so it hears the moves that may drag.
		return !e.Touch && e.Button == input.ButtonPrimary && !s.Disabled && !s.gone
	case input.PointerMove:
		if !s.drag.mouse {
			return false
		}
		if !s.drag.started {
			// The move that took the press: the drag starts here, with no jump for the slop.
			s.drag.from, s.drag.started = s.along(e.Pos)-s.dy.Value(), true
		}
		s.moveTo(s.along(e.Pos)-s.drag.from, e.Time, u)
		return true
	case input.PointerUp:
		if !s.drag.mouse {
			return false
		}
		if input.IsAway(e.Pos) {
			s.endDrag()
			s.glide(u.Theme())
			u.Invalidate()
			return true
		}
		s.letGo(e.Time, u)
		return true
	case input.Scroll:
		if !e.Touch || s.drag.mouse {
			return false
		}
		if e.Fling {
			return s.drag.flung
		}
		if !s.drag.on {
			if s.Disabled || s.gone || !s.startsOurWay(e.Delta) {
				return false
			}
			s.drag.on, s.drag.flung = true, false
			s.drag.trail = anim.Trail{}
		}
		s.moveTo(s.dy.Value()+s.along(e.Delta), e.Time, u)
		return true
	case input.ScrollEnd:
		if !s.drag.on || s.drag.mouse {
			return false
		}
		s.drag.flung = true
		if e.Off {
			// Called off, not lifted: the child goes back up, whatever the finger did.
			s.endDrag()
			s.glide(u.Theme())
			u.Invalidate()
			return true
		}
		s.letGo(e.Time, u)
		return true
	}
	return false
}

// DragsTouch implements [gunim.TouchDragger]: while a finger drags the child, the drag is the SwipeAway's.
func (s *SwipeAway) DragsTouch() bool { return s.drag.on && !s.drag.mouse }

// moveTo puts the child y from its place, at once: down, and never above it, or with Sideways to either side.
func (s *SwipeAway) moveTo(y float32, at time.Time, u *gunim.UI) {
	if !s.Sideways {
		y = max(0, y)
	}
	s.dy.Jump(y)
	s.drag.trail.Add(geom.Pt(0, y), at)
	u.Invalidate()
}

// letGo ends a drag let go at t: past the reach, or flung down, the child goes on away, and otherwise it springs back
// up with the pointer's speed.
func (s *SwipeAway) letGo(t time.Time, u *gunim.UI) {
	v := s.drag.trail.Velocity(t).Y
	y := s.dy.Value()
	s.endDrag()
	anim.Fling(s.dy, v, anim.Decay{})
	if s.Sideways {
		// Out the side it went, or was flung to, and back from a short drag.
		side := float32(1)
		if y < 0 {
			side = -1
		}
		reach := s.w * SwipeAwayReach.Get(u.Theme())
		if y != 0 && (abs32(y) > reach && v*side > -swipeAwayFling || v*side > swipeAwayFling) {
			s.side = side
			s.dismiss(u)
			return
		}
		s.glide(u.Theme())
		u.Invalidate()
		return
	}
	if y > 0 && (y > s.h*SwipeAwayReach.Get(u.Theme()) && v > -swipeAwayFling || v > swipeAwayFling) {
		s.dismiss(u)
		return
	}
	s.glide(u.Theme())
	u.Invalidate()
}

// Access implements [gunim.Accessible]: a group named Label, which Close and Dismiss send away. Gone, it says nothing.
func (s *SwipeAway) Access() access.Info {
	if s.gone {
		return access.Info{Role: access.RoleNone}
	}
	info := access.Info{Role: access.RoleGroup, Name: s.Label}
	if !s.Disabled && !s.gone {
		info.Actions = []string{access.ActionClose, SwipeAwayDismiss.Get(s.live)}
	}
	return info
}

// AccessAct implements [gunim.AccessActor]: Close and Dismiss send the child away, as a swipe does.
func (s *SwipeAway) AccessAct(r access.Request, u *gunim.UI) bool {
	if s.Disabled || s.gone {
		return false
	}
	if r.Action != access.ActionClose && r.Action != SwipeAwayDismiss.Get(u.Theme()) {
		return false
	}
	s.dismiss(u)
	return true
}
