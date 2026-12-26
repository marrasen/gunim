//go:build linux && !android

package midi

import (
	"testing"
	"time"
)

// A thread held up as it measures the queue against the clock measures again, so the queue's time stays right: off by
// half of how long it was held, every message for the second after would leave, or be stamped, that much off.
func TestTheQueuesTimeIsRightThoughMeasuringItIsHeldUp(t *testing.T) {
	const behind = 3 * time.Millisecond
	for _, tt := range []struct {
		name string
		held []time.Duration // after the queue is read, by the reading
		off  time.Duration   // the most it may be off
	}{
		{"not held up", nil, 0},
		{"held up once", []time.Duration{900 * time.Microsecond}, 0},
		{"held up at all but one", []time.Duration{5e6, 5e6, 5e6, 5e6, 5e6, 0, 5e6, 5e6}, 0},
		{"held up at every one", []time.Duration{5e6, 4e6, 3e6, 60e3, 2e6, 5e6, 5e6, 5e6, 5e6}, 30 * time.Microsecond},
	} {
		base := time.Now()
		clock := base.Add(time.Minute)
		reads := 0
		skew, ok := skewOf(base, func() time.Time { return clock }, func() (int64, bool) {
			clock = clock.Add(time.Microsecond)
			q := int64(clock.Sub(base) - behind)
			clock = clock.Add(time.Microsecond)
			if reads < len(tt.held) {
				clock = clock.Add(tt.held[reads])
			}
			reads++
			return q, true
		})
		if off := (time.Duration(skew) - behind).Abs(); !ok || off > tt.off {
			t.Errorf("%s: %v behind, read %d times, want %v within %v", tt.name, time.Duration(skew), reads, behind, tt.off)
		}
	}
	if _, ok := skewOf(time.Now(), time.Now, func() (int64, bool) { return 0, false }); ok {
		t.Error("a queue that can't be read gave a time")
	}
}
