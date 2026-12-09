package text

import (
	"testing"
)

// dejaVuStyle names each style of DejaVu Sans Mono, by its bold and italic flags.
var dejaVuStyle = map[[2]bool]string{
	{false, false}: "regular",
	{true, false}:  "bold",
	{false, true}:  "oblique",
	{true, true}:   "bold oblique",
}

// Each style of DejaVu Sans Mono loads, is a face of its own, and has the regular face's advance and line extents, so
// a terminal's cells of any style line up.
func TestDejaVuMonoStylesShareTheCells(t *testing.T) {
	regular := DejaVuSansMono()
	if DejaVuMono(false, false) != regular {
		t.Fatal("DejaVuMono(false, false) is another face than DejaVuSansMono")
	}
	const size = 14
	asc, desc, gap := regular.Metrics(size)
	_, cell, ok := regular.Glyph('M', size)
	if !ok || cell <= 0 {
		t.Fatalf("the regular face's M is %v wide, found %v", cell, ok)
	}
	seen := map[*Face]string{}
	for style, name := range dejaVuStyle {
		f := DejaVuMono(style[0], style[1])
		if f == nil {
			t.Fatalf("%s is nil", name)
		}
		if other, ok := seen[f]; ok {
			t.Errorf("%s is the same face as %s", name, other)
		}
		seen[f] = name
		if f != DejaVuMono(style[0], style[1]) {
			t.Errorf("%s is parsed again on the second call", name)
		}
		if a, d, g := f.Metrics(size); a != asc || d != desc || g != gap {
			t.Errorf("%s's line extents are %v, %v and %v, want the regular face's %v, %v and %v", name, a, d, g, asc, desc, gap)
		}
		for _, r := range "MiW .|_─█—@" {
			if _, w, ok := f.Glyph(r, size); !ok || w != cell {
				t.Errorf("%s's %q is %v wide, found %v, want %v", name, r, w, ok, cell)
			}
		}
		// Shaping rounds an advance to a 64th of a pixel, the same in every style.
		const line = "Wil.l_ M─█"
		if got, want := f.Shape(line, size), regular.Shape(line, size); got.Advance != want.Advance ||
			len(got.Glyphs) != len(want.Glyphs) || got.Glyphs[9].At != want.Glyphs[9].At {
			t.Errorf("%s sets %q %v wide, with its last at %v; want %v and %v as in the regular face",
				name, line, got.Advance, got.Glyphs[len(got.Glyphs)-1].At, want.Advance, want.Glyphs[9].At)
		}
	}
}

// Bold is heavier than regular, and oblique and bold oblique lean further to the right than their upright faces.
func TestDejaVuMonoBoldIsHeavierAndObliqueSlants(t *testing.T) {
	const size = 64
	type shape struct {
		ink  int
		lean float32
	}
	measure := func(f *Face, r rune) shape {
		g, _, ok := f.Glyph(r, size)
		if !ok {
			t.Fatalf("%q is missing", r)
		}
		m := f.Rasterize(g.ID, size, 0, Raster{})
		if m.H < 8 {
			t.Fatalf("%q is %d pixels tall", r, m.H)
		}
		// The middle of the ink in the top quarter, from the middle of the ink in the bottom quarter.
		middle := func(y0, y1 int) float32 {
			var sum, n float32
			for y := y0; y < y1; y++ {
				for x := range m.W {
					c := float32(m.Pix[y*m.W+x])
					sum += c * float32(x)
					n += c
				}
			}
			return sum / n
		}
		var s shape
		for _, c := range m.Pix {
			s.ink += int(c)
		}
		s.lean = middle(0, m.H/4) - middle(m.H-m.H/4, m.H)
		return s
	}
	for _, r := range "HN" {
		regular := measure(DejaVuMono(false, false), r)
		bold := measure(DejaVuMono(true, false), r)
		oblique := measure(DejaVuMono(false, true), r)
		boldOblique := measure(DejaVuMono(true, true), r)
		if bold.ink*10 < regular.ink*12 {
			t.Errorf("bold %q has %d of ink, not much more than regular's %d", r, bold.ink, regular.ink)
		}
		if boldOblique.ink*10 < oblique.ink*12 {
			t.Errorf("bold oblique %q has %d of ink, not much more than oblique's %d", r, boldOblique.ink, oblique.ink)
		}
		// At 64 px an H is 47 px tall, and slanted at 11 degrees its quarters are some 7 px further apart than upright.
		for name, s := range map[string][2]shape{"oblique": {oblique, regular}, "bold oblique": {boldOblique, bold}} {
			if lean := s[0].lean - s[1].lean; lean < 4 {
				t.Errorf("%s %q leans %v px further right than upright, want 4 or more", name, r, lean)
			}
		}
	}
}

