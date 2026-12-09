package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// hollow is content that is h tall and draws nothing, so every op a scroll view over it paints is its bar's.
type hollow struct{ h float32 }

func (b *hollow) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(c.Max.W, b.h))
}

func (b *hollow) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

// barOps is what a frame drew of a bar: its thumbs, rounded, and its tracks, square.
type barOps struct {
	thumbs, tracks []*paint.RRectOp
}

func barOf(ops []paint.Op) barOps {
	var b barOps
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok {
			if r.Radius > 0 {
				b.thumbs = append(b.thumbs, r)
			} else {
				b.tracks = append(b.tracks, r)
			}
		}
	}
	return b
}

func colourOf(r *paint.RRectOp) color.NRGBA { return r.Fill.Solid }

var (
	restBar  = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x28}
	shownBar = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x50}
	hoverBar = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xa0}
)

// stageBar mounts a scroll view 800 by 600 over content 3000 tall, at zoom, with the bar's rest colour rest, scrolled
// part of the way down, and returns it and what runs a frame and returns what it drew of the bar.
func stageBar(t *testing.T, zoom float32, rest color.NRGBA) (s *Scroll, w *gunim.Window, frame func() barOps) {
	t.Helper()
	s = NewScroll(&hollow{h: 3000})
	th := Dark().With(theme.Set(ScrollbarRest, rest))
	w, run := stageLook(t, s, th, zoom)
	run(2)
	frame = func() barOps {
		run(1)
		return barOf(w.Offscreen().Ops())
	}
	return s, w, frame
}

// A visible rest colour keeps a thin thumb in view at rest, and the bar fades to it, never to nothing.
func TestTheBarRestsAtItsRestColour(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s, _, frame := stageBar(t, zoom, restBar)
			b := frame()
			if len(b.thumbs) != 1 || len(b.tracks) != 0 {
				t.Fatalf("at rest the bar drew %d thumbs and %d tracks, want 1 and 0", len(b.thumbs), len(b.tracks))
			}
			if got := colourOf(b.thumbs[0]); got != restBar {
				t.Fatalf("at rest the thumb is %v, want %v", got, restBar)
			}
			if got := b.thumbs[0].Rect.Size().W; got != ScrollbarWidth.Default() {
				t.Fatalf("at rest the thumb is %v wide, want %v", got, ScrollbarWidth.Default())
			}
			// Half way through a scroll the bar comes up, and fades back down to the rest colour, one thumb on every
			// frame, its alpha falling once it has started to.
			s.ScrollTo(1200, Quick.Default())
			prev, falling := colourOf(b.thumbs[0]).A, false
			for i := range 180 {
				b := frame()
				if len(b.thumbs) != 1 {
					t.Fatalf("frame %d drew %d thumbs, want 1", i, len(b.thumbs))
				}
				a := colourOf(b.thumbs[0]).A
				if a < restBar.A || a > shownBar.A {
					t.Fatalf("frame %d: the thumb's alpha is %#x, outside rest %#x and shown %#x", i, a, restBar.A,
						shownBar.A)
				}
				if a < prev {
					falling = true
				}
				if falling && a > prev {
					t.Fatalf("frame %d: fading to rest, the thumb's alpha rose from %#x to %#x", i, prev, a)
				}
				prev = a
			}
			if prev != restBar.A {
				t.Fatalf("three seconds on the thumb's alpha is %#x, want the rest's %#x", prev, restBar.A)
			}
		})
	}
}

// The default rest colour, clear, hides the bar at rest as before.
func TestTheBarHidesAtRestByDefault(t *testing.T) {
	_, _, frame := stageBar(t, 1, color.NRGBA{})
	if b := frame(); len(b.thumbs)+len(b.tracks) != 0 {
		t.Fatalf("at rest the bar drew %d thumbs and %d tracks, want none", len(b.thumbs), len(b.tracks))
	}
}

