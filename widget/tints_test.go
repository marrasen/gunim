package widget

import (
	"image/color"
	"math"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

var (
	teal  = paint.RGB(0x2b, 0xc4, 0xb0)
	coral = paint.RGB(0xff, 0x7a, 0x6b)
	amber = paint.RGB(0xf5, 0xb8, 0x41)
)

// tintParts returns the parts EachTint gives.
func tintParts(r geom.Rect, gap float32, axis Axis, tints []Tint) []tintRect {
	var out []tintRect
	EachTint(r, gap, axis, tints, func(part geom.Rect, c color.NRGBA) { out = append(out, tintRect{r: part, c: c}) })
	return out
}

func tintNear(a, b float32) bool { return math.Abs(float64(a-b)) < 0.01 }

func TestEachTintSplitsByShareWithGaps(t *testing.T) {
	r := geom.Rc(10, 5, 4, 100)
	parts := tintParts(r, 2, Vertical, []Tint{{Color: teal, Share: 1}, {Color: coral, Share: 3}})
	if len(parts) != 2 {
		t.Fatalf("%d parts, want 2", len(parts))
	}
	// 100 less one full gap of 2 is 98: a quarter and three quarters of it.
	if a, b := parts[0].r, parts[1].r; !tintNear(a.Size().H, 24.5) || !tintNear(b.Size().H, 73.5) || !tintNear(b.Min.Y-a.Max.Y, 2) {
		t.Fatalf("parts %v and %v, want 24.5 and 73.5 tall with 2 between", a, b)
	}
	if parts[0].r.Min != r.Min || !tintNear(parts[1].r.Max.Y, r.Max.Y) || parts[0].c != teal || parts[1].c != coral {
		t.Fatalf("the parts %v do not fill %v in order", parts, r)
	}
	along := tintParts(geom.Rc(0, 0, 100, 4), 2, Horizontal, EvenTints(teal, coral))
	if !tintNear(along[0].r.Size().W, 49) || along[0].r.Size().H != 4 {
		t.Fatalf("along a row the first part is %v, want 49 by 4", along[0].r)
	}
}

func TestEachTintOpensAGapAsAColourGrowsIn(t *testing.T) {
	r := geom.Rc(0, 0, 100, 4)
	gapAt := func(share float32) float32 {
		parts := tintParts(r, 2, Horizontal, []Tint{{Color: teal, Share: 1}, {Color: coral, Share: share}})
		if len(parts) < 2 {
			return 0
		}
		return parts[1].r.Min.X - parts[0].r.Max.X
	}
	last := float32(-1)
	for _, s := range []float32{0.001, 0.01, 0.03, 0.06, 0.087, 0.2, 1} {
		g := gapAt(s)
		if g < last-0.001 || g > 2.001 {
			t.Fatalf("at share %v the gap is %v, after %v: want it to open steadily to 2", s, g, last)
		}
		last = g
	}
	if !tintNear(last, 2) {
		t.Fatalf("at an even share the gap is %v, want 2", last)
	}
	if n := len(tintParts(r, 2, Horizontal, []Tint{{Color: teal, Share: 1}, {Color: coral, Share: 0.001}})); n != 1 {
		t.Fatalf("a colour of a thousandth drew %d parts, want only the other", n)
	}
}

func TestEachTintGivesWayInASmallBox(t *testing.T) {
	for _, long := range []float32{0, 1, 3, 7} {
		parts := tintParts(geom.Rc(0, 0, long, 4), 2, Horizontal, EvenTints(teal, coral, amber))
		end := float32(0)
		for _, p := range parts {
			if p.r.Size().W < 0 || p.r.Min.X < end-0.001 || p.r.Max.X > long+0.001 {
				t.Fatalf("in %v the parts are %v", long, parts)
			}
			end = p.r.Max.X
		}
	}
	if parts := tintParts(geom.Rc(0, 0, 10, 4), 2, Horizontal, nil); parts != nil {
		t.Fatalf("no tints drew %v", parts)
	}
	if parts := tintParts(geom.Rc(0, 0, 10, 4), 2, Horizontal, []Tint{{Color: teal}}); parts != nil {
		t.Fatalf("tints of no share drew %v", parts)
	}
}

func TestPaintSplitClipsEachColourToItsPart(t *testing.T) {
	var p paint.Painter
	draws := 0
	PaintSplit(&p, geom.Rc(0, 0, 20, 20), 0, []Tint{{Color: teal, Share: 1}}, func(c color.NRGBA) { draws++ })
	if draws != 1 || len(p.Ops()) != 0 {
		t.Fatalf("one colour drew %d times with %d ops, want once and no layer", draws, len(p.Ops()))
	}
	var got []color.NRGBA
	PaintSplit(&p, geom.Rc(0, 0, 20, 20), 0, EvenTints(teal, coral), func(c color.NRGBA) {
		got = append(got, c)
		p.RRect(geom.Rc(0, 0, 20, 20), 10, paint.Solid(c))
	})
	var clips []geom.Rect
	for _, op := range p.Ops() {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			clips = append(clips, l.Opts.Bounds)
		}
	}
	if len(got) != 2 || got[0] != teal || got[1] != coral || len(clips) != 2 || clips[0] != geom.Rc(0, 0, 10, 20) ||
		clips[1] != geom.Rc(10, 0, 10, 20) {
		t.Fatalf("two colours drew %v clipped to %v", got, clips)
	}
}

