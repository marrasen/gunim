package gunim

import (
	"math"
	"time"

	"github.com/marrasen/gunim/geom"
)

// A finger's fling goes as a phone's own lists go: Android's, and
// Chrome's on Android, which carries the same curve.
//
// The speed at the lift is read as Android's VelocityTracker reads it, by
// default: a second-degree polynomial fitted, by least squares with no
// weights, to the finger's samples over the last 100 ms, at most 20 of
// them, and its slope at the newest. A finger that stopped for longer than
// 40 ms has no speed. Each way is held within the fastest fling, and one
// slower than the slowest fling either way flings not at all.
//
// The fling then follows Android's spline (OverScroller): from a speed v,
// in physical pixels a second, on a screen of ppi pixels an inch,
//
//	c = 9.80665 m/s² × 39.37 in/m × ppi × 0.84
//	l = ln(0.35 v / (0.015 c))
//	time = e^(l / (D − 1)) s,  distance = 0.015 c e^(D l / (D − 1)) px,
//
// where D = ln 0.78 / ln 0.9, and the path along that distance in that
// time is the spline flingSpline tabulates. ppi is 160 for each unit of
// the screen's density, so a fling covers the same logical pixels at any
// density.
//
// Flicks in the same way add up, as Chrome's FlingBooster adds them: a
// finger that lands on a fling still going at 350 pixels a second or more,
// scrolls the same way within 50 ms of landing, keeps going at 150 pixels
// a second or more with no gap of 50 ms, and lifts within 50 ms of its
// last move at 350 pixels a second or more, flings on at its own speed
// plus the speed the fling before started at. The list stops under the
// finger all the same, so a tap stops it.
const (
	// speedHorizon is how far back a finger's samples count to its speed.
	speedHorizon = 100 * time.Millisecond
	// speedSamples is how many samples count, at most.
	speedSamples = 20
	// fingerStopped is a gap between samples, or before the lift, that
	// says the finger had stopped.
	fingerStopped = 40 * time.Millisecond
	// flingMin and flingMax are the slowest and the fastest fling, in
	// logical pixels a second, each way: Android's 50 dp and 8000 dp.
	flingMin = 50
	flingMax = 8000
	// boostMin is the least speed, in logical pixels a second, of a fling
	// running as a finger lands and of the fling that finger makes, for
	// the two to add up; boostDrag is the least speed of the finger's
	// moves between; boostGap the longest gap between those events.
	boostMin  = 350
	boostDrag = 150
	boostGap  = 50 * time.Millisecond
)

// The spline's constants, as Android's OverScroller has them.
const (
	splineInflexion = 0.35
	splineStart     = 0.5
	splineEnd       = 1.0
	splineFriction  = 0.015
	splineSamples   = 100
)

// splineDecel is D: ln 0.78 / ln 0.9.
var splineDecel = math.Log(0.78) / math.Log(0.9)

// flingSpline is the spline's distance, from 0 to 1, at each hundredth of
// its time.
var flingSpline = func() (pos [splineSamples + 1]float64) {
	const p1 = splineStart * splineInflexion
	const p2 = 1 - splineEnd*(1-splineInflexion)
	lo := 0.0
	for i := range splineSamples {
		alpha := float64(i) / splineSamples
		hi := 1.0
		var x, coef float64
		for {
			x = lo + (hi-lo)/2
			coef = 3 * x * (1 - x)
			tx := coef*((1-x)*p1+x*p2) + x*x*x
			if math.Abs(tx-alpha) < 1e-5 {
				break
			}
			if tx > alpha {
				hi = x
			} else {
				lo = x
			}
		}
		pos[i] = coef*((1-x)*splineStart+x) + x*x*x
	}
	pos[splineSamples] = 1
	return pos
}()

// splineAt returns how far along its distance, from 0 to 1, the spline
// is at u of its time, and its slope there.
func splineAt(u float64) (along, slope float64) {
	if u >= 1 {
		return 1, 0
	}
	i := int(splineSamples * max(u, 0))
	lo, hi := float64(i)/splineSamples, float64(i+1)/splineSamples
	slope = (flingSpline[i+1] - flingSpline[i]) / (hi - lo)
	return flingSpline[i] + (u-lo)*slope, slope
}

