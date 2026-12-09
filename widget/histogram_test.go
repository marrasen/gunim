package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// bumps is a picture's levels: each channel a sum of two bumps, as the audit's specimen draws them.
func bumps() (out [3][256]uint32) {
	b := [3][2][3]float64{
		{{70, 28, 900}, {180, 40, 600}},
		{{95, 34, 1000}, {160, 30, 500}},
		{{120, 45, 800}, {210, 18, 400}},
	}
	for c := range 3 {
		for i := range 256 {
			v := 0.0
			for _, k := range b[c] {
				d := float64(i) - k[0]
				v += k[2] * math.Exp(-d*d/(2*k[1]*k[1]))
			}
			out[c][i] = uint32(v * 100)
		}
	}
	return out
}

// lightsIn returns the areas among ops added as light, one for each channel that shows.
func lightsIn(ops []paint.Op) []*paint.AreaOp {
	var out []*paint.AreaOp
	for _, a := range areasIn(ops) {
		if a.Blend == paint.BlendAdd {
			out = append(out, a)
		}
	}
	return out
}

// areasIn returns the areas among ops.
func areasIn(ops []paint.Op) []*paint.AreaOp {
	var out []*paint.AreaOp
	for _, op := range ops {
		if a, ok := op.(*paint.AreaOp); ok {
			out = append(out, a)
		}
	}
	return out
}

// quads counts the quads ops draw: a rounded rectangle, a glyph run and a mask each, and a quad for each
// stretch of an area or a ribbon that shows.
func quads(ops []paint.Op) int {
	n := 0
	for _, op := range ops {
		switch op := op.(type) {
		case *paint.RRectOp, *paint.TextOp, *paint.MaskOp:
			n++
		case *paint.AreaOp:
			n += len(op.Points) - 1
		case *paint.RibbonOp:
			for i := range len(op.Points) - 1 {
				if op.Points[i].Color.A > 0 || op.Points[i+1].Color.A > 0 {
					n++
				}
			}
		}
	}
	return n
}

// A histogram 296 px wide draws each channel twice as one area of about a point each 3 px: first in black at the
// channel's alpha, covering the well under it, then added as light over it. No column of pixels is drawn on its
// own: 6 areas of 100 points, about 600 quads, where a column each drew up to 888 rounded rectangles.
func TestAHistogramDrawsEachChannelAsOneArea(t *testing.T) {
	h := NewHistogram()
	w, run := stage(t, &frame{child: h, size: geom.Sz(296, 96)})
	run(1)
	do(t, w, func(u *gunim.UI) { h.SetCounts(bumps(), u) })
	run(60)
	ops := painted(h, geom.Sz(296, 96))
	areas := areasIn(ops)
	if len(areas) != 6 {
		t.Fatalf("the histogram draws %d areas, want two for each channel", len(areas))
	}
	inks := []color.NRGBA{HistogramRed.Default(), HistogramGreen.Default(), HistogramBlue.Default()}
	for c, a := range areas {
		if n := len(a.Points); n < 90 || n > 110 {
			t.Errorf("area %d has %d points across 296 px, want about one each 3 px", c, n)
		}
		cover, light := color.NRGBA{A: inks[c%3].A}, inks[c%3]
		if c < 3 && (a.Blend == paint.BlendAdd || a.Points[0].Color != cover) {
			t.Errorf("area %d is drawn with blend %v in %v, want laid over the well in %v", c, a.Blend, a.Points[0].Color, cover)
		}
		if c >= 3 && (a.Blend != paint.BlendAdd || a.Points[0].Color != light) {
			t.Errorf("area %d is drawn with blend %v in %v, want added as light in %v", c, a.Blend, a.Points[0].Color, light)
		}
		if c >= 3 {
			for k, q := range a.Points {
				if q.At != areas[c-3].Points[k].At {
					t.Fatalf("channel %d's light runs through %v at point %d, and its cover through %v", c-3, q.At, k,
						areas[c-3].Points[k].At)
				}
			}
		}
		for _, q := range a.Points {
			if q.At.Y < HistogramInset.Default().Top-0.01 || q.At.Y > 96 || q.Base.Y != 96 || q.At.X != q.Base.X {
				t.Fatalf("channel %d has a point at %v over %v, want inside the box under its inset, over the floor", c, q.At, q.Base)
			}
		}
	}
	if n := len(rrects(ops)); n != 1 {
		t.Errorf("the histogram draws %d rounded rectangles, want only its box", n)
	}
	if n := quads(ops); n > 640 {
		t.Errorf("the histogram draws %d quads, want about 600", n)
	}
	t.Logf("a histogram 296 px wide draws %d quads", quads(ops))
}