func TestTintGlideGrowsANewColourInAndLetsAGoneOneShrinkAway(t *testing.T) {
	g := NewTintGlide(Tint{Color: teal, Share: 1, Label: "Work"})
	g.Set([]Tint{{Color: teal, Share: 1, Label: "Work"}, {Color: coral, Share: 1, Label: "Home"}}, Settle.Default())
	if now := g.Now(); len(now) != 2 || now[1].Share != 0 {
		t.Fatalf("a colour just set stands at %v, want it at no share", now)
	}
	last, version := float32(0), g.Version()
	for frame := 0; ; frame++ {
		moving := g.Step(time.Second / 60)
		now := g.Now()
		if moving && g.Version() == version {
			t.Fatalf("frame %d moved and kept its version", frame)
		}
		version = g.Version()
		if len(now) != 2 || now[1].Share < last-0.2 || now[1].Share < 0 || now[1].Color != coral || now[1].Label != "Home" {
			t.Fatalf("frame %d stands at %v, after a share of %v", frame, now, last)
		}
		last = now[1].Share
		if !moving {
			break
		}
		if frame > 300 {
			t.Fatal("the glide never landed")
		}
	}
	if now := g.Now(); now[1].Share != 1 {
		t.Fatalf("the glide landed at %v", now)
	}
	// Going back to one colour, the other shrinks away and then is dropped.
	g.Set([]Tint{{Color: amber, Share: 1}}, Settle.Default())
	for g.Step(time.Second / 60) {
		if now := g.Now(); len(now) != 2 || now[1].Color != coral {
			t.Fatalf("on the way the tints are %v, want coral shrinking away in its own colour", now)
		}
	}
	if now := g.Now(); len(now) != 1 || now[0].Color != amber || now[0].Share != 1 {
		t.Fatalf("landed at %v, want amber alone", now)
	}
}

// tintBarStage mounts bar alone in a box of size.
func tintBarStage(t *testing.T, bar *TintBar, size geom.Size) (w *gunim.Window, run func(int)) {
	t.Helper()
	return stage(t, &frame{child: bar, size: size})
}

func TestTintBarShowsTintsSetBeforeItsFirstLayoutAtOnce(t *testing.T) {
	bar := NewTintBar(EvenTints(teal)...)
	bar.Axis = Vertical
	bar.SetTints([]Tint{{Color: teal, Share: 1}, {Color: coral, Share: 1}}, nil)
	w, _ := tintBarStage(t, bar, geom.Sz(4, 100))
	fills := rrects(w.Offscreen().Ops())
	if len(fills) != 2 || fills[0].Fill.Solid != teal || fills[1].Fill.Solid != coral || !tintNear(fills[0].Rect.Size().H, 49) {
		t.Fatalf("the first frame draws %d parts, want teal and coral at once, each 49 tall", len(fills))
	}
	if bar.Step(time.Second / 60) {
		t.Fatal("the bar moves at rest")
	}
}

func TestTintBarGlidesOnEveryFrameToNewTints(t *testing.T) {
	bar := NewTintBar(EvenTints(teal, coral)...)
	bar.Axis = Vertical
	w, run := tintBarStage(t, bar, geom.Sz(4, 100))
	// Set part way through another glide, from an awkward state.
	bar.SetTints([]Tint{{Color: teal, Share: 1}}, nil)
	run(5)
	bar.SetTints([]Tint{{Color: teal, Share: 1}, {Color: coral, Share: 1}, {Color: amber, Share: 2}}, nil)
	if got := bar.Tints(); len(got) != 3 || got[2].Color != amber {
		t.Fatalf("Tints after a set = %v", got)
	}
	lastAmber := float32(-1)
	for frame := range 240 {
		run(1)
		ops := w.Offscreen().Ops()
		if s := spills(ops, geom.Sz(4, 100), 0.01); len(s) > 0 {
			t.Fatalf("frame %d draws outside the bar: %v", frame, s)
		}
		amberH := float32(0)
		for _, r := range rrects(ops) {
			if r.Fill.Solid == amber {
				amberH = r.Rect.Size().H
			}
		}
		if amberH < lastAmber-0.5 {
			t.Fatalf("frame %d: amber shrank from %v to %v on its way in", frame, lastAmber, amberH)
		}
		lastAmber = amberH
	}
	if !tintNear(lastAmber, 48) {
		t.Fatalf("amber came to rest %v tall, want half of 100 less two gaps of 2", lastAmber)
	}
	if bar.Step(time.Second / 60) {
		t.Fatal("the bar still moves after 4 seconds")
	}
}

