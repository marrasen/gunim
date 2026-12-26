package text

import (
	"strings"
	"unicode"

	"github.com/go-text/typesetting/segmenter"

	"github.com/marrasen/gunim/geom"
)

// A Span is a piece of text in a face and size of its own, for
// [LayoutSpans].
type Span struct {
	Text string
	Face *Face
	// Size is the font size in logical pixels.
	Size float32
	// Box, when above zero, makes the span a box that many pixels wide in place of its text, such as an icon. It
	// is as tall as the span's text, and breaks with the text beside it as a letter would.
	Box float32
	// Pad's Left and Right are room before the span's text and after it, as CSS's padding on an inline element:
	// inline code on a chip takes it. A span cut over two lines has it at its two ends only. Its Top and Bottom
	// take no room, as in CSS.
	Pad geom.Insets
	// NoWrap keeps the span on one line, breaking it only where it alone is wider than the line, as CSS's
	// white-space: nowrap.
	NoWrap bool
}

// A Piece is the part of one span that sits on one line of a
// [SpanParagraph].
type Piece struct {
	// Span is the index of the span the piece comes from.
	Span int
	Run  Run
	// At is the top-left of the piece's line box, where Run.Paint puts it.
	At geom.Point
	// Start is the rune the piece starts at, counted through the spans' texts one after another, with a box as one
	// rune.
	Start int
	// Lead and Trail are the span's Pad the piece has before At and after its Run: a chip drawn round the piece
	// reaches from At.X-Lead to At.X+Run.Advance+Trail.
	Lead, Trail float32
}

// A SpanLine is one line of a [SpanParagraph].
type SpanLine struct {
	Pieces []Piece
	// Top is the line's top within the paragraph, and Height the room it
	// takes to the next line's top.
	Top, Height float32
	// Width is how far the line's text reaches, without trailing spaces.
	Width float32
	// shift is how far the line's alignment moves it right.
	shift float32
}

// A SpanParagraph is spans laid out in lines.
type SpanParagraph struct {
	Lines []SpanLine
	// Size is the box the lines fill.
	Size geom.Size
}

// boxRune stands for a box when finding where lines may break, so a box breaks as a letter does.
const boxRune = 'x'

// unit is the text between two places a line may break: pieces of one or
// more spans, laid out one after another.
type unit struct {
	pieces []Piece
	// texts are the pieces' texts, in the same order.
	texts []string
	// width is how far the unit reaches, and ink how far without the
	// spaces at its end.
	width, ink float32
	// mandatory says a line must end after the unit.
	mandatory bool
}

// LayoutSpans sets spans as one paragraph, each in its own face and size,
// wrapped at width where Unicode's line breaking rules allow, and within a
// word only when the word alone is wider than width. A newline starts a
// new line. A width of zero or less sets each line unbroken.
//
// It sets text left to right; a right-to-left run keeps its own order
// within a piece. Lines step as [Face.Layout] steps them: st's LineHeight
// sets each line's height, else its LineScale scales the line's own
// spacing, from the largest ascent, descent and gap among its spans, each
// rounded to a device pixel at st's Scale. Every piece's Run then has its
// span's ascent and descent rounded so. st's Align places the lines, and
// the rest of st is not used.
func LayoutSpans(spans []Span, st Style, width float32) SpanParagraph {
	units := unitsOf(spans)

	var out SpanParagraph
	var line []Piece
	var pen, ink float32
	flush := func() {
		out.Lines = append(out.Lines, finishLine(spans, line, ink, st))
		line, pen, ink = nil, 0, 0
	}
	place := func(u unit) {
		for _, p := range u.pieces {
			p.At.X += pen
			line = append(line, p)
		}
		if u.ink > 0 {
			ink = pen + u.ink
		}
		pen += u.width
	}
	for _, u := range units {
		if width > 0 && len(line) > 0 && pen+u.ink > width {
			flush()
		}
		for width > 0 && len(line) == 0 && u.ink > width {
			head, rest, ok := splitUnit(spans, u, width)
			if !ok {
				break
			}
			place(head)
			flush()
			u = rest
		}
		place(u)
		if u.mandatory {
			flush()
		}
	}
	if len(line) > 0 || len(out.Lines) == 0 {
		flush()
	}

	var top float32
	for i := range out.Lines {
		l := &out.Lines[i]
		l.Top = top
		for k := range l.Pieces {
			l.Pieces[k].At.Y += top
		}
		top += l.Height
		out.Size.W = max(out.Size.W, l.Width)
	}
	out.Size.H = top
	for i := range out.Lines {
		l := &out.Lines[i]
		var shift float32
		switch st.Align {
		case AlignCenter:
			shift = (out.Size.W - l.Width) / 2
		case AlignEnd:
			shift = out.Size.W - l.Width
		case AlignStart:
		}
		l.shift = shift
		for k := range l.Pieces {
			l.Pieces[k].At.X += shift
		}
	}
	return out
}

