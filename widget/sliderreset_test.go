package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// ptAbs is how far p is from the origin, along the larger axis.
func ptAbs(p geom.Point) float32 { return max(abs32(p.X), abs32(p.Y)) }

// resetBack returns the backdrop drawn behind a slider row's reset mark, found as the rounded rectangle over the
// mark's box, in device pixels, or nil where none is drawn.
func resetBack(t *testing.T, ops []paint.Op, box geom.Rect, scale float32) *paint.RRectOp {
	t.Helper()
	box = geom.Rect{Min: box.Min.Mul(scale), Max: box.Max.Mul(scale)}
	var found *paint.RRectOp
	for _, op := range rrects(ops) {
		d := devRect(op, scale)
		if abs32(d.Min.X-box.Min.X) > 1 || abs32(d.Min.Y-box.Min.Y) > 1 || abs32(d.Max.X-box.Max.X) > 1 ||
			abs32(d.Max.Y-box.Max.Y) > 1 {
			continue
		}
		if found != nil {
			t.Fatal("two backdrops behind the reset mark")
		}
		found = op
	}
	return found
}

// A slider row's reset mark lights a backdrop under the pointer, on every frame, at zooms 1 and 1.5. The pointer
// comes over the mark, leaves part way in and comes back, the theme switches to the light one while the mark is lit,
// and the pointer leaves. The backdrop fades in and out with no jump, on whole device pixels, lands on
// SliderRowResetHover as each theme makes it, and is gone at rest, where the window rests too. The mark turns on the
// way and lands upright, at its size at rest, under the pointer.
func TestASliderRowsResetLightsABackdropOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		row, w, u, run := stageRow(t, zoom, Dark())
		scale := w.Offscreen().Scale()
		on, off := row.reset.Center(), geom.Pt(row.reset.Min.X-40, row.reset.Center().Y)
		back := func() color.NRGBA {
			if op := resetBack(t, w.Offscreen().Ops(), row.reset, scale); op != nil {
				d := devRect(op, scale)
				for _, v := range []float32{d.Min.X, d.Min.Y, d.Max.X, d.Max.Y} {
					if !wholePx(v) {
						t.Fatalf("zoom %v: the backdrop %v is off whole device pixels", zoom, d)
					}
				}
				return op.Fill.Solid
			}
			return color.NRGBA{}
		}
		if got := back(); got.A > 0 {
			t.Fatalf("zoom %v: at rest the reset mark has a backdrop in %v", zoom, got)
		}
		// mark is where the reset mark's corners are drawn, in the window's space.
		mark := func() [2]geom.Point {
			m := sliderRowDrawn(t, w).mark
			if m == nil {
				t.Fatalf("zoom %v: no reset mark", zoom)
			}
			return [2]geom.Point{m.Transform.Apply(m.Rect.Min), m.Transform.Apply(m.Rect.Max)}
		}
		still := mark()
		turned := false
		was := back()
		for frame := range 200 {
			switch frame {
			case 0, 9:
				w.Input(input.PointerMove{Pos: on})
			case 4:
				w.Input(input.PointerMove{Pos: off})
			case 40:
				u.UseTheme(Light())
			case 120:
				w.Input(input.PointerMove{Pos: off})
			}
			run(1)
			got := back()
			if d := apart(was, got); d > 0x08 {
				t.Fatalf("zoom %v, frame %d: the backdrop jumps from %v to %v", zoom, frame, was, got)
			}
			was = got
			// Before the theme switch moves the row, the mark turns as the pointer comes and goes.
			if m := mark(); frame < 40 && ptAbs(m[0].Sub(still[0])) > 0.5 {
				turned = true
			}
			switch frame {
			case 39, 119:
				nearInk(t, "under the pointer, the backdrop", got, resetHover(u.Theme()))
				// Upright and at its size at rest: its corners square on its box's centre, SliderRowResetIcon apart.
				m, c, d := mark(), row.reset.Center(), SliderRowResetIcon.Get(u.Theme())
				want := [2]geom.Point{geom.Pt(c.X-d/2, c.Y-d/2), geom.Pt(c.X+d/2, c.Y+d/2)}
				if ptAbs(m[0].Sub(want[0])) > 0.01 || ptAbs(m[1].Sub(want[1])) > 0.01 {
					t.Errorf("zoom %v, frame %d: under the pointer the mark is drawn at %v, want upright at %v", zoom,
						frame, m, want)
				}
			case 199:
				if got.A > 0 {
					t.Errorf("zoom %v: with the pointer gone, the backdrop is %v", zoom, got)
				}
			}
		}
		if !turned {
			t.Errorf("zoom %v: the mark never turned as the pointer came and went", zoom)
		}
		run(30)
		if !w.Still() {
			t.Errorf("zoom %v: the window asks for frames once the backdrop has gone", zoom)
		}
	}
}

