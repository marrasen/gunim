// SPDX-License-Identifier: Apache-2.0

package glfw

import "math"

// A touchpad's fingers, as raw input reports them, add what Windows'
// gestures leave out: Windows takes two fingers as a swipe or as a pinch,
// decided as they start, and never both. The fingers themselves say how
// far they went together and how much they spread, whatever Windows
// decided.

// finger is a finger on a touchpad, in millimetres from its top left.
type finger struct {
	id   uint32
	x, y float32
}

// fingersMove is what two fingers did since the last frame.
type fingersMove struct {
	// dx and dy are how far, in millimetres, their midpoint went.
	dx, dy float32
	// scale is how much farther apart they are, 1 for no change.
	scale float32
	// spread is how much farther apart they are than as they came down.
	spread float32
}

// fingers follows two fingers from frame to frame.
type fingers struct {
	ids  [2]uint32
	on   bool
	x, y float32 // their midpoint
	d    float32 // how far apart they are
	d0   float32 // how far apart they came down
}

// frame takes in the fingers on the touchpad, and reports what two of
// them did, and whether there were the same two as before. Any other
// number of fingers, or new ones, start again.
func (f *fingers) frame(on []finger) (fingersMove, bool) {
	if len(on) != 2 {
		f.on = false
		return fingersMove{}, false
	}
	a, b := on[0], on[1]
	if a.id > b.id {
		a, b = b, a
	}
	x, y := (a.x+b.x)/2, (a.y+b.y)/2
	d := float32(math.Hypot(float64(b.x-a.x), float64(b.y-a.y)))
	same := f.on && f.ids == [2]uint32{a.id, b.id} && f.d > 0 && d > 0
	var mv fingersMove
	if same {
		mv = fingersMove{dx: x - f.x, dy: y - f.y, scale: d / f.d, spread: d / f.d0}
	} else {
		f.ids, f.on, f.d0 = [2]uint32{a.id, b.id}, true, d
	}
	f.x, f.y, f.d = x, y, d
	return mv, same
}

// fingersSpreadToPinch is how much two fingers that swipe spread, or
// close, before they pinch as well: enough that a swipe's wobble doesn't
// zoom.
const fingersSpreadToPinch = 1.15

// pinchesFrom says a spread of fingers that swipe makes them pinch.
func pinchesFrom(spread float32) bool {
	return spread > fingersSpreadToPinch || (spread > 0 && spread < 1/fingersSpreadToPinch)
}

// fingersScale learns how far, in the window's pixels, Windows moves a
// swipe for each millimetre the fingers go, and which way: from whole
// swipes, so a pinch's pan goes as far, and the same way, as a swipe.
type fingersScale struct {
	// swipeX and swipeY are how far the swipe going on moved, in pixels,
	// and fingerX and fingerY how far its fingers went, in millimetres.
	swipeX, swipeY, fingerX, fingerY float32
	// perMM is what the swipes so far say.
	perMM float32
}

// fingersPerMMGuess is how many pixels a millimetre is before any swipe
// says: the content follows the fingers.
const fingersPerMMGuess = 8

// fingersLearnFrom is how far, in millimetres, a swipe's fingers go
// before it says anything.
const fingersLearnFrom = 10

func (s *fingersScale) px(mm float32) float32 {
	if s.perMM == 0 {
		return mm * fingersPerMMGuess
	}
	return mm * s.perMM
}

// swipe adds what a swipe moved; fingers what its fingers did.
func (s *fingersScale) swipe(dx, dy float32)   { s.swipeX, s.swipeY = s.swipeX+dx, s.swipeY+dy }
func (s *fingersScale) fingers(dx, dy float32) { s.fingerX, s.fingerY = s.fingerX+dx, s.fingerY+dy }

// end learns from the swipe that ended, if learn says it was a swipe
// alone and its fingers went far enough, and starts again.
func (s *fingersScale) end(learn bool) {
	f2 := s.fingerX*s.fingerX + s.fingerY*s.fingerY
	if learn && f2 >= fingersLearnFrom*fingersLearnFrom {
		k := (s.swipeX*s.fingerX + s.swipeY*s.fingerY) / f2
		if s.perMM == 0 {
			s.perMM = k
		} else {
			s.perMM = (s.perMM*3 + k) / 4
		}
	}
	s.swipeX, s.swipeY, s.fingerX, s.fingerY = 0, 0, 0, 0
}