// MinWidth returns the least width [LayoutSpans] sets spans in without breaking within a word or a span kept on one
// line: the width of the widest stretch between two places a line may break, as CSS's min-content. A table's column is
// narrowed no further.
func MinWidth(spans []Span) float32 {
	var w float32
	for _, u := range unitsOf(spans) {
		w = max(w, u.ink)
	}
	return w
}

// unitsOf shapes spans in units, cut where a line may break.
func unitsOf(spans []Span) []unit {
	var all []rune
	var owner []int
	for i, s := range spans {
		if s.Box > 0 {
			all = append(all, boxRune)
			owner = append(owner, i)
			continue
		}
		for _, r := range s.Text {
			all = append(all, r)
			owner = append(owner, i)
		}
	}
	var units []unit
	if len(all) > 0 {
		var seg segmenter.Segmenter
		seg.Init(breakText(all))
		lines := seg.LineIterator()
		start := 0
		for lines.Next() {
			l := lines.Line()
			end := l.Offset + len(l.Text)
			// A break inside a span kept on one line joins the units on either side of it.
			if !l.IsMandatoryBreak && end < len(all) && owner[end-1] == owner[end] && spans[owner[end]].NoWrap {
				continue
			}
			units = append(units, makeUnit(spans, all, owner, start, end, l.IsMandatoryBreak))
			start = end
		}
	}
	return units
}

// makeUnit shapes the runes of all from start up to end, one piece for each
// span they touch.
func makeUnit(spans []Span, all []rune, owner []int, start, end int, mandatory bool) unit {
	u := unit{mandatory: mandatory}
	for a := start; a < end; {
		b := a
		for b < end && owner[b] == owner[a] {
			b++
		}
		s := spans[owner[a]]
		var lead, trail float32
		if a == 0 || owner[a-1] != owner[a] {
			lead = s.Pad.Left
		}
		if b == len(all) || owner[b] != owner[a] {
			trail = s.Pad.Right
		}
		if s.Box > 0 {
			run := s.Face.Shape("", s.Size)
			run.Advance = s.Box
			u.pieces = append(u.pieces, Piece{Span: owner[a], Run: run, At: geom.Pt(u.width, 0), Start: a})
			u.texts = append(u.texts, "")
			u.width += s.Box
			u.ink = u.width
			a = b
			continue
		}
		text := strings.TrimRight(string(all[a:b]), "\r\n")
		run := s.Face.Shape(text, s.Size)
		u.width += lead
		u.pieces = append(u.pieces, Piece{Span: owner[a], Run: run, At: geom.Pt(u.width, 0), Start: a, Lead: lead, Trail: trail})
		u.texts = append(u.texts, text)
		// The ink ends before the spaces the unit ends in, and takes in the padding after text that ends in none.
		inked := strings.TrimRightFunc(text, unicode.IsSpace)
		ink := u.width + run.CaretX(len([]rune(inked)))
		if len(inked) == len(text) {
			ink += trail
		}
		if strings.TrimSpace(text) != "" {
			u.ink = ink
		}
		u.width += run.Advance + trail
		a = b
	}
	return u
}

// splitUnit cuts u after as many runes as fit in width, at least one, and
// reports false when there is nothing to cut. A box, such as an icon, that
// runs past width moves to the rest with what follows it.
func splitUnit(spans []Span, u unit, width float32) (head, rest unit, ok bool) {
	for i, p := range u.pieces {
		runes := []rune(u.texts[i])
		// A piece fits with the padding after it.
		if p.At.X+p.Run.Advance+p.Trail <= width {
			continue
		}
		if len(runes) == 0 {
			if i == 0 {
				continue
			}
			head, rest = cutBefore(u, i)
			return head, rest, true
		}
		k := 0
		for k < len(runes) && p.At.X+p.Run.CaretX(k+1)+trailAt(p, k+1, len(runes)) <= width {
			k++
		}
		if k == 0 {
			// With text before it, the cut falls before this piece. After
			// boxes alone, the head keeps a rune, as the unit's first
			// piece does.
			for j := range i {
				if u.texts[j] != "" {
					head, rest = cutBefore(u, i)
					return head, rest, true
				}
			}
			k = 1
		}
		if k >= len(runes) && i == len(u.pieces)-1 {
			return unit{}, unit{}, false
		}
		s := spans[p.Span]
		left := s.Face.Shape(string(runes[:k]), s.Size)
		right := s.Face.Shape(string(runes[k:]), s.Size)
		head = unit{
			pieces: append(append([]Piece(nil), u.pieces[:i]...), Piece{Span: p.Span, Run: left, At: p.At, Start: p.Start, Lead: p.Lead}),
			texts:  append(append([]string(nil), u.texts[:i]...), string(runes[:k])),
		}
		head.width = p.At.X + left.Advance
		head.ink = head.width
		rest = unit{pieces: []Piece{{Span: p.Span, Run: right, Start: p.Start + k, Trail: p.Trail}}, texts: []string{string(runes[k:])}, mandatory: u.mandatory}
		x := right.Advance + p.Trail
		for j, q := range u.pieces[i+1:] {
			q.At.X = x + q.Lead
			rest.pieces = append(rest.pieces, q)
			rest.texts = append(rest.texts, u.texts[i+1+j])
			x = q.At.X + q.Run.Advance + q.Trail
		}
		rest.width = x
		rest.ink = x - (u.width - u.ink)
		return head, rest, true
	}
	return unit{}, unit{}, false
}

