package gunim

import (
	"log"
	"os"

	"github.com/marrasen/gunim/geom"

	"github.com/marrasen/gunim/paint"
)

// steadyDebug is set by GUNIM_DEBUG_STEADY=1, which paints every Steady
// node's subtree anew, laid out as carried, and logs each whose key
// said it would draw the same, and did not.
var steadyDebug = os.Getenv("GUNIM_DEBUG_STEADY") == "1"

// carries reports whether the frame carries Steady node s's subtree as
// it was laid out, k its node: within cs, with the key k gives in f. It
// marks the subtree laid out where it does.
func (u *UI) carries(s *state, k Steady, cs Constraints, f Frame) bool {
	kp := s.keep
	if kp == nil {
		kp = &keeping{}
		s.keep = kp
	}
	key, ok := k.SteadyKey(f)
	if !ok {
		key = nil
	}
	carry := ok && kp.ok && kp.laid+1 == u.seq && kp.drawn+1 == u.seq && kp.cs == cs && kp.stirred != u.seq &&
		sameKey(kp.key, key) && u.calmFor(s, k)
	kp.key, kp.cs, kp.laid, kp.carry = key, cs, u.seq, carry
	if carry {
		stampLaid(s, u.seq)
	}
	return carry
}

// calmFor reports whether nothing this frame stirred Steady node s, k its
// node, but what its key tells: whether its subtree lays out and paints as
// before where its key is the same.
//
// It walks s's subtree once a frame, and keeps what it found for the rest
// of the frame.
func (u *UI) calmFor(s *state, k Steady) bool {
	if kp := s.keep; kp != nil && kp.calmAt == u.seq {
		return kp.calm
	}
	calm := u.calm
	if !calm && u.apart && s.touched != u.touches {
		// Only what the frame reached elsewhere stirred it, and the key
		// says what that changed here.
		if a, apart := k.(SteadyApart); apart {
			calm = a.SteadyApart()
		} else if m, moves := k.(SteadyThroughMoves); moves && u.moved {
			calm = m.SteadyThroughMoves()
		}
	}
	calm = calm && still(s, u.seq) && !themeMoving(s, u.seq)
	if kp := s.keep; kp != nil {
		kp.calmAt, kp.calm = u.seq, calm
	}
	return calm
}

// measure is a size a Steady node's subtree took at cs with key, in frame
// seq.
type measure struct {
	cs   Constraints
	size geom.Size
	key  any
	seq  uint64
}

// note keeps size as what the subtree takes at cs with key, as of frame
// seq, in place of the oldest it kept.
func (kp *keeping) note(cs Constraints, size geom.Size, key any, seq uint64) {
	for i := range kp.sizes {
		if m := &kp.sizes[i]; m.cs == cs && m.seq != 0 {
			m.size, m.key, m.seq = size, key, seq
			return
		}
	}
	kp.sizes[kp.next] = measure{cs: cs, size: size, key: key, seq: seq}
	kp.next = (kp.next + 1) % len(kp.sizes)
}

// remembered returns the size Steady node s, k its node, took at cs in
// this frame or the one before, where its key in f and the rest say it
// lays out as it did then.
func (u *UI) remembered(s *state, k Steady, cs Constraints, f Frame) (geom.Size, bool) {
	kp := s.keep
	if kp == nil {
		return geom.Size{}, false
	}
	key, ok := k.SteadyKey(f)
	if !ok || !u.calmFor(s, k) {
		return geom.Size{}, false
	}
	for i := range kp.sizes {
		if m := &kp.sizes[i]; m.seq != 0 && m.seq+1 >= u.seq && m.cs == cs && sameKey(m.key, key) {
			m.seq = u.seq
			return m.size, true
		}
	}
	return geom.Size{}, false
}

// remember keeps size as what Steady node s, k its node, takes at cs with
// its key in f.
func (u *UI) remember(s *state, k Steady, cs Constraints, size geom.Size, f Frame) {
	if s.keep == nil {
		s.keep = &keeping{}
	}
	if key, ok := k.SteadyKey(f); ok {
		s.keep.note(cs, size, key, u.seq)
	}
}

// sameKey reports whether keys a and b are equal: never where either is
// of a type that cannot be compared, as a slice.
func sameKey(a, b any) (same bool) {
	defer func() {
		if recover() != nil {
			same = false
		}
	}()
	return a == b
}

// moving reports whether s moved, by its Step or its WakeIn, in frame
// seq or at the end of the one before.
func (s *state) moving(seq uint64) bool { return movedLately(s.moved, seq) }