// splineFling returns how long a fling at speed v, in logical pixels a
// second, runs and how far it goes, in logical pixels, on a screen of
// density physical pixels to a logical one. The spline works in physical
// pixels, at 160 dpi a unit of density.
func splineFling(v, density float64) (dur time.Duration, dist float64) {
	if density <= 0 {
		density = 1
	}
	coef := 9.80665 * 39.37 * 160 * density * 0.84
	l := math.Log(splineInflexion * math.Abs(v) * density / (splineFriction * coef))
	secs := math.Exp(l / (splineDecel - 1))
	px := splineFriction * coef * math.Exp(splineDecel/(splineDecel-1)*l)
	return time.Duration(secs * float64(time.Second)), px / density
}

// touchFling is a scroll coasting on after the finger lifted, along
// Android's spline: v0 is its speed at the start, dir the unit way it
// goes, dist and dur how far and how long it goes, ran how long it has
// run and done how far it has gone. took is what took the finger's
// latest scroll, which its scrolls go to; nil where nothing did.
type touchFling struct {
	root *state
	at   geom.Point
	took *state
	// under is whether took lay under at when it was last seen, so that what
	// replaces it there takes the fling on; owed is a step held for a frame
	// while what replaces it is not yet laid out.
	under bool
	held  bool
	owed  geom.Point
	v0    geom.Point
	dir   geom.Point
	dist  float64
	dur   time.Duration
	ran   time.Duration
	done  float64
}

// newFling starts a fling at v from at, on a screen of density.
func newFling(root *state, at, v geom.Point, density float64) *touchFling {
	speed := math.Hypot(float64(v.X), float64(v.Y))
	dur, dist := splineFling(speed, density)
	return &touchFling{root: root, at: at, v0: v, dir: v.Mul(float32(1 / speed)), dist: dist, dur: dur}
}

// velocity returns how fast the fling goes now, in logical pixels a
// second.
func (f *touchFling) velocity() geom.Point {
	_, slope := splineAt(f.ran.Seconds() / f.dur.Seconds())
	return f.dir.Mul(float32(slope * f.dist / f.dur.Seconds()))
}

// step runs the fling on by dt, and returns how far it moved, and
// whether it runs on.
func (f *touchFling) step(dt time.Duration) (geom.Point, bool) {
	f.ran += dt
	along, _ := splineAt(f.ran.Seconds() / f.dur.Seconds())
	d := along*f.dist - f.done
	f.done = along * f.dist
	return f.dir.Mul(float32(d)), f.ran < f.dur && f.dist-f.done >= 0.1
}

// fingerSample is where a finger was, and when.
type fingerSample struct {
	at time.Time
	p  geom.Point
}

// speedTracker reads a finger's speed from its samples, as Android's
// VelocityTracker does by default (see above).
type speedTracker struct {
	s [speedSamples]fingerSample
	n int
}

// add notes the finger at p at t. A sample after a gap of fingerStopped
// starts afresh, and one within speedSpan of the newest counts not: a
// pixel of wobble as a finger lifts, a tenth of a millisecond after the
// move before, would read as a fling the other way.
func (k *speedTracker) add(t time.Time, p geom.Point) {
	if k.n > 0 {
		gap := t.Sub(k.s[k.n-1].at)
		switch {
		case gap > fingerStopped:
			k.n = 0
		case gap < speedSpan:
			return
		}
	}
	if k.n == len(k.s) {
		copy(k.s[:], k.s[1:])
		k.n--
	}
	k.s[k.n] = fingerSample{t, p}
	k.n++
}

