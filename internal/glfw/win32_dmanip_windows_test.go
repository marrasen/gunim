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
		if mv := g.content(c.m, 500, 300); mv.dx != c.dx || mv.dy != c.dy || mv.scale != 0 || mv.pinchStart {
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
	if mv := g.content(at(1, 0, 0), 500, 300); mv != (dmMove{}) {
		t.Fatalf("the content going back moved %+v", mv)
	}
	if end := g.status(dmStatusReady, dmStatusRunning); end.reset {
		t.Fatal("a gesture that moved nothing sends the content back")
	}
}

// A pinch says how much the fingers spread each update, and how far they went together besides: what the content
// moves past a zoom about the pointer. It stays a pinch to its end.
func TestAPinchSpreadsMovesAndEnds(t *testing.T) {
	near := func(a, b float32) bool { return a-b < 0.01 && b-a < 0.01 }
	g := newDMGesture()
	// A pinch on a touchpad, measured: zoomed about the pointer, at 1524, 742, alone.
	if mv := g.content(at(1.3638233, -554.4668, -269.9569), 1524, 742); !mv.pinchStart || mv.scale != 1.3638233 ||
		!near(mv.dx, 0) || !near(mv.dy, 0) {
		t.Fatalf("the pinch starts with %+v, want no move", mv)
	}
	// Spread by a tenth more, about the pointer, and gone 20 right and 10 up besides.
	k := float32(1.1)
	x, y := -554.4668*k+1524*(1-k)+20, -269.9569*k+742*(1-k)-10
	if mv := g.content(at(1.3638233*k, x, y), 1524, 742); mv.pinchStart || !near(mv.scale, k) || !near(mv.dx, 20) ||
		!near(mv.dy, -10) {
		t.Fatalf("the pinch goes on with %+v, want a scale of 1.1 and a move of 20, -10", mv)
	}
	if g.status(dmStatusInertia, dmStatusRunning); g.coasting {
		t.Fatal("a pinch coasts as a swipe")
	}
	if end := g.status(dmStatusReady, dmStatusInertia); !end.pinch || !end.reset {
		t.Fatalf("the pinch ends with %+v", end)
	}
}
