package widget

import (
	"fmt"
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
)

// bump is one channel's counts as one smooth bump at mid, s bins wide, peak tall, and the other two empty.
func bump(mid, s, peak float64) (out [3][256]uint32) {
	for i := range 256 {
		d := float64(i) - mid
		out[0][i] = uint32(peak * math.Exp(-d*d/(2*s*s)))
	}
	return out
}

// rises checks that a's line climbs to its peak and falls after it, never stepping back on either side: the
// height of a smooth bump with no stairs on its slopes.
func rises(t *testing.T, what string, a *paint.AreaOp) {
	t.Helper()
	top := 0
	for k, q := range a.Points {
		if q.At.Y < a.Points[top].At.Y {
			top = k
		}
	}
	for k := 1; k < len(a.Points); k++ {
		y0, y1 := a.Points[k-1].At.Y, a.Points[k].At.Y
		// Up the screen is up the histogram: before the peak y falls, after it y grows.
		if k <= top && y1 > y0+1e-3 || k > top && y1 < y0-1e-3 {
			t.Fatalf("%s: the line steps back at point %d of %d, from %v to %v, its peak at %d", what, k, len(a.Points),
				y0, y1, top)
		}
	}
}

// A smooth bump comes out as one bump: on each side of its peak the line only climbs or only falls, at any width
// and at zoom 1 and 1.5.
func TestAHistogramsSlopesRiseAndFallWithoutSteps(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, width := range []float32{120, 296, 600, 1000} {
			t.Run(fmt.Sprint(zoom, "x", width), func(t *testing.T) {
				h := NewHistogram()
				w, run := stage(t, &frame{child: h, size: geom.Sz(width, 96)})
				w.Offscreen().SetZoom(zoom)
				run(1)
				for _, b := range [][3]float64{{128, 40, 1000}, {70, 28, 900}, {210, 18, 400}, {40, 6, 50}} {
					do(t, w, func(u *gunim.UI) { h.SetCounts(bump(b[0], b[1], b[2]), u) })
					run(60)
					lights := lightsIn(w.Offscreen().Ops())
					if len(lights) != 1 {
						t.Fatalf("one channel draws %d areas of light", len(lights))
					}
					rises(t, fmt.Sprintf("a bump at %v, %v wide", b[0], b[1]), lights[0])
				}
			})
		}
	}
}

// The specimen's counts, two smooth bumps a channel, come out as an even line: from one point to the next, the
// slope changes by little, at zoom 1 and 1.5. Before, each point took the tallest of a window two or three bins
// wide by turns, so its slope changed every 3 px, and every slope showed as stairs: a mean bend of 0.49 to 0.55 px
// per point 296 px wide and 0.31 to 0.35 px 600 px wide, where it is now 0.08 to 0.13 and 0.02 to 0.03.
func TestAHistogramsSlopesAreEven(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, width := range []float32{296, 600} {
			t.Run(fmt.Sprint(zoom, "x", width), func(t *testing.T) {
				h := NewHistogram()
				w, run := stage(t, &frame{child: h, size: geom.Sz(width, 96)})
				w.Offscreen().SetZoom(zoom)
				run(1)
				do(t, w, func(u *gunim.UI) { h.SetCounts(bumps(), u) })
				run(60)
				for c, a := range lightsIn(w.Offscreen().Ops()) {
					worst, sum := 0.0, 0.0
					for k := 2; k < len(a.Points); k++ {
						bend := math.Abs(float64(a.Points[k].At.Y - 2*a.Points[k-1].At.Y + a.Points[k-2].At.Y))
						worst, sum = max(worst, bend), sum+bend
					}
					if mean := sum / float64(len(a.Points)-2); mean > 0.2 || worst > 0.8 {
						t.Errorf("channel %d bends by %.2f px a point on average and %.2f at most, want under 0.2 and 0.8",
							c, mean, worst)
					}
				}
			})
		}
	}
}

// A peak one bin wide keeps its height, however many bins a point stands for.
func TestAHistogramKeepsANarrowPeak(t *testing.T) {
	for _, width := range []float32{60, 120, 296} {
		h := NewHistogram()
		w, run := stage(t, &frame{child: h, size: geom.Sz(width, 96)})
		run(1)
		var counts [3][256]uint32
		for i := range 256 {
			counts[0][i] = 10
		}
		counts[0][101] = 1000
		do(t, w, func(u *gunim.UI) { h.SetCounts(counts, u) })
		run(60)
		top := float32(96)
		for _, q := range lightsIn(w.Offscreen().Ops())[0].Points {
			top = min(top, q.At.Y)
		}
		if want := HistogramInset.Default().Top; top > want+0.01 {
			t.Errorf("%v px wide, a peak one bin wide reaches %v, want the top of the room, %v", width, top, want)
		}
	}
}