func TestTintBarLaysOutAlongItsRoom(t *testing.T) {
	th := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: th}
	bar := NewTintBar()
	if got := bar.Layout(gunim.Constraints{Max: geom.Sz(120, 50)}, f, gunim.Children{}); got != geom.Sz(120, 4) {
		t.Fatalf("along a row it is %v, want 120 by 4", got)
	}
	bar.Axis = Vertical
	if got := bar.Layout(gunim.Constraints{Max: geom.Sz(120, 50)}, f, gunim.Children{}); got != geom.Sz(4, 50) {
		t.Fatalf("down a column it is %v, want 4 by 50", got)
	}
}

func TestTintBarReadsItsLabels(t *testing.T) {
	bar := NewTintBar(Tint{Color: teal, Share: 1, Label: "Work"}, Tint{Color: coral, Share: 1, Label: "Home"})
	bar.Label = "Labels"
	if got := bar.Access(); got.Role != access.RoleImage || got.Name != "Labels: Work, Home" {
		t.Fatalf("Access() = %+v", got)
	}
}

func TestTintBarPaintsItsGolden(t *testing.T) {
	bar := NewTintBar(Tint{Color: teal, Share: 1}, Tint{Color: coral, Share: 2}, Tint{Color: amber, Share: 1})
	w, _ := tintBarStage(t, bar, geom.Sz(160, 4))
	gunimtest.GoldenOps(t, filepath.Join("testdata", "tintbar.txt"), w.Offscreen().Ops())
}

// A bar of many tints at rest works nothing out on a frame: 100 000 tints cost what 100 do.
func BenchmarkTintBarPaintAtRest(b *testing.B) {
	for _, n := range []int{100, 100_000} {
		b.Run(strconv.Itoa(n), func(b *testing.B) {
			tints := make([]Tint, n)
			for i := range tints {
				tints[i] = Tint{Color: paint.RGB(uint8(i), uint8(i>>8), 0x80), Share: 1}
			}
			bar := NewTintBar(tints...)
			th := theme.NewLive(Dark())
			f := gunim.Frame{Scale: 1, Theme: th}
			box := bar.Layout(gunim.Tight(geom.Sz(800, 4)), f, gunim.Children{})
			var p paint.Painter
			bar.Paint(&p, f, box, gunim.Children{})
			b.ReportAllocs()
			b.ResetTimer()
			for range b.N {
				p.Reset()
				bar.Step(time.Second / 60)
				bar.Paint(&p, f, box, gunim.Children{})
			}
		})
	}
}

func TestTintsOfAShareThatIsNotFiniteCountAsNothing(t *testing.T) {
	nan, inf := float32(math.NaN()), float32(math.Inf(1))
	for _, bad := range []float32{nan, inf, float32(math.Inf(-1))} {
		tints := []Tint{{Color: teal, Share: 1}, {Color: coral, Share: bad}, {Color: amber, Share: 1}}
		parts := tintParts(geom.Rc(0, 0, 100, 4), 2, Horizontal, tints)
		// The colour of no share opens no gap beside it, so the other two take half each.
		if len(parts) != 2 || parts[0].c != teal || parts[1].c != amber || !tintNear(parts[0].r.Size().W, 50) {
			t.Fatalf("with a share of %v EachTint gave %v, want teal and amber, each 50 wide", bad, parts)
		}
		g := NewTintGlide(EvenTints(teal)...)
		g.Set(tints, Settle.Default())
		frames := 0
		for g.Step(time.Second / 60) {
			frames++
			if frames > 600 {
				t.Fatalf("a glide set to a share of %v still moves after %d frames", bad, frames)
			}
		}
		if now := g.Now(); now[1].Share != 0 {
			t.Fatalf("a glide set to a share of %v landed at %v", bad, now)
		}
		g.Jump(tints)
		if now := g.Now(); now[1].Share != 0 || g.Step(time.Second/60) {
			t.Fatalf("a glide jumped to a share of %v stands at %v, or moves", bad, now)
		}
	}
}
