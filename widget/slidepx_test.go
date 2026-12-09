package widget

import (
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// devRect is op's rectangle in the window's device pixels.
func devRect(op *paint.RRectOp, scale float32) geom.Rect {
	return geom.Rect{Min: op.Transform.Apply(op.Rect.Min).Mul(scale), Max: op.Transform.Apply(op.Rect.Max).Mul(scale)}
}

func wholePx(v float32) bool { return math.Abs(float64(v)-math.Round(float64(v))) < 1e-3 }

// accentOp returns the one rounded rectangle in ops filled with the accent and h logical px tall or less, such as the
// line under a tab, or nil.
func accentOp(t *testing.T, ops []paint.Op, maxH float32) *paint.RRectOp {
	t.Helper()
	var found *paint.RRectOp
	for _, op := range rrects(ops) {
		if op.Fill.Solid == Accent.Default() && op.Rect.Size().H <= maxH {
			if found != nil {
				t.Fatalf("two accent shapes: %v and %v", found.Rect, op.Rect)
			}
			found = op
		}
	}
	return found
}

// offAt holds child at a fraction of a pixel in from the window's corner, as a parent's padding may.
func offAt(child gunim.Node) *Pad {
	p := NewPad(child)
	p.Padding = theme.Fixed(geom.Insets{Top: 5.3, Left: 3.7})
	return p
}

// The line under the chosen tab slides along on every frame of a move,
// a retarget mid-glide too, and keeps the rows it lands on all the way:
// its top and bottom are on the same whole device pixels on every frame,
// at zooms of 1, 1.25 and 1.5, while its ends glide by fractions (#576).
func TestTheTabLineSlidesOnItsRows(t *testing.T) {
	for _, zoom := range []float32{1, 1.25, 1.5} {
		tabs := NewTabBar("Access", "People", "What they get", "Activity")
		w, run := stage(t, &frame{child: offAt(tabs), size: geom.Sz(600, 80)})
		w.Offscreen().SetZoom(zoom)
		run(3)
		scale := w.Offscreen().Scale()
		line := func() geom.Rect {
			op := accentOp(t, w.Offscreen().Ops(), TabLine.Default())
			if op == nil {
				t.Fatalf("zoom %v: the frame drew no line under the tab", zoom)
			}
			return devRect(op, scale)
		}
		rest := line()
		if !wholePx(rest.Min.Y) || !wholePx(rest.Max.Y) {
			t.Fatalf("zoom %v: the line rests at %v, want its top and bottom on whole device pixels", zoom, rest)
		}
		u := stageUI(t, w, run)
		fractions := 0
		for frame := range 90 {
			switch frame {
			case 0:
				tabs.SetSelected(3, u)
			case 6:
				// Turned back mid-glide, by a click.
				sp := tabs.spans[1]
				click(w, 3.7+(sp[0]+sp[1])/2-tabs.off.Value(), 5.3+tabs.head/2)
			}
			run(1)
			got := line()
			if got.Min.Y != rest.Min.Y || got.Max.Y != rest.Max.Y {
				t.Fatalf("zoom %v, frame %d: the line covers rows %v to %v, want %v to %v", zoom, frame,
					got.Min.Y, got.Max.Y, rest.Min.Y, rest.Max.Y)
			}
			if !wholePx(got.Min.X) {
				fractions++
			}
		}
		if tabs.Selected() != 1 {
			t.Fatalf("zoom %v: the click chose tab %d", zoom, tabs.Selected())
		}
		if fractions == 0 {
			t.Errorf("zoom %v: the line's ends stepped whole pixels all the way, want them to glide", zoom)
		}
		if end, in := tabs.line.Value(), tabs.inner[1]; tabs.line.Active() || end != geom.Pt(in[0], in[1]) {
			t.Errorf("zoom %v: the line lands from %v to %v, want under the second title, %v", zoom, end.X, end.Y, in)
		}
	}
}

// The pill of a segmented control slides along on every frame of a move,
// a retarget mid-glide too, and keeps its rows all the way, at zooms of
// 1, 1.25 and 1.5.
func TestTheSegmentedPillSlidesOnItsRows(t *testing.T) {
	for _, zoom := range []float32{1, 1.25, 1.5} {
		s := NewSegmented("Everything", "Pick windows", "Read only")
		s.Fit = true
		w, run := stage(t, &frame{child: offAt(topRow(s)), size: geom.Sz(600, 80)})
		w.Offscreen().SetZoom(zoom)
		run(3)
		scale := w.Offscreen().Scale()
		pill := func() geom.Rect {
			op := accentOp(t, w.Offscreen().Ops(), SegmentedHeight.Default())
			if op == nil {
				t.Fatalf("zoom %v: the frame drew no pill", zoom)
			}
			return devRect(op, scale)
		}
		rest := pill()
		if !wholePx(rest.Min.Y) || !wholePx(rest.Max.Y) {
			t.Fatalf("zoom %v: the pill rests at %v, want its top and bottom on whole device pixels", zoom, rest)
		}
		u := stageUI(t, w, run)
		fractions := 0
		for frame := range 90 {
			switch frame {
			case 0:
				s.SetSelected(2, u)
			case 5:
				// Turned back mid-glide, by a key.
				u.Focus(s)
				w.Input(input.KeyPress{Key: input.KeyLeft})
			}
			run(1)
			got := pill()
			if got.Min.Y != rest.Min.Y || got.Max.Y != rest.Max.Y {
				t.Fatalf("zoom %v, frame %d: the pill covers rows %v to %v, want %v to %v", zoom, frame,
					got.Min.Y, got.Max.Y, rest.Min.Y, rest.Max.Y)
			}
			if !wholePx(got.Min.X) {
				fractions++
			}
		}
		if s.Selected() != 1 {
			t.Fatalf("zoom %v: Left from the third option chose %d", zoom, s.Selected())
		}
		if fractions == 0 {
			t.Errorf("zoom %v: the pill stepped whole pixels all the way, want it to glide", zoom)
		}
	}
}
