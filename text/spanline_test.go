package text

import (
	"strings"
	"testing"

	"github.com/marrasen/gunim/geom"
)

// Spans step their lines as Layout does: the font's ascent, descent and gap each rounded to a device pixel, and a
// pixel line height's half leading rounded down, so a paragraph of spans and a label of the same text line up.
func TestSpansStepTheirLinesAsLayoutDoes(t *testing.T) {
	f := Default()
	for _, st := range []Style{
		{Size: 13, Scale: 1}, {Size: 13, Scale: 2}, {Size: 11, Scale: 1.5}, {Size: 13, Scale: 1, LineHeight: 18},
		{Size: 13, Scale: 2, LineHeight: 17}, {Size: 13, Scale: 1, LineScale: 1.4},
	} {
		s := "one two three four five six seven eight nine ten eleven twelve"
		want := f.Layout(s, st, 120)
		got := LayoutSpans([]Span{{Text: s, Face: f, Size: st.Size}}, st, 120)
		if len(got.Lines) != len(want.Lines) || len(got.Lines) < 2 {
			t.Fatalf("%+v: the spans took %d lines and the label %d", st, len(got.Lines), len(want.Lines))
		}
		if got.Lines[0].Height != want.LineHeight {
			t.Errorf("%+v: the spans step %v and the label %v", st, got.Lines[0].Height, want.LineHeight)
		}
		for i, l := range got.Lines {
			pc, line := l.Pieces[0], want.Lines[i]
			if base, wantBase := pc.At.Y+pc.Run.Ascent, line.At.Y+line.Run.Ascent; base != wantBase {
				t.Errorf("%+v: line %d's baseline is at %v in the spans and %v in the label", st, i, base, wantBase)
			}
		}
	}
}

// A span's padding takes room beside it in its line, and none above or below it; the pieces say how much each has.
func TestASpansPaddingTakesRoomBesideIt(t *testing.T) {
	f := Default()
	pad := geom.Insets{Top: 1, Left: 5, Right: 4, Bottom: 1}
	plain := LayoutSpans([]Span{{Text: "Run ", Face: f, Size: 13}, {Text: "make", Face: f, Size: 13},
		{Text: " now", Face: f, Size: 13}}, Style{}, 0)
	padded := LayoutSpans([]Span{{Text: "Run ", Face: f, Size: 13}, {Text: "make", Face: f, Size: 13, Pad: pad},
		{Text: " now", Face: f, Size: 13}}, Style{}, 0)
	p, q := plain.Lines[0].Pieces, padded.Lines[0].Pieces
	if len(q) != len(p) || q[1].Span != 1 || q[2].Span != 2 {
		t.Fatalf("the padded line has %d pieces and the plain one %d", len(q), len(p))
	}
	if d := q[1].At.X - p[1].At.X; d != pad.Left {
		t.Errorf("the padded span starts %v later, want %v", d, pad.Left)
	}
	if d := q[2].At.X - p[2].At.X; d != pad.Left+pad.Right {
		t.Errorf("the span after it starts %v later, want %v", d, pad.Left+pad.Right)
	}
	if q[1].Lead != pad.Left || q[1].Trail != pad.Right || q[0].Lead != 0 || q[2].Trail != 0 {
		t.Errorf("the pieces have padding %v/%v, %v/%v, %v/%v", q[0].Lead, q[0].Trail, q[1].Lead, q[1].Trail,
			q[2].Lead, q[2].Trail)
	}
	if padded.Size.H != plain.Size.H {
		t.Errorf("the padding made the line %v tall, from %v", padded.Size.H, plain.Size.H)
	}
}

// A span kept on one line moves whole to the next line where it would break, as CSS's white-space: nowrap.
func TestASpanKeptOnOneLineMovesWhole(t *testing.T) {
	f := Default()
	spans := []Span{{Text: "Run the command ", Face: f, Size: 13}, {Text: "kakel share --relay", Face: f, Size: 13},
		{Text: " to share.", Face: f, Size: 13}}
	width := f.Shape("Run the command kakel share", 13).Advance + 2
	loose := LayoutSpans(spans, Style{}, width)
	if pieces := spanPieces(loose, 1); pieces < 2 {
		t.Fatalf("the test wants the span to break when free to: it took %d pieces", pieces)
	}
	spans[1].NoWrap = true
	kept := LayoutSpans(spans, Style{}, width)
	if pieces := spanPieces(kept, 1); pieces != 1 {
		t.Errorf("the span kept on one line is in %d pieces", pieces)
	}
	for _, pc := range kept.Lines[0].Pieces {
		if pc.Span == 1 {
			t.Errorf("the span kept on one line starts on the first line, where it does not fit")
		}
	}
}

