package widget

import (
	"fmt"
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// spinnerIn returns the busy spinner's arc among ops, and the angle it is turned to: the one ribbon a status
// switch draws.
func spinnerIn(t *testing.T, ops []paint.Op) (arc *paint.RibbonOp, angle float64) {
	t.Helper()
	for _, op := range ops {
		if r, ok := op.(*paint.RibbonOp); ok {
			if arc != nil {
				t.Fatal("the switch draws more than one ribbon")
			}
			arc = r
		}
	}
	if arc == nil {
		return nil, 0
	}
	return arc, math.Atan2(float64(arc.Transform.D), float64(arc.Transform.A))
}

// turned is how far the spinner turned from a to b, between -π and π.
func turned(a, b float64) float64 {
	d := math.Mod(b-a+3*math.Pi, 2*math.Pi) - math.Pi
	return d
}

// wordsX is where the switch's words start, in the frame w drew last.
func wordsX(t *testing.T, w *gunim.Window) float32 {
	t.Helper()
	for _, op := range w.Offscreen().Ops() {
		if o, ok := op.(*paint.TextOp); ok {
			return o.Transform.C
		}
	}
	t.Fatal("the switch draws no words")
	return 0
}

// A busy switch turns a ring before its words. As it turns busy, the chip widens on every frame by what its last
// step said, the words move along with it, and the ring fades in and turns a little each frame, never jumping. Once
// it has room, the chip is the ring and its gap wider, the knob is dimmed, and the switch keeps asking for frames;
// at zoom 1 and 1.5.
func TestABusyStatusSwitchTurnsASpinnerBeforeItsWords(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s, w, u, run := stageStatus(t, zoom, theme.Theme{})
			th := u.Theme()
			if arc, _ := spinnerIn(t, w.Offscreen().Ops()); arc != nil {
				t.Fatal("a switch at rest draws a spinner")
			}
			base, x0 := s.size.W, wordsX(t, w)
			room := StatusSwitchSpinner.Get(th) + StatusSwitchSpinnerGap.Get(th)
			do(t, w, func(u *gunim.UI) { s.SetBusy(true, u) })
			lastW, lastA, lastX := s.size.W, float64(0), x0
			var alpha uint8
			seen := false
			for f := range 60 {
				run(1)
				if d := s.size.W - lastW; math.Abs(float64(d-s.SizeMoved().W)) > 1e-3 || d < -1e-3 || d > room/3 {
					t.Fatalf("frame %d: the chip went from %v to %v wide, its step said %v", f, lastW, s.size.W, s.SizeMoved().W)
				}
				if x := wordsX(t, w); math.Abs(float64(x-lastX-(s.size.W-lastW))) > 0.01 {
					t.Fatalf("frame %d: the words moved from %v to %v as the chip grew %v", f, lastX, x, s.size.W-lastW)
				}
				arc, a := spinnerIn(t, w.Offscreen().Ops())
				if arc == nil {
					// The frame that turns it busy starts the fade from nothing.
					if f > 0 {
						t.Fatalf("frame %d of turning busy draws no spinner", f)
					}
					lastW, lastX = s.size.W, wordsX(t, w)
					continue
				}
				if seen {
					if d := turned(lastA, a); d < 0.05 || d > 0.25 {
						t.Fatalf("frame %d: the spinner turned %v, want a sixtieth of a turn each 0.8 s", f, d)
					}
				}
				if na := arc.Points[0].Color.A; na < alpha {
					t.Fatalf("frame %d: the spinner faded from %d to %d as it came in", f, alpha, na)
				}
				lastW, lastA, lastX, alpha, seen = s.size.W, a, wordsX(t, w), arc.Points[0].Color.A, true
			}
			if d := s.size.W - base; math.Abs(float64(d-room)) > 0.01 {
				t.Fatalf("busy, the chip is %v wider, want the spinner and its gap, %v", d, room)
			}
			_, knob := trackAndKnob(t, w, th)
			if want := uint8(float32(Knob.Get(th).A)*StatusSwitchBusyKnob.Get(th) + 0.5); knob.Fill.Solid.A != want {
				t.Fatalf("busy, the knob's alpha is %d, want %d", knob.Fill.Solid.A, want)
			}
			if !s.Step(time.Second / 60) {
				t.Fatal("a busy switch on screen stopped asking for frames")
			}
			if s.Step(time.Second / 60) {
				t.Fatal("a busy switch out of sight still asks for frames")
			}
		})
	}
}

