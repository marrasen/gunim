package text

import (
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
)

// near reports whether a and b are within a sixty-fourth of a pixel, the
// step advances round to.
func near(a, b float32) bool { return math.Abs(float64(a-b)) <= 1.0/64+1e-4 }

// Lines set with no line height step as Chrome steps `line-height: normal`:
// the font's ascent and descent each rounded to a whole device pixel. The
// numbers are Chrome's, measured for Inter at each size.
func TestDefaultLinesStepAsChromes(t *testing.T) {
	f := Default()
	for _, tc := range []struct {
		scale, size, step, base float32
	}{
		{1, 11, 14, 11}, {1, 12, 15, 12}, {1, 13, 16, 13}, {1, 14, 17, 14}, {1, 16, 20, 16}, {1, 20, 24, 19}, {1, 28, 34, 27},
		{2, 11, 13, 10.5}, {2, 12, 14.5, 11.5}, {2, 13, 15.5, 12.5}, {2, 14, 17, 13.5}, {2, 16, 19.5, 15.5}, {2, 20, 24.5, 19.5}, {2, 28, 34, 27},
	} {
		p := f.Layout("Hx\nxH", Style{Size: tc.size, Scale: tc.scale}, 0)
		if p.LineHeight != tc.step || p.Size.H != 2*tc.step {
			t.Errorf("at %v px and scale %v lines step %v, %v in all, want %v as Chrome", tc.size, tc.scale, p.LineHeight, p.Size.H, tc.step)
		}
		for i, l := range p.Lines {
			if base := l.At.Y + l.Run.Ascent; base != float32(i)*tc.step+tc.base {
				t.Errorf("at %v px and scale %v line %d's baseline is at %v, want %v as Chrome", tc.size, tc.scale, i, base, float32(i)*tc.step+tc.base)
			}
		}
	}
}

// A paragraph with a line height in pixels sets its lines where Chrome
// sets them: each line's box a whole step below the one before, the half
// of the leading above it rounded down to a device pixel, and the same
// words on each line. The numbers are Chrome's getClientRects for this
// paragraph in a 200 px wide div, Inter at 13 px.
func TestPixelLineHeightSetsLinesAsChrome(t *testing.T) {
	const s = "One-time links expire after twenty four hours, and a new one is made on the next share."
	widths := []float32{162.515625, 179.59375, 188.65625}
	for _, tc := range []struct {
		scale, lineHeight, height float32
		tops                      []float32
	}{
		{1, 18, 16, []float32{1, 19, 37}},
		{1, 19.5, 16, []float32{1, 20.5, 40}},
		{2, 18, 15.5, []float32{1, 19, 37}},
		{2, 19.5, 15.5, []float32{2, 21.5, 41}},
	} {
		p := Default().Layout(s, Style{Size: 13, LineHeight: tc.lineHeight, Scale: tc.scale}, 200)
		if len(p.Lines) != len(tc.tops) {
			t.Fatalf("%v px lines at scale %v: %d lines, want %d", tc.lineHeight, tc.scale, len(p.Lines), len(tc.tops))
		}
		if p.LineHeight != tc.lineHeight || p.Size.H != 3*tc.lineHeight {
			t.Errorf("%v px lines step %v, %v in all", tc.lineHeight, p.LineHeight, p.Size.H)
		}
		for i, l := range p.Lines {
			if l.At.Y != tc.tops[i] || l.Run.Height() != tc.height {
				t.Errorf("%v px lines at scale %v: line %d's box is %v tall at %v, want %v at %v as Chrome",
					tc.lineHeight, tc.scale, i, l.Run.Height(), l.At.Y, tc.height, tc.tops[i])
			}
			if math.Abs(float64(l.Run.Advance-widths[i])) > 0.1 {
				t.Errorf("line %d is %v wide, and %v in Chrome", i, l.Run.Advance, widths[i])
			}
			// The caret and a click keep to each line's box.
			if _, at := p.Caret(l.Run.Start + 1); at.Y != l.At.Y {
				t.Errorf("a caret on line %d is at y %v, want the line's top %v", i, at.Y, l.At.Y)
			}
			if got := p.Index(geom.Pt(l.Run.CaretX(l.Run.Start+2), l.At.Y+l.Run.Height()/2)); got != l.Run.Start+2 {
				t.Errorf("a click in line %d went to rune %d, want %d", i, got, l.Run.Start+2)
			}
		}
	}
}

