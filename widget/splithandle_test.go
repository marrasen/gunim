package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// splitOps is what a frame drew of a split's divider over panes that draw nothing: the line, the grip and the ring.
type splitOps struct {
	lines, grips, rings []*paint.RRectOp
}

func splitOf(ops []paint.Op) splitOps {
	var s splitOps
	for _, op := range ops {
		r, ok := op.(*paint.RRectOp)
		switch {
		case !ok:
		case r.Stroke.Width > 0:
			s.rings = append(s.rings, r)
		case r.Radius > 0:
			s.grips = append(s.grips, r)
		default:
			s.lines = append(s.lines, r)
		}
	}
	return s
}

// stageThinSplit mounts a split 406 by 300 whose panes meet at a 1 px line, at zoom, with its first pane 200 wide,
// and returns it and what runs a frame and returns what it drew of the divider.
func stageThinSplit(t *testing.T, zoom float32) (s *Split, w *gunim.Window, run func(int), next func() splitOps) {
	t.Helper()
	s = NewSplit(&hollow{}, &hollow{})
	th := Dark().With(theme.Set(SplitGap, 1))
	w, run = stageLook(t, &frame{child: s, size: geom.Sz(406, 300)}, th, zoom)
	s.SetShare(200.0/405, nil)
	run(2)
	next = func() splitOps {
		run(1)
		return splitOf(w.Offscreen().Ops())
	}
	return s, w, run, next
}

// A 1 px line leaves a strip of SplitHit to take it by, reaching over the panes' edges, and a drag from the edge of
// that strip moves the divider with the pointer, with no jump as it takes hold.
func TestAThinDividerIsTakenByAWiderStrip(t *testing.T) {
	s, w, run, _ := stageThinSplit(t, 1)
	if s.gap != 1 || s.hit != SplitHit.Default() {
		t.Fatalf("the gap is %v and the strip %v, want 1 and %v", s.gap, s.hit, SplitHit.Default())
	}
	mid := s.firstLength() + 0.5
	for _, c := range []struct {
		d  float32
		on bool
	}{{0, true}, {-2.9, true}, {2.9, true}, {-3.1, false}, {3.1, false}} {
		if got := s.ClaimsPointer(geom.Pt(mid+c.d, 100)); got != c.on {
			t.Errorf("%v from the line the split takes the pointer: %v, want %v", c.d, got, c.on)
		}
		if got := s.Cursor(geom.Pt(mid+c.d, 100)) == input.CursorResizeH; got != c.on {
			t.Errorf("%v from the line the pointer shows resize arrows: %v, want %v", c.d, got, c.on)
		}
	}
	from := s.firstLength()
	now := time.Now()
	w.Input(input.PointerMove{Pos: geom.Pt(mid+2.5, 100), Time: now})
	w.Input(input.PointerDown{Pos: geom.Pt(mid+2.5, 100), Button: input.ButtonPrimary, Clicks: 1, Time: now})
	for d := float32(0); d >= -40; d -= 5 {
		w.Input(input.PointerMove{Pos: geom.Pt(mid+2.5+d, 100), Time: now})
		run(1)
		if got := s.firstLength(); got != from+d {
			t.Fatalf("dragged %v, the first pane is %v wide, want %v", d, got, from+d)
		}
	}
	w.Input(input.PointerUp{Pos: geom.Pt(mid-37.5, 100), Button: input.ButtonPrimary, Time: now})
	run(1)
}

// With the default tokens the strip is the 6 px gap itself, as it was before the strip had a token.
func TestADividersStripIsItsGapByDefault(t *testing.T) {
	_, s, _ := newSplitStage(t)
	a := s.firstLength()
	for _, c := range []struct {
		x  float32
		on bool
	}{{a - 0.1, false}, {a, true}, {a + 5.9, true}, {a + 6, false}} {
		if got := s.ClaimsPointer(geom.Pt(c.x, 100)); got != c.on {
			t.Errorf("at x %v the split takes the pointer: %v, want %v", c.x, got, c.on)
		}
	}
}

