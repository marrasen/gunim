package eq

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/gunimtest"
)

// Once the band's row, an early child of the view, leaves, as a child that removes itself does, the parts after it
// keep their places on every frame. Before the fix, each moved up a slot and was laid out as the part before it.
func TestTheRowLeavingLeavesTheRestInPlace(t *testing.T) {
	v, ok := showing(t).(*full)
	if !ok {
		t.Fatal("the window's view is of another type")
	}
	w, u := gunimtest.Show(t, Descriptor.ViewSize, v)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	stay := make([]gunim.Node, 0, 9+len(v.knobs))
	stay = append(stay, v.panel, v.scroll, v.bar, v.views, v.match, v.stop, v.target, v.tuner.Button, v.tuner.Card)
	for _, k := range v.knobs {
		stay = append(stay, k)
	}
	gunimtest.KeepsPlaces(t, w, u, v.row, stay...)
}