// Tracking adds its space after every character, the last included, as
// Chrome's letter-spacing does: "SHARES" at 11 px with 0.06 em is 47.53 px
// wide in Chrome, 6 × 0.66 px more than without.
func TestTrackingSpacesEveryCharacter(t *testing.T) {
	f := Default()
	plain := f.Layout("SHARES", Style{Size: 11}, 0).Lines[0].Run
	tracked := f.Layout("SHARES", Style{Size: 11, Tracking: 0.06}, 0).Lines[0].Run
	if !near(tracked.Advance, plain.Advance+6*0.66) || math.Abs(float64(tracked.Advance-47.53125)) > 0.05 {
		t.Fatalf("tracked SHARES is %v wide, want %v, and 47.53 in Chrome", tracked.Advance, plain.Advance+6*0.66)
	}
	if got := f.ShapeStyle("SHARES", Style{Size: 11, Tracking: 0.06}).Advance; got != tracked.Advance {
		t.Errorf("shaped, tracked SHARES is %v wide, and laid out %v", got, tracked.Advance)
	}
	for i := range 7 {
		want := plain.CaretX(i) + float32(i)*0.66
		x := tracked.CaretX(i)
		if !near(x, want) {
			t.Errorf("the caret before rune %d is at %v, want %v", i, x, want)
		}
		// A click just past each caret, and just before it, puts the caret there.
		for _, dx := range []float32{-1, 1} {
			if got := tracked.Index(x + dx); got != i {
				t.Errorf("a click at %v went to rune %d, want %d", x+dx, got, i)
			}
			if got, at := tracked.Hit(x + dx); got != i || at != x {
				t.Errorf("a hit at %v went to rune %d at %v, want %d at %v", x+dx, got, at, i, x)
			}
		}
	}
	tighter := f.Layout("SHARES", Style{Size: 20, Tracking: -0.01}, 0).Lines[0].Run
	if want := f.Layout("SHARES", Style{Size: 20}, 0).Lines[0].Run.Advance - 6*0.2; !near(tighter.Advance, want) {
		t.Errorf("SHARES at -0.01 em is %v wide, want %v", tighter.Advance, want)
	}
}

// Wrapping counts tracking: a width the plain text fits in breaks the
// tracked text, and every tracked line fits its width. Each mark stays on
// its letter.
func TestTrackedTextWrapsAndCuts(t *testing.T) {
	f := Default()
	const s = "alpha beta gamma"
	plain := f.Layout(s, Style{Size: 14}, 0).Lines[0].Run.Advance
	tracked := f.Layout(s, Style{Size: 14, Tracking: 0.1}, plain+1)
	if len(tracked.Lines) != 2 {
		t.Fatalf("tracked text in %v px set %d lines, want 2: its spacing makes it wider", plain+1, len(tracked.Lines))
	}
	for i, l := range tracked.Lines {
		if l.Run.Advance > plain+1 {
			t.Errorf("tracked line %d is %v wide, past %v", i, l.Run.Advance, plain+1)
		}
	}
	cut := f.Layout("alpha beta gamma delta epsilon", Style{Size: 14, Tracking: 0.1, MaxLines: 1}, 120)
	if !cut.Truncated || len(cut.Lines) != 1 || cut.Lines[0].Run.Advance > 120 {
		t.Errorf("a tracked line cut at 120 px is %v wide, %d lines, truncated %v", cut.Lines[0].Run.Advance, len(cut.Lines), cut.Truncated)
	}
	// e and a combining acute: one cluster, spaced once, the mark over its letter.
	marked := f.Layout("éx", Style{Size: 20, Tracking: 0.1}, 0).Lines[0].Run
	if plainMarked := f.Layout("éx", Style{Size: 20}, 0).Lines[0].Run; !near(marked.Advance, plainMarked.Advance+2*2) {
		t.Errorf("é x tracked is %v wide, want %v: one space for each of its two characters", marked.Advance, plainMarked.Advance+4)
	}
}

// Tracked text sets no ligatures, as in Chrome, so each letter takes its
// own space; Features can turn them back on.
func TestTrackingTurnsLigaturesOff(t *testing.T) {
	f := Default()
	if n := len(f.Layout("fi", Style{Size: 20, Tracking: 0.1}, 0).Lines[0].Run.Glyphs); n != 2 {
		t.Errorf("tracked fi drew %d glyphs, want 2", n)
	}
	plain := len(f.Layout("fi", Style{Size: 20}, 0).Lines[0].Run.Glyphs)
	if n := len(f.Layout("fi", Style{Size: 20, Tracking: 0.1, Features: "liga"}, 0).Lines[0].Run.Glyphs); n != plain {
		t.Errorf("tracked fi with liga on drew %d glyphs, want %d as untracked", n, plain)
	}
}

// tnum gives every digit one advance, so a number that ticks keeps its
// width.
func TestTabularDigitsShareOneAdvance(t *testing.T) {
	f := Default()
	width := func(s, features string) float32 {
		return f.Layout(s, Style{Size: 13, Features: features}, 0).Lines[0].Run.Advance
	}
	if width("111", "") == width("888", "") {
		t.Fatal("setup: Inter's proportional 1 and 8 should differ")
	}
	one := width("1", "tnum")
	for _, d := range "0123456789" {
		if got := width(string(d), "tnum"); got != one {
			t.Errorf("tabular %c is %v wide, and 1 is %v", d, got, one)
		}
	}
	if a, b := width("15 min", "tnum"), width("18 min", "tnum"); a != b {
		t.Errorf("tabular 15 min is %v wide and 18 min %v", a, b)
	}
	if got := f.ShapeStyle("111", Style{Size: 13, Features: "tnum"}).Advance; got != width("888", "tnum") {
		t.Errorf("shaped tabular 111 is %v wide, laid out 888 %v", got, width("888", "tnum"))
	}
	// A malformed entry is skipped, and the rest still apply.
	if got := width("111", "tnum, !!, -liga"); got != width("111", "tnum") {
		t.Errorf("tnum after a malformed entry is %v wide, want %v", got, width("111", "tnum"))
	}
}