// A slider with a rest and FillFrom set to SliderFillFromMin fills from Min to its knob on every frame as it glides back to
// rest, and shows rest's mark under the fill. With the zero FillFrom it fills from rest, and at rest shows no fill.
func TestASliderFillsFromMinOrFromRest(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		row, w, u, run := stageRow(t, zoom, Dark())
		th := u.Theme()
		fills := func() (fill, knob *paint.RRectOp, mark bool) {
			for _, op := range rrects(w.Offscreen().Ops()) {
				switch {
				case op.Fill.Solid == Accent.Get(th) && op.Rect.Size().H <= SliderTrack.Get(th)+0.01:
					if fill != nil {
						t.Fatalf("zoom %v: two fills", zoom)
					}
					fill = op
				case op.Fill.Solid == Knob.Get(th):
					knob = op
				case op.Fill.Solid == SliderRestMark.Get(th):
					mark = true
				}
			}
			if knob == nil {
				t.Fatalf("zoom %v: no knob", zoom)
			}
			return fill, knob, mark
		}
		// From rest: the fill runs from 50 to the knob at 72.
		fill, knob, _ := fills()
		if fill == nil || abs32(fill.Rect.Max.X-knob.Rect.Center().X) > 0.01 || fill.Rect.Size().W > knob.Rect.Center().X/2 {
			t.Fatalf("zoom %v: from rest, the fill is %v with the knob at %v", zoom, fill, knob.Rect.Center())
		}
		row.Slider.FillFrom = SliderFillFromMin
		u.Invalidate()
		run(1)
		start, _, _ := fills()
		x0 := start.Rect.Min.X
		// The reset sends the knob gliding back to rest; the fill keeps its start at Min and its end at the knob.
		click(w, row.reset.Center().X, row.reset.Center().Y)
		for frame := range 90 {
			run(1)
			fill, knob, mark := fills()
			if fill == nil {
				t.Fatalf("zoom %v, frame %d: no fill from Min", zoom, frame)
			}
			if fill.Rect.Min.X != x0 || abs32(fill.Rect.Max.X-knob.Rect.Center().X) > 0.01 {
				t.Fatalf("zoom %v, frame %d: the fill runs %v-%v, want from %v to the knob at %v", zoom, frame,
					fill.Rect.Min.X, fill.Rect.Max.X, x0, knob.Rect.Center().X)
			}
			if !mark {
				t.Fatalf("zoom %v, frame %d: rest's mark is gone", zoom, frame)
			}
		}
		if v := row.Slider.Value(); v != 50 {
			t.Fatalf("zoom %v: the reset left the slider at %v, want 50", zoom, v)
		}
		// Back on the zero FillFrom at rest, the fill is gone to nothing.
		row.Slider.FillFrom = SliderFillFromRest
		u.Invalidate()
		run(1)
		if fill, _, _ := fills(); fill != nil && fill.Rect.Size().W > 0.01 {
			t.Fatalf("zoom %v: from rest, at rest, the fill is %v wide", zoom, fill.Rect.Size().W)
		}
	}
}
