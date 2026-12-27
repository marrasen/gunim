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
	"github.com/marrasen/gunim/internal/flicks"
)

const (
	samplePeriod = flicks.SamplePeriod
	framePeriod  = flicks.FramePeriod
)

type (
	flick       = flicks.Flick
	flickSample = flicks.Sample
	flickResult = flicks.Result
)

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
func runFlicks(t *testing.T, zoom float32, newestOnly bool, run ...flick) flickResult {
	t.Helper()
	r := &flingRecorder{}
	dw := driver.Offscreen(geom.Sz(400*zoom, 800*zoom))
	dw.SetZoom(zoom)
	w := newWindow(dw, nil)
	w.ui.Insert(w.ui.Root(), r)
	w.Frame(framePeriod)
	finger := func(ev any) { w.Input(ev) }
	var res flickResult
	for _, f := range run {
		s, lift := f.Samples()
		base := w.clock
		at := base.Add
		x := float32(150)
		y0 := float64(600)
		finger(input.PointerDown{Pos: geom.Pt(x, float32(y0)), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at(0)})
		next := 1
		for end := framePeriod; ; end += framePeriod {
			var batch []flickSample
			for next < len(s) && s[next].At <= end {
				batch = append(batch, s[next])
				next++
			}
			if newestOnly && len(batch) > 0 {
				batch = []flickSample{{At: end, Y: batch[len(batch)-1].Y}}
			}
			for _, b := range batch {
				finger(input.PointerMove{Pos: geom.Pt(x, float32(y0-b.Y)), Touch: true, Time: at(b.At)})
			}
			if lift <= end {
				liftAt := lift
				if newestOnly {
					liftAt = end
				}
				finger(input.PointerUp{Pos: geom.Pt(x, float32(y0-s[len(s)-1].Y)), Button: input.ButtonPrimary, Touch: true, Time: at(liftAt)})
				break
			}
			r.frame++
			w.Frame(framePeriod)
		}
		res = flickResult{Speed: startSpeed(w.ui)}
		r.fling, r.last = 0, r.frame
		first := r.frame
		frames := int(f.Gap / framePeriod)
		if f.Gap == 0 {
			frames = 1200
		}
		for range frames {
			r.frame++
			w.Frame(framePeriod)
		}
		res.Dist = r.fling
		res.Time = time.Duration(r.last-first) * framePeriod
	}
	return res
}

var (
	slowFlick    = flicks.Slow
	mediumFlick  = flicks.Medium
	fastFlick    = flicks.Fast
	wildFlick    = flicks.Wild
	runFlick     = flicks.Run
	androidFlick = flicks.Android
)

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
			a.Speed, a.Dist, ms(a.Time), g.Speed, g.Dist, ms(g.Time), n.Speed, n.Dist, ms(n.Time))
	}
	for _, f := range []flick{slowFlick, mediumFlick, fastFlick, wildFlick} {
		row(f.Name, f.Top, androidFlick(f, 2.625), runFlicks(t, 1, false, f), runFlicks(t, 1, true, f))
	}
	last := runFlick
	last.Gap = 0
	one := androidFlick(runFlick, 2.625)
	three := one
	three.Speed *= 3
	three.Time, three.Dist = flicks.Spline(three.Speed, 2.625)
	row("three in a row", runFlick.Top, three, runFlicks(t, 1, false, runFlick, runFlick, last), runFlicks(t, 1, true, runFlick, runFlick, last))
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
		if !flickNear(got.Speed, want.Speed, 0.005) || !flickNear(got.Dist, want.Dist, 0.01) ||
			(got.Time-want.Time).Abs() > 3*framePeriod {
			t.Errorf("%s: flung at %.0f px/s, %.0f px in %v; Android: %.0f px/s, %.0f px in %v", f.Name,
				got.Speed, got.Dist, got.Time, want.Speed, want.Dist, want.Time)
		}
	}
	// A screen that hands over only each frame's newest sample, at the
	// frame's time, reads much the same.
	for _, f := range []flick{slowFlick, mediumFlick, fastFlick} {
		if want, got := androidFlick(f, 1), runFlicks(t, 1, true, f); !flickNear(got.Speed, want.Speed, 0.1) {
			t.Errorf("%s, newest samples only: flung at %.0f px/s, want about %.0f", f.Name, got.Speed, want.Speed)
		}
	}
	slow, fast := runFlicks(t, 1, false, mediumFlick), runFlicks(t, 1, false, fastFlick)
	if fast.Dist/fast.Speed < 2*slow.Dist/slow.Speed {
		t.Errorf("a fast flick went %.2f s worth of its speed, a medium one %.2f: want the fast one much further",
			fast.Dist/fast.Speed, slow.Dist/slow.Speed)
	}
}

