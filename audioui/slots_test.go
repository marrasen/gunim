package audioui

import (
	"testing"

	"github.com/marrasen/gunim/audio/calibrate"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// Once the row of steps leaves, as a child that removes itself does, the calibrator's other parts keep their places
// on every frame. Before the fix, each after it moved up a slot and was laid out as the part before it.
func TestTheStepsLeavingLeaveTheRestInPlace(t *testing.T) {
	s := newCalStage(t, geom.Sz(480, 640), calibrate.Options{})
	s.run(30)
	k := s.k
	gunimtest.KeepsPlaces(t, s.w, gunimtest.UI(t, s.w, "cal"), k.steps,
		k.target, k.wrapped[0], k.wrapped[1], k.result, k.again, k.accept)
}
