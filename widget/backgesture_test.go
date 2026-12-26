package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// stackGestureStage mounts a stack of two screens in a phone's window, and returns it with the window and a run of frames.
func stackGestureStage(t *testing.T) (s *Stack, g *grab, w *gunim.Window, run func(int)) {
	t.Helper()
	s = NewStack(NewLabel("Home"))
	g = &grab{child: s}
	w = gunim.NewOffscreenWith(gunim.WindowOptions{Size: geom.Sz(400, 600), LeaveOnBack: true})
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	s.Push(NewLabel("Deeper"), g.ui)
	run(60)
	return s, g, w, run
}

// gesture sends a back gesture's step.
func gesture(w *gunim.Window, phase input.BackPhase, progress float32) {
	w.Input(driver.BackProgress{Progress: progress, Edge: input.BackEdgeLeft, Phase: phase, Time: time.Now()})
}

// The top screen of a stack moves aside as a back gesture goes, and back into place, on every frame, where it is called
// off, with nothing popped; a gesture that ends in the Back slides it off from where it stands.
func TestAStackFollowsABackGesture(t *testing.T) {
	s, _, w, run := stackGestureStage(t)
	popped := 0
	s.OnPop = func(*gunim.UI) gunim.Intent { popped++; return nil }
	top := s.front()
	gesture(w, input.BackStarted, 0)
	for i := 1; i <= 10; i++ {
		gesture(w, input.BackMoved, float32(i)/10)
		run(1)
		if want := float32(i) / 10 * 0.3; abs32(top.off.Value()-want) > 0.001 {
			t.Fatalf("at %d/10 of the gesture the screen stands %.3f aside, want %.3f", i, top.off.Value(), want)
		}
	}
	// Held still, it stays where the gesture left it.
	run(20)
	if abs32(top.off.Value()-0.3) > 0.001 {
		t.Fatalf("held, the screen went to %.3f aside, want 0.3", top.off.Value())
	}
	gesture(w, input.BackCancelled, 0)
	last := top.off.Value()
	for range 60 {
		run(1)
		if v := top.off.Value(); v > last+0.001 {
			t.Fatalf("called off, the screen went from %.3f to %.3f, away from its place", last, v)
		}
		last = top.off.Value()
	}
	if s.Len() != 2 || popped != 0 || top.off.Value() != 0 {
		t.Fatalf("called off, %d screens are left, %d popped, and the top stands %.3f aside", s.Len(), popped, top.off.Value())
	}
	// A move after the end is not followed.
	gesture(w, input.BackMoved, 0.5)
	run(1)
	if top.off.Value() != 0 {
		t.Fatal("a move after the gesture was called off moved the screen")
	}

	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.8)
	run(1)
	at := top.off.Value()
	w.Input(driver.BackAsked{Time: time.Now()})
	if s.Len() != 1 || popped != 1 {
		t.Fatalf("the Back left %d screens and popped %d", s.Len(), popped)
	}
	last = at
	for f := range 60 {
		run(1)
		if v := top.off.Value(); v < last-0.001 {
			t.Fatalf("frame %d: sliding off, the screen went back from %.3f to %.3f", f, last, v)
		}
		last = top.off.Value()
	}
	if last < 0.999 {
		t.Fatalf("the screen popped stands %.3f aside, want gone", last)
	}
}

// Where the system shows no progress, as on Android 13 and for its button, only the Back comes, and the stack pops as it
// did before.
func TestAStackPopsForABackWithNoGesture(t *testing.T) {
	s, _, w, run := stackGestureStage(t)
	top := s.front()
	w.Input(driver.BackAsked{Time: time.Now()})
	run(5)
	if s.Len() != 1 || top.off.Value() <= 0 {
		t.Fatalf("the Back left %d screens, the top %.3f aside", s.Len(), top.off.Value())
	}
}

// A sheet over a stack follows the gesture, not the stack under it: it sinks, and comes back up where the gesture is
// called off; the Back closes it from where it stands.
func TestASheetOverAStackFollowsTheBackGesture(t *testing.T) {
	s, g, w, run := stackGestureStage(t)
	sheet := NewBottomSheet("Details", NewLabel("Body"))
	g.ui.Insert(g.ui.Root(), sheet)
	run(60)
	rest := sheet.pos.Value()
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.5)
	run(10)
	if want := rest * (1 - 0.5*0.2); abs32(sheet.pos.Value()-want) > 0.01 || s.front().off.Value() != 0 {
		t.Fatalf("half way, the sheet stands at %.1f, want %.1f, and the stack's top %.3f aside", sheet.pos.Value(), want,
			s.front().off.Value())
	}
	gesture(w, input.BackCancelled, 0)
	run(60)
	if abs32(sheet.pos.Value()-rest) > 0.01 {
		t.Fatalf("called off, the sheet stands at %.1f, want %.1f", sheet.pos.Value(), rest)
	}
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 1)
	run(1)
	at := sheet.pos.Value()
	w.Input(driver.BackAsked{Time: time.Now()})
	run(1)
	if s.Len() != 2 || sheet.pos.Value() > at+0.01 {
		t.Fatalf("the Back left %d screens, and the sheet went from %.1f to %.1f", s.Len(), at, sheet.pos.Value())
	}
	run(60)
	if sheet.pos.Value() > 0.5 {
		t.Fatalf("the sheet is still up at %.1f", sheet.pos.Value())
	}
}

// With nothing to go back to, the gesture goes to no one, and a stack of one screen stays still.
func TestABackGestureWithNothingToGoBackToMovesNothing(t *testing.T) {
	s, g, w, run := stackGestureStage(t)
	s.Pop(g.ui)
	run(60)
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.7)
	run(1)
	if s.front().off.Value() != 0 {
		t.Fatalf("a stack of one screen moved %.3f aside", s.front().off.Value())
	}
	gesture(w, input.BackCancelled, 0)
	run(1)
}
