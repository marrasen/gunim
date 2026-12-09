package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

func progressStage(t *testing.T) (b *ProgressBar, set func(float32), run func(int)) {
	t.Helper()
	w := gunimtest.New(t, geom.Sz(300, 40), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "bar", func(float32) *ProgressBar {
		b = NewProgressBar()
		return b
	}, func(b *ProgressBar, v float32, u *gunim.UI) { b.SetValue(v, u) })
	c := w.Client()
	if err := c.Mount(gunim.Root, "bar", "bar", float32(0), "bar"); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	set = func(v float32) {
		if err := c.Publish("bar", v); err != nil {
			t.Fatal(err)
		}
	}
	return b, set, run
}

func TestAProgressBarGlidesToEachValue(t *testing.T) {
	b, set, run := progressStage(t)
	set(0.5)
	last := b.Shown()
	for i := range 60 {
		run(1)
		v := b.Shown()
		if v < last-0.001 || v > 0.51 {
			t.Fatalf("frame %d: going to a half, the fill went from %v to %v", i, last, v)
		}
		last = v
	}
	if last < 0.49 {
		t.Fatalf("settled, the fill is at %v, want a half", last)
	}
}

func TestAnIndeterminateBarKeepsDrawing(t *testing.T) {
	b, _, run := progressStage(t)
	b.Indeterminate = true
	run(120)
	if !b.Step(time.Second / 60) {
		t.Fatal("two seconds on, an indeterminate bar stopped asking for frames")
	}
	b.Indeterminate = false
	run(120)
	if b.Step(time.Second / 60) {
		t.Fatal("at rest, a bar still asks for frames")
	}
}

// The fill is the theme's ProgressFill where it sets one, and Accent where it does not; a bar's own Fill wins over
// both. The corners are half the height, or the theme's ProgressRadius up to that.
func TestAProgressBarTakesItsFillAndRadiusFromTheTheme(t *testing.T) {
	green := color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0xff}
	amber := color.NRGBA{R: 0xe5, G: 0xa5, B: 0x4b, A: 0xff}
	box := geom.Sz(200, 8)
	fillOf := func(b *ProgressBar, th *theme.Live) *paint.RRectOp {
		rs := rrects(paintedIn(b, box, th))
		if len(rs) != 2 {
			t.Fatalf("a bar half full draws %d rounded rectangles, want the track and the fill", len(rs))
		}
		return rs[1]
	}
	b := NewProgressBar()
	b.SetValue(0.5, nil)
	plain := theme.NewLive(theme.Make("plain"))
	if f := fillOf(b, plain); f.Fill.Solid != Accent.Default() || f.Radius != 4 {
		t.Errorf("with no theme the fill is %v, %v round; want the accent, 4 round", f.Fill.Solid, f.Radius)
	}
	set := theme.NewLive(theme.Make("set", theme.Set(ProgressFill, green), theme.Set(ProgressRadius, 1)))
	if f := fillOf(b, set); f.Fill.Solid != green || f.Radius != 1 {
		t.Errorf("with a theme's fill and radius the fill is %v, %v round; want %v, 1 round", f.Fill.Solid, f.Radius, green)
	}
	big := theme.NewLive(theme.Make("big", theme.Set(ProgressRadius, 30)))
	if f := fillOf(b, big); f.Radius != 4 {
		t.Errorf("a radius of 30 rounds a bar 8 high %v, want 4", f.Radius)
	}
	b.Fill = theme.Fixed(amber)
	if f := fillOf(b, set); f.Fill.Solid != amber {
		t.Errorf("a bar's own fill draws %v, want %v", f.Fill.Solid, amber)
	}
}

// stripeOf returns the indeterminate stripe among ops, or nil.
func stripeOf(ops []paint.Op) *paint.RRectOp {
	for _, r := range rrects(ops) {
		if r.Fill.Gradient != nil {
			return r
		}
	}
	return nil
}