// A character the regular face has and a style lacks draws from the regular face, in its cell, before the system's
// fonts: bold lacks the mathematical monospace letters, and the oblique faces the dingbats.
func TestDejaVuMonoStylesFallBackToTheRegularFace(t *testing.T) {
	UseSystemFonts(false)
	t.Cleanup(func() { UseSystemFonts(true) })
	const size = 14
	regular := DejaVuSansMono()
	_, cell, _ := regular.Glyph('M', size)
	for _, c := range []struct {
		bold, italic bool
		r            rune
	}{
		{true, false, '𝙰'},
		{false, true, '✓'},
		{true, true, '✓'},
	} {
		f := DejaVuMono(c.bold, c.italic)
		name := dejaVuStyle[[2]bool{c.bold, c.italic}]
		if _, ok := f.face.NominalGlyph(c.r); ok {
			t.Fatalf("%s has %q itself, so the test proves nothing", name, c.r)
		}
		want, _, ok := regular.Glyph(c.r, size)
		if !ok {
			t.Fatalf("the regular face lacks %q", c.r)
		}
		g, w, ok := f.Glyph(c.r, size)
		if !ok || g.Face != regular.id || g.ID != want.ID || w != cell {
			t.Errorf("%s's %q is glyph %d of face %d, %v wide, found %v; want glyph %d of the regular face %d, %v wide",
				name, c.r, g.ID, g.Face, w, ok, want.ID, regular.id, cell)
		}
		if got := f.Cell(string(c.r), size, cell, 13, 4); len(got) != 1 || got[0].Face != regular.id {
			t.Errorf("%s's cell for %q is %+v, want one glyph of the regular face", name, c.r, got)
		}
		if run := f.Shape("a"+string(c.r)+"b", size); len(run.Glyphs) != 3 || run.Glyphs[1].Face != regular.id ||
			run.Glyphs[0].Face != f.id || run.Advance != regular.Shape("aMb", size).Advance {
			t.Errorf("%s sets a%cb as %+v, %v wide", name, c.r, run.Glyphs, run.Advance)
		}
	}
}

// A program that sets code only in the regular face carries only its file; one that calls [DejaVuMono] carries all
// four. A widget program carries the regular face, which MonoFont names, and none of the other three.
func TestOnlyTheRegularDejaVuIsLinkedWhereAProgramNamesOnlyIt(t *testing.T) {
	if testing.Short() {
		t.Skip("builds three programs")
	}
	holds := linkProbes(t, map[string]linkProbe{
		"regular": {"text", `text.DejaVuSansMono().Shape("QW7P-3XKD", 14)`},
		"styles":  {"text", `text.DejaVuMono(true, false).Shape("QW7P-3XKD", 14)`},
		"widget":  {"widget", `widget.MonoFont.Get(nil).Shape("QW7P-3XKD", 14)`},
	})
	styles := map[string][]byte{"bold": dejaVuSansMonoBold, "oblique": dejaVuSansMonoOblique,
		"bold oblique": dejaVuSansMonoBoldOblique}
	for _, probe := range []string{"regular", "widget"} {
		if !holds(probe, dejaVuSansMono) {
			t.Fatalf("the %s probe lacks the regular face it sets code in, so the test proves nothing", probe)
		}
		for name, file := range styles {
			if holds(probe, file) {
				t.Errorf("the %s probe, which names only the regular face, carries %s", probe, name)
			}
		}
	}
	styles["regular"] = dejaVuSansMono
	for name, file := range styles {
		if !holds("styles", file) {
			t.Errorf("a program that calls DejaVuMono lacks %s", name)
		}
	}
}