// movedLately reports whether something that last moved in frame
// at still counts as moving in frame seq: in that frame or the one
// after, as the step that lands a value reports rest.
func movedLately(at, seq uint64) bool { return at+1 >= seq }

// still reports whether no node in s's subtree is moving, and all are
// present, and none lost a child in frame seq.
func still(s *state, seq uint64) bool {
	if s.presence != Present || s.moving(seq) || s.lost == seq {
		return false
	}
	for _, k := range s.kids {
		if !still(k, seq) {
			return false
		}
	}
	return true
}

// themeMoving reports whether the theme s paints in is moving: a
// [ThemeScope] above it, or above the node that opened its popup,
// moving to another theme.
func themeMoving(s *state, seq uint64) bool {
	for a := s.up(); a != nil; a = a.up() {
		if _, ok := a.node.(ThemeScope); ok && a.moving(seq) {
			return true
		}
	}
	return false
}

// stampLaid marks laid out, in frame seq, each node below s that the
// frame before laid out, as Layout would have; below a carried node,
// what each was laid out as stands.
func stampLaid(s *state, seq uint64) {
	for _, k := range s.kids {
		if k.laid+1 == seq {
			k.laid = seq
			if kp := k.keep; kp != nil && kp.laid+1 == seq {
				// A Steady node inside keeps its layout too, for a frame
				// that carries it alone.
				kp.laid, kp.carry = seq, false
			}
			stampLaid(k, seq)
		}
	}
}

// stampDrawn marks drawn, in frame seq, each node below s that the frame
// before drew, as Paint would have. A node laid out but not drawn stays
// undrawn, for input and the rest to pass by.
func stampDrawn(s *state, seq uint64) {
	for _, k := range s.kids {
		if k.drawn+1 == seq {
			k.drawn = seq
			stampDrawn(k, seq)
		}
	}
}

// moveKept moves the runs the Steady nodes below s painted in the frame
// before, inside outer, to where they lie in again, outer recorded anew
// in frame seq: so the frame after can carry one of them alone, while
// what is round it is drawn anew.
func moveKept(s *state, outer, again paint.Run, p *paint.Painter, seq uint64) {
	for _, k := range s.kids {
		if k.drawn != seq {
			continue
		}
		if kp := k.keep; kp != nil && kp.drawn+1 == seq {
			if run, ok := p.Moved(kp.run, outer, again); ok {
				kp.run, kp.drawn = run, seq
			}
		}
		moveKept(k, outer, again, p, seq)
	}
}

// paintKept paints c, a Steady node, kp what is kept of it: the run it
// painted the frame before, where the frame carries it and it paints in
// the same place, inside the same clips, under the same blend; else as
// usual, keeping the run for the next frame.
//
// unsnapped is the count of nodes drawn off the pixels as they moved
// before c's own place was settled: a run with any drawn so, c's own
// included, is drawn again, for them to land snapped. A run is carried
// only where it was snapped alike, from the same place laid out.
func (u *UI) paintKept(c Child, kp *keeping, p *paint.Painter, f Frame, unsnapped int) {
	s := c.n
	same := kp.carry && kp.laid == u.seq && s.toWindow == kp.toWindow && s.proj == nil && s.clip.Same(kp.clip) &&
		p.BlendInForce() == kp.blend && s.snapped == kp.snapped
	if same && !steadyDebug {
		mark, old := p.Mark(), kp.run
		if p.Again(kp.run) {
			kp.run, kp.drawn = p.RunFrom(mark), u.seq
			stampDrawn(s, u.seq)
			moveKept(s, old, kp.run, p, u.seq)
			if u.chrome != nil {
				noteTitleBars(u, s, u.seq)
			}
			return
		}
	}
	old := kp.run
	mark, floated, kept := p.Mark(), p.Floated(), u.keptPainted
	c.paintNode(p, f)
	kp.run, kp.drawn, kp.toWindow, kp.clip, kp.blend = p.RunFrom(mark), u.seq, s.toWindow, s.clip, p.BlendInForce()
	kp.snapped = s.snapped
	kp.ok = s.proj == nil && p.Floated() == floated && u.keptPainted == kept && u.unsnapped == unsnapped
	if steadyDebug && same && !p.SameAs(old, mark) {
		log.Printf("gunim steady: a %T's key held, but its subtree drew otherwise", s.node)
	}
}

// noteTitleBars notes the title bar's parts in s's subtree, carried
// unpainted, where they were painted: those drawn in frame seq.
func noteTitleBars(u *UI, s *state, seq uint64) {
	for _, k := range s.kids {
		if k.drawn == seq {
			u.noteTitleBar(k.node, k.toWindow, k.size)
			noteTitleBars(u, k, seq)
		}
	}
}
