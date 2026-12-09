package braid

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/gunimtest"
)

// Once the first lane's pan knob leaves, as a child that removes itself does, the other controls keep their places on
// every frame. Before the fix, each after it moved up a slot.
func TestAKnobLeavingLeavesTheRestInPlace(t *testing.T) {
	p, ok := showing(t).(*panel)
	if !ok {
		t.Fatal("the window's view is of another type")
	}
	w, u := gunimtest.Show(t, Descriptor.ViewSize, p)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	gunimtest.KeepsPlaces(t, w, u, p.pan[0], p.invert[0], p.invert[1], p.pan[1], p.mono, p.gain)
}