// Turned busy and back mid-glide, and busy again mid-fade, the chip's width, the words and the spinner's strength
// move a little on every frame, never a jump. Once the switch is no longer busy, the spinner is gone, the chip is
// as wide as before, and the switch lets the window rest.
func TestAStatusSwitchToggledBusyMidGlideNeverJumps(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s, w, u, run := stageStatus(t, zoom, theme.Theme{})
			base := s.size.W
			room := StatusSwitchSpinner.Get(u.Theme()) + StatusSwitchSpinnerGap.Get(u.Theme())
			lastW, lastX, lastA := s.size.W, wordsX(t, w), 0
			strength := func() int {
				if arc, _ := spinnerIn(t, w.Offscreen().Ops()); arc != nil {
					return int(arc.Points[0].Color.A)
				}
				return 0
			}
			for _, step := range []struct {
				busy   bool
				frames int
			}{{true, 5}, {false, 4}, {true, 3}, {false, 90}} {
				do(t, w, func(u *gunim.UI) { s.SetBusy(step.busy, u) })
				for f := range step.frames {
					run(1)
					if d := s.size.W - lastW; math.Abs(float64(d)) > float64(room/3) || math.Abs(float64(d-s.SizeMoved().W)) > 1e-3 {
						t.Fatalf("busy %v, frame %d: the chip went from %v to %v wide, its step said %v", step.busy, f,
							lastW, s.size.W, s.SizeMoved().W)
					}
					if x := wordsX(t, w); math.Abs(float64(x-lastX)) > float64(room/3) {
						t.Fatalf("busy %v, frame %d: the words jumped from %v to %v", step.busy, f, lastX, x)
					}
					if a := strength(); a-lastA > 90 || lastA-a > 90 {
						t.Fatalf("busy %v, frame %d: the spinner's alpha jumped from %d to %d", step.busy, f, lastA, a)
					}
					lastW, lastX, lastA = s.size.W, wordsX(t, w), strength()
				}
			}
			if lastA != 0 || math.Abs(float64(s.size.W-base)) > 0.01 {
				t.Fatalf("no longer busy, the spinner shows at %d and the chip is %v wide, want gone and %v", lastA, s.size.W, base)
			}
			if s.Step(time.Second / 60) {
				t.Fatal("a switch no longer busy still asks for frames")
			}
		})
	}
}

// A theme switch in the middle of a spin keeps the spinner turning by a little on every frame, and its colour and
// the knob's glide to the new theme's.
func TestAStatusSwitchKeepsSpinningThroughAThemeSwitch(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s, w, u, run := stageStatus(t, zoom, theme.Theme{})
			s.Ink = Accent
			do(t, w, func(u *gunim.UI) { s.SetBusy(true, u) })
			run(30)
			arc, last := spinnerIn(t, w.Offscreen().Ops())
			ink := arc.Points[0].Color
			_, knob := trackAndKnob(t, w, u.Theme())
			lastKnob := knob.Fill.Solid
			u.UseTheme(Light())
			far := func(a, b color.NRGBA) int {
				d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
				return max(d(a.R, b.R), d(a.G, b.G), d(a.B, b.B))
			}
			for f := range 60 {
				run(1)
				arc, a := spinnerIn(t, w.Offscreen().Ops())
				if arc == nil {
					t.Fatalf("frame %d of the theme switch draws no spinner", f)
				}
				if d := turned(last, a); d < 0.05 || d > 0.25 {
					t.Fatalf("frame %d of the theme switch: the spinner turned %v", f, d)
				}
				if c := arc.Points[0].Color; far(c, ink) > 40 {
					t.Fatalf("frame %d of the theme switch: the spinner's colour jumped from %v to %v", f, ink, c)
				}
				_, knob := trackAndKnob(t, w, u.Theme())
				if far(knob.Fill.Solid, lastKnob) > 40 {
					t.Fatalf("frame %d of the theme switch: the knob jumped from %v to %v", f, lastKnob, knob.Fill.Solid)
				}
				last, ink, lastKnob = a, arc.Points[0].Color, knob.Fill.Solid
			}
			if want := paint.Faded(Accent.In(Light()), 1); far(ink, want) > 2 {
				t.Fatalf("after the theme switch, the spinner is %v, want the light accent %v", ink, want)
			}
		})
	}
}

// With motion off, a busy switch's spinner stands still, at once, and the switch lets the window rest. The spinner
// is one ring and one arc, a ribbon of about a point each 3 px.
func TestABusyStatusSwitchStandsStillWithLessMotion(t *testing.T) {
	s, w, u, run := stageStatus(t, 1, Dark().With(theme.Set(theme.Scale, 0)))
	do(t, w, func(u *gunim.UI) { s.SetBusy(true, u) })
	run(2)
	arc, a := spinnerIn(t, w.Offscreen().Ops())
	if arc == nil {
		t.Fatal("with motion off, a busy switch draws no spinner")
	}
	d := StatusSwitchSpinner.Get(u.Theme())
	if n, long := len(arc.Points), math.Pi*float64(d)*statusArc; n < 2 || float64(n-1) > long/3+1 {
		t.Fatalf("the arc, %v px long, has %d points", long, n)
	}
	for range 2 {
		if s.Step(time.Second / 60) {
			t.Fatal("with motion off, a busy switch asks for frames")
		}
	}
	run(10)
	if _, b := spinnerIn(t, w.Offscreen().Ops()); b != a {
		t.Fatalf("with motion off, the spinner turned from %v to %v", a, b)
	}
}