// The pointer on the bar widens the thumb, lights it toward the hover colour and fades a track in under it, on every
// frame without a jump back, and all of it goes the other way as the pointer leaves the bar. The pointer comes onto
// the bar while it is fading out, and leaves it half way through its growth.
func TestTheBarGrowsAndLightsUnderThePointerOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, rest := range []color.NRGBA{{}, restBar} {
			t.Run(fmt.Sprint(zoom, rest.A), func(t *testing.T) {
				s, w, frame := stageBar(t, zoom, rest)
				width := s.width
				inset, strip := ScrollbarInset.Default(), ScrollbarGrabWidth.Default()+2*ScrollbarInset.Default()
				// The content moves, the bar comes up, and the pointer is away; the bar starts to fade.
				s.ScrollTo(900, Quick.Default())
				for range 60 {
					frame()
				}
				var b barOps
				for i := 0; ; i++ {
					b = frame()
					if s.bars.shown.Target() == 0 && s.bars.shown.Value() < 0.6 {
						break
					}
					if i > 300 {
						t.Fatal("the bar never faded")
					}
				}
				// check asserts what one frame drew: one thumb at its inset from the edge, between its two widths,
				// and a track only under the pointer, as wide as the strip the pointer takes.
				check := func(i int, b barOps) (w float32, a uint8) {
					t.Helper()
					if len(b.thumbs) != 1 {
						t.Fatalf("frame %d drew %d thumbs, want 1", i, len(b.thumbs))
					}
					th := b.thumbs[0].Rect
					if d := th.Max.X - (width - inset); d < -0.01 || d > 0.01 {
						t.Fatalf("frame %d: the thumb's right edge is at %v, want %v", i, th.Max.X, width-inset)
					}
					w = th.Size().W
					if w < ScrollbarWidth.Default()-0.01 || w > ScrollbarGrabWidth.Default()+0.01 {
						t.Fatalf("frame %d: the thumb is %v wide", i, w)
					}
					if len(b.tracks) > 1 {
						t.Fatalf("frame %d drew %d tracks", i, len(b.tracks))
					}
					if len(b.tracks) == 1 {
						tr := b.tracks[0].Rect
						if tr.Min.X != width-strip || tr.Max.X != width || tr.Size().H != s.viewport {
							t.Fatalf("frame %d: the track is %v, want %v wide down the right edge", i, tr, strip)
						}
					}
					return w, colourOf(b.thumbs[0]).A
				}
				var pw float32
				var pa uint8
				if len(b.thumbs) == 1 {
					pw, pa = check(-1, b)
				}
				// phase runs n frames after the pointer moved to p, toward dir: 1 for wider and brighter, -1 for
				// narrower and dimmer. A spring may carry on its way a frame or two as it turns; once it has turned it
				// never goes back, and no frame steps further than a spring at its fastest goes.
				phase := func(name string, p geom.Point, n int, dir float32) {
					t.Helper()
					w.Input(input.PointerMove{Pos: p, Time: time.Now()})
					turned := false
					for i := range n {
						b = frame()
						nw, na := check(i, b)
						dw, da := (nw-pw)*dir, (float32(na)-float32(pa))*dir
						if dw > 0.001 || da > 0 {
							turned = true
						}
						if turned && (dw < -0.001 || da < 0) {
							t.Fatalf("%s, frame %d: the thumb went back from %v wide at alpha %#x to %v at %#x", name, i,
								pw, pa, nw, na)
						}
						if abs32(nw-pw) > 0.4*(ScrollbarGrabWidth.Default()-ScrollbarWidth.Default()) ||
							abs32(float32(na)-float32(pa)) > 0x30 {
							t.Fatalf("%s, frame %d: the thumb jumped from %v wide at alpha %#x to %v at %#x", name, i, pw,
								pa, nw, na)
						}
						pw, pa = nw, na
					}
				}
				// Onto the bar, mid-fade.
				phase("onto the bar", geom.Pt(width-3, 300), 4, 1)
				if s.ybar.wide.Value() >= 0.99 || s.ybar.wide.Value() <= 0.01 {
					t.Fatalf("the thumb is %v of its way wider after 4 frames, so the leave below misses the growth",
						s.ybar.wide.Value())
				}
				// Off the bar onto the content, half way through the growth: it narrows and dims, to the shown look.
				phase("off the bar", geom.Pt(width/2, 300), 90, -1)
				if pw != ScrollbarWidth.Default() || pa != shownBar.A || len(b.tracks) != 0 {
					t.Fatalf("off the bar the thumb is %v wide at alpha %#x over %d tracks, want %v at %#x and none", pw,
						pa, len(b.tracks), ScrollbarWidth.Default(), shownBar.A)
				}
				// Back on, it grows all the way to the hover look over a track.
				phase("back on the bar", geom.Pt(width-1, 200), 90, 1)
				if pw != ScrollbarGrabWidth.Default() || colourOf(b.thumbs[0]) != hoverBar || len(b.tracks) != 1 ||
					colourOf(b.tracks[0]) != ScrollbarTrack.Default() {
					t.Fatalf("on the bar the thumb is %v wide in %v over %d tracks, want %v in %v over the track",
						pw, colourOf(b.thumbs[0]), len(b.tracks), ScrollbarGrabWidth.Default(), hoverBar)
				}
			})
		}
	}
}

// The strip the pointer takes for the bar is the widest thumb with its inset on both sides: 14 by default, as it was
// before the inset was a token, so no view's hit area moved.
func TestTheBarsStripKeepsItsWidth(t *testing.T) {
	s, _, frame := stageBar(t, 1, color.NRGBA{})
	frame()
	if got := scrollStrip(s.th); got != 14 {
		t.Fatalf("the bar's strip is %v wide, want 14", got)
	}
	for _, c := range []struct {
		x  float32
		on bool
	}{{s.width - 14, true}, {s.width - 14.5, false}, {s.width - 1, true}} {
		if got := s.ClaimsPointer(geom.Pt(c.x, 100)); got != c.on {
			t.Errorf("at x %v the bar claims the pointer: %v, want %v", c.x, got, c.on)
		}
	}
}

