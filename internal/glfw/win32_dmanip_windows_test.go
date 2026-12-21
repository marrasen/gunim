package glfw

import "testing"

// at is a content transform as DirectManipulation gives it: scaled by k and moved by x and y.
func at(k, x, y float32) [dmContentTransformCount]float32 {
	return [dmContentTransformCount]float32{k, 0, 0, k, x, y}
}

// A diagonal swipe moves both ways in each update, and coasts on once the fingers lift. As it ends, the content goes
// back for the next swipe, which starts from there.
func TestADiagonalSwipeMovesBothWaysAtOnce(t *testing.T) {
	g := newDMGesture()
	g.status(dmStatusRunning, dmStatusReady)
	for i, c := range []struct {
		m      [dmContentTransformCount]float32
		dx, dy float32
	}{
		{at(1, -3, 5), -3, 5},
		{at(1, -10, 12), -7, 7},
	} {
		if mv := g.content(c.m); mv.dx != c.dx || mv.dy != c.dy || mv.scale != 0 || mv.pinchStart {
			t.Fatalf("update %d: %+v, want a move of %v, %v", i, mv, c.dx, c.dy)
		}
	}
	if g.coasting {
		t.Fatal("the swipe coasts with the fingers down")
	}
	if g.status(dmStatusInertia, dmStatusRunning); !g.coasting {
		t.Fatal("the swipe doesn't coast as the fingers lift")
	}
	if end := g.status(dmStatusReady, dmStatusInertia); !end.reset || end.pinch {
		t.Fatalf("the swipe ends with %+v, want the content back", end)
	}
	if mv := g.content(at(1, 0, 0)); mv != (dmMove{}) {
		t.Fatalf("the content going back moved %+v", mv)
	}
	if end := g.status(dmStatusReady, dmStatusRunning); end.reset {
		t.Fatal("a gesture that moved nothing sends the content back")
	}
}

// A pinch says how much the fingers spread each update, and stays a pinch to its end, however its fingers move.
func TestAPinchSpreadsAndEnds(t *testing.T) {
	g := newDMGesture()
	if mv := g.content(at(1.25, 4, 4)); !mv.pinchStart || mv.scale != 1.25 || mv.dx != 0 || mv.dy != 0 {
		t.Fatalf("the pinch starts with %+v", mv)
	}
	if mv := g.content(at(1, 9, 9)); mv.pinchStart || mv.scale != 0.8 || mv.dx != 0 || mv.dy != 0 {
		t.Fatalf("the pinch closes with %+v", mv)
	}
	if g.status(dmStatusInertia, dmStatusRunning); g.coasting {
		t.Fatal("a pinch coasts as a swipe")
	}
	if end := g.status(dmStatusReady, dmStatusInertia); !end.pinch || !end.reset {
		t.Fatalf("the pinch ends with %+v", end)
	}
}