// speed returns the finger's speed as it lifted at lift, in logical
// pixels a second: none where it had stopped by then.
func (k *speedTracker) speed(lift time.Time) geom.Point {
	if k.n < 2 || lift.Sub(k.s[k.n-1].at) > fingerStopped {
		return geom.Point{}
	}
	newest := k.s[k.n-1].at
	first := k.n - 1
	for first > 0 && newest.Sub(k.s[first-1].at) <= speedHorizon {
		first--
	}
	s := k.s[first:k.n]
	if len(s) < 2 {
		return geom.Point{}
	}
	return geom.Pt(float32(slopeAtNewest(s, func(p geom.Point) float32 { return p.X })),
		float32(slopeAtNewest(s, func(p geom.Point) float32 { return p.Y })))
}

// slopeAtNewest fits a polynomial of the second degree, or the first for
// two samples, to one axis of s by least squares, and returns its slope at
// the newest sample.
func slopeAtNewest(s []fingerSample, axis func(geom.Point) float32) float64 {
	newest := s[len(s)-1]
	o := float64(axis(newest.p))
	if len(s) == 2 {
		dt := newest.at.Sub(s[0].at).Seconds()
		if dt <= 0 {
			return 0
		}
		return (o - float64(axis(s[0].p))) / dt
	}
	var sx, sx2, sx3, sx4, sy, sxy, sx2y float64
	for _, m := range s {
		x := -newest.at.Sub(m.at).Seconds()
		y := float64(axis(m.p)) - o
		sx += x
		sx2 += x * x
		sx3 += x * x * x
		sx4 += x * x * x * x
		sy += y
		sxy += x * y
		sx2y += x * x * y
	}
	n := float64(len(s))
	sxx := sx2 - sx*sx/n
	sxy -= sx * sy / n
	sxx2 := sx3 - sx*sx2/n
	sx2y -= sx2 * sy / n
	sx2x2 := sx4 - sx2*sx2/n
	den := sxx*sx2x2 - sxx2*sxx2
	if den == 0 {
		return 0
	}
	return (sxy*sx2x2 - sx2y*sxx2) / den
}

// flingBoost follows a finger that landed on a running fling, for the
// fling it makes to add up with the one before: prev is the speed that
// one started at, cutoff the time the next of the finger's events must
// come by, and lastAt when it last moved, zero before it scrolls.
type flingBoost struct {
	prev   geom.Point
	cutoff time.Time
	lastAt time.Time
}

// dot is the dot product of a and b.
func dot(a, b geom.Point) float64 { return float64(a.X)*float64(b.X) + float64(a.Y)*float64(b.Y) }

// hypot is the length of p.
func hypot(p geom.Point) float64 { return math.Hypot(float64(p.X), float64(p.Y)) }

// boostOn starts a boost for a finger landing at t on fling f, running
// at its speed now: nil where it is too slow to add up.
func boostOn(f *touchFling, t time.Time) *flingBoost {
	if f == nil || t.IsZero() || hypot(f.velocity()) < boostMin {
		return nil
	}
	return &flingBoost{prev: f.v0, cutoff: t.Add(boostGap)}
}

// began notes the finger leaving the slop at t, and returns b, or nil
// where it came too late.
func (b *flingBoost) began(t time.Time) *flingBoost {
	if b == nil || t.After(b.cutoff) {
		return nil
	}
	b.cutoff = t.Add(boostGap)
	return b
}

// moved notes the finger scrolling by d at t, and returns b, or nil where
// the move came too late, went the other way or was too slow.
func (b *flingBoost) moved(d geom.Point, t time.Time) *flingBoost {
	if b == nil || t.After(b.cutoff) || dot(b.prev, d) <= 0 {
		return nil
	}
	if !b.lastAt.IsZero() {
		if dt := t.Sub(b.lastAt).Seconds(); dt >= 0.001 && hypot(d)/dt < boostDrag {
			return nil
		}
	}
	b.lastAt, b.cutoff = t, t.Add(boostGap)
	return b
}

// lifted returns the speed of a fling at v the finger made as it lifted
// at t: v, plus the speed the fling before started at where the two add
// up.
func (b *flingBoost) lifted(v geom.Point, t time.Time) geom.Point {
	if b == nil || t.After(b.cutoff) || dot(b.prev, v) <= 0 || hypot(v) < boostMin {
		return v
	}
	return v.Add(b.prev)
}