// The knob of a switch that is off is quieter than the knob of one that is on: Knob a quarter of the way to the
// off track, or StatusSwitchKnobOff where a theme sets it. As the switch turns off, the knob's colour moves toward
// it on every frame.
func TestAStatusSwitchsOffKnobIsQuieter(t *testing.T) {
	s, w, u, run := stageStatus(t, 1, theme.Theme{})
	th := u.Theme()
	_, knob := trackAndKnob(t, w, th)
	if knob.Fill.Solid != Knob.Get(th) {
		t.Fatalf("an on switch's knob is %v, want Knob %v", knob.Fill.Solid, Knob.Get(th))
	}
	off := anim.Mix(anim.ColorCodec, Knob.Get(th), SwitchOff.Get(th), 0.25)
	if off != StatusSwitchKnobOff.Default() {
		t.Fatalf("StatusSwitchKnobOff's default is %v, and what it follows is %v", StatusSwitchKnobOff.Default(), off)
	}
	far := func(c color.NRGBA) int {
		d := func(x, y uint8) int { return max(int(x)-int(y), int(y)-int(x)) }
		return d(c.R, off.R) + d(c.G, off.G) + d(c.B, off.B)
	}
	do(t, w, func(u *gunim.UI) { s.SetChecked(false, u) })
	last := far(knob.Fill.Solid)
	for f := range 60 {
		run(1)
		_, knob := trackAndKnob(t, w, th)
		if d := far(knob.Fill.Solid); d > last {
			t.Fatalf("frame %d of turning off: the knob went from %d to %d away from the off knob", f, last, d)
		} else {
			last = d
		}
	}
	if last > 1 {
		t.Fatalf("an off switch's knob is %d from %v", last, off)
	}
	set := color.NRGBA{R: 0x90, G: 0x94, B: 0x9c, A: 0xff}
	u.UseTheme(Dark().With(theme.Set(StatusSwitchKnobOff, set)))
	run(60)
	if _, knob := trackAndKnob(t, w, u.Theme()); knob.Fill.Solid != set {
		t.Fatalf("with StatusSwitchKnobOff set, an off switch's knob is %v, want %v", knob.Fill.Solid, set)
	}
}

// A busy switch stays cheap: a handful of ops, all inside its box and its focus ring's reach.
func TestABusyStatusSwitchIsCheap(t *testing.T) {
	s := NewStatusSwitch("connecting")
	s.SetBusy(true, nil)
	s.SetChecked(true, nil)
	_, run := stage(t, &frame{child: topRow(s), size: geom.Sz(400, 60)})
	run(2)
	ops := painted(s, s.size)
	if n := len(ops); n > 12 {
		t.Fatalf("a busy switch paints %d ops", n)
	}
	if bad := spills(ops, s.size, 3); len(bad) > 0 {
		t.Fatalf("a busy switch draws outside its box: %v", bad)
	}
}

// A busy switch keeps a window drawing while its spinner shows. Scrolled out of sight, it lets the window rest, as
// a switch that is not busy does; scrolled back, it turns again.
func TestABusyStatusSwitchScrolledOutOfSightLetsTheWindowRest(t *testing.T) {
	for _, busy := range []bool{false, true} {
		s := NewStatusSwitch("connecting")
		s.SetBusy(busy, nil)
		sc := NewScroll(Column(topRow(s), newSpot(300, 2000)))
		w := gunimtest.New(t, geom.Sz(300, 400), nil)
		// Every frame paints, as on a screen: what showed is what was painted.
		w.PaintWhenLooked(false)
		gunim.RegisterView(w, "page", func(struct{}) gunim.Node { return sc }, nil)
		if err := w.Client().Mount(gunim.Root, "page", "page", struct{}{}); err != nil {
			t.Fatal(err)
		}
		run := func(n int) bool {
			for range n {
				w.Frame(time.Second / 60)
			}
			return w.Still()
		}
		if still := run(30); still == busy {
			t.Fatalf("busy %v, in sight: the window is still %v", busy, still)
		}
		sc.ScrollTo(1000, Quick.Default())
		if !run(60) {
			t.Fatalf("busy %v, scrolled 1000 px out of sight: the window is not still", busy)
		}
		sc.ScrollTo(0, Quick.Default())
		run(60)
		if still := run(5); still == busy {
			t.Fatalf("busy %v, scrolled back into sight: the window is still %v", busy, still)
		}
	}
}