// The grip fades in at the divider's middle as the pointer comes onto the strip, and out as it leaves half way; the
// keyboard's ring, given as the grip fades out, brings it back and rings it. Every frame the grip is one rounded
// rectangle at its place, its alpha moves one way at a time with no jump, and the ring keeps to the split's box.
func TestASplitsGripFadesInOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s, w, run, frame := stageThinSplit(t, zoom)
			box := s.own
			mid := s.firstLength() + 0.5
			along, across := SplitHandleLength.Default(), SplitHandleWidth.Default()
			want := geom.Rc(mid-across/2, box.H/2-along/2, across, along)
			full := SplitHandle.Default().A
			if b := frame(); len(b.grips)+len(b.rings) != 0 || len(b.lines) != 1 {
				t.Fatalf("at rest the divider drew %d lines, %d grips and %d rings, want the line alone", len(b.lines),
					len(b.grips), len(b.rings))
			}
			// alpha checks a frame's grip and returns its alpha, 0 where it drew none.
			alpha := func(name string, i int, b splitOps) uint8 {
				t.Helper()
				if len(b.lines) != 1 || len(b.grips) > 1 || len(b.rings) > 1 {
					t.Fatalf("%s, frame %d: %d lines, %d grips and %d rings", name, i, len(b.lines), len(b.grips),
						len(b.rings))
				}
				for _, r := range b.rings {
					if spilt := spills([]paint.Op{r}, box, 0); len(spilt) > 0 {
						t.Fatalf("%s, frame %d: the ring reaches out of the split: %v", name, i, spilt)
					}
					// The ring's stroke lands on whole device pixels, up to half a pixel from where it was asked for.
					ring := geom.Rect{Min: want.Min.Sub(geom.Pt(3, 3)), Max: want.Max.Add(geom.Pt(3, 3))}
					if got := r.Rect; !nearPt(got.Min, ring.Min) || !nearPt(got.Max, ring.Max) {
						t.Fatalf("%s, frame %d: the ring is round %v, want 3 out from the grip %v", name, i, got, want)
					}
				}
				if len(b.grips) == 0 {
					return 0
				}
				if got := b.grips[0].Rect; !nearPt(got.Min, want.Min) || !nearPt(got.Max, want.Max) {
					t.Fatalf("%s, frame %d: the grip is at %v, want %v", name, i, got, want)
				}
				return b.grips[0].Fill.Solid.A
			}
			prev := uint8(0)
			// phase runs n frames toward dir, 1 for brighter and -1 for fainter.
			phase := func(name string, n int, dir int) {
				t.Helper()
				turned := false
				for i := range n {
					a := alpha(name, i, frame())
					d := (int(a) - int(prev)) * dir
					if d > 0 {
						turned = true
					}
					if turned && d < 0 {
						t.Fatalf("%s, frame %d: the grip went back from %#x to %#x", name, i, prev, a)
					}
					if d > 0x90 || d < -0x90 {
						t.Fatalf("%s, frame %d: the grip jumped from %#x to %#x", name, i, prev, a)
					}
					prev = a
				}
			}
			// Onto the strip over the second pane's edge, and away again after three frames.
			w.Input(input.PointerMove{Pos: geom.Pt(mid+2.5, 120), Time: time.Now()})
			phase("onto the strip", 3, 1)
			if prev == 0 || prev == full {
				t.Fatalf("after three frames the grip is at alpha %#x, so the leave misses its fade", prev)
			}
			w.Input(input.PointerMove{Pos: geom.Pt(mid+60, 120), Time: time.Now()})
			phase("off the strip", 2, -1)
			if prev == 0 {
				t.Fatal("the grip faded out in two frames, so the Tab below lands on nothing")
			}
			// The keyboard comes to the divider as the grip fades.
			w.Input(input.KeyPress{Key: input.KeyTab})
			phase("the keyboard on the divider", 60, 1)
			if prev != full {
				t.Fatalf("with the keyboard on the divider the grip is at alpha %#x, want %#x", prev, full)
			}
			if b := frame(); len(b.rings) != 1 || b.lines[0].Fill.Solid != SplitHot.Default() {
				t.Fatalf("with the keyboard on the divider %d rings drew and the line is %v, want 1 ring and %v",
					len(b.rings), b.lines[0].Fill.Solid, SplitHot.Default())
			}
			run(1)
		})
	}
}

// nearPt reports whether a and b lie within half a pixel of each other both ways.
func nearPt(a, b geom.Point) bool { return abs32(a.X-b.X) <= 0.5 && abs32(a.Y-b.Y) <= 0.5 }
