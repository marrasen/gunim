package widget

import (
	"image/color"
	"math"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// sameHue reports whether a and b are one colour, whatever their alpha.
func sameHue(a, b color.NRGBA) bool { return a.R == b.R && a.G == b.G && a.B == b.B }

// lineOf returns the text op of n glyphs in ink's hue, and where its line starts in the window, or nil.
func lineOf(ops []paint.Op, n int, ink color.NRGBA) (*paint.TextOp, geom.Point) {
	for _, op := range textOps(ops) {
		if len(op.Glyphs) == n && sameHue(op.Color, ink) {
			return op, op.Transform.Apply(geom.Point{})
		}
	}
	return nil, geom.Point{}
}

// caretOf returns the caret among ops: the tall rounded rectangle about w wide in the accent's hue, in the window's
// space, and whether it is drawn. At rest its edges stand on whole device pixels, so it may be up to a pixel narrower
// or wider.
func caretOf(ops []paint.Op, w float32, accent color.NRGBA) (geom.Rect, bool) {
	for _, op := range rrects(ops) {
		size := op.Rect.Size()
		if math.Abs(float64(size.W-w)) <= 1 && size.H > 4*size.W && sameHue(op.Fill.Solid, accent) &&
			op.Fill.Solid.A > 0 {
			return geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)}, true
		}
	}
	return geom.Rect{}, false
}

// The placeholder of an empty field stands clear of the caret, as the HTML mockup's does: as the field takes the
// keyboard it slides aside by the caret's half width and FieldPlaceholderGap, and slides back as the keyboard
// leaves, on every frame and never in one step, through focus coming and going mid-glide. The first letter typed
// lands where the placeholder stood without the keyboard. A field set against its end keeps the placeholder before
// the caret, and a text area does as a field does.
func TestThePlaceholderStandsClearOfTheCaret(t *testing.T) {
	type subject struct {
		name  string
		node  gunim.Node
		end   bool
		front func() float32 // the placeholder's advance
	}
	const ph = "Message"
	subjects := func() []subject {
		f := NewTextField()
		f.Placeholder = ph
		e := NewTextField()
		e.Placeholder, e.Align = ph, text.AlignEnd
		a := NewTextArea()
		a.Placeholder, a.Rows = ph, 2
		adv := func() float32 { return text.Default().Shape(ph, TextSize.Default()).Advance }
		return []subject{{"field", f, false, adv}, {"field at its end", e, true, adv}, {"area", a, false, adv}}
	}
	for _, zoom := range []float32{1, 1.5} {
		for _, sub := range subjects() {
			other := NewTextField()
			w, run := stage(t, &frame{child: offAt(Column(sub.node, other)), size: geom.Sz(300, 300)})
			w.Offscreen().SetZoom(zoom)
			do(t, w, func(u *gunim.UI) { u.UseTheme(Dark().With(theme.Set(CaretBlink, 0))) })
			w.Input(input.WindowFocusGained{})
			run(60)
			u := stageUI(t, w, run)
			th := u.Theme()
			cw := FieldCaretWidth.Get(th)
			aside := cw/2 + FieldPlaceholderGap.Get(th)
			r, _ := u.Bounds(sub.node)
			o, _ := u.Bounds(other)
			edge := func(at geom.Point) float32 {
				if sub.end {
					return at.X + sub.front()
				}
				return at.X
			}
			op, at := lineOf(w.Offscreen().Ops(), len(ph), Placeholder.Get(th))
			if op == nil {
				t.Fatalf("%s, zoom %v: no placeholder drawn", sub.name, zoom)
			}
			rest := edge(at)
			was := rest
			for frame := range 120 {
				switch frame {
				case 0, 5:
					click(w, r.Min.X+r.Size().W/2, r.Min.Y+10)
				case 3:
					// The keyboard leaves while the placeholder still slides aside.
					click(w, o.Min.X+20, o.Min.Y+10)
				case 60:
					w.Input(input.TextInput{Text: "W"})
				}
				run(1)
				ops := w.Offscreen().Ops()
				if frame >= 60 {
					op, at := lineOf(ops, 1, Ink.Get(th))
					if op == nil {
						t.Fatalf("%s, zoom %v, frame %d: the W typed is not drawn", sub.name, zoom, frame)
					}
					letter := at.X
					if sub.end {
						letter += text.Default().Shape("W", TextSize.Get(th)).Advance
					}
					if frame == 60 && math.Abs(float64(letter-rest)) > 0.01 {
						t.Fatalf("%s, zoom %v: the first letter lands at %v, want where the placeholder stood, %v",
							sub.name, zoom, letter, rest)
					}
					continue
				}
				op, at := lineOf(ops, len(ph), Placeholder.Get(th))
				if op == nil {
					t.Fatalf("%s, zoom %v, frame %d: no placeholder drawn", sub.name, zoom, frame)
				}
				x := edge(at)
				if step := float32(math.Abs(float64(x - was))); step > aside*0.75 {
					t.Fatalf("%s, zoom %v, frame %d: the placeholder steps %v at once, from %v to %v",
						sub.name, zoom, frame, step, was, x)
				}
				was = x
				moved := x - rest
				if sub.end {
					moved = rest - x
				}
				if moved < -0.01 || moved > aside+0.01 {
					t.Fatalf("%s, zoom %v, frame %d: the placeholder stands %v aside, want 0 to %v", sub.name, zoom,
						frame, moved, aside)
				}
				if frame != 59 {
					continue
				}
				caret, ok := caretOf(ops, cw, Accent.Get(th))
				if !ok {
					t.Fatalf("%s, zoom %v: no caret in the field with the keyboard", sub.name, zoom)
				}
				// The caret stands on whole device pixels: its middle up to half a pixel from where it is placed, and
				// its edges up to a pixel out from its middle. It keeps clear of where the placeholder starts.
				px := 0.5/zoom + 0.01
				mid := (caret.Min.X + caret.Max.X) / 2
				off, room := x-mid, x-caret.Max.X
				if sub.end {
					off, room = mid-x, caret.Min.X-x
				}
				if math.Abs(float64(off-aside)) > float64(px) || room < 0.25 || math.Abs(float64(moved-aside)) > 0.01 {
					t.Errorf("%s, zoom %v: with the keyboard the placeholder stands %v from the caret's middle, %v from "+
						"its edge, and %v aside, want %v, clear of it, and %v", sub.name, zoom, off, room, moved, aside,
						aside)
				}
			}
		}
	}
}

