package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// besideFrame is child at 200 by 32 in a frame that takes the secondary button's presses, as a card with a menu does.
func besideFrame(child gunim.Node) *frame {
	return &frame{child: child, size: geom.Sz(200, 32), handle: func(e input.Event, _ *gunim.UI) bool {
		d, ok := e.(input.PointerDown)
		return ok && d.Button == input.ButtonSecondary
	}}
}

// pressBeside presses at with the primary button, moves to to, and presses the frame under it with the secondary. Both
// buttons come up there, and the pointer then goes back over at.
func pressBeside(in func(any), at, to geom.Point) {
	beside := geom.Pt(100, 60)
	in(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	in(input.PointerMove{Pos: to, Time: time.Now()})
	in(input.PointerDown{Pos: beside, Button: input.ButtonSecondary, Clicks: 1, Time: time.Now()})
	in(input.PointerUp{Pos: beside, Button: input.ButtonPrimary, Time: time.Now()})
	in(input.PointerUp{Pos: beside, Button: input.ButtonSecondary, Time: time.Now()})
	in(input.PointerMove{Pos: at, Time: time.Now()})
}

func TestAnotherNodesPressEndsASlidersDrag(t *testing.T) {
	s := NewSlider(0, 100)
	commits := 0
	s.OnCommit = func(float32, *gunim.UI) gunim.Intent { commits++; return nil }
	w, run := stage(t, besideFrame(s))
	pressBeside(func(e any) { w.Input(e) }, geom.Pt(50, 16), geom.Pt(150, 16))
	run(1)
	if v := s.Value(); v < 60 || commits != 1 {
		t.Fatalf("the slider is at %v after %d commits, want where the drag left it, and one commit", v, commits)
	}
}

// A popup's nodes overhear no presses, so the field hears of one only as the pointer is taken from it.
func TestAnotherNodesPressEndsANumberDragInAPopup(t *testing.T) {
	n := NewNumberField(0, 1e6)
	n.SetValue(100, nil)
	ends := 0
	n.OnDragEnd = func(float64, *gunim.UI) gunim.Intent { ends++; return nil }
	root := &frame{child: NewLabel(""), size: geom.Sz(10, 10)}
	w, run := stage(t, root)
	p := gunimtest.UI(t, w, "stage").OpenPopup(root, besideFrame(n), gunim.PopupOptions{Max: geom.Sz(200, 100)})
	run(2)
	pressBeside(p.Input, geom.Pt(100, 16), geom.Pt(100, -24))
	run(1)
	if n.Dragging() || n.Value() != 110 || ends != 1 {
		t.Fatalf("the field is at %v, dragging %v, after %d ends; want 110, still, after one", n.Value(), n.Dragging(), ends)
	}
	// A press that hasn't moved is no click either.
	pressBeside(p.Input, geom.Pt(100, 16), geom.Pt(100, 16))
	run(1)
	if n.typing || n.Dragging() {
		t.Fatalf("a press taken over typed %v, dragging %v", n.typing, n.Dragging())
	}
}

func TestAnotherNodesPressCallsOffADraggablesClick(t *testing.T) {
	clicks := 0
	d := NewDraggable(NewLabel("Card"), 1)
	d.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	w, run := stage(t, besideFrame(d))
	pressBeside(func(e any) { w.Input(e) }, geom.Pt(20, 16), geom.Pt(20, 16))
	run(1)
	if clicks != 0 {
		t.Fatal("a press taken over clicked the card")
	}
	click(w, 20, 16)
	run(1)
	if clicks != 1 {
		t.Fatalf("a click after it clicked the card %d times, want once", clicks)
	}
}
