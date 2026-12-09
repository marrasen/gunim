package widget

import (
	"image/color"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// stageRow mounts a slider row of a slider from 0 to 100 at 72, resting at 50, at zoom, under th where th is set.
func stageRow(t *testing.T, zoom float32, th theme.Theme) (*SliderRow, *gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	s := NewSlider(0, 100)
	s.Snap, s.HasRest, s.Rest = 1, true, 50
	s.SetValue(72, nil)
	row := NewSliderRow("Volume", s)
	row.Format = func(v float32) string { return strconv.Itoa(int(v+0.5)) + "%" }
	w, run := stage(t, &frame{child: row, size: geom.Sz(380, 32)})
	w.Offscreen().SetZoom(zoom)
	u := stageUI(t, w, run)
	if th.Name != "" {
		u.UseTheme(th)
	}
	run(60)
	return row, w, u, run
}

// rowDrawn is what a slider row drew in a frame: its label's and readout's text, its reset mark, and the slider's
// knob, each with the opacity of the layers round it, and the active fill.
type rowDrawn struct {
	label, value *paint.TextOp
	mark         *paint.MaskOp
	knob, fill   *paint.RRectOp
	// faint is the opacity round the label, the readout, the mark and the knob.
	faint [4]float32
}

// sliderRowDrawn reads the frame w drew last.
func sliderRowDrawn(t *testing.T, w *gunim.Window) rowDrawn {
	t.Helper()
	var d rowDrawn
	opacity := []float32{1}
	var texts int
	for _, op := range w.Offscreen().Ops() {
		now := opacity[len(opacity)-1]
		switch op := op.(type) {
		case *paint.LayerOp:
			opacity = append(opacity, now*op.Opts.Opacity)
		case *paint.LayerEndOp:
			opacity = opacity[:len(opacity)-1]
		case *paint.TextOp:
			if texts == 0 {
				d.label, d.faint[0] = op, now
			} else {
				d.value, d.faint[1] = op, now
			}
			texts++
		case *paint.MaskOp:
			d.mark, d.faint[2] = op, now
		case *paint.RRectOp:
			if op.Shadow.Color.A > 0 {
				d.knob, d.faint[3] = op, now
			}
			if op.Rect.Min.X == -SliderRowActivePadding.Default().Left && op.Radius == SliderRowActiveRadius.Default() {
				d.fill = op
			}
		}
	}
	if texts != 2 || d.knob == nil {
		t.Fatalf("the row drew %d runs of text and knob %v; want its label, its readout and a knob", texts, d.knob)
	}
	return d
}

// rgbNear reports whether a and b differ by at most 2 in each channel, alpha included.
func rgbNear(a, b color.NRGBA) bool {
	near := func(x, y uint8) bool { return x-y <= 2 || y-x <= 2 }
	return near(a.R, b.R) && near(a.G, b.G) && near(a.B, b.B) && near(a.A, b.A)
}

// A row's label rests in the readout's secondary ink, the ink its tokens declare, and brightens to Ink on every frame as the row is marked
// active, and dims again as it is let go, at zoom 1 and 1.5. The readout's digits are all one width.
func TestASliderRowsLabelBrightensWhileActive(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		row, w, u, run := stageRow(t, zoom, theme.Theme{})
		th := u.Theme()
		soft := Ink.Get(th)
		soft.A = sliderRowSoft
		if d := sliderRowDrawn(t, w); d.label.Color != soft || d.value.Color != soft {
			t.Fatalf("zoom %v: the label rests in %v and the readout in %v, want both in %v", zoom, d.label.Color, d.value.Color, soft)
		}
		if SliderRowInk.Default() != soft || SliderRowLabelInk.Default() != soft {
			t.Fatalf("SliderRowInk declares %v and SliderRowLabelInk %v, want what the dark theme draws, %v",
				SliderRowInk.Default(), SliderRowLabelInk.Default(), soft)
		}
		// lights runs frames and checks the label's alpha moves toward want's on each.
		lights := func(what string, want color.NRGBA) {
			t.Helper()
			was := sliderRowDrawn(t, w).label.Color.A
			for i := range 60 {
				run(1)
				now := sliderRowDrawn(t, w).label.Color.A
				if (int(want.A)-int(was))*(int(now)-int(was)) < 0 {
					t.Fatalf("zoom %v: %s, frame %d: the label's ink went from %v to %v, want it moving to %v", zoom, what, i, was, now, want.A)
				}
				was = now
			}
			if got := sliderRowDrawn(t, w).label.Color; !rgbNear(got, want) {
				t.Fatalf("zoom %v: %s: the label settled in %v, want %v", zoom, what, got, want)
			}
		}
		row.SetActive(true, u)
		lights("marked active", Ink.Get(th))
		row.SetActive(false, u)
		lights("let go", soft)
	}
	row, _, u, _ := stageRow(t, 1, theme.Theme{})
	if row.value.Features != "tnum" {
		t.Fatalf("the readout sets features %q, want tnum", row.value.Features)
	}
	f := gunim.Frame{Scale: 1, Theme: u.Theme()}
	row.value.Text = "11%"
	narrow := row.value.paragraph(f, 0).Size.W
	row.value.Text = "88%"
	if wide := row.value.paragraph(f, 0).Size.W; wide != narrow {
		t.Fatalf("the readout is %v wide at 11%% and %v at 88%%, want one width", narrow, wide)
	}
}