// A press on a number field gives it the keyboard, but the halo waits while the press holds, so the pressed field
// reads apart from a focused one: an accent edge over the pressed tint, as the HTML mockup draws it. Through a drag
// and its end the halo glides, on every frame, and it comes in once the press lets go. A field that has the keyboard
// already lets its halo fade as the press takes it.
func TestAPressHoldsTheNumberFieldsHaloBack(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, focused := range []bool{false, true} {
			n := NewNumberField(0, 100)
			w, run := stage(t, &frame{child: offAt(Column(n)), size: geom.Sz(200, 100)})
			w.Offscreen().SetZoom(zoom)
			run(3)
			u := stageUI(t, w, run)
			th := u.Theme()
			if focused {
				do(t, w, func(u *gunim.UI) { u.Focus(n) })
				run(60)
			}
			r, _ := u.Bounds(n)
			at := geom.Pt(r.Min.X+60, r.Min.Y+r.Size().H/2)
			full := fieldColor(FieldFocusHalo, th, focusHalo)
			var was uint8
			if focused {
				was = full.A
			}
			for frame := range 120 {
				switch frame {
				case 0:
					w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1})
				case 10, 12, 14:
					at.Y -= 8
					w.Input(input.PointerMove{Pos: at})
				case 40:
					w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary})
				}
				run(1)
				box := fieldBox(t, w.Offscreen().Ops())
				halo := box.Shadow.Color.A
				if box.Shadow.Spread == 0 {
					halo = 0
				}
				if d := abs(int(halo) - int(was)); d > 0x18 {
					t.Fatalf("zoom %v, focused %v, frame %d: the halo jumps from %#x to %#x", zoom, focused, frame, was,
						halo)
				}
				was = halo
				switch frame {
				case 39:
					if halo != 0 {
						t.Errorf("zoom %v, focused %v: dragged, the halo shows at %#x", zoom, focused, halo)
					}
					if box.Inset[0].Color != Accent.Get(th) {
						t.Errorf("zoom %v, focused %v: dragged, the edge is %v, want the accent", zoom, focused,
							box.Inset[0].Color)
					}
				case 119:
					if halo != full.A {
						t.Errorf("zoom %v, focused %v: let go, the halo is %#x, want %#x", zoom, focused, halo, full.A)
					}
				}
			}
			if n.Value() <= 0 {
				t.Errorf("zoom %v, focused %v: the drag up left the value at %v", zoom, focused, n.Value())
			}
		}
	}
}

