package text

import (
	"image/color"
	"slices"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

var (
	plainInk = color.NRGBA{R: 0x20, G: 0x20, B: 0x20, A: 0xff}
	redInk   = color.NRGBA{R: 0xd0, A: 0xff}
	blueInk  = color.NRGBA{B: 0xd0, A: 0xff}
)

// inked is a glyph as it was painted: where it stands and its colour.
type inked struct {
	g paint.Glyph
	c color.NRGBA
}

// painted returns the glyphs draw painted, in the order of the ops, each with its op's colour, and how many ops drew.
func painted(draw func(p *paint.Painter)) (out []inked, ops int) {
	var p paint.Painter
	draw(&p)
	for _, op := range p.Ops() {
		tx, ok := op.(*paint.TextOp)
		if !ok {
			continue
		}
		ops++
		for _, g := range tx.Glyphs {
			g.At = tx.Transform.Apply(g.At)
			out = append(out, inked{g, tx.Color})
		}
	}
	return out, ops
}

// colours returns the colours of glyphs, a letter each: p for plain, r for red, b for blue.
func colours(glyphs []inked) string {
	out := make([]byte, 0, len(glyphs))
	for _, g := range glyphs {
		switch g.c {
		case redInk:
			out = append(out, 'r')
		case blueInk:
			out = append(out, 'b')
		default:
			out = append(out, 'p')
		}
	}
	return string(out)
}

// samePlaces reports whether marked draws the glyphs plain draws, each where plain draws it.
func samePlaces(marked, plain []inked) bool {
	return slices.EqualFunc(marked, plain, func(a, b inked) bool { return a.g == b.g })
}

// Marks colour the glyphs of their runes and change nothing else: each glyph stands where it stands painted plain,
// a ligature takes the colour of a mark on any of its letters, a letter's combining accent takes its letter's, a
// mark in the second paragraph of a text counts runes from the text's start, and a stretch of one colour is one op.
func TestMarksColourTheirRunesAndMoveNothing(t *testing.T) {
	f := Default()
	for _, c := range []struct {
		name  string
		para  Paragraph
		marks []Mark
		want  string
		ops   int
	}{
		{"a word", f.Layout("ab cd", Style{Size: 14}, 0), []Mark{{3, 5, redInk}}, "ppprr", 2},
		{"a ligature, one letter of it marked", f.Layout("->x", Style{Size: 20}, 0), []Mark{{1, 2, redInk}}, "rp", 2},
		{"an accent", f.Layout("e\u0301x", Style{Size: 20}, 0), []Mark{{0, 1, redInk}}, "", 2},
		{"the second paragraph", f.Layout("ab\ncd", Style{Size: 14}, 0), []Mark{{3, 4, redInk}}, "pprp", 3},
		{"past both ends, and overlapping", f.Layout("abcd", Style{Size: 14}, 0),
			[]Mark{{-10, 1, redInk}, {0, 3, blueInk}, {2, 1000, redInk}}, "rbbr", 3},
		{"none on the text", f.Layout("abcd", Style{Size: 14}, 0), []Mark{{4, 9, redInk}, {2, 2, redInk}}, "pppp", 1},
	} {
		plain, _ := painted(func(p *paint.Painter) { c.para.Paint(p, geom.Pt(10, 20), plainInk) })
		marked, ops := painted(func(p *paint.Painter) { c.para.PaintMarked(p, geom.Pt(10, 20), plainInk, c.marks) })
		if !samePlaces(marked, plain) {
			t.Errorf("%s: marked, the glyphs stand at %v, want %v", c.name, marked, plain)
		}
		got := colours(marked)
		if c.name == "an accent" {
			// The accent may be a glyph of its own, or one with its letter: either way, it is red with it.
			want := string(slices.Repeat([]byte("r"), len(marked)-1)) + "p"
			if got != want {
				t.Errorf("%s: the glyphs are %s, want %s", c.name, got, want)
			}
		} else if got != c.want {
			t.Errorf("%s: the glyphs are %s, want %s", c.name, got, c.want)
		}
		if ops != c.ops {
			t.Errorf("%s: %d ops, want %d", c.name, ops, c.ops)
		}
	}
	if n := len(f.Layout("->x", Style{Size: 20}, 0).Lines[0].Run.Glyphs); n != 2 {
		t.Fatalf("setup: ->x sets %d glyphs, want -> as one", n)
	}
}

// The ellipsis of a cut stays plain where the marks hold the whole text, a "…" of the text's own taking its mark: a
// line limit's, Fit's, and Fit's "…" alone.
func TestAnEllipsisTakesNoMark(t *testing.T) {
	f := Default()
	all := []Mark{{0, 1000, redInk}}
	cut := f.Layout("ab cd ef gh ij kl mn", Style{Size: 14, MaxLines: 1}, 40)
	if !cut.Truncated {
		t.Fatal("setup: the text is not cut")
	}
	marked, _ := painted(func(p *paint.Painter) { cut.PaintMarked(p, geom.Point{}, plainInk, all) })
	if got := colours(marked); got[len(got)-1] != 'p' || got[0] != 'r' {
		t.Errorf("a line limit's cut: %s, want red with a plain ellipsis", got)
	}
	own := f.Layout("a…b", Style{Size: 14}, 0)
	marked, _ = painted(func(p *paint.Painter) { own.PaintMarked(p, geom.Point{}, plainInk, all) })
	if got := colours(marked); got != "rrr" {
		t.Errorf("a … of the text's own: %s, want it red", got)
	}
	for _, room := range []float32{60, f.Shape("…", 14).Advance + 1} {
		run := f.Fit("Lease agreement.pdf", 14, room)
		marked, _ = painted(func(p *paint.Painter) { run.PaintMarked(p, geom.Point{}, plainInk, all) })
		got := colours(marked)
		if got == "" || got[len(got)-1] != 'p' || len(got) > 1 && got[0] != 'r' {
			t.Errorf("Fit in %v: %s, want red with a plain ellipsis", room, got)
		}
		// From below the text's start, as a mark that starts on a line before does, it still draws none.
		for _, start := range []int{0, -1, -5} {
			if run.Draws(len(run.Glyphs)-1, start, 1000) {
				t.Errorf("Fit in %v: the ellipsis draws runes %d to 1000 of the text", room, start)
			}
		}
	}
	last := cut.Lines[len(cut.Lines)-1].Run
	if last.Draws(len(last.Glyphs)-1, -5, 1000) {
		t.Error("a line limit's ellipsis draws runes -5 to 1000 of the text")
	}
}

// Draws counts runes as Start and End do, past a line break: on the second line of "ab\ncd", c is rune 3.
func TestDrawsCountsAsStartAndEndDo(t *testing.T) {
	p := Default().Layout("ab\ncd", Style{Size: 14}, 0)
	if len(p.Lines) != 2 {
		t.Fatalf("setup: %d lines, want 2", len(p.Lines))
	}
	second := p.Lines[1].Run
	if second.Start != 3 {
		t.Fatalf("setup: the second line starts at rune %d, want 3", second.Start)
	}
	if !second.Draws(0, 3, 4) {
		t.Error("the second line's c does not draw rune 3")
	}
	if second.Draws(0, 0, 1) {
		t.Error("the second line's c draws rune 0, the first line's a")
	}
}

// In text of two directions, a mark on a Hebrew word colours its glyphs, which stand right to left.
func TestAMarkInRightToLeftText(t *testing.T) {
	latin, _ := latinWithHebrew(t)
	para := latin.Layout("abc שלום def", Style{Size: 16}, 0)
	plain, _ := painted(func(p *paint.Painter) { para.Paint(p, geom.Point{}, plainInk) })
	marked, _ := painted(func(p *paint.Painter) { para.PaintMarked(p, geom.Point{}, plainInk, []Mark{{4, 8, redInk}}) })
	if !samePlaces(marked, plain) {
		t.Fatal("marked, the glyphs moved")
	}
	if got := colours(marked); got != "pppprrrrpppp" {
		t.Errorf("the glyphs are %s, want the Hebrew word red", got)
	}
}

// With no marks, PaintMarked is Paint: the same op, and no more.
func TestNoMarksPaintsAsPaint(t *testing.T) {
	para := Default().Layout("ab cd ef", Style{Size: 14, MaxLines: 2}, 30)
	plain, n := painted(func(p *paint.Painter) { para.Paint(p, geom.Point{}, plainInk) })
	marked, m := painted(func(p *paint.Painter) { para.PaintMarked(p, geom.Point{}, plainInk, nil) })
	if !slices.Equal(marked, plain) || m != n {
		t.Errorf("with no marks: %d ops, want %d as Paint's", m, n)
	}
}