// trailAt is the padding after piece p's first k runes of n: its Trail where they are all of them.
func trailAt(p Piece, k, n int) float32 {
	if k == n {
		return p.Trail
	}
	return 0
}

// cutBefore cuts u before its piece i, which moves to the start of the rest.
func cutBefore(u unit, i int) (head, rest unit) {
	at := u.pieces[i].At.X - u.pieces[i].Lead
	head = unit{pieces: append([]Piece(nil), u.pieces[:i]...), texts: append([]string(nil), u.texts[:i]...), width: at, ink: at}
	rest = unit{texts: append([]string(nil), u.texts[i:]...), mandatory: u.mandatory, width: u.width - at, ink: u.ink - at}
	for _, q := range u.pieces[i:] {
		q.At.X -= at
		rest.pieces = append(rest.pieces, q)
	}
	return head, rest
}

// finishLine sets the line's height from its spans' metrics, each rounded to a device pixel as [Face.Layout] rounds
// them, and puts every piece's line box at the same baseline.
func finishLine(spans []Span, pieces []Piece, ink float32, st Style) SpanLine {
	px := st.pixel()
	var ascent, descent, gap float32
	measure := func(s Span) {
		a, d, g := s.Face.devMetrics(s.Size, px)
		ascent, descent, gap = max(ascent, a), max(descent, d), max(gap, g)
	}
	for _, p := range pieces {
		measure(spans[p.Span])
	}
	if len(pieces) == 0 && len(spans) > 0 {
		measure(spans[0])
	}
	step, half := st.lineStep(ascent, descent, gap)
	for i := range pieces {
		p := &pieces[i]
		s := spans[p.Span]
		a, d, _ := s.Face.devMetrics(s.Size, px)
		p.Run.Ascent, p.Run.Descent = a/px, d/px
		// A piece's box starts its own ascent above the shared baseline.
		p.At.Y = (half+ascent)/px - p.Run.Ascent
	}
	return SpanLine{Pieces: pieces, Height: step / px, Width: ink}
}

// Index returns the rune a caret put at pt, in the paragraph's space, sits before: on the line pt is level with, or
// the nearest line, at the place on it nearest pt.
func (p SpanParagraph) Index(pt geom.Point) int {
	if len(p.Lines) == 0 {
		return 0
	}
	line := p.Lines[len(p.Lines)-1]
	for _, l := range p.Lines {
		if pt.Y < l.Top+l.Height {
			line = l
			break
		}
	}
	if len(line.Pieces) == 0 {
		return 0
	}
	pc := line.Pieces[len(line.Pieces)-1]
	for _, q := range line.Pieces {
		if pt.X < q.At.X+q.Run.Advance {
			pc = q
			break
		}
	}
	return pc.Start + pc.Run.Index(pt.X-pc.At.X)
}

// Select calls fn with the box, in the paragraph's space, that runes start to end cover on each line they touch. A
// selection that carries on past a newline covers a little more, standing for the line break; past a line that
// wraps it ends at the line's last letter.
func (p SpanParagraph) Select(start, end int, fn func(geom.Rect)) {
	const lineBreak = 6
	for k, l := range p.Lines {
		if len(l.Pieces) == 0 {
			continue
		}
		first, last := l.Pieces[0], l.Pieces[len(l.Pieces)-1]
		from, to := first.Start, last.Start+last.Run.End
		if end < from || start > to || start == end {
			continue
		}
		x0, x1 := float32(-1), float32(0)
		for _, pc := range l.Pieces {
			a, b := max(start, pc.Start), min(end, pc.Start+pc.Run.End)
			if a > b {
				continue
			}
			l0, l1 := pc.At.X+pc.Run.CaretX(a-pc.Start), pc.At.X+pc.Run.CaretX(b-pc.Start)
			if x0 < 0 || l0 < x0 {
				x0 = l0
			}
			x1 = max(x1, l1)
		}
		if x0 < 0 {
			continue
		}
		switch {
		case end <= to:
		case k+1 < len(p.Lines) && len(p.Lines[k+1].Pieces) > 0 && p.Lines[k+1].Pieces[0].Start == to:
			// The line wraps: the selection ends with its letters.
			x1 = max(x0, min(x1, l.shift+l.Width))
		default:
			x1 += lineBreak
		}
		fn(geom.Rc(x0, l.Top, x1-x0, l.Height))
	}
}