// On every frame at 120 Hz the stripe moves on by the same step, and it fades in and out at its ends: clear at
// both, whole in its middle. Its box keeps inside the track.
func TestAnIndeterminateStripeSlidesSmoothlyWithSoftEnds(t *testing.T) {
	b := NewProgressBar()
	b.Indeterminate = true
	w, _ := stage(t, &frame{child: b, size: geom.Sz(300, 6)})
	step := 1.3 * 300 / float32(progressSweep.Seconds()*120)
	last := float32(math.NaN())
	wraps := 0
	for i := range 400 {
		w.Frame(time.Second / 120)
		s := stripeOf(w.Offscreen().Ops())
		if s == nil {
			if i > 0 && !math.IsNaN(float64(last)) && last < 280 {
				t.Fatalf("frame %d: the stripe went away in the middle of the track, at %v", i, last)
			}
			continue
		}
		g := s.Fill.Gradient
		if g.Start.A != 0 || g.End.A != 0 || len(g.Stops) != 2 || g.Stops[0].Color.A != 0xff || g.Stops[1].Color.A != 0xff {
			t.Fatalf("frame %d: the stripe is %+v, want clear at its ends and whole in its middle", i, g)
		}
		if s.Rect.Min.X < -0.01 || s.Rect.Max.X > 300.01 {
			t.Fatalf("frame %d: the stripe's box %v runs outside the track", i, s.Rect)
		}
		x := g.From.X
		if !math.IsNaN(float64(last)) {
			switch d := x - last; {
			case d < 0:
				wraps++
			case d < step-0.05 || d > step+0.05:
				t.Fatalf("frame %d: the stripe moved %v, want %v each frame", i, d, step)
			}
		}
		last = x
	}
	if wraps == 0 {
		t.Fatal("in 400 frames the stripe never crossed the track")
	}
}

// Turned Disabled, a bar fades and its fill turns grey on every frame, with no step back, and a screen reader hears
// it is disabled. Its stripe stands still, and it stops asking for frames.
func TestADisabledBarFadesGreysAndStands(t *testing.T) {
	b := NewProgressBar()
	b.SetValue(0.6, nil)
	w, run := stage(t, &frame{child: b, size: geom.Sz(300, 6)})
	run(2)
	grey := ProgressFillDisabled.Default()
	far := func(c color.NRGBA) int {
		d := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
		return d(c.R, grey.R) + d(c.G, grey.G) + d(c.B, grey.B)
	}
	rs := rrects(w.Offscreen().Ops())
	lastTrack, lastFar := rs[len(rs)-2].Fill.Solid.A, far(rs[len(rs)-1].Fill.Solid)
	do(t, w, func(u *gunim.UI) { b.Disabled = true; u.Invalidate() })
	for i := range 40 {
		run(1)
		rs := rrects(w.Offscreen().Ops())
		track, fill := rs[len(rs)-2].Fill.Solid, rs[len(rs)-1].Fill.Solid
		if track.A > lastTrack || far(fill) > lastFar {
			t.Fatalf("frame %d of disabling: the track's alpha went %d to %d, the fill's distance from grey %d to %d",
				i, lastTrack, track.A, lastFar, far(fill))
		}
		lastTrack, lastFar = track.A, far(fill)
	}
	if want := uint8(float32(ProgressTrack.Default().A)*FaintOpacity.Default() + 0.5); lastTrack != want || lastFar > 3 {
		t.Fatalf("disabled, the track's alpha is %d and the fill is %d from grey; want %d and grey", lastTrack, lastFar, want)
	}
	if b.Access().State&access.StateDisabled == 0 {
		t.Fatal("a disabled bar tells a screen reader it is enabled")
	}
	b.Indeterminate = true
	run(3)
	at := stripeOf(w.Offscreen().Ops())
	run(10)
	if b.Step(time.Second / 60) {
		t.Fatal("a disabled indeterminate bar asks for frames")
	}
	if now := stripeOf(w.Offscreen().Ops()); at != nil && now != nil && now.Fill.Gradient.From != at.Fill.Gradient.From {
		t.Fatalf("a disabled bar's stripe moved from %v to %v", at.Fill.Gradient.From, now.Fill.Gradient.From)
	}
}
