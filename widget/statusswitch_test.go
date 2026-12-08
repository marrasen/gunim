package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// statusGreen is the state's colour the status switch tests set.
var statusGreen = color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0xff}

// stageStatus mounts a status switch saying "connected" in green, on, at zoom, under th where th is set.
func stageStatus(t *testing.T, zoom float32, th theme.Theme) (*StatusSwitch, *gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	s := NewStatusSwitch("connected")
	s.Ink = theme.Fixed(statusGreen)
	s.SetChecked(true, nil)
	w, run := stage(t, &frame{child: topRow(s), size: geom.Sz(400, 60)})
	w.Offscreen().SetZoom(zoom)
	u := stageUI(t, w, run)
	if th.Name != "" {
		u.UseTheme(th)
	}
	run(60)
	return s, w, u, run
}

// chipFill is the fill of the status switch's chip in the frame w drew last: the rounded rectangle its size.
func chipFill(t *testing.T, w *gunim.Window, s *StatusSwitch) color.NRGBA {
	t.Helper()
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Rect.Size() == s.size {
			return r.Fill.Solid
		}
	}
	t.Fatalf("the frame drew no chip %v", s.size)
	return color.NRGBA{}
}

// tintOf is a's share of 255, the chip's tint.
func tintOf(c color.NRGBA) float32 { return float32(c.A) / 255 }

// A status switch's words take its own size and face: Medium by default, at 12, whatever size a theme gives
// badges, and Font where a theme sets Font and leaves MediumFont.
func TestAStatusSwitchSetsItsWordsInItsOwnSizeAndFace(t *testing.T) {
	s, w, u, run := stageStatus(t, 1, theme.Theme{})
	if got, want := s.face(u.Theme()), faceIn(MediumFont, u.Theme()); got != want {
		t.Fatal("a status switch's words are not set in MediumFont by default")
	}
	size := func() float32 {
		ts := textOps(w.Offscreen().Ops())
		if len(ts) != 1 {
			t.Fatalf("the frame drew %d runs of text, want the switch's words", len(ts))
		}
		return ts[0].Size
	}
	if got := size(); got != 12 {
		t.Fatalf("the words are %v px, want StatusSwitchSize's 12", got)
	}
	wide := s.size.W
	u.UseTheme(Dark().With(theme.Set(BadgeSize, 20)))
	run(60)
	if got := size(); got != 12 || s.size.W != wide {
		t.Fatalf("with badges at 20 the words are %v px and the chip %v wide, want 12 and %v as before", got, s.size.W, wide)
	}
	u.UseTheme(Dark().With(theme.Set(StatusSwitchSize, 15)))
	run(60)
	if got := size(); got != 15 || s.size.W <= wide {
		t.Fatalf("with StatusSwitchSize 15 the words are %v px and the chip %v wide, want 15 and wider than %v", got, s.size.W, wide)
	}
	regular := text.Inter(text.Regular, false)
	u.UseTheme(Dark().With(theme.Set(Font, regular)))
	run(60)
	if s.face(u.Theme()) != regular {
		t.Fatal("a theme that sets Font and leaves MediumFont got another face for the words")
	}
	s.Face = theme.Fixed(text.Inter(text.SemiBold, false))
	if s.face(u.Theme()) != s.Face.Default() {
		t.Fatal("the switch's own Face does not win over the theme's")
	}
}

// Under the pointer, and deeper while pressed, the chip deepens in the state's colour on every frame, at zoom 1
// and 1.5; it never turns grey. Disabled mid-press under the pointer, it falls back to its tint at rest on every
// frame, and fades.
func TestAStatusSwitchDeepensItsTintUnderThePointer(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		s, w, _, run := stageStatus(t, zoom, theme.Theme{})
		rest := tintOf(chipFill(t, w, s))
		if d := rest - StatusSwitchTint.Default(); d < -0.01 || d > 0.01 {
			t.Fatalf("zoom %v: the chip rests at a tint of %v, want %v", zoom, rest, StatusSwitchTint.Default())
		}
		// rises runs n frames and checks the chip keeps the state's colour and moves toward want on each.
		moves := func(what string, n int, want float32) {
			t.Helper()
			was := tintOf(chipFill(t, w, s))
			for i := range n {
				run(1)
				c := chipFill(t, w, s)
				if c.R != statusGreen.R || c.G != statusGreen.G || c.B != statusGreen.B {
					t.Fatalf("zoom %v: %s, frame %d: the chip is %v, want the state's green", zoom, what, i, c)
				}
				now := tintOf(c)
				if (want-was)*(now-was) < -1e-3 || (want-now)*(want-was) < -1e-3 {
					t.Fatalf("zoom %v: %s, frame %d: the tint went from %v to %v, want it moving to %v", zoom, what, i, was, now, want)
				}
				was = now
			}
			if d := was - want; d < -0.01 || d > 0.01 {
				t.Fatalf("zoom %v: %s: the tint settled at %v, want %v", zoom, what, was, want)
			}
		}
		mid := geom.Pt(s.size.W/2, s.size.H/2)
		w.Input(input.PointerMove{Pos: mid, Time: time.Now()})
		moves("under the pointer", 60, StatusSwitchTintHover.Default())
		w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		moves("pressed", 60, StatusSwitchTintPress.Default())
		s.Disabled = true
		moves("disabled mid-press", 60, rest)
		w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary, Time: time.Now()})
		run(1)
		if s.held || s.squash.Target() != 0 || s.dim.Target() != 1 {
			t.Fatalf("zoom %v: disabled mid-press, the switch is held %v, squashed to %v, dimmed to %v",
				zoom, s.held, s.squash.Target(), s.dim.Target())
		}
	}
}