// Its radius, inset, edge, foot and line come from the theme.
func TestAHistogramsLookComesFromTheTheme(t *testing.T) {
	edge := HistogramFill.Default()
	edge.R = 0x80
	th := theme.NewLive(theme.Make("test",
		theme.Set(HistogramRadius, 9),
		theme.Set(HistogramInset, geom.Insets{Top: 20, Bottom: 4, Left: 2, Right: 2}),
		theme.Set(HistogramEdge, edge),
		theme.Set(HistogramFoot, 0.25),
		theme.Set(HistogramLine, 1.5),
	))
	h := NewHistogram()
	w, run := stage(t, &frame{child: h, size: geom.Sz(296, 96)})
	run(1)
	do(t, w, func(u *gunim.UI) { h.SetCounts(bumps(), u) })
	run(60)
	ops := paintedIn(h, geom.Sz(296, 96), th)
	box := rrects(ops)[0]
	if box.Radius != 9 || box.Inset[0].Color != edge || box.Inset[0].Spread != 1 {
		t.Errorf("the box is %+v, want radius 9 and a 1 px ring of the theme's edge", box)
	}
	areas := areasIn(ops)
	for _, a := range areas {
		first, last := a.Points[0], a.Points[len(a.Points)-1]
		if first.At.X != 2 || last.At.X != 294 {
			t.Errorf("an area runs from %v to %v, want 2 to 294", first.At.X, last.At.X)
		}
		for _, q := range a.Points {
			if q.At.Y < 20-0.01 || q.At.Y > 92+0.01 {
				t.Fatalf("a point at %v lies outside the inset of 20 over and 4 under", q.At)
			}
			if want := paint.Faded(q.Color, 0.25); q.BaseColor != want {
				t.Fatalf("a foot is %v, want a quarter of %v", q.BaseColor, q.Color)
			}
		}
	}
	ribbons := 0
	for _, op := range ops {
		if r, ok := op.(*paint.RibbonOp); ok {
			ribbons++
			if r.Points[0].Width != 1.5 || r.Points[0].Color.A != 0xff {
				t.Errorf("a top line is %+v, want 1.5 wide in the channel's colour, whole", r.Points[0])
			}
		}
	}
	if ribbons != 3 {
		t.Errorf("the histogram draws %d lines along the tops, want 3", ribbons)
	}
}

