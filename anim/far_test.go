package anim

import (
	"testing"
	"time"
)

// A spring far from zero comes to rest too. A float32 holds a place far down a long list only to a hundredth of a
// pixel, so a spring's last small steps round away: it stood still a hair from its target, still going, and the window
// drew frames for as long as it showed.
func TestASpringFarFromZeroComesToRest(t *testing.T) {
	t.Parallel()
	for _, sp := range []Spring{Snappy, Gentle, Bouncy, {Response: 1.2, Damping: 1}, {Response: 0.45, Damping: 1.6}} {
		for _, hz := range []int{30, 60, 90, 120, 240} {
			for _, to := range []float32{0, 900, 86576.99, -86576.99, 400000, 4000000} {
				for _, from := range []float32{0.02, 0.3, -1, 7, 60, -900} {
					for _, v := range []float32{0, 3, -2500} {
						a := NewFloat(to + from)
						a.state[0].Velocity = v
						a.Retarget(to, sp)
						dt := time.Second / time.Duration(hz)
						n := 0
						for a.Step(dt) {
							n++
							if n > 15*hz {
								s := a.state[0]
								t.Fatalf("%+v at %d Hz from %g off %g at speed %g: still going after 15 s, %g off at speed %g",
									sp, hz, from, to, v, s.Position-s.To, s.Velocity)
							}
						}
						if a.Value() != to {
							t.Fatalf("%+v came to rest at %g, not %g", sp, a.Value(), to)
						}
					}
				}
			}
		}
	}
}