// A bare switch's chip is clear at rest and shows the state's colour only under the pointer.
func TestABareStatusSwitchTintsOnlyUnderThePointer(t *testing.T) {
	s, w, _, run := stageStatus(t, 1, theme.Theme{})
	s.Bare = true
	run(2)
	if c := chipFill(t, w, s); c.A != 0 {
		t.Fatalf("a bare chip rests at %v, want clear", c)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(s.size.W/2, s.size.H/2), Time: time.Now()})
	run(60)
	c := chipFill(t, w, s)
	if c.R != statusGreen.R || c.G != statusGreen.G || c.B != statusGreen.B || tintOf(c) < StatusSwitchTintHover.Default()-0.01 {
		t.Fatalf("a bare chip under the pointer is %v, want the state's green at the hover tint", c)
	}
}

// trackAndKnob are the switch's track and knob in the frame w drew last: the rounded rectangles as tall as the
// track, and the one with a shadow.
func trackAndKnob(t *testing.T, w *gunim.Window, th *theme.Live) (track, knob *paint.RRectOp) {
	t.Helper()
	for _, r := range rrects(w.Offscreen().Ops()) {
		switch {
		case r.Shadow.Color.A > 0:
			knob = r
		case r.Rect.Size().H == StatusSwitchTrackHeight.Get(th) && r.Rect.Size().W == StatusSwitchTrackWidth.Get(th):
			track = r
		}
	}
	if track == nil || knob == nil {
		t.Fatal("the frame drew no track or no knob")
	}
	return track, knob
}

// The knob's inset comes from the theme. The track has no edge by default; with StatusSwitchTrackEdge set, an off
// switch's track is edged in the state's colour, and the edge fades out on every frame as the switch turns on.
func TestAStatusSwitchsKnobAndTrackEdgeComeFromTheTheme(t *testing.T) {
	s, w, u, run := stageStatus(t, 1, theme.Theme{})
	s.SetChecked(false, u)
	run(60)
	track, knob := trackAndKnob(t, w, u.Theme())
	if track.Inset[0].Color.A != 0 || track.Stroke.Width != 0 {
		t.Fatalf("an off switch's track is edged by default: %+v", track)
	}
	if d := knob.Rect.Min.X - track.Rect.Min.X; d != 2 {
		t.Fatalf("the knob sits %v in from the track's start, want StatusSwitchKnobInset's 2", d)
	}
	u.UseTheme(Dark().With(theme.Set(StatusSwitchKnobInset, 3), theme.Set(StatusSwitchTrackEdge, 1.5)))
	run(60)
	track, knob = trackAndKnob(t, w, u.Theme())
	if d := knob.Rect.Min.X - track.Rect.Min.X; d != 3 {
		t.Fatalf("the knob sits %v in from the track's start, want the theme's 3", d)
	}
	if e := track.Inset[0]; e.Spread != 1.5 || e.Color != statusGreen {
		t.Fatalf("an off switch's track is edged with %+v, want 1.5 of the state's green", e)
	}
	s.SetChecked(true, u)
	was := track.Inset[0].Color.A
	for i := range 60 {
		run(1)
		track, _ := trackAndKnob(t, w, u.Theme())
		if a := track.Inset[0].Color.A; a > was {
			t.Fatalf("frame %d of turning on: the edge went from %v to %v, want it fading out", i, was, a)
		} else {
			was = a
		}
	}
	if was != 0 {
		t.Fatalf("an on switch's track keeps an edge of %v", was)
	}
}

// A status switch's focus ring takes the focus ring's tokens: its ink, its width and its gap.
func TestAStatusSwitchsFocusRingComesFromTheTheme(t *testing.T) {
	red := color.NRGBA{R: 0xe0, G: 0x30, B: 0x30, A: 0xff}
	s, w, _, run := stageStatus(t, 1, Dark().With(
		theme.Set(FocusInk, red), theme.Set(FocusWidth, 3), theme.Set(FocusGap, 1)))
	key(w, run, input.KeyTab, 0)
	run(60)
	want := geom.Rect{Max: s.size.Point()}.Inset(geom.Uniform(-2.5))
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Stroke.Color == red {
			if r.Stroke.Width != 3 || r.Rect != want {
				t.Fatalf("the ring is %v wide round %v, want 3 round %v", r.Stroke.Width, r.Rect, want)
			}
			return
		}
	}
	t.Fatal("the focused switch drew no ring in FocusInk")
}
