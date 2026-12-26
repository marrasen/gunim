//go:build linux && !android

package midi

import "time"

// skewTries is how often skewOf reads the queue at most, and skewGood how close together the readings of the clock
// round one must be for it to stop.
const (
	skewTries = 8
	skewGood  = 20 * time.Microsecond
)

// skewOf measures how far the queue's time, counted from base, has fallen behind the clock's, in nanoseconds: now reads
// the clock, and queued the queue. The queue is read between two readings of the clock, and taken as read half way
// between them, so a thread held up there would have the time wrong by up to half of how long it was held. It reads
// again until the clock's two are close, and goes by the closest it had. It reports false where the queue can't be read.
func skewOf(base time.Time, now func() time.Time, queued func() (int64, bool)) (skew int64, ok bool) {
	var best time.Duration
	for range skewTries {
		before := now()
		q, read := queued()
		if !read {
			break
		}
		took := now().Sub(before)
		if !ok || took < best {
			skew, best, ok = int64(before.Sub(base)+took/2)-q, took, true
		}
		if best <= skewGood {
			break
		}
	}
	return skew, ok
}