func TestUpperIsLocaleSafe(t *testing.T) {
	for in, want := range map[string]string{"Shares": "SHARES", "links": "LINKS", "straße": "STRASSE", "élan": "ÉLAN"} {
		if got := Upper(in); got != want {
			t.Errorf("Upper(%q) = %q, want %q", in, got, want)
		}
	}
}

// Spans set lines as Layout sets them: one span's text steps as Layout steps it at each scale, its baseline at the
// same place, and a pixel line height puts the half of the leading above each line, rounded down to a device pixel,
// at the tops Chrome measured for TestPixelLineHeightSetsLinesAsChrome.
func TestSpansStepAsLayout(t *testing.T) {
	const s = "One-time links expire after twenty four hours, and a new one is made on the next share."
	f := Default()
	for _, tc := range []struct {
		lineHeight, lineScale, scale float32
		tops                         []float32
	}{
		{0, 0, 1, nil}, {0, 0, 1.5, nil}, {0, 0, 2, nil}, {0, 1.4, 1, nil}, {0, 1.4, 2, nil},
		{18, 0, 1, []float32{1, 19, 37}},
		{19.5, 0, 1, []float32{1, 20.5, 40}},
		{18, 0, 2, []float32{1, 19, 37}},
		{19.5, 0, 2, []float32{2, 21.5, 41}},
	} {
		st := Style{Size: 13, LineHeight: tc.lineHeight, LineScale: tc.lineScale, Scale: tc.scale}
		want := f.Layout(s, st, 200)
		got := LayoutSpans([]Span{{Text: s, Face: f, Size: 13}}, st, 200)
		if len(got.Lines) != len(want.Lines) {
			t.Fatalf("%+v: spans set %d lines, Layout %d", st, len(got.Lines), len(want.Lines))
		}
		if got.Size.H != want.Size.H {
			t.Errorf("%+v: spans are %v tall, Layout %v", st, got.Size.H, want.Size.H)
		}
		if f.LineStep(st) != want.LineHeight {
			t.Errorf("%+v: LineStep is %v, and Layout steps %v", st, f.LineStep(st), want.LineHeight)
		}
		for i, l := range got.Lines {
			w := want.Lines[i]
			pc := l.Pieces[0]
			if l.Height != want.LineHeight || pc.At.Y != w.At.Y || pc.Run.Ascent != w.Run.Ascent || pc.Run.Descent != w.Run.Descent {
				t.Errorf("%+v: line %d is %v high with its box at %v, %v by %v, and Layout's %v high at %v, %v by %v",
					st, i, l.Height, pc.At.Y, pc.Run.Ascent, pc.Run.Descent, want.LineHeight, w.At.Y, w.Run.Ascent, w.Run.Descent)
			}
			if i < len(tc.tops) && pc.At.Y != tc.tops[i] {
				t.Errorf("%+v: line %d's box is at %v, and %v in Chrome", st, i, pc.At.Y, tc.tops[i])
			}
		}
	}
}

// Tracked right-to-left text puts each letter's spacing on its right, as Chrome does: in Chrome, "שלום" in DejaVu
// Sans at 16 px with 0.2 em has its first letter's ink 3 px in from the line's right edge, and its last letter's
// against the left edge. So each glyph moves right by the spacing of the glyphs left of it, and the caret before
// the first letter, at the right edge, sits one spacing past that letter.
func TestTrackedRightToLeftSpacesAsChrome(t *testing.T) {
	latin, _ := latinWithHebrew(t)
	const s = "שלום"
	plain := latin.Layout(s, Style{Size: 16}, 0).Lines[0].Run
	tracked := latin.Layout(s, Style{Size: 16, Tracking: 0.2}, 0).Lines[0].Run
	const space = 3.2
	if len(plain.Glyphs) != 4 || len(tracked.Glyphs) != 4 {
		t.Fatalf("%s set in %d and %d glyphs, want 4", s, len(plain.Glyphs), len(tracked.Glyphs))
	}
	for i, g := range tracked.Glyphs {
		if want := plain.Glyphs[i].At.X + float32(i)*space; !near(g.At.X, want) {
			t.Errorf("glyph %d, from the left, is at %v, want %v", i, g.At.X, want)
		}
	}
	for i := range 5 {
		// Rune i's caret is on the right of glyph 3-i, past its spacing.
		if want := plain.CaretX(i) + float32(4-i)*space; !near(tracked.CaretX(i), want) {
			t.Errorf("the caret before rune %d is at %v, want %v", i, tracked.CaretX(i), want)
		}
	}
}
