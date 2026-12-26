package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/input"
)

// back sends the Back a gesture ends in.
func back(w *gunim.Window) { w.Input(driver.BackAsked{Time: time.Now()}) }

// A sheet a back gesture closed comes up again, to where it rests, when the program shows it again.
func TestASheetClosedByAGestureComesUpWhenShownAgain(t *testing.T) {
	_, g, w, run := stackGestureStage(t)
	sheet := NewBottomSheet("Details", NewLabel("Body"))
	g.ui.Insert(g.ui.Root(), sheet)
	run(60)
	rest := sheet.pos.Value()
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.6)
	back(w)
	run(60)
	g.ui.Insert(g.ui.Root(), sheet)
	run(60)
	if abs32(sheet.pos.Value()-rest) > 0.01 {
		t.Fatalf("shown again, the sheet stands at %.1f, want %.1f", sheet.pos.Value(), rest)
	}
}

// Where the Back that ends a gesture goes to another node, as a sheet the program opened while the finger was down,
// the stack that followed the gesture puts its screen back, and pops none.
func TestAStackPutsItsScreenBackWhenTheBackGoesElsewhere(t *testing.T) {
	s, g, w, run := stackGestureStage(t)
	popped := 0
	s.OnPop = func(*gunim.UI) gunim.Intent { popped++; return nil }
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.8)
	run(1)
	sheet := NewBottomSheet("Signed out", NewLabel("Body"))
	g.ui.Insert(g.ui.Root(), sheet)
	run(1)
	back(w)
	run(120)
	if s.Len() != 2 || popped != 0 || s.front().off.Value() != 0 {
		t.Fatalf("%d screens are left, %d popped, and the top stands %.3f aside", s.Len(), popped, s.front().off.Value())
	}
	if g.ui.Holds(sheet) {
		t.Fatal("the Back did not close the sheet it went to")
	}
}

// A screen the program pops while the finger is down is the one the user moved: the Back the gesture ends in pops
// no other, with two screens left of three, and with one left of two, where the program stays.
func TestTheBackAfterTheProgramPopsInAGesturePopsNoMore(t *testing.T) {
	for _, n := range []int{3, 2} {
		s, g, w, run := stackGestureStage(t)
		if n == 3 {
			s.Push(NewLabel("Third"), g.ui)
			run(60)
		}
		popped := 0
		s.OnPop = func(*gunim.UI) gunim.Intent { popped++; return nil }
		gesture(w, input.BackStarted, 0)
		gesture(w, input.BackMoved, 0.5)
		run(1)
		s.Pop(g.ui)
		run(1)
		if !s.TakesBack() {
			t.Fatalf("of %d screens, the stack lets the Back the gesture ends in go past it", n)
		}
		back(w)
		run(60)
		if s.Len() != n-1 || popped != 0 {
			t.Fatalf("of %d screens, after the program's Pop and the Back, %d are left and %d popped", n, s.Len(), popped)
		}
		if s.TakesBack() != (n > 2) {
			t.Fatalf("of %d screens, the stack still takes Back after the spent one", n)
		}
		// The next Back is a Back of its own.
		if n == 3 {
			back(w)
			run(60)
			if s.Len() != 1 || popped != 1 {
				t.Fatalf("the Back after went to %d screens and popped %d", s.Len(), popped)
			}
		}
	}
}

// A sheet the program closes while the finger is down spends the Back: the stack under it pops nothing.
func TestTheBackAfterTheProgramClosesTheSheetInAGestureGoesNowhere(t *testing.T) {
	s, g, w, run := stackGestureStage(t)
	sheet := NewBottomSheet("Details", NewLabel("Body"))
	g.ui.Insert(g.ui.Root(), sheet)
	run(60)
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.5)
	run(1)
	g.ui.Remove(sheet)
	run(1)
	back(w)
	run(60)
	if s.Len() != 2 {
		t.Fatalf("the Back after the sheet was closed left %d screens, want 2", s.Len())
	}
	// The next Back pops as ever.
	back(w)
	run(60)
	if s.Len() != 1 {
		t.Fatalf("the Back after left %d screens, want 1", s.Len())
	}
}

// From the right edge the top screen moves left, toward the finger, and the Back slides it off to the left; the
// swipe from the left edge after it drags it to the right as before.
func TestAStackFollowsAGestureFromTheRightEdgeToTheLeft(t *testing.T) {
	s, g, w, run := stackGestureStage(t)
	top := s.front()
	w.Input(driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeRight, Time: time.Now()})
	w.Input(driver.BackProgress{Phase: input.BackMoved, Progress: 0.5, Edge: input.BackEdgeRight, Time: time.Now()})
	run(1)
	r, _ := g.ui.Bounds(top.child)
	if want := -0.5 * 0.3 * s.width; abs32(r.Min.X-want) > 0.5 {
		t.Fatalf("half way from the right edge, the screen stands at %.1f, want %.1f", r.Min.X, want)
	}
	w.Input(driver.BackProgress{Phase: input.BackCancelled, Edge: input.BackEdgeRight, Time: time.Now()})
	run(60)
	if r, _ := g.ui.Bounds(top.child); r.Min.X != 0 {
		t.Fatalf("called off, the screen stands at %.1f", r.Min.X)
	}
	w.Input(driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeRight, Time: time.Now()})
	w.Input(driver.BackProgress{Phase: input.BackMoved, Progress: 0.8, Edge: input.BackEdgeRight, Time: time.Now()})
	run(1)
	was, _ := g.ui.Bounds(top.child)
	back(w)
	for f := range 60 {
		run(1)
		r, ok := g.ui.Bounds(top.child)
		if !ok {
			break
		}
		if r.Min.X > was.Min.X+0.5 {
			t.Fatalf("frame %d: sliding off, the screen went right from %.1f to %.1f", f, was.Min.X, r.Min.X)
		}
		was = r
	}
	if s.Len() != 1 {
		t.Fatalf("the Back left %d screens", s.Len())
	}
	s.Push(NewLabel("Again"), g.ui)
	run(60)
	if r, _ := g.ui.Bounds(s.front().child); r.Min.X != 0 {
		t.Fatal("a screen pushed stands to the left")
	}
}
