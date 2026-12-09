package widget

import (
	"fmt"
	"reflect"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// plainLive is the default theme, for where tickSpan puts a label.
var plainLive = theme.NewLive(Dark())

// tickSets are the ticks the label tests run: the mockup's four, eleven tens, and a set out of order with two labels
// at one value and one past the range.
var tickSets = map[string][]SliderTick{
	"mockup": {{At: 0, Label: "1 min"}, {At: 34, Label: "15 min"}, {At: 67, Label: "1 hour"}, {At: 100, Label: "1 day"}},
	"tens": func() []SliderTick {
		ts := make([]SliderTick, 0, 11)
		for i := range 11 {
			ts = append(ts, SliderTick{At: float32(i * 10), Label: strconv.Itoa(i*10) + " %"})
		}
		return ts
	}(),
	"jumbled": {{At: 100, Label: "high"}, {At: 50, Label: "middle"}, {At: 0, Label: "low"}, {At: 50, Label: "half"},
		{At: 120, Label: "past"}, {At: 25, Label: ""}},
}

// checkTickLabels checks the labels of s as they show now. Every label drawn, fading in or wholly shown, keeps
// SliderTickGap clear of every other; once the fades rest, every label drawn is wholly shown, the one at Min is among them, and the
// one at Max shows exactly where it is clear of the one at Min. The labels drawn are the ones that show, where
// tickSpan has them.
func checkTickLabels(t *testing.T, w *gunim.Window, s *Slider, rest bool, what string) {
	t.Helper()
	gap := SliderTickGap.Default()
	var drawn []int
	for i, tk := range s.Ticks {
		if tk.Label == "" || tk.At < s.Min || tk.At > s.Max {
			continue
		}
		v := s.tickShown[i].Value()
		if v > 0 {
			drawn = append(drawn, i)
		}
		if rest && v > 0 && v < 1 {
			t.Fatalf("%s: at rest the label %q is %v shown", what, tk.Label, v)
		}
	}
	for a := range drawn {
		for b := a + 1; b < len(drawn); b++ {
			alo, ahi := s.tickSpan(drawn[a], plainLive)
			blo, bhi := s.tickSpan(drawn[b], plainLive)
			if !(ahi+gap <= blo+0.01 || bhi+gap <= alo+0.01) {
				t.Fatalf("%s: %q over %v to %v and %q over %v to %v touch", what, s.Ticks[drawn[a]].Label, alo, ahi,
					s.Ticks[drawn[b]].Label, blo, bhi)
			}
		}
	}
	var labels int
	for _, op := range textOps(w.Offscreen().Ops()) {
		if c := op.Color; c.R == SliderTickInk.Default().R && c.G == SliderTickInk.Default().G && c.B == SliderTickInk.Default().B {
			if labels < len(drawn) {
				lo, _ := s.tickSpan(drawn[labels], plainLive)
				if x := op.Transform.Apply(geom.Point{}).X; x < lo-1 || x > lo+1 {
					t.Fatalf("%s: the label %q is drawn at %v, its place %v", what, s.Ticks[drawn[labels]].Label, x, lo)
				}
			}
			labels++
		}
	}
	if labels != len(drawn) {
		t.Fatalf("%s: drew %d labels, want the %d that show", what, labels, len(drawn))
	}
	if !rest {
		return
	}
	head, tail := -1, -1
	for i, tk := range s.Ticks {
		if tk.Label == "" || tk.At < s.Min || tk.At > s.Max {
			continue
		}
		if head < 0 || tk.At < s.Ticks[head].At {
			head = i
		}
		if tail < 0 || tk.At >= s.Ticks[tail].At {
			tail = i
		}
	}
	if s.tickShown[head].Value() != 1 {
		t.Fatalf("%s: the label at Min, %q, is hidden", what, s.Ticks[head].Label)
	}
	hlo, hhi := s.tickSpan(head, plainLive)
	tlo, thi := s.tickSpan(tail, plainLive)
	if apart := hhi+gap <= tlo || thi+gap <= hlo; apart != (s.tickShown[tail].Value() == 1) {
		t.Fatalf("%s: the label at Max, %q, shows %v; clear of the one at Min %v", what, s.Ticks[tail].Label,
			s.tickShown[tail].Value(), apart)
	}
}

// A slider's tick labels never touch, at any width, zoom or text size: as the slider narrows a frame at a time, and
// widens again, the labels it has no room for fade out and back in, the ends kept, and once the fades rest none
// touches. The screen reader hears the same value at every width.
func TestASlidersTickLabelsNeverTouch(t *testing.T) {
	for name, ticks := range tickSets {
		for _, zoom := range []float32{1, 1.5} {
			for _, scale := range []float32{1, 1.5} {
				what := fmt.Sprintf("%s at zoom %v, text %v", name, zoom, scale)
				s := NewSlider(0, 100)
				s.Label = "Lock after"
				s.Ticks = ticks
				s.SetValue(34, nil)
				fr := &frame{child: NewThemed(s, theme.ScaleText(Dark(), scale)), size: geom.Sz(520, 90)}
				w, run := stage(t, fr)
				w.Offscreen().SetZoom(zoom)
				u := stageUI(t, w, run)
				run(2)
				access := s.Access()
				checkTickLabels(t, w, s, true, what+", wide")
				if name == "mockup" && scale == 1 {
					for i := range s.Ticks {
						if s.tickShown[i].Value() != 1 {
							t.Fatalf("%s: at 520 px the label %q is hidden", what, s.Ticks[i].Label)
						}
					}
				}
				for _, step := range []float32{-7, 11} {
					for {
						fr.size.W += step
						if fr.size.W < 20 || fr.size.W > 520 {
							break
						}
						u.Invalidate()
						run(1)
						checkTickLabels(t, w, s, false, fmt.Sprintf("%s, %v px wide", what, fr.size.W))
						if fr.size.W < 400 && int(fr.size.W)%5 == 0 {
							run(40)
							checkTickLabels(t, w, s, true, fmt.Sprintf("%s, at rest %v px wide", what, fr.size.W))
						}
					}
					run(40)
					checkTickLabels(t, w, s, true, fmt.Sprintf("%s, at rest %v px wide", what, fr.size.W))
				}
				if got := s.Access(); !reflect.DeepEqual(got, access) {
					t.Fatalf("%s: the screen reader hears %+v, was %+v", what, got, access)
				}
			}
		}
	}
}

// fullRow is a button, a slider whose track spans it with knob.halo 4, and a value, in a row 4 px apart: closer than
// the knob's overhang. clicks counts the button's clicks.
type fullRow struct {
	w      *gunim.Window
	u      *gunim.UI
	run    func(int)
	fr     *frame
	s      *Slider
	clicks int
}

func fullSliderRow(t *testing.T, v float32) *fullRow {
	t.Helper()
	f := &fullRow{s: NewSlider(0, 100)}
	f.s.SetValue(v, nil)
	b := NewButton("Reset")
	b.OnClick = func(*gunim.UI) gunim.Intent { f.clicks++; return nil }
	slider := NewThemed(f.s, theme.Make("full", theme.Set(SliderInset, 0), theme.Set(KnobHalo, 4)))
	r := Row(b, slider, NewLabel("100 %"))
	r.Gap = theme.Fixed[float32](4)
	r.Grow(slider, 1)
	f.fr = &frame{child: r, size: geom.Sz(560, 40)}
	f.w, f.run = stage(t, f.fr)
	f.u = stageUI(t, f.w, f.run)
	f.run(2)
	return f
}

// sliderAt returns where the slider lies in the window.
func sliderAt(t *testing.T, u *gunim.UI, s *Slider) geom.Rect {
	t.Helper()
	r, ok := u.Bounds(s)
	if !ok {
		t.Fatal("the slider was not drawn")
	}
	return r
}

// With slider.inset 0 the knob at an end reaches past the slider: there it takes a press and a drag, while the
// button beside it keeps the presses on its own box, and past a knob that is not at the end the press is the row's.
func TestTheKnobPastAFullWidthTrackTakesThePointer(t *testing.T) {
	t.Run("at Min", func(t *testing.T) {
		f := fullSliderRow(t, 0)
		w, u, run, s := f.w, f.u, f.run, f.s
		r := sliderAt(t, u, s)
		y := r.Min.Y + ControlHeight.Default()/2
		w.Input(input.PointerDown{Pos: geom.Pt(r.Min.X-3, y), Clicks: 1, Time: time.Now()})
		run(1)
		if !s.Held() || s.Value() != 0 {
			t.Fatalf("a press 3 px left of the slider, on its knob, held %v and set %v; want the knob taken at 0",
				s.Held(), s.Value())
		}
		w.Input(input.PointerMove{Pos: geom.Pt(r.Min.X-3+r.Size().W/4, y)})
		w.Input(input.PointerUp{Pos: geom.Pt(r.Min.X-3+r.Size().W/4, y)})
		run(30)
		if v := s.Value(); v < 24.9 || v > 25.1 {
			t.Fatalf("a drag a quarter of the track from the knob's overhang set %v, want 25", v)
		}
		if f.clicks != 0 {
			t.Fatalf("the button took %d clicks", f.clicks)
		}
	})
	t.Run("the button keeps its box", func(t *testing.T) {
		f := fullSliderRow(t, 0)
		w, u, run, s := f.w, f.u, f.run, f.s
		r := sliderAt(t, u, s)
		click(w, r.Min.X-6, r.Min.Y+ControlHeight.Default()/2)
		run(30)
		if f.clicks != 1 || s.Held() || s.Value() != 0 {
			t.Fatalf("a click on the button, inside the knob's reach, clicked it %d times; the slider held %v at %v",
				f.clicks, s.Held(), s.Value())
		}
	})
	t.Run("at Max", func(t *testing.T) {
		f := fullSliderRow(t, 100)
		w, u, run, s := f.w, f.u, f.run, f.s
		r := sliderAt(t, u, s)
		y := r.Min.Y + ControlHeight.Default()/2
		w.Input(input.PointerMove{Pos: geom.Pt(r.Max.X+3, y)})
		run(30)
		if s.hover.Target() != 1 {
			t.Fatal("the pointer over the knob past the right end left it unlit")
		}
		w.Input(input.PointerDown{Pos: geom.Pt(r.Max.X+3, y), Clicks: 1, Time: time.Now()})
		w.Input(input.PointerMove{Pos: geom.Pt(r.Max.X+3-r.Size().W/2, y)})
		run(1)
		w.Input(input.PointerUp{Pos: geom.Pt(r.Max.X+3-r.Size().W/2, y)})
		run(30)
		if v := s.Value(); v < 49.9 || v > 50.1 {
			t.Fatalf("a drag half the track from the knob's overhang at Max set %v, want 50", v)
		}
	})
	t.Run("in the middle", func(t *testing.T) {
		f := fullSliderRow(t, 50)
		w, u, run, s := f.w, f.u, f.run, f.s
		r := sliderAt(t, u, s)
		click(w, r.Min.X-3, r.Min.Y+ControlHeight.Default()/2)
		run(30)
		if s.Held() || s.Value() != 50 || f.clicks != 0 {
			t.Fatalf("a click left of the slider with its knob in the middle held %v, set %v and clicked the button %d times",
				s.Held(), s.Value(), f.clicks)
		}
	})
}

// A drag taken on the knob's overhang goes on as the slider is resized under it, on every frame: the knob stays held,
// the value in range, the knob drawn where the value is, and its overhang where the knob reaches. Let go past the end,
// over the overhang, the knob stays lit.
func TestADragFromTheOverhangSurvivesAResize(t *testing.T) {
	f := fullSliderRow(t, 0)
	w, u, run, fr, s := f.w, f.u, f.run, f.fr, f.s
	r := sliderAt(t, u, s)
	y := r.Min.Y + ControlHeight.Default()/2
	x := r.Min.X - 4
	w.Input(input.PointerDown{Pos: geom.Pt(x, y), Clicks: 1, Time: time.Now()})
	run(1)
	for i := range 60 {
		if i < 30 {
			x += 9
		} else {
			x -= 11
		}
		fr.size.W -= 3
		u.Invalidate()
		w.Input(input.PointerMove{Pos: geom.Pt(x, y)})
		run(1)
		if !s.Held() {
			t.Fatalf("frame %d: the drag let go of the knob", i)
		}
		if v := s.Value(); v < 0 || v > 100 {
			t.Fatalf("frame %d: the value is %v, outside 0 to 100", i, v)
		}
		var knob geom.Rect
		for _, op := range rrects(w.Offscreen().Ops()) {
			if op.Fill.Solid == Knob.Default() {
				knob = op.Rect
			}
		}
		at := s.at.Value() * s.size.W
		if c := knob.Center().X; c < at-0.75 || c > at+0.75 {
			t.Fatalf("frame %d: the knob's middle is at %v, its place %v", i, c, at)
		}
		want := max(0, -knob.Min.X)
		if o := s.Overhang(); o.Left < want-0.01 || o.Left > want+0.01 || o.Right != max(0, knob.Max.X-s.size.W) {
			t.Fatalf("frame %d: the overhang is %+v round a knob over %v in a slider %v wide", i, o, knob, s.size.W)
		}
	}
	w.Input(input.PointerMove{Pos: geom.Pt(r.Min.X-3, y)})
	run(30)
	if s.Value() != 0 {
		t.Fatalf("dragged back past the start, the value is %v, want 0", s.Value())
	}
	w.Input(input.PointerUp{Pos: geom.Pt(r.Min.X-3, y)})
	run(30)
	if s.Held() || s.hover.Target() != 1 {
		t.Fatalf("let go over the knob's overhang: held %v, lit %v; want let go and lit", s.Held(), s.hover.Target())
	}
}

// keptTicks returns the labels s shows, by their place in s.Ticks.
func keptTicks(s *Slider) map[int]bool {
	kept := map[int]bool{}
	for i, k := range s.tickKeep {
		if k {
			kept[i] = true
		}
	}
	return kept
}

// A slider in a Grid's Auto column is measured at one width and laid out at another. Its labels follow the width it
// is laid out at: they arrive, and the window comes to rest.
func TestTickLabelsInAnAutoColumnArriveAndRest(t *testing.T) {
	s := NewSlider(0, 100)
	s.Ticks = tickSets["tens"]
	ref := NewSlider(0, 100)
	ref.Ticks = tickSets["tens"]
	words := NewLabel("Lock the screen after this long without a key or a touch")
	w, run := stage(t, &frame{child: NewGrid([]Track{Auto()}, words, s), size: geom.Sz(800, 200)})
	run(120)
	if s.size.W <= FieldWidth.Default() {
		t.Fatalf("the slider is %v wide, want the label's width, past the %v it is measured at", s.size.W,
			FieldWidth.Default())
	}
	if !w.Still() {
		t.Fatal("after 120 frames the window still moves")
	}
	checkTickLabels(t, w, s, true, "in an Auto column")
	_, runRef := stage(t, &frame{child: ref, size: s.size})
	runRef(2)
	if got, want := keptTicks(s), keptTicks(ref); !reflect.DeepEqual(got, want) {
		t.Fatalf("at %v px in an Auto column the labels %v show, want %v as at that width alone", s.size.W, got, want)
	}
	for i := range keptTicks(s) {
		if v := s.tickShown[i].Value(); v != 1 {
			t.Fatalf("the label %q is %v shown", s.Ticks[i].Label, v)
		}
	}
}

// A slider that widens a pixel a frame only adds labels, and one that narrows only takes them away. The labels shown,
// but for the last, are evenly spaced along the ticks from Min.
func TestAWiderSliderOnlyAddsTickLabels(t *testing.T) {
	for name, ticks := range tickSets {
		for _, scale := range []float32{1, 1.5} {
			what := fmt.Sprintf("%s, text %v", name, scale)
			s := NewSlider(0, 100)
			s.Ticks = ticks
			fr := &frame{child: NewThemed(s, theme.ScaleText(Dark(), scale)), size: geom.Sz(20, 90)}
			w, run := stage(t, fr)
			u := stageUI(t, w, run)
			run(2)
			for _, step := range []float32{1, -1} {
				was := keptTicks(s)
				for fr.size.W+step >= 20 && fr.size.W+step <= 560 {
					fr.size.W += step
					u.Invalidate()
					run(1)
					now := keptTicks(s)
					grew, shrank := now, was
					if step < 0 {
						grew, shrank = was, now
					}
					for i := range shrank {
						if !grew[i] {
							t.Fatalf("%s: from %v to %v px the label %q went the wrong way", what, fr.size.W-step,
								fr.size.W, s.Ticks[i].Label)
						}
					}
					var places []int
					for j, i := range s.tickOrder {
						if now[i] && j != len(s.tickOrder)-1 {
							places = append(places, j)
						}
					}
					for k := 2; k < len(places); k++ {
						if places[k]-places[k-1] != places[1]-places[0] {
							t.Fatalf("%s: at %v px the labels show at %v along the ticks, unevenly", what, fr.size.W, places)
						}
					}
					checkTickLabels(t, w, s, false, fmt.Sprintf("%s, %v px", what, fr.size.W))
					was = now
				}
			}
		}
	}
}