// Flicks the same way, each landing on the fling before while it still
// runs, add up as Chrome's do: each flings on at its own speed plus the
// speed the one before started at.
func TestFlicksTheSameWayAddUp(t *testing.T) {
	one := runFlicks(t, 1, false, flick{Name: "one", Top: runFlick.Top, Rise: runFlick.Rise})
	last := runFlick
	last.Gap = 0
	three := runFlicks(t, 1, false, runFlick, runFlick, last)
	if !flickNear(three.Speed, 3*one.Speed, 0.01) {
		t.Errorf("the third of three flicks flung at %.0f px/s, want three times one's %.0f", three.Speed, one.Speed)
	}
	// A flick the other way stops the fling and goes its own way at its
	// own speed.
	back := last
	back.Top = -back.Top
	if got := runFlicks(t, 1, false, runFlick, back); !flickNear(got.Speed, one.Speed, 0.01) {
		t.Errorf("a flick back flung at %.0f px/s, want its own %.0f", got.Speed, one.Speed)
	}
	// A slow drag adds nothing, nor does a flick landing after the fling
	// has slowed below 350 px/s.
	slow := slowFlick
	if got, want := runFlicks(t, 1, false, runFlick, slow), runFlicks(t, 1, false, slow); !flickNear(got.Speed, want.Speed, 0.01) {
		t.Errorf("a slow flick after a fast one flung at %.0f px/s, want its own %.0f", got.Speed, want.Speed)
	}
	late := runFlick
	late.Gap = 1500 * time.Millisecond
	if got := runFlicks(t, 1, false, late, last); !flickNear(got.Speed, one.Speed, 0.01) {
		t.Errorf("a flick on a fling nearly run out flung at %.0f px/s, want its own %.0f", got.Speed, one.Speed)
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
	if got := runFlicks(t, 1, false, flick{Name: "crawl", Top: 45, Rise: 400 * time.Millisecond}); got.Speed != 0 {
		t.Errorf("a finger lifting at 45 px/s flung at %.0f", got.Speed)
	}
	if got := runFlicks(t, 1, false, wildFlick); got.Speed != 8000 {
		t.Errorf("a finger lifting at 12000 px/s flung at %.0f, want 8000", got.Speed)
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
		if !flickNear(got.Dist, one.Dist, 0.001) || !flickNear(got.Dist, want.Dist, 0.01) || got.Time != one.Time {
			t.Errorf("at density %v a fast flick went %.0f px in %v; at 1, %.0f px in %v", d, got.Dist, got.Time, one.Dist, one.Time)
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

// trackSpeed feeds a speed tracker a finger going up the screen at each
// speed in turn, in px/s, for its time, sampled every step, and returns the
// speed it reads at a lift a millisecond after the last sample.
func trackSpeed(step time.Duration, legs ...leg) (k *speedTracker, at time.Time, y float64) {
	k = &speedTracker{}
	at = time.Now()
	k.add(at, geom.Pt(0, 0))
	for _, l := range legs {
		for d := step; d <= l.dur; d += step {
			at = at.Add(step)
			y -= l.v * step.Seconds()
			k.add(at, geom.Pt(0, float32(y)))
		}
	}
	return k, at, y
}

// leg is a stretch of a finger's move: its speed, in px/s, and how long.
type leg struct {
	v   float64
	dur time.Duration
}

// The speed reading keeps to the last 100 ms of samples: a finger that went
// slowly and then steadily fast for longer than that reads at its fast
// speed alone.
func TestTheSpeedReadsTheLast100ms(t *testing.T) {
	k, at, _ := trackSpeed(framePeriod, leg{500, 300 * time.Millisecond}, leg{3000, 150 * time.Millisecond})
	if got := -k.speed(at.Add(time.Millisecond)).Y; !flickNear(float64(got), 3000, 0.001) {
		t.Fatalf("a finger steady at 3000 px/s for its last 150 ms read at %.0f", got)
	}
}

// A finger that stopped for more than 40 ms starts its speed afresh: the
// samples before the pause count for nothing.
func TestTheSpeedStartsAfreshAfterAPause(t *testing.T) {
	k, at, y := trackSpeed(samplePeriod, leg{100, 200 * time.Millisecond})
	at = at.Add(60 * time.Millisecond)
	for range 4 {
		at = at.Add(samplePeriod)
		y -= 2400 * samplePeriod.Seconds()
		k.add(at, geom.Pt(0, float32(y)))
	}
	if got := -k.speed(at.Add(time.Millisecond)).Y; !flickNear(float64(got), 2400, 0.001) {
		t.Fatalf("a flick after a pause read at %.0f px/s, want its own 2400", got)
	}
}

// A sample within 2 ms of the one before counts not: a pixel of wobble
// half a millisecond before the lift reads as no fling back.
func TestASampleTooSoonCountsNot(t *testing.T) {
	k, at, y := trackSpeed(samplePeriod, leg{2400, 80 * time.Millisecond})
	at = at.Add(500 * time.Microsecond)
	k.add(at, geom.Pt(0, float32(y+2)))
	if got := -k.speed(at.Add(time.Millisecond)).Y; !flickNear(float64(got), 2400, 0.001) {
		t.Fatalf("a flick with a wobble as it lifted read at %.0f px/s, want 2400", got)
	}
}

// A second finger that scrolls on its own, while the first holds still,
// reads its speed from every sample too: its moves come a frame at a time,
// each carrying the samples merged into it.
func TestASecondFingersFlingReadsEverySample(t *testing.T) {
	want := runFlicks(t, 1, false, fastFlick)
	h := touchesStage(t, &recorder{}, &recorder{})
	h.down(1, 50, 50)
	base := h.at.Add(time.Second)
	s, lift := fastFlick.Samples()
	pos := func(y float64) geom.Point { return geom.Pt(150, float32(90-y)) }
	h.w.ui.handlePlatform(input.Finger{ID: 2, Pos: pos(0), Phase: input.FingerDown, Time: base})
	next := 1
	for end := framePeriod; next < len(s); end += framePeriod {
		var earlier input.Samples
		var last flickSample
		for ; next < len(s) && s[next].At <= end; next++ {
			if last.At != 0 {
				earlier = append(earlier, input.Sample{Pos: pos(last.Y), Time: base.Add(last.At)})
			}
			last = s[next]
		}
		m := input.Finger{ID: 2, Pos: pos(last.Y), Phase: input.FingerMove, Time: base.Add(last.At)}
		if len(earlier) > 0 {
			m.Earlier = &earlier
		}
		h.w.ui.handlePlatform(m)
	}
	h.w.ui.handlePlatform(input.Finger{ID: 2, Pos: pos(s[len(s)-1].Y), Phase: input.FingerUp, Time: base.Add(lift)})
	if got := startSpeed(h.w.ui); !flickNear(got, want.Speed, 0.005) {
		t.Fatalf("the second finger flung at %.0f px/s, want %.0f, as from every sample", got, want.Speed)
	}
}