// Its Empty node shows while it has no counts. On every frame as counts arrive, the channels rise and the node
// fades out; on every frame after Clear, they sink and it fades back in.
func TestAHistogramsEmptyNodeFadesAsCountsComeAndGo(t *testing.T) {
	h := NewHistogram()
	h.Empty = NewLabel("No photo")
	w, run := stage(t, &frame{child: h, size: geom.Sz(296, 96)})
	run(2)
	if !h.IsEmpty() || h.blank.Value() != 1 {
		t.Fatalf("a new histogram is empty %v with its Empty node at %v, want shown", h.IsEmpty(), h.blank.Value())
	}
	if n := len(glyphRuns(w.Offscreen().Ops())); n == 0 {
		t.Fatal("an empty histogram draws no Empty node")
	}
	peak := func() float32 {
		s := h.shown()
		var v float32
		for c := range s {
			for _, x := range &s[c] {
				v = max(v, x)
			}
		}
		return v
	}
	do(t, w, func(u *gunim.UI) { h.SetCounts(bumps(), u) })
	lastBlank, lastPeak := float32(1), float32(0)
	for i := range 60 {
		run(1)
		b, p := h.blank.Value(), peak()
		if b > lastBlank+1e-4 || p < lastPeak-1e-4 {
			t.Fatalf("frame %d of counts arriving: the Empty node went %v to %v, the tallest channel %v to %v", i, lastBlank, b, lastPeak, p)
		}
		lastBlank, lastPeak = b, p
	}
	if lastBlank > 0.01 || lastPeak < 0.99 || len(glyphRuns(w.Offscreen().Ops())) != 0 {
		t.Fatalf("settled with counts, the Empty node is at %v and the channels at %v", lastBlank, lastPeak)
	}
	// Half way through new counts, Clear sinks them from where they are.
	do(t, w, func(u *gunim.UI) { h.SetCounts([3][256]uint32{}, u) })
	run(4)
	do(t, w, func(u *gunim.UI) { h.Clear(u) })
	for i := range 60 {
		run(1)
		b, p := h.blank.Value(), peak()
		if b < lastBlank-1e-4 || p > lastPeak+1e-4 {
			t.Fatalf("frame %d of clearing: the Empty node went %v to %v, the tallest channel %v to %v", i, lastBlank, b, lastPeak, p)
		}
		lastBlank, lastPeak = b, p
	}
	if !h.IsEmpty() || lastBlank < 0.99 || lastPeak > 0.001 || len(areasIn(w.Offscreen().Ops())) != 0 {
		t.Fatalf("cleared, the Empty node is at %v and the channels at %v", lastBlank, lastPeak)
	}
}

// glyphRuns returns the glyph runs among ops.
func glyphRuns(ops []paint.Op) []*paint.TextOp {
	var out []*paint.TextOp
	for _, op := range ops {
		if r, ok := op.(*paint.TextOp); ok {
			out = append(out, r)
		}
	}
	return out
}

// At rest, laid out on half pixels, the histogram's box and the drop zone's fill stand on whole device pixels, at
// zoom 1 and at zoom 1.5, and so do the top and bottom of the progress bar's track and fill. Their round ends stay
// where layout puts them, as a circle's curve does.
func TestHistogramProgressAndDropZoneAreCrispAtRest(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		h := NewHistogram()
		bar := NewProgressBar()
		bar.SetValue(0.4, nil)
		barBox := NewBox(bar)
		barBox.Width, barBox.Height = 200.5, 6
		zone := NewDropZone(NewBox(nil))
		zone.Outlined = true
		zoneBox := NewBox(zone)
		zoneBox.Width, zoneBox.Height = 226.5, 168.5
		histBox := NewBox(h)
		histBox.Width = 296.5
		ground := NewBox(nil)
		ground.Width, ground.Height = 600, 400
		o := NewOverlay(ground).Add(histBox, AtTopLeft, geom.Pt(10.5, 10.5)).Add(barBox, AtTopLeft, geom.Pt(20.5, 150.25)).
			Add(zoneBox, AtTopLeft, geom.Pt(300.5, 180.5))
		w, run := stage(t, &frame{child: o, size: geom.Sz(600, 400)})
		w.Offscreen().SetZoom(zoom)
		run(1)
		do(t, w, func(u *gunim.UI) { h.SetCounts(bumps(), u) })
		run(60)
		sc := w.Offscreen().Scale()
		checked := 0
		for _, r := range rrects(w.Offscreen().Ops()) {
			fill := r.Fill.Solid
			switch fill {
			case HistogramFill.Default(), ProgressTrack.Default(), Accent.Default(), DropZoneFill.Default():
			default:
				continue
			}
			lo, hi := r.Transform.Apply(r.Rect.Min).Mul(sc), r.Transform.Apply(r.Rect.Max).Mul(sc)
			if r.Radius*2 >= r.Rect.Size().H {
				lo.X, hi.X = 0, 0
			}
			if !wholeRect(geom.Rect{Min: lo, Max: hi}) {
				t.Errorf("at zoom %v a box in %v lies over %v to %v device pixels, want whole ones", zoom, fill, lo, hi)
			}
			checked++
		}
		if checked != 4 {
			t.Fatalf("at zoom %v found %d of the four boxes", zoom, checked)
		}
	}
}
