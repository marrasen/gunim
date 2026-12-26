package android

import (
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/input"
)

// backProgressEvent turns what GunimBack.java sends of the back gesture into the driver's event: phase and edge as
// input.BackPhase and input.BackEdge number them, with what lies outside them called off and edgeless.
func backProgressEvent(phase, edge int, progress float32, at time.Time) driver.BackProgress {
	p := input.BackCancelled
	switch phase {
	case 0:
		p = input.BackStarted
	case 1:
		p = input.BackMoved
	}
	e := input.BackEdgeNone
	switch edge {
	case 1:
		e = input.BackEdgeLeft
	case 2:
		e = input.BackEdgeRight
	}
	if progress != progress || progress < 0 {
		// NaN, or less than nothing.
		progress = 0
	}
	return driver.BackProgress{Progress: min(progress, 1), Edge: e, Phase: p, Time: at}
}
