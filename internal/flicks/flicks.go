// Package flicks holds a finger's flicks on a phone's screen, sampled as
// the screen samples them, and what Android makes of each by its own
// formulas, for tests that compare gunim's flings with Android's.
package flicks

import (
	"math"
	"time"
)

// The screen samples a finger every SamplePeriod, and Android hands the
// samples over in batches, one a frame every FramePeriod.
const (
	SamplePeriod = time.Second / 240
	FramePeriod  = time.Second / 120
)

// A Flick is a finger that lands, speeds up smoothly to Top, in logical
// pixels a second up the screen, over Rise, and lifts at it, as a flick
// does. Gap is how long after its lift the next flick of a run lands.
type Flick struct {
	Name string
	Top  float64
	Rise time.Duration
	Gap  time.Duration
}

// The flicks the tests run.
var (
	Slow   = Flick{Name: "slow", Top: 400, Rise: 200 * time.Millisecond}
	Medium = Flick{Name: "medium", Top: 1500, Rise: 120 * time.Millisecond}
	Fast   = Flick{Name: "fast", Top: 5000, Rise: 80 * time.Millisecond}
	Wild   = Flick{Name: "past the top", Top: 12000, Rise: 60 * time.Millisecond}
	Run    = Flick{Name: "one of three", Top: 3000, Rise: 80 * time.Millisecond, Gap: 150 * time.Millisecond}
)

// A Sample is how far up the finger was, At in.
type Sample struct {
	At time.Duration
	Y  float64
}

// Samples returns f's samples, from its landing to its last before the
// lift, and the lift's own time, a millisecond after: the finger's speed
// is Top*(1-cos(pi t/Rise))/2.
func (f Flick) Samples() (s []Sample, lift time.Duration) {
	rise := f.Rise.Seconds()
	y := func(t float64) float64 { return f.Top / 2 * (t - rise/math.Pi*math.Sin(math.Pi*t/rise)) }
	for at := time.Duration(0); at <= f.Rise; at += SamplePeriod {
		s = append(s, Sample{at, y(at.Seconds())})
	}
	return s, s[len(s)-1].At + time.Millisecond
}

// A Result is what came of a flick: the fling's first speed, in logical
// pixels a second, how far it went after the lift, in logical pixels, and
// how long it ran.
type Result struct {
	Speed, Dist float64
	Time        time.Duration
}

// Android works out what Android makes of f, from its own formulas as
// written in VelocityTracker (LSQ2) and OverScroller: the finger's speed
// as it lifts, read from all its samples, and the fling's distance and
// time, on a screen of density.
func Android(f Flick, density float64) Result {
	s, lift := f.Samples()
	newest := s[len(s)-1]
	if lift-newest.At > 40*time.Millisecond {
		return Result{}
	}
	// A second-degree polynomial through the samples of the last 100 ms,
	// at most 20, by least squares: the normal equations, solved by
	// Cramer's rule, and the slope at the newest.
	var m [3][3]float64
	var r [3]float64
	n := 0
	for i := len(s) - 1; i >= 0 && n < 20 && newest.At-s[i].At <= 100*time.Millisecond; i-- {
		x := (s[i].At - newest.At).Seconds()
		p := [3]float64{1, x, x * x}
		for a := range 3 {
			for b := range 3 {
				m[a][b] += p[a] * p[b]
			}
			r[a] += p[a] * s[i].Y
		}
		n++
	}
	det := func(m [3][3]float64) float64 {
		return m[0][0]*(m[1][1]*m[2][2]-m[1][2]*m[2][1]) - m[0][1]*(m[1][0]*m[2][2]-m[1][2]*m[2][0]) +
			m[0][2]*(m[1][0]*m[2][1]-m[1][1]*m[2][0])
	}
	m1 := m
	for a := range 3 {
		m1[a][1] = r[a]
	}
	v := min(det(m1)/det(m), 8000)
	if v <= 50 {
		return Result{Speed: v}
	}
	dur, dist := Spline(v, density)
	return Result{Speed: v, Dist: dist, Time: dur}
}

// Spline returns how long Android's fling at v, in logical pixels a
// second, runs and how far it goes, in logical pixels: its spline worked
// in physical pixels, at 160 dpi a unit of density.
func Spline(v, density float64) (dur time.Duration, dist float64) {
	vp := v * density
	ppi := 160 * density
	coef := 9.80665 * 39.37 * ppi * 0.84
	decel := math.Log(0.78) / math.Log(0.9)
	l := math.Log(0.35 * vp / (0.015 * coef))
	secs := math.Exp(l / (decel - 1))
	px := 0.015 * coef * math.Exp(decel/(decel-1)*l)
	return time.Duration(secs * float64(time.Second)), px / density
}
