//go:build linux || windows || darwin

package desktop

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/internal/glfw"
)

// A touchpad's frames of fingers come as fingers coming down, moving, those that did, and lifting where they were.
func TestATouchpadsFramesAreFingersDownMovingAndUp(t *testing.T) {
	was := map[int]geom.Point{}
	pad := geom.Sz(112, 66)
	var got []input.PadFinger
	frame := func(on ...glfw.PadFinger) {
		got = got[:0]
		padFingerEvents(was, on, pad, time.Time{}, func(e input.PadFinger) { got = append(got, e) })
	}
	frame(glfw.PadFinger{ID: 1, X: 10, Y: 20})
	if len(got) != 1 || got[0].Phase != input.FingerDown || got[0].Pos != geom.Pt(10, 20) || got[0].Pad != pad {
		t.Fatalf("a finger coming down gave %+v", got)
	}
	frame(glfw.PadFinger{ID: 1, X: 10, Y: 20}, glfw.PadFinger{ID: 2, X: 50, Y: 30})
	if len(got) != 1 || got[0].ID != 2 || got[0].Phase != input.FingerDown {
		t.Fatalf("a second finger coming down beside one standing still gave %+v", got)
	}
	frame(glfw.PadFinger{ID: 2, X: 55, Y: 30})
	if len(got) != 2 || got[0].ID != 1 || got[0].Phase != input.FingerUp || got[0].Pos != geom.Pt(10, 20) ||
		got[1].ID != 2 || got[1].Phase != input.FingerMove || got[1].Pos != geom.Pt(55, 30) {
		t.Fatalf("one finger lifting as the other moved gave %+v", got)
	}
	frame()
	if len(got) != 1 || got[0].ID != 2 || got[0].Phase != input.FingerUp || len(was) != 0 {
		t.Fatalf("the last finger lifting gave %+v, leaving %v", got, was)
	}
}