// A disabled slider's row fades its label, its readout, its reset mark and, while the row is active, its active
// fill with the slider, on every frame, and comes back with it. Disabled with the pointer on the reset mark, the mark lets go of its hover. At zoom 1 and
// 1.5, the mark keeps inside its box under the pointer.
func TestADisabledSliderRowFadesWithItsSlider(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		row, w, u, run := stageRow(t, zoom, theme.Theme{})
		row.SetActive(true, u)
		run(60)
		c := row.reset.Center()
		w.Input(input.PointerMove{Pos: c, Time: time.Now()})
		run(3)
		if row.hot.Value() <= 0 {
			t.Fatalf("zoom %v: three frames on the reset mark, it shows no hover", zoom)
		}
		// together runs frames and checks the label, the readout, the mark and the knob fade as one, toward want.
		together := func(what string, want float32) {
			t.Helper()
			was := sliderRowDrawn(t, w).faint[0]
			for i := range 60 {
				run(1)
				d := sliderRowDrawn(t, w)
				if d.mark == nil {
					t.Fatalf("zoom %v: %s, frame %d: the row drew no reset mark", zoom, what, i)
				}
				if m := d.mark.Rect; m.Size().W > row.reset.Size().W || m.Size().H > row.reset.Size().H {
					t.Fatalf("zoom %v: %s, frame %d: the mark is %v, past its box %v", zoom, what, i, m.Size(), row.reset.Size())
				}
				if d.fill == nil {
					t.Fatalf("zoom %v: %s, frame %d: the active row drew no fill", zoom, what, i)
				}
				if got, want := float32(d.fill.Fill.Solid.A), float32(SliderRowActive.Default().A)*d.faint[3]; got < want-1 || got > want+1 {
					t.Fatalf("zoom %v: %s, frame %d: the active fill's alpha is %v, want %v, faded with the knob", zoom, what, i, got, want)
				}
				for k, f := range d.faint {
					if f != d.faint[3] {
						t.Fatalf("zoom %v: %s, frame %d: part %d drew at %v and the knob at %v, want them as one", zoom, what, i, k, f, d.faint[3])
					}
				}
				if now := d.faint[0]; (want-was)*(now-was) < -1e-4 {
					t.Fatalf("zoom %v: %s, frame %d: the row went from %v to %v, want it moving to %v", zoom, what, i, was, now, want)
				} else {
					was = now
				}
			}
			if d := was - want; d < -0.01 || d > 0.01 {
				t.Fatalf("zoom %v: %s: the row settled at %v, want %v", zoom, what, was, want)
			}
		}
		row.Slider.Disabled = true
		together("disabled under the pointer", FaintOpacity.Default())
		if row.hot.Value() > 0.01 {
			t.Fatalf("zoom %v: disabled under the pointer, the mark stays %v lit", zoom, row.hot.Value())
		}
		row.Slider.Disabled = false
		together("enabled again", 1)
	}
}

// A drag of the slider let go over the reset mark leaves the value where the drag took it, and a reset clicked
// while the knob glides counts the readout down on every frame from where the knob is, at zoom 1 and 1.5.
func TestASliderRowResetsOnlyOnAClickOfItsOwn(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		row, w, _, run := stageRow(t, zoom, theme.Theme{})
		s := row.Slider
		// On the knob, which sits at 0.72 of the slider's width after the label.
		at := geom.Pt(SliderRowLabel.Default()+s.size.W*0.72, s.size.H/2)
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		run(1)
		w.Input(input.PointerMove{Pos: geom.Pt(at.X+40, at.Y), Time: time.Now()})
		run(1)
		w.Input(input.PointerMove{Pos: row.reset.Center(), Time: time.Now()})
		run(1)
		w.Input(input.PointerUp{Pos: row.reset.Center(), Button: input.ButtonPrimary, Time: time.Now()})
		run(60)
		if s.Value() == s.Rest || s.Value() < 72 {
			t.Fatalf("zoom %v: a drag let go on the reset mark left %v, want the dragged value", zoom, s.Value())
		}
		// Sent gliding by the app, and reset mid-glide: the readout follows the knob on every frame.
		s.SetValue(10, stageUI(t, w, run))
		run(2)
		c := row.reset.Center()
		click(w, c.X, c.Y)
		for i := range 60 {
			run(1)
			if got, want := row.value.Text, row.format(s.Shown()); got != want {
				t.Fatalf("zoom %v: frame %d of the reset: the readout says %q, want %q", zoom, i, got, want)
			}
		}
		if s.Value() != s.Rest || row.value.Text != "50%" {
			t.Fatalf("zoom %v: the reset left %v, reading %q; want 50%%", zoom, s.Value(), row.value.Text)
		}
	}
}