// Counts that change on every frame, as a live camera's do, glide on every frame: each channel stays one area of
// light over one cover, about a point each 3 px, inside the box, its smooth bump still one bump with no stairs, at
// zoom 1 and 1.5.
func TestAHistogramFedEveryFrameStaysSmoothAndCheap(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			h := NewHistogram()
			w, run := stage(t, &frame{child: h, size: geom.Sz(296, 96)})
			w.Offscreen().SetZoom(zoom)
			run(1)
			for f := range 120 {
				mid := 60 + float64(f)
				var counts [3][256]uint32
				for c := range 3 {
					one := bump(mid+float64(c)*20, 30+float64(f%7), 1000+float64(f*13%300))
					counts[c] = one[0]
				}
				do(t, w, func(u *gunim.UI) { h.SetCounts(counts, u) })
				run(1)
				ops := w.Offscreen().Ops()
				if n := len(areasIn(ops)); n != 6 {
					t.Fatalf("frame %d draws %d areas, want a cover and a light for each channel", f, n)
				}
				if n := quads(ops); n > 640 {
					t.Fatalf("frame %d draws %d quads, want about 600", f, n)
				}
				for c, a := range lightsIn(ops) {
					rises(t, fmt.Sprintf("frame %d, channel %d", f, c), a)
					for _, q := range a.Points {
						if q.At.X < 0 || q.At.X > 296 || q.At.Y < 0 || q.At.Y > 96 {
							t.Fatalf("frame %d, channel %d: a point at %v lies outside the box", f, c, q.At)
						}
					}
				}
			}
		})
	}
}

// Where the three channels overlap, they make the soft blue white a canvas makes with "lighter" in a layer of its
// own over the well: the well hidden under the channels, and their colours added. Before, the channels added to
// the well too, and their overlap came out a cyan white, green and blue both full.
func TestAHistogramsOverlapIsTheWhiteACanvasMakes(t *testing.T) {
	h := NewHistogram()
	w, run := stage(t, &frame{child: h, size: geom.Sz(200, 96)})
	run(1)
	var counts [3][256]uint32
	for c := range 3 {
		for i := range 256 {
			counts[c][i] = 100
		}
	}
	do(t, w, func(u *gunim.UI) { h.SetCounts(counts, u) })
	run(60)
	img := gunimtest.Pixels(t, w)
	// What html/histogram.html's canvas gives: the sum of each channel's colour times its alpha, over what shows of
	// the well, the product of what each channel lets through.
	fill, through := HistogramFill.Default(), float64(1)
	var sum [3]float64
	for _, ink := range []struct{ r, g, b, a uint8 }{
		{HistogramRed.Default().R, HistogramRed.Default().G, HistogramRed.Default().B, HistogramRed.Default().A},
		{HistogramGreen.Default().R, HistogramGreen.Default().G, HistogramGreen.Default().B, HistogramGreen.Default().A},
		{HistogramBlue.Default().R, HistogramBlue.Default().G, HistogramBlue.Default().B, HistogramBlue.Default().A},
	} {
		a := float64(ink.a) / 255
		sum[0] += float64(ink.r) * a
		sum[1] += float64(ink.g) * a
		sum[2] += float64(ink.b) * a
		through *= 1 - a
	}
	want := [3]uint8{}
	for i, f := range []uint8{fill.R, fill.G, fill.B} {
		want[i] = uint8(min(255, math.Round(sum[i]+float64(f)*through)))
	}
	r, g, b, _ := img.At(100, 70).RGBA()
	got := [3]uint8{uint8(r >> 8), uint8(g >> 8), uint8(b >> 8)}
	for i := range 3 {
		if d := int(got[i]) - int(want[i]); d > 4 || d < -4 {
			t.Fatalf("the channels' overlap is %v, want %v", got, want)
		}
	}
}

// BenchmarkHistogramFedEveryFrame times a frame of a histogram 600 px wide whose counts change on every frame, as
// a live camera's do: the counts set, the channels glided, laid out and painted. It reports the quads the frame
// draws.
func BenchmarkHistogramFedEveryFrame(b *testing.B) {
	h := NewHistogram()
	w, run := stage(b, &frame{child: h, size: geom.Sz(600, 96)})
	var feeds [16][3][256]uint32
	for f := range feeds {
		for c := range 3 {
			one := bump(60+float64(f*4+c*40), 30, 1000+float64(f*20))
			feeds[f][c] = one[0]
		}
	}
	next := 0
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ struct{}, u *gunim.UI) {
		h.SetCounts(feeds[next%len(feeds)], u)
		next++
	})
	feed := func() {
		if err := w.Client().Patch("stage", struct{}{}); err != nil {
			b.Fatal(err)
		}
		run(1)
	}
	feed()
	feed()
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		feed()
	}
	b.StopTimer()
	b.ReportMetric(float64(quads(w.Offscreen().Ops())), "quads")
}
