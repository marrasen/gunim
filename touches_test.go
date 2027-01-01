package gunim

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// manyTouched is a node several fingers press.
type manyTouched struct{ dragsTouch }

func (*manyTouched) TakesTouches() bool { return true }

// wheelZooms is a node that zooms with the wheel, and so with a pinch.
type wheelZooms struct{ recorder }

func (*wheelZooms) ZoomsWithWheel() bool { return true }

// hands is a window that takes touches, and fingers on it as a driver sends them: the first as the pointer too.
type hands struct {
	w     *Window
	first int
	at    time.Time
}

// touchesStage opens a window 200 wide and 100 high with a on the left half and b on the right.
func touchesStage(t *testing.T, a, b Node) *hands {
	t.Helper()
	w := newTestWindow()
	w.ui.takesTouches.Store(true)
	s := &swapped{}
	w.ui.Insert(w.ui.Root(), s)
	w.ui.Insert(s, a)
	if b != nil {
		w.ui.Insert(s, b)
	}
	run(w, 1)
	return &hands{w: w, first: -1, at: time.Now()}
}

func (h *hands) down(id int, x, y float32) {
	p := geom.Pt(x, y)
	first := len(h.w.ui.hand.down) == 0
	h.w.ui.handlePlatform(input.Finger{ID: id, Pos: p, Phase: input.FingerDown, Time: h.at})
	if first {
		h.first = id
		h.w.ui.handlePlatform(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: h.at})
	}
}

func (h *hands) move(id int, x, y float32) {
	p := geom.Pt(x, y)
	h.at = h.at.Add(8 * time.Millisecond)
	h.w.ui.handlePlatform(input.Finger{ID: id, Pos: p, Phase: input.FingerMove, Time: h.at})
	if id == h.first {
		h.w.ui.handlePlatform(input.PointerMove{Pos: p, Touch: true, Time: h.at})
	}
}

func (h *hands) up(id int, x, y float32) {
	p := geom.Pt(x, y)
	if id == h.first {
		h.first = -1
		h.w.ui.handlePlatform(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Touch: true, Time: h.at})
	}
	h.w.ui.handlePlatform(input.Finger{ID: id, Pos: p, Phase: input.FingerUp, Time: h.at})
}

// presses returns where r's presses came down, last moved and lifted, by finger.
func presses(r *recorder) (down, moved, up map[int]geom.Point) {
	down, moved, up = map[int]geom.Point{}, map[int]geom.Point{}, map[int]geom.Point{}
	for _, e := range r.events {
		switch e := e.(type) {
		case input.PointerDown:
			down[e.Finger] = e.Pos
		case input.PointerMove:
			moved[e.Finger] = e.Pos
		case input.PointerUp:
			up[e.Finger] = e.Pos
		}
	}
	return down, moved, up
}

func TestTwoFingersDragTwoNodesAtOnce(t *testing.T) {
	a, b := &dragsTouch{}, &dragsTouch{}
	h := touchesStage(t, a, b)
	h.down(7, 50, 20)
	h.move(7, 50, 40)
	h.down(9, 150, 80)
	h.move(9, 150, 50)
	h.move(7, 50, 60)
	h.up(7, 50, 60)
	h.move(9, 150, 30) // goes on with the first finger gone
	h.up(9, 150, 30)
	_, moved, up := presses(&a.recorder)
	if len(moved) != 1 || moved[0] != geom.Pt(50, 60) || up[0] != geom.Pt(50, 60) {
		t.Errorf("the first finger's node heard moves %v and lifts %v", moved, up)
	}
	_, moved, up = presses(&b.recorder)
	if len(moved) != 1 || moved[1] != geom.Pt(50, 30) || up[1] != geom.Pt(50, 30) {
		t.Errorf("the second finger's node heard moves %v and lifts %v", moved, up)
	}
}

// A second finger on a node one finger holds presses it too where it takes several, and does nothing where not.
func TestASecondFingerPressesTheSameNodeWhereItTakesSeveral(t *testing.T) {
	many, one := &manyTouched{}, &dragsTouch{}
	for _, c := range []struct {
		n    Node
		r    *recorder
		want int
	}{{many, &many.recorder, 2}, {one, &one.recorder, 1}} {
		h := touchesStage(t, c.n, nil)
		h.down(1, 20, 20)
		h.move(1, 20, 40)
		h.down(2, 70, 20)
		h.move(2, 70, 60)
		h.up(2, 70, 60)
		h.up(1, 20, 40)
		down, _, up := presses(c.r)
		if len(down) != c.want || len(up) != c.want {
			t.Errorf("%T heard fingers %v come down and %v lift, want %d of each", c.n, down, up, c.want)
		}
		if _, n := scrolled(c.r); n != 0 {
			t.Errorf("%T was scrolled by the second finger", c.n)
		}
	}
}

