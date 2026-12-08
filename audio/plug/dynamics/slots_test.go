package dynamics

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/gunimtest"
)

// Once a section in the middle of the panel leaves, as a child that removes itself does, the history, the meters,
// the other sections, Key's bolt, the trim pot and the tuner keep their places on every frame. Before the fix, the
// parts after it moved up a slot.
func TestAMiddleSectionLeavingLeavesTheRestInPlace(t *testing.T) {
	p := showing(t)
	if len(p.sections) < 3 {
		t.Fatalf("the panel has %d sections; want three or more to take one from the middle", len(p.sections))
	}
	w, u := gunimtest.Show(t, Descriptor.ViewSize, p)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	stay := make([]gunim.Node, 0, 6+len(p.sections))
	stay = append(stay, p.hist, p.gr, p.out, p.key, p.zero, p.tuner.Button, p.tuner.Card)
	for i, s := range p.sections {
		if i != 1 {
			stay = append(stay, s)
		}
	}
	gunimtest.KeepsPlaces(t, w, u, p.sections[1], stay...)
}