// spanPieces counts p's pieces of span i.
func spanPieces(p SpanParagraph, i int) int {
	n := 0
	for _, l := range p.Lines {
		for _, pc := range l.Pieces {
			if pc.Span == i {
				n++
			}
		}
	}
	return n
}

// A selection carried past a line that wraps ends with its letters; past a newline it covers a little more.
func TestASelectionEndsWithAWrappedLinesLetters(t *testing.T) {
	f := Default()
	s := "alpha beta gamma delta\nepsilon"
	width := f.Shape("alpha beta gamma", 13).Advance + 4
	p := LayoutSpans([]Span{{Text: s, Face: f, Size: 13}}, Style{}, width)
	if len(p.Lines) != 3 {
		t.Fatalf("the text took %d lines, want 3", len(p.Lines))
	}
	var boxes []geom.Rect
	p.Select(0, len([]rune(s)), func(r geom.Rect) { boxes = append(boxes, r) })
	if len(boxes) != 3 {
		t.Fatalf("the selection covers %d lines, want 3", len(boxes))
	}
	if got, want := boxes[0].Max.X, p.Lines[0].Width; got != want {
		t.Errorf("past the wrapped line the selection reaches %v, want its letters' end at %v", got, want)
	}
	if got := boxes[1].Max.X; got <= p.Lines[1].Width {
		t.Errorf("past the newline the selection reaches %v, want past the line's end at %v", got, p.Lines[1].Width)
	}

	para := f.Layout(s, Style{Size: 13}, width)
	if para.Lines[1].Run.Start != para.Lines[0].Run.End {
		t.Fatalf("a wrapped line ends at rune %d and the next starts at %d", para.Lines[0].Run.End, para.Lines[1].Run.Start)
	}
}

// A paragraph cut after some lines ends its last line at a word, before the ellipsis, as Chrome's line clamp
// does, and within a word only where a word alone is wider than the line.
func TestACutEndsAtAWord(t *testing.T) {
	f := Default()
	s := "Anyone with the code gets in until you make a new one. Known people skip the code, and kakel asks you " +
		"before a stranger joins. Anyone with the code gets in until you make a new one."
	st := Style{Size: 13, MaxLines: 2}
	p := f.Layout(s, st, 300)
	if !p.Truncated || len(p.Lines) != 2 {
		t.Fatalf("the cut took %d lines, truncated %v", len(p.Lines), p.Truncated)
	}
	runes := []rune(s)
	last := p.Lines[1].Run
	shown := last.Advance - f.Shape("…", 13).Advance
	word := false
	for k := last.Start + 1; k <= len(runes); k++ {
		if k < len(runes) && runes[k] != ' ' {
			continue
		}
		w := f.Shape(strings.TrimRight(string(runes[last.Start:k]), " "), 13).Advance
		if w > shown-0.5 && w < shown+0.5 {
			word = true
			break
		}
	}
	if !word {
		t.Errorf("the cut line shows %v px of text before its ellipsis, which ends at no word", shown)
	}
	for _, l := range p.Lines {
		if l.Run.Advance > 300+0.5 {
			t.Errorf("a line runs %v wide, past 300", l.Run.Advance)
		}
	}

	// One word wider than the line still breaks within it.
	long := f.Layout(strings.Repeat("x", 80), Style{Size: 13, MaxLines: 2}, 100)
	for _, l := range long.Lines {
		if l.Run.Advance > 100+0.5 {
			t.Errorf("a line of one long word runs %v wide, past 100", l.Run.Advance)
		}
	}
}

// A padded span alone on a line keeps inside the line, padding and all: where its letters fit and its padding
// does not, it breaks within it as a word wider than the line does.
func TestAPaddedSpanKeepsInsideItsLine(t *testing.T) {
	f := Default()
	pad := geom.Insets{Left: 5, Right: 5}
	text := f.Shape("make", 13).Advance
	width := pad.Left + text + pad.Right - 3
	p := LayoutSpans([]Span{{Text: "make", Face: f, Size: 13, Pad: pad, NoWrap: true}}, Style{}, width)
	for i, l := range p.Lines {
		if l.Width > width {
			t.Errorf("line %d of the padded span reaches %v, past the width %v", i, l.Width, width)
		}
		for _, pc := range l.Pieces {
			if end := pc.At.X + pc.Run.Advance + pc.Trail; end > width {
				t.Errorf("a piece on line %d ends with its padding at %v, past %v", i, end, width)
			}
		}
	}
}