// Two fingers down on what zooms pinch it: the first one's press is called off, and neither presses after.
func TestTwoFingersOnWhatZoomsPinch(t *testing.T) {
	z := &wheelZooms{}
	h := touchesStage(t, z, nil)
	h.down(1, 40, 50)
	h.down(2, 60, 50)
	h.move(2, 90, 50)
	h.up(2, 90, 50)
	h.move(1, 10, 50)
	h.up(1, 10, 50)
	down, _, up := presses(&z.recorder)
	if len(down) != 1 || up[0].X > -1000 {
		t.Errorf("heard presses %v and lifts %v, want the first called off alone", down, up)
	}
	var zoomed float32
	for _, e := range z.events {
		if s, ok := e.(input.Scroll); ok && s.Mods.Has(input.ModControl) {
			zoomed += s.Notches.Y
		}
	}
	if zoomed < 3 {
		t.Errorf("fingers spread from 20 to 50 apart zoomed by %v notches", zoomed)
	}
	if len(h.w.ui.hand.down) != 0 || h.w.ui.hand.spent || h.w.ui.capture != nil {
		t.Errorf("with the fingers up, the window still holds %+v", h.w.ui.hand)
	}
}

// A node leaving the tree under a second finger is let go, and the first finger's drag goes on.
func TestANodeLeavingLetsGoOfItsFinger(t *testing.T) {
	a, b := &dragsTouch{}, &dragsTouch{}
	h := touchesStage(t, a, b)
	h.down(1, 50, 20)
	h.move(1, 50, 40)
	h.down(2, 150, 20)
	h.w.ui.Remove(b)
	run(h.w, 1)
	h.move(2, 150, 60)
	h.move(1, 50, 70)
	h.up(2, 150, 60)
	if _, moved, _ := presses(&a.recorder); moved[0].Y != 70 {
		t.Errorf("the first finger's drag stopped at %v", moved[0])
	}
}

func TestTakeTouchesTakesTheDriversFingers(t *testing.T) {
	off := driver.Offscreen(geom.Sz(100, 100))
	w := newWindow(off, nil)
	if err := w.Client().TakeTouches(true); err != nil || !off.FingersTaken() || !w.ui.takesTouches.Load() {
		t.Fatalf("TakeTouches gave %v", err)
	}
}

// A node removed under one finger, by another finger's press or by the program, hears that finger let go, and the
// finger's lift reaches no node.
func TestANodeRemovedUnderAFingerHearsItLetGo(t *testing.T) {
	for _, c := range []struct {
		name string
		// held is the finger whose node goes, and by says the other finger's press removes it.
		held int
		by   bool
	}{{"the first finger's, by the second's press", 1, true}, {"the second finger's, by the program", 2, false}} {
		t.Run(c.name, func(t *testing.T) {
			left := []input.Button{input.ButtonPrimary}
			a, b := &releases{takes: left}, &releases{takes: left}
			h := touchesStage(t, a, b)
			gone, stays := a, b
			if c.held == 2 {
				gone, stays = b, a
			}
			if c.by {
				stays.onDown = func(u *UI) { u.Remove(gone) }
			}
			h.down(1, 50, 5)
			h.down(2, 150, 5)
			h.w.ui.Remove(gone)
			if want := []string{"down 0", "off 0"}; !slices.Equal(gone.heard, want) {
				t.Errorf("the node removed heard %q, want %q", gone.heard, want)
			}
			run(h.w, 1)
			if c.held == 1 {
				h.up(1, 50, 5)
				h.up(2, 150, 5)
			} else {
				h.up(2, 150, 5)
				h.up(1, 50, 5)
			}
			if want := []string{"down 0", "up 0"}; !slices.Equal(stays.heard, want) || len(gone.heard) != 2 {
				t.Errorf("the nodes heard %q and %q by the end, want %q of the one that stays", gone.heard, stays.heard, want)
			}
		})
	}
}