func TestABlendFromClearKeepsTheHue(t *testing.T) {
	to := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x50}
	for _, f := range []float32{0.25, 0.5, 0.75} {
		got := blendColor(color.NRGBA{}, to, f)
		if got.R != 0xff || got.G != 0xff || got.B != 0xff {
			t.Errorf("a blend from clear at %v is %v, which darkened", f, got)
		}
		if want := uint8(float32(to.A)*f + 0.5); got.A != want {
			t.Errorf("a blend from clear at %v has alpha %#x, want %#x", f, got.A, want)
		}
	}
}

// wideAs is content h tall that keeps the width it is laid out at.
type wideAs struct {
	h, w float32
}

func (b *wideAs) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	b.w = c.Max.W
	return c.Constrain(geom.Sz(c.Max.W, b.h))
}

func (b *wideAs) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

// With Gutter, the content stops short of the bar's strip, scrolling or not, and the thumb, thin or grown under the
// pointer, lies wholly right of it. Without, the content runs under the bar.
func TestAGutterKeepsTheBarOffTheContent(t *testing.T) {
	for _, gutter := range []bool{true, false} {
		for _, tall := range []float32{3000, 100} {
			t.Run(fmt.Sprint(gutter, tall), func(t *testing.T) {
				in := &wideAs{h: tall}
				s := NewScroll(in)
				s.Gutter = gutter
				w, run := stageLook(t, s, Dark().With(theme.Set(ScrollbarRest, restBar)), 1)
				run(2)
				strip := scrollStrip(nil)
				want := float32(800)
				if gutter {
					want -= strip
				}
				if in.w != want {
					t.Fatalf("the content is laid out %v wide, want %v", in.w, want)
				}
				if tall < 600 {
					return
				}
				w.Input(input.PointerMove{Pos: geom.Pt(800-strip/2, 300)})
				for i := range 30 {
					run(1)
					b := barOf(w.Offscreen().Ops())
					if len(b.thumbs) != 1 {
						t.Fatalf("frame %d: %d thumbs, want 1", i, len(b.thumbs))
					}
					if x := b.thumbs[0].Rect.Min.X; gutter && x < in.w || !gutter && x >= in.w {
						t.Fatalf("frame %d: the thumb starts at %v, the content ends at %v (gutter %v)", i, x, in.w, gutter)
					}
				}
			})
		}
	}
}

// placedAs is wideAs that notes where it was drawn.
type placedAs struct {
	wideAs
	at geom.Point
}

func (b *placedAs) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, _ gunim.Children) {
	b.at = p.Transform().Apply(geom.Point{})
}

// With Padding, the content stands inside the room at each side, and the
// bar's strip lies in the right side's room where that is as wide,
// adding to it only where it is not: margins even, the thumb never over
// the content, every frame of its growing under the pointer. The room
// above and below scrolls with the content.
func TestScrollPaddingHoldsTheBar(t *testing.T) {
	strip := scrollStrip(nil)
	for _, right := range []float32{28, strip / 2} {
		t.Run(fmt.Sprint(right), func(t *testing.T) {
			in := &placedAs{wideAs: wideAs{h: 3000}}
			s := NewScroll(in)
			s.Gutter = true
			s.Padding = theme.Fixed(geom.Insets{Left: 28, Right: right, Top: 20, Bottom: 30})
			w, run := stageLook(t, s, Dark().With(theme.Set(ScrollbarRest, restBar)), 1)
			run(2)
			want := 800 - 28 - max(right, strip)
			if in.w != want {
				t.Fatalf("the content is laid out %v wide, want %v", in.w, want)
			}
			if in.at != geom.Pt(28, 20) {
				t.Fatalf("the content is drawn at %v, want (28, 20)", in.at)
			}
			w.Input(input.PointerMove{Pos: geom.Pt(800-strip/2, 300)})
			for i := range 30 {
				run(1)
				b := barOf(w.Offscreen().Ops())
				if len(b.thumbs) != 1 {
					t.Fatalf("frame %d: %d thumbs, want 1", i, len(b.thumbs))
				}
				if x := b.thumbs[0].Rect.Min.X; x < 28+in.w || b.thumbs[0].Rect.Max.X > 800 {
					t.Fatalf("frame %d: the thumb spans %v, the content ends at %v", i, b.thumbs[0].Rect, 28+in.w)
				}
			}
			s.ScrollTo(1e6, Quick.Default())
			run(60)
			if got, want := s.Offset(), float32(3000+20+30-600); got != want {
				t.Fatalf("scrolled to the end at %v, want %v, the room above and below in it", got, want)
			}
			if in.at.Y != 600-30-3000 {
				t.Fatalf("at the end the content is drawn at %v, want the room under it below", in.at)
			}
		})
	}
}
