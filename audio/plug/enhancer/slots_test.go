package enhancer

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/gunimtest"
)

// Once a section in the middle of the panel leaves, as a child that removes itself does, the display, the curve, the
// output, the other sections and the tuner keep their places on every frame. Before the fix, the parts after it
// moved up a slot.
func TestAMiddleSectionLeavingLeavesTheRestInPlace(t *testing.T) {
	p, ok := showing(t).(*panel)
	if !ok {
		t.Fatal("the window's view is of another type")
	}
	if len(p.sections) < 3 {
		t.Fatalf("the panel has %d sections; want three or more to take one from the middle", len(p.sections))
	}
	w, u := gunimtest.Show(t, Descriptor.ViewSize, p)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	stay := make([]gunim.Node, 0, 5+len(p.sections))
	stay = append(stay, p.disp, p.curve, p.output, p.tuner.Button, p.tuner.Card)
	for i, s := range p.sections {
		if i != 1 {
			stay = append(stay, s)
		}
	}
	gunimtest.KeepsPlaces(t, w, u, p.sections[1], stay...)
}
