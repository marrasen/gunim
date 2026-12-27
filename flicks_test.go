package gunim

import (
	"fmt"
	"math"
	"os"
	"testing"
	"time"

	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// The flicks below are a finger on a phone's screen: it lands, speeds up
// smoothly to its top speed and lifts at it, as a flick does. The screen
// samples it every samplePeriod, and Android hands the samples over in
// batches, one a frame at frameRate.
const (
	samplePeriod = time.Second / 240
	framePeriod  = time.Second / 120
)

// flick is a recorded flick: how fast the finger went at its lift, in
// logical pixels a second up the screen, how long it sped up for, and how
// long after its lift the next flick of a run lands.
type flick struct {
	name string
	top  float64
	rise time.Duration
	gap  time.Duration
}

// sample is where the finger was, rise in, and when.
type flickSample struct {
	at time.Duration
	y  float64
}

// samples returns f's samples, from its landing to its last before the
// lift, and the lift's own time: the finger's speed is top*(1-cos(pi
// t/rise))/2, top at the lift.
func (f flick) samples() (s []flickSample, lift time.Duration) {
	rise := f.rise.Seconds()
	y := func(t float64) float64 { return f.top / 2 * (t - rise/math.Pi*math.Sin(math.Pi*t/rise)) }
	for at := time.Duration(0); at <= f.rise; at += samplePeriod {
		s = append(s, flickSample{at, y(at.Seconds())})
	}
	return s, s[len(s)-1].at + time.Millisecond
}

// flickResult is what came of a flick: the fling's first speed, the
// distance it went after the lift and how long it ran, in logical pixels,
// pixels a second and time.
type flickResult struct {
	speed, dist float64
	time        time.Duration
}

// flingRecorder records the fling's scrolls, frame by frame.
type flingRecorder struct {
	recorder
	fling float64
	last  int
	frame int
}

func (r *flingRecorder) Handle(e input.Event, u *UI) bool {
	if s, ok := e.(input.Scroll); ok && s.Fling {
		r.fling += math.Abs(float64(s.Delta.Y))
		r.last = r.frame
	}
	return r.recorder.Handle(e, u)
}

// runFlicks sends the flicks one after the other through a window at
// zoom, each landing gap after the last lifted, at 120 frames a second,
// each frame taking what was sampled before it: every sample, or, as the
// driver did before, the newest only, stamped with the frame's time. It
// returns what came of the last.
func runFlicks(t *testing.T, zoom float32, newestOnly bool, flicks ...flick) flickResult {
	t.Helper()
	r := &flingRecorder{}
	dw := driver.Offscreen(geom.Sz(400*zoom, 800*zoom))
	dw.SetZoom(zoom)
	w := newWindow(dw, nil)
	w.ui.Insert(w.ui.Root(), r)
	w.Frame(framePeriod)
	finger := func(ev any) { w.Input(ev) }
	var res flickResult
	for _, f := range flicks {
		s, lift := f.samples()
		base := w.clock
		at := base.Add
		x := float32(150)
		y0 := float64(600)
		finger(input.PointerDown{Pos: geom.Pt(x, float32(y0)), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at(0)})
		next := 1
		for end := framePeriod; ; end += framePeriod {
			var batch []flickSample
			for next < len(s) && s[next].at <= end {
				batch = append(batch, s[next])
				next++
			}
			if newestOnly && len(batch) > 0 {
				batch = []flickSample{{end, batch[len(batch)-1].y}}
			}
			for _, b := range batch {
				finger(input.PointerMove{Pos: geom.Pt(x, float32(y0-b.y)), Touch: true, Time: at(b.at)})
			}
			if lift <= end {
				liftAt := lift
				if newestOnly {
					liftAt = end
				}
				finger(input.PointerUp{Pos: geom.Pt(x, float32(y0-s[len(s)-1].y)), Button: input.ButtonPrimary, Touch: true, Time: at(liftAt)})
				break
			}
			r.frame++
			w.Frame(framePeriod)
		}
		res = flickResult{speed: startSpeed(w.ui)}
		r.fling, r.last = 0, r.frame
		first := r.frame
		frames := int(f.gap / framePeriod)
		if f.gap == 0 {
			frames = 1200
		}
		for range frames {
			r.frame++
			w.Frame(framePeriod)
		}
		res.dist = r.fling
		res.time = time.Duration(r.last-first) * framePeriod
	}
	return res
}

var (
	slowFlick   = flick{name: "slow", top: 400, rise: 200 * time.Millisecond}
	mediumFlick = flick{name: "medium", top: 1500, rise: 120 * time.Millisecond}
	fastFlick   = flick{name: "fast", top: 5000, rise: 80 * time.Millisecond}
	wildFlick   = flick{name: "past the top", top: 12000, rise: 60 * time.Millisecond}
	runFlick    = flick{name: "one of three", top: 3000, rise: 80 * time.Millisecond, gap: 150 * time.Millisecond}
)

// androidFlick works out what Android makes of f, from its own formulas
// as written in VelocityTracker (LSQ2) and OverScroller, apart from the
// code under test: the finger's speed as it lifts, read from all its
// samples, and the fling's distance and time, on a screen of density.
func androidFlick(f flick, density float64) flickResult {
	s, lift := f.samples()
	newest := s[len(s)-1]
	if lift-newest.at > 40*time.Millisecond {
		return flickResult{}
	}
	// A second-degree polynomial through the samples of the last 100 ms,
	// at most 20, by least squares: the normal equations, solved by
	// Cramer's rule, and the slope at the newest.
	var m [3][3]float64
	var r [3]float64
	n := 0
	for i := len(s) - 1; i >= 0 && n < 20 && newest.at-s[i].at <= 100*time.Millisecond; i-- {
		x := (s[i].at - newest.at).Seconds()
		p := [3]float64{1, x, x * x}
		for a := range 3 {
			for b := range 3 {
				m[a][b] += p[a] * p[b]
			}
			r[a] += p[a] * s[i].y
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
		return flickResult{speed: v}
	}
	// The spline's distance and time, in physical pixels at 160 dpi a
	// unit of density.
	vp := v * density
	ppi := 160 * density
	coef := 9.80665 * 39.37 * ppi * 0.84
	decel := math.Log(0.78) / math.Log(0.9)
	l := math.Log(0.35 * vp / (0.015 * coef))
	secs := math.Exp(l / (decel - 1))
	dist := 0.015 * coef * math.Exp(decel/(decel-1)*l)
	return flickResult{speed: v, dist: dist / density, time: time.Duration(secs * float64(time.Second))}
}

// TestFlickTable prints what the recorded flicks come to, with
// GUNIM_FLICK_TABLE set: by Android's formulas, and through gunim, its
// driver handing over every sample or, as before, only a frame's newest.
func TestFlickTable(t *testing.T) {
	if os.Getenv("GUNIM_FLICK_TABLE") == "" {
		t.Skip("GUNIM_FLICK_TABLE not set")
	}
	ms := func(d time.Duration) float64 { return float64(d.Microseconds()) / 1000 }
	row := func(name string, top float64, a, g, n flickResult) {
		fmt.Printf("| %s | %.0f | %.0f / %.0f / %.0f ms | %.0f / %.0f / %.0f ms | %.0f / %.0f / %.0f ms |\n", name, top,
			a.speed, a.dist, ms(a.time), g.speed, g.dist, ms(g.time), n.speed, n.dist, ms(n.time))
	}
	for _, f := range []flick{slowFlick, mediumFlick, fastFlick, wildFlick} {
		row(f.name, f.top, androidFlick(f, 2.625), runFlicks(t, 1, false, f), runFlicks(t, 1, true, f))
	}
	last := runFlick
	last.gap = 0
	one := androidFlick(runFlick, 2.625)
	three := one
	three.speed *= 3
	three.time, three.dist = splineFling(three.speed, 2.625)
	row("three in a row", runFlick.top, three, runFlicks(t, 1, false, runFlick, runFlick, last), runFlicks(t, 1, true, runFlick, runFlick, last))
}

// startSpeed is the speed the fling in u started at, in logical pixels a
// second: none where none runs.
func startSpeed(u *UI) float64 {
	if u.fling == nil {
		return 0
	}
	return hypot(u.fling.v0)
}

// flickNear reports whether got is within frac of want.
func flickNear(got, want, frac float64) bool { return math.Abs(got-want) <= frac*math.Abs(want) }

// The recorded flicks fling as Android's formulas say: the speed read from
// every sample the screen took, and the spline's distance and time, a fast
// flick going much further for its speed than a slow one.
func TestRecordedFlicksFlingAsAndroidsListsDo(t *testing.T) {
	for _, f := range []flick{slowFlick, mediumFlick, fastFlick, wildFlick} {
		want, got := androidFlick(f, 2.625), runFlicks(t, 1, false, f)
		if !flickNear(got.speed, want.speed, 0.005) || !flickNear(got.dist, want.dist, 0.01) ||
			(got.time-want.time).Abs() > 3*framePeriod {
			t.Errorf("%s: flung at %.0f px/s, %.0f px in %v; Android: %.0f px/s, %.0f px in %v", f.name,
				got.speed, got.dist, got.time, want.speed, want.dist, want.time)
		}
	}
	// A screen that hands over only each frame's newest sample, at the
	// frame's time, reads much the same.
	for _, f := range []flick{slowFlick, mediumFlick, fastFlick} {
		if want, got := androidFlick(f, 1), runFlicks(t, 1, true, f); !flickNear(got.speed, want.speed, 0.1) {
			t.Errorf("%s, newest samples only: flung at %.0f px/s, want about %.0f", f.name, got.speed, want.speed)
		}
	}
	slow, fast := runFlicks(t, 1, false, mediumFlick), runFlicks(t, 1, false, fastFlick)
	if fast.dist/fast.speed < 2*slow.dist/slow.speed {
		t.Errorf("a fast flick went %.2f s worth of its speed, a medium one %.2f: want the fast one much further",
			fast.dist/fast.speed, slow.dist/slow.speed)
	}
}

// Flicks the same way, each landing on the fling before while it still
// runs, add up as Chrome's do: each flings on at its own speed plus the
// speed the one before started at.
func TestFlicksTheSameWayAddUp(t *testing.T) {
	one := runFlicks(t, 1, false, flick{name: "one", top: runFlick.top, rise: runFlick.rise})
	last := runFlick
	last.gap = 0
	three := runFlicks(t, 1, false, runFlick, runFlick, last)
	if !flickNear(three.speed, 3*one.speed, 0.01) {
		t.Errorf("the third of three flicks flung at %.0f px/s, want three times one's %.0f", three.speed, one.speed)
	}
	// A flick the other way stops the fling and goes its own way at its
	// own speed.
	back := last
	back.top = -back.top
	if got := runFlicks(t, 1, false, runFlick, back); !flickNear(got.speed, one.speed, 0.01) {
		t.Errorf("a flick back flung at %.0f px/s, want its own %.0f", got.speed, one.speed)
	}
	// A slow drag adds nothing, nor does a flick landing after the fling
	// has slowed below 350 px/s.
	slow := slowFlick
	if got, want := runFlicks(t, 1, false, runFlick, slow), runFlicks(t, 1, false, slow); !flickNear(got.speed, want.speed, 0.01) {
		t.Errorf("a slow flick after a fast one flung at %.0f px/s, want its own %.0f", got.speed, want.speed)
	}
	late := runFlick
	late.gap = 1500 * time.Millisecond
	if got := runFlicks(t, 1, false, late, last); !flickNear(got.speed, one.speed, 0.01) {
		t.Errorf("a flick on a fling nearly run out flung at %.0f px/s, want its own %.0f", got.speed, one.speed)
	}
}

// A tap on a running fling stops it, and the flick after the tap adds
// nothing to the fling the tap stopped.
func TestATapStopsAFlingAndAddsNothing(t *testing.T) {
	flickOn := func(w *Window, finger func(any)) float64 {
		swipe(finger, geom.Pt(100, 300), geom.Pt(100, 200), 5, w.clock, 0)
		return startSpeed(w.ui)
	}
	alone := func() float64 { w, finger := touchStage(t, &recorder{}); return flickOn(w, finger) }()
	r := &flingRecorder{}
	w, finger := touchStage(t, r)
	flickOn(w, finger)
	for range 5 {
		w.Frame(framePeriod)
	}
	if w.ui.fling == nil {
		t.Fatal("the flick made no fling")
	}
	at := w.clock
	finger(input.PointerDown{Pos: geom.Pt(100, 300), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	finger(input.PointerUp{Pos: geom.Pt(100, 300), Button: input.ButtonPrimary, Touch: true, Time: at.Add(30 * time.Millisecond)})
	r.fling = 0
	w.Frame(framePeriod)
	if w.ui.fling != nil || r.fling != 0 {
		t.Fatal("the fling went on after a tap")
	}
	if got := flickOn(w, finger); !flickNear(got, alone, 0.001) {
		t.Fatalf("the flick after a tap flung at %.0f px/s, want its own %.0f", got, alone)
	}
}

// The speed at the lift goes by the samples' own times: a lift just after
// the last move flings at the finger's speed, and one 40 ms or more after
// it, the finger having stopped, flings not.
func TestTheSpeedAtTheLiftGoesByTheSamplesTimes(t *testing.T) {
	lift := func(after time.Duration) float64 {
		w, finger := touchStage(t, &recorder{})
		at := w.clock
		finger(input.PointerDown{Pos: geom.Pt(100, 380), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
		y := float32(380)
		for range 12 {
			at = at.Add(samplePeriod)
			y -= 10 // 2400 px/s
			finger(input.PointerMove{Pos: geom.Pt(100, y), Touch: true, Time: at})
		}
		finger(input.PointerUp{Pos: geom.Pt(100, y), Button: input.ButtonPrimary, Touch: true, Time: at.Add(after)})
		return startSpeed(w.ui)
	}
	if got := lift(500 * time.Microsecond); !flickNear(got, 2400, 0.001) {
		t.Errorf("lifted just after its last move, the finger flung at %.0f px/s, want 2400", got)
	}
	if got := lift(39 * time.Millisecond); !flickNear(got, 2400, 0.001) {
		t.Errorf("lifted 39 ms after its last move, the finger flung at %.0f px/s, want 2400", got)
	}
	if got := lift(41 * time.Millisecond); got != 0 {
		t.Errorf("lifted 41 ms after its last move, the finger flung at %.0f px/s, want none", got)
	}
}

// A fling is no slower than 50 px/s, nor faster than 8000, each way.
func TestAFlingsSpeedHasAFloorAndACeiling(t *testing.T) {
	if got := runFlicks(t, 1, false, flick{name: "crawl", top: 45, rise: 400 * time.Millisecond}); got.speed != 0 {
		t.Errorf("a finger lifting at 45 px/s flung at %.0f", got.speed)
	}
	if got := runFlicks(t, 1, false, wildFlick); got.speed != 8000 {
		t.Errorf("a finger lifting at 12000 px/s flung at %.0f, want 8000", got.speed)
	}
}

// The spline works in physical pixels, at 160 dpi a unit of density, so a
// fling at a speed in logical pixels goes as far in logical pixels, and as
// long, at any density.
func TestAFlingGoesAsFarAtAnyDensity(t *testing.T) {
	one := runFlicks(t, 1, false, fastFlick)
	for _, d := range []float32{2, 2.625, 3.5} {
		got := runFlicks(t, d, false, fastFlick)
		want := androidFlick(fastFlick, float64(d))
		if !flickNear(got.dist, one.dist, 0.001) || !flickNear(got.dist, want.dist, 0.01) || got.time != one.time {
			t.Errorf("at density %v a fast flick went %.0f px in %v; at 1, %.0f px in %v", d, got.dist, got.time, one.dist, one.time)
		}
	}
	// In physical pixels: Android's own numbers for 4000 dp/s at 420 dpi.
	dur, dist := splineFling(4000, 2.625)
	if px := dist * 2.625; !flickNear(px, 5662, 0.001) || (dur-1541*time.Millisecond).Abs() > time.Millisecond {
		t.Errorf("4000 dp/s at density 2.625 flings %.0f physical px in %v, want 5662 in 1.541s", px, dur)
	}
}

// A finger that leaves the slop scrolls on at once by as far as it went
// past it: none of a quick flick's first move is lost.
func TestAScrollTakesTheMovePastTheSlop(t *testing.T) {
	r := &recorder{}
	w, finger := touchStage(t, r)
	at := w.clock
	finger(input.PointerDown{Pos: geom.Pt(100, 300), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	finger(input.PointerMove{Pos: geom.Pt(100, 270), Touch: true, Time: at.Add(8 * time.Millisecond)})
	if sum, _ := scrolled(r); sum != geom.Pt(0, -22) {
		t.Fatalf("a first move of 30 scrolled %v, want 22 up: all past the slop of 8", sum)
	}
}

// A frame of a fling costs next to nothing, and makes no garbage.
func TestAFlingsFrameAllocatesNothing(t *testing.T) {
	f := newFling(nil, geom.Point{}, geom.Pt(0, -6000), 2.625)
	if n := testing.AllocsPerRun(100, func() { f.step(framePeriod / 100) }); n != 0 {
		t.Fatalf("a fling's step made %v allocations", n)
	}
}

func BenchmarkFlingStep(b *testing.B) {
	f := newFling(nil, geom.Point{}, geom.Pt(0, -6000), 2.625)
	for b.Loop() {
		f.ran = 0
		f.step(framePeriod)
	}
}

// A finger that lands on a fling keeps its chance to add up only while it
// scrolls on the same way, quickly, with no gap of 50 ms.
func TestAFlickAddsUpOnlyAsChromesDo(t *testing.T) {
	t0 := time.Now()
	ms := func(n int) time.Time { return t0.Add(time.Duration(n) * time.Millisecond) }
	up := geom.Pt(0, -3000)
	fresh := func() *flingBoost {
		f := newFling(nil, geom.Point{}, up, 1)
		return boostOn(f, ms(0)).began(ms(20)).moved(geom.Pt(0, -20), ms(28))
	}
	for _, c := range []struct {
		name  string
		boost func() *flingBoost
		lift  time.Time
		adds  bool
	}{
		{"on the same way", fresh, ms(40), true},
		{"after a move back", func() *flingBoost { return fresh().moved(geom.Pt(0, 5), ms(36)) }, ms(40), false},
		{"after a slow move", func() *flingBoost { return fresh().moved(geom.Pt(0, -1), ms(36)) }, ms(40), false},
		{"lifting 50 ms late", fresh, ms(79), false},
		{"leaving the slop late", func() *flingBoost {
			return boostOn(newFling(nil, geom.Point{}, up, 1), ms(0)).began(ms(51))
		}, ms(60), false},
	} {
		if got := c.boost().lifted(up, c.lift); (got != up) != c.adds {
			t.Errorf("%s: a flick at %v flung at %v", c.name, up, got)
		}
	}
	// A fling slowed below 350 px/s takes none.
	f := newFling(nil, geom.Point{}, up, 1)
	f.ran = f.dur - 10*time.Millisecond
	if boostOn(f, ms(0)) != nil {
		t.Errorf("a fling at %v px/s took a boost", hypot(f.velocity()))
	}
}