// A secret field's dots are set at FieldSecretSize, FieldSecretSpacing apart, centred on the text's line, so the
// caret stands as tall and as high as with the text shown, and the eye's toggle moves it not at all.
func TestSecretDotsAreLargeAndApart(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		f := NewTextField()
		f.Secret = true
		f.SetText("hunter22", nil)
		w, run := stage(t, &frame{child: offAt(Column(f)), size: geom.Sz(300, 100)})
		w.Offscreen().SetZoom(zoom)
		do(t, w, func(u *gunim.UI) {
			u.UseTheme(Dark().With(theme.Set(CaretBlink, 0)))
			u.Focus(f)
		})
		w.Input(input.WindowFocusGained{})
		run(60)
		u := stageUI(t, w, run)
		th := u.Theme()
		size, track := TextSize.Get(th)*15/13, FieldSecretSpacing.Get(th)
		ops := w.Offscreen().Ops()
		dots, base := lineOf(ops, 8, Ink.Get(th))
		if dots == nil {
			t.Fatalf("zoom %v: no dots drawn", zoom)
		}
		if dots.Size != size {
			t.Errorf("zoom %v: the dots are set at %v, want %v", zoom, dots.Size, size)
		}
		dot := text.Default().Shape("•", size)
		if step := dots.Glyphs[1].At.X - dots.Glyphs[0].At.X; math.Abs(float64(step-dot.Advance-track)) > 0.01 {
			t.Errorf("zoom %v: the dots stand %v apart, want the dot's %v and %v", zoom, step, dot.Advance, track)
		}
		caret, ok := caretOf(ops, FieldCaretWidth.Get(th), Accent.Get(th))
		if !ok {
			t.Fatalf("zoom %v: no caret", zoom)
		}
		mid := base.Y - dot.Ascent + dot.Height()/2
		if c := (caret.Min.Y + caret.Max.Y) / 2; math.Abs(float64(mid-c)) > 0.5/float64(zoom)+0.01 {
			t.Errorf("zoom %v: the dots' line is centred at %v, and the caret at %v", zoom, mid, c)
		}
		w.Input(input.KeyPress{Key: input.KeyF8, Mods: input.ModAlt})
		run(1)
		shown, ok := caretOf(w.Offscreen().Ops(), FieldCaretWidth.Get(th), Accent.Get(th))
		if !ok || shown.Min.Y != caret.Min.Y || shown.Size().H != caret.Size().H {
			t.Errorf("zoom %v: with the text shown the caret spans %v, and with the dots %v", zoom, shown, caret)
		}
		if op, _ := lineOf(w.Offscreen().Ops(), 8, Ink.Get(th)); op == nil || op.Size != TextSize.Get(th) {
			t.Errorf("zoom %v: with the text shown, it is not set at the text's size", zoom)
		}
	}
}

// An area's long placeholder slides aside as the area takes the keyboard without breaking its lines anew: it is laid
// out once, at the width it has once aside, and every line keeps its words on every frame of the slide.
func TestALongPlaceholderKeepsItsLinesAsItSlides(t *testing.T) {
	const ph = "Write a note for Anna about the relay, the windows she sees, and the pair"
	for _, zoom := range []float32{1, 1.5} {
		for w := float32(150); w <= 260; w += 10 {
			a := NewTextArea()
			a.Placeholder, a.Rows = ph, 4
			other := NewTextField()
			win, run := stage(t, &frame{child: offAt(Column(NewSized(a, w, 0), other)), size: geom.Sz(400, 300)})
			win.Offscreen().SetZoom(zoom)
			run(3)
			u := stageUI(t, win, run)
			th := u.Theme()
			lines := func() []int {
				var n []int
				for _, op := range textOps(win.Offscreen().Ops()) {
					if sameHue(op.Color, Placeholder.Get(th)) {
						n = append(n, len(op.Glyphs))
					}
				}
				return n
			}
			want := lines()
			if len(want) < 2 {
				t.Fatalf("zoom %v, width %v: the placeholder takes %d lines, want it to wrap", zoom, w, len(want))
			}
			width := a.phLaid[0].width
			r, _ := u.Bounds(a)
			o, _ := u.Bounds(other)
			for frame := range 60 {
				switch frame {
				case 0, 6:
					click(win, r.Min.X+10, r.Min.Y+10)
				case 3, 30:
					click(win, o.Min.X+10, o.Min.Y+10)
				}
				run(1)
				if got := lines(); !slices.Equal(got, want) {
					t.Fatalf("zoom %v, width %v, frame %d: the placeholder's lines hold %v glyphs, want %v", zoom, w,
						frame, got, want)
				}
				if a.phLaid[0].width != width {
					t.Fatalf("zoom %v, width %v, frame %d: the placeholder is laid out again at %v, from %v", zoom, w,
						frame, a.phLaid[0].width, width)
				}
			}
		}
	}
}

// While a press hides the caret, as a number field's drag does, the placeholder keeps its place, and it glides aside
// once the caret comes back.
func TestThePlaceholderKeepsItsPlaceWhileThePressHidesTheCaret(t *testing.T) {
	f := NewTextField()
	f.Placeholder = "Message"
	w, run := stage(t, &frame{child: offAt(Column(f)), size: geom.Sz(300, 100)})
	w.Input(input.WindowFocusGained{})
	run(3)
	u := stageUI(t, w, run)
	th := u.Theme()
	_, at := lineOf(w.Offscreen().Ops(), 7, Placeholder.Get(th))
	rest, was := at.X, at.X
	aside := placeholderAside(th, text.AlignStart, 1)
	f.caretless = true
	do(t, w, func(u *gunim.UI) { u.Focus(f) })
	for frame := range 90 {
		if frame == 40 {
			f.caretless = false
			u.Invalidate()
		}
		run(1)
		_, at := lineOf(w.Offscreen().Ops(), 7, Placeholder.Get(th))
		if frame < 40 && at.X != rest {
			t.Fatalf("frame %d: with the caret hidden the placeholder moves to %v, from %v", frame, at.X, rest)
		}
		if step := at.X - was; step < 0 || step > aside*0.75 {
			t.Fatalf("frame %d: the placeholder steps %v, from %v to %v", frame, step, was, at.X)
		}
		was = at.X
	}
	if math.Abs(float64(was-rest-aside)) > 0.01 {
		t.Errorf("with the caret back the placeholder stands %v aside, want %v", was-rest, aside)
	}
}
