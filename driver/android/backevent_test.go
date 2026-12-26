package android

import (
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/input"
)

// What GunimBack.java sends of the back gesture becomes the driver's event, numbered as the input package numbers its
// phases and edges, held between 0 and 1, and called off for a phase it does not know.
func TestTheBackGestureFromJavaBecomesTheDriversEvent(t *testing.T) {
	at := time.Unix(100, 0)
	for _, c := range []struct {
		phase, edge int
		progress    float32
		want        driver.BackProgress
	}{
		{0, 1, 0, driver.BackProgress{Phase: input.BackStarted, Edge: input.BackEdgeLeft, Time: at}},
		{1, 2, 0.4, driver.BackProgress{Progress: 0.4, Phase: input.BackMoved, Edge: input.BackEdgeRight, Time: at}},
		{1, 0, 1.5, driver.BackProgress{Progress: 1, Phase: input.BackMoved, Edge: input.BackEdgeNone, Time: at}},
		{2, 1, 0, driver.BackProgress{Phase: input.BackCancelled, Edge: input.BackEdgeLeft, Time: at}},
		{7, 9, float32(math.NaN()), driver.BackProgress{Phase: input.BackCancelled, Edge: input.BackEdgeNone, Time: at}},
		{1, 1, -0.2, driver.BackProgress{Phase: input.BackMoved, Edge: input.BackEdgeLeft, Time: at}},
	} {
		if got := backProgressEvent(c.phase, c.edge, c.progress, at); got != c.want {
			t.Errorf("phase %d, edge %d, progress %v: got %+v, want %+v", c.phase, c.edge, c.progress, got, c.want)
		}
	}
	// The numbers GunimBack.java sends are those of the input package.
	if input.BackStarted != 0 || input.BackMoved != 1 || input.BackCancelled != 2 ||
		input.BackEdgeNone != 0 || input.BackEdgeLeft != 1 || input.BackEdgeRight != 2 {
		t.Fatal("the input package numbers its back phases or edges otherwise than GunimBack.java does")
	}
}