// The active fill, its bar, the gaps and the reset mark's box come from the theme.
func TestASliderRowsLooksComeFromTheTheme(t *testing.T) {
	th := Dark().With(
		theme.Set(SliderRowActivePadding, geom.Insets{Left: 10, Right: 6, Top: 1, Bottom: 1}),
		theme.Set(SliderRowActiveRadius, 9),
		theme.Set(SliderRowActiveBar, 4),
		theme.Set(SliderRowGap, 10),
		theme.Set(SliderRowResetSize, 20),
	)
	row, w, u, run := stageRow(t, 1, th)
	row.SetActive(true, u)
	run(60)
	var fill, bar *paint.RRectOp
	for _, r := range rrects(w.Offscreen().Ops()) {
		switch r.Fill.Solid {
		case SliderRowActive.Get(u.Theme()):
			fill = r
		case Accent.Get(u.Theme()):
			if bar == nil {
				bar = r
			}
		}
	}
	if fill == nil || bar == nil {
		t.Fatal("an active row drew no fill or no bar")
	}
	if want := (geom.Rect{Min: geom.Pt(-10, -1), Max: geom.Pt(386, 33)}); fill.Rect != want || fill.Radius != 9 {
		t.Fatalf("the active fill is %v round %v, want %v round 9", fill.Rect, fill.Radius, want)
	}
	if bar.Rect.Size().W != 4 || bar.Rect.Min.X != -8 {
		t.Fatalf("the bar is %v, want 4 wide at -8", bar.Rect)
	}
	if row.reset.Size().W != 20 || row.reset.Max.X != 380 {
		t.Fatalf("the reset mark's box is %v, want 20 wide at the row's end", row.reset)
	}
	if end, want := SliderRowLabel.Default()+row.Slider.size.W, 380-20-10-SliderRowValue.Default()-10; end != want {
		t.Fatalf("the slider ends at %v, want %v: the gaps, the readout and the mark after it", end, want)
	}
}

// In a light theme of an app's own, which sets only the base colours, the row's label and readout and the status
// switch's chip follow those colours: the label and readout read at 4.5:1 or more on the background, keeping the
// secondary ink's 68% where that reads so, and the chip keeps the state's colour under the pointer.
func TestARowAndAStatusSwitchFollowAnAppsLightTheme(t *testing.T) {
	hex := func(v uint32) color.NRGBA {
		return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
	}
	for _, c := range []struct{ ink, ground color.NRGBA }{
		{hex(0x20222a), hex(0xfaf8f2)},
		{hex(0x333333), hex(0xf0f0f0)},
		{hex(0x555555), hex(0xffffff)},
	} {
		paper := theme.Make("paper", theme.Set(Ink, c.ink), theme.Set(Background, c.ground),
			theme.Set(Accent, hex(0x1a6dc8)))
		row, w, u, run := stageRow(t, 1, paper)
		d := sliderRowDrawn(t, w)
		soft := c.ink
		soft.A = sliderRowSoft
		for _, part := range []struct {
			what string
			c    color.NRGBA
		}{{"label", d.label.Color}, {"readout", d.value.Color}} {
			if r := paint.ContrastRatio(onGround(part.c, c.ground), c.ground); r < 4.5 {
				t.Errorf("%v on %v: the %s's ink %v reads at %.2f:1, want 4.5:1 or more", c.ink, c.ground, part.what, part.c, r)
			}
			if paint.ContrastRatio(onGround(soft, c.ground), c.ground) >= 4.5 && part.c != soft {
				t.Errorf("%v on %v: the %s's ink is %v, want the secondary ink %v, which reads", c.ink, c.ground, part.what, part.c, soft)
			}
		}
		row.SetActive(true, u)
		run(60)
		if got := sliderRowDrawn(t, w).label.Color; !rgbNear(got, c.ink) {
			t.Errorf("%v on %v: the active row's label is %v, want the theme's Ink", c.ink, c.ground, got)
		}
		s, sw, _, srun := stageStatus(t, 1, paper)
		sw.Input(input.PointerMove{Pos: geom.Pt(s.size.W/2, s.size.H/2), Time: time.Now()})
		srun(60)
		if f := chipFill(t, sw, s); f.R != statusGreen.R || f.G != statusGreen.G || f.B != statusGreen.B {
			t.Errorf("%v on %v: under the pointer the chip is %v, want the state's green", c.ink, c.ground, f)
		}
	}
}
