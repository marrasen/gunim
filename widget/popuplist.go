package widget

import (
	"image/color"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/go-text/typesetting/segmenter"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// popuplist.go holds what the popup lists share: a menu's card, the letters a query matched set in ink and weight,
// and shortcuts shown as keycaps.

// paintCard draws a popup's card as a menu draws its own, card inside a margin of margin. Square, it fills the card
// at once with square corners, for a popup's window that cannot blend. Otherwise it draws the round card with its
// shadow, and while moving it fades in at t and unfolds from its top edge. It returns what ends the fade and the
// unfolding, to call once what lies on the card is drawn.
func paintCard(p *paint.Painter, th *theme.Live, card geom.Rect, margin, t float32, moving, square bool) (end func()) {
	if square {
		p.RRect(card, 0, paint.Solid(MenuFill.Get(th)))
		p.RRectStroke(card, 0, paint.Fill{}, paint.Stroke{Width: 1, Color: MenuBorder.Get(th)})
		return func() {}
	}
	radius := MenuRadius.Get(th)
	endLayer, endScale := func() {}, func() {}
	if moving {
		endLayer = p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: card.Max.Add(geom.Pt(margin, margin))}, Opacity: min(1, max(0, t))})
		endScale = p.Push(paint.Scale(0.96+0.04*t, geom.Pt(card.Center().X, card.Min.Y)))
	}
	p.ShadowRRect(card, radius, paint.Solid(MenuFill.Get(th)), paint.Shadow{
		Offset: geom.Pt(0, 3),
		Blur:   margin * 0.6,
		Color:  MenuShadow.Get(th),
	})
	p.RRectStroke(card, radius, paint.Fill{}, paint.Stroke{Width: 1, Color: MenuBorder.Get(th)})
	return func() {
		endScale()
		endLayer()
	}
}

// markFace is the face for the letters a query matched: tok where the theme sets it, and else [boldIn].
func markFace(tok theme.Token[*text.Face], th *theme.Live) *text.Face {
	if f := tok.Get(th); f != nil {
		return f
	}
	return boldIn(th)
}

// markedText is a line with some of its runes marked, as the letters a query matched: a run for each stretch of
// plain or marked runes, the marked set in a face of their own. A line with right-to-left text, or with a mark that
// starts or ends inside a character, is shaped whole in the plain face and marked by ink alone, as its stretches
// shaped apart would be set in the wrong order, or split an accent from its letter. It is shaped again only when the
// text, the marks, the faces or the size change, or the fonts do.
type markedText struct {
	s          string
	at         []int
	face, mark *text.Face
	size       float32
	ok         bool
	from       text.Stamp
	runs       []markedRun
	// whole says the line was shaped as one run, and chars are where its characters start, as rune indices, with the
	// line's end last.
	whole bool
	chars []int
	// advance is the whole line's width.
	advance float32
	// ell and markEll are an ellipsis in each face, for a line cut short.
	ell, markEll shapedText
}

// markedRun is a stretch of a [markedText]: its run, where it starts, and whether it is marked.
type markedRun struct {
	run    text.Run
	x      float32
	marked bool
}

// shape shapes s, the runes at the indices in at (in order) set in mark and the rest in face. The stretches stay the
// line's until the next shape.
func (m *markedText) shape(face, mark *text.Face, s string, at []int, size float32) {
	if m.from.Moved() || !m.ok || m.s != s || m.face != face || m.mark != mark || m.size != size || !slices.Equal(m.at, at) {
		m.ok, m.s, m.face, m.mark, m.size = true, s, face, mark, size
		m.at = append(m.at[:0], at...)
		m.split()
	}
}

// split cuts the line into its stretches and shapes each.
func (m *markedText) split() {
	m.runs, m.advance = m.runs[:0], 0
	if m.whole = m.needsWhole(); m.whole {
		m.splitGlyphs()
		return
	}
	add := func(part string, marked bool) {
		if part == "" {
			return
		}
		f := m.face
		if marked {
			f = m.mark
		}
		run := f.Shape(part, m.size)
		m.runs = append(m.runs, markedRun{run: run, x: m.advance, marked: marked})
		m.advance += run.Advance
	}
	// start is the byte where the stretch being read began, and next the mark looked for.
	start, next, marked := 0, 0, false
	r := 0
	for i := range m.s {
		for next < len(m.at) && m.at[next] < r {
			next++
		}
		on := next < len(m.at) && m.at[next] == r
		if on != marked {
			add(m.s[start:i], marked)
			start, marked = i, on
		}
		r++
	}
	add(m.s[start:], marked)
}

// marked reports whether rune i is marked.
func (m *markedText) marked(i int) bool {
	_, ok := slices.BinarySearch(m.at, i)
	return ok
}

// needsWhole reports whether the line is shaped whole: it holds right-to-left text, or a mark starts or ends inside a
// character. It finds the line's characters where it holds runes that may join others.
func (m *markedText) needsWhole() bool {
	m.chars = m.chars[:0]
	if len(m.at) == 0 {
		return false
	}
	rtl, simple := false, true
	for _, r := range m.s {
		rtl = rtl || rightToLeft(r)
		// Below the combining marks, each rune is a character of its own.
		simple = simple && r < 0x300
	}
	if simple {
		return rtl
	}
	runes := []rune(m.s)
	var seg segmenter.Segmenter
	seg.Init(runes)
	for it := seg.GraphemeIterator(); it.Next(); {
		m.chars = append(m.chars, it.Grapheme().Offset)
	}
	m.chars = append(m.chars, len(runes))
	if rtl {
		return true
	}
	for i := 1; i < len(runes); i++ {
		if m.marked(i-1) != m.marked(i) {
			if _, ok := slices.BinarySearch(m.chars, i); !ok {
				return true
			}
		}
	}
	return false
}

// splitGlyphs shapes the line as one run in the plain face, and cuts its glyphs into stretches of plain and marked
// ones, each in its place. A character is marked whole where any rune of it is.
func (m *markedText) splitGlyphs() {
	run := m.face.Shape(m.s, m.size)
	m.advance = run.Advance
	if len(m.chars) == 0 {
		// Each rune is a character of its own.
		for i := range utf8.RuneCountInString(m.s) + 1 {
			m.chars = append(m.chars, i)
		}
	}
	// spans are the x ranges of the marked characters: from the caret before a character to the caret after it.
	var spans [][2]float32
	for k := 0; k+1 < len(m.chars); k++ {
		from, to := m.chars[k], m.chars[k+1]
		if !slices.ContainsFunc(m.at, func(i int) bool { return i >= from && i < to }) {
			continue
		}
		a, b := run.CaretX(from), run.CaretX(to)
		spans = append(spans, [2]float32{min(a, b), max(a, b)})
	}
	markedAt := func(x float32) bool {
		return slices.ContainsFunc(spans, func(s [2]float32) bool { return x >= s[0]-0.01 && x < s[1]-0.01 })
	}
	for k := 0; k < len(run.Glyphs); {
		on := markedAt(run.Glyphs[k].At.X)
		end := k + 1
		for end < len(run.Glyphs) && markedAt(run.Glyphs[end].At.X) == on {
			end++
		}
		x, stop := float32(0), run.Advance
		if k > 0 {
			x = run.Glyphs[k].At.X
		}
		if end < len(run.Glyphs) {
			stop = run.Glyphs[end].At.X
		}
		part := run
		part.Glyphs = make([]paint.Glyph, end-k)
		for i, g := range run.Glyphs[k:end] {
			g.At.X -= x
			part.Glyphs[i] = g
		}
		part.Advance = stop - x
		m.runs = append(m.runs, markedRun{run: part, x: x, marked: on})
		k = end
	}
}

// paint draws the line with its top left at at, cut with an ellipsis to room. Plain runes are in ink, and marked ones
// in markInk, on fill where it shows. It returns how wide the line was drawn.
func (m *markedText) paint(p *paint.Painter, at geom.Point, room float32, ink, markInk, fill color.NRGBA) float32 {
	// cut is the stretch the line is cut in: the one that runs past room, or one before it where the room left in it
	// is too little for the ellipsis.
	cut := len(m.runs)
	if m.advance > room {
		for k, s := range m.runs {
			if s.x+s.run.Advance > room {
				cut = k
				break
			}
		}
		for cut > 0 && room-m.runs[cut].x < m.ellipsis(m.runs[cut].marked).Advance {
			cut--
		}
	}
	var w float32
	for k, s := range m.runs {
		if k > cut {
			break
		}
		run := s.run
		if k == cut {
			run = cutRunWith(run, m.ellipsis(s.marked), room-s.x)
		}
		c := ink
		if s.marked {
			c = markInk
			if fill.A > 0 && run.Advance > 0 {
				p.RRect(geom.Rc(at.X+s.x-1, at.Y, run.Advance+2, run.Height()), 3, paint.Solid(fill))
			}
		}
		run.Paint(p, geom.Pt(at.X+s.x, at.Y), c)
		w = s.x + run.Advance
	}
	return w
}

// ellipsis is an ellipsis in the face of the marked runes, or of the plain.
func (m *markedText) ellipsis(marked bool) text.Run {
	if marked && !m.whole {
		return m.markEll.shape(m.mark, "…", m.size)
	}
	return m.ell.shape(m.face, "…", m.size)
}

// height is the line's height, or 0 before it is shaped.
func (m *markedText) height() float32 {
	if len(m.runs) == 0 {
		return 0
	}
	return m.runs[0].run.Height()
}

// keycaps are a shortcut's keys, as "Ctrl O" is Ctrl and O, each shaped once for each change of the shortcut, its
// face or its size.
type keycaps struct {
	of   string
	face *text.Face
	size float32
	from text.Stamp
	runs []text.Run
}

// shape returns the keys of the shortcut s, its words, shaped in face at size.
func (k *keycaps) shape(face *text.Face, s string, size float32) []text.Run {
	if k.from.Moved() || k.of != s || k.face != face || k.size != size {
		k.of, k.face, k.size = s, face, size
		k.runs = k.runs[:0]
		for _, key := range keysOf(s) {
			k.runs = append(k.runs, face.Shape(key, size))
		}
	}
	return k.runs
}

// keysOf returns the keys of a shortcut: its words, and the keys a + joins in them, so "Ctrl O" and "Ctrl+Shift+W"
// show a keycap for each key. A + with nothing after it, as in "Ctrl++", is the + key.
func keysOf(s string) []string {
	var keys []string
	for _, word := range strings.Fields(s) {
		parts := strings.Split(word, "+")
		for i := 0; i < len(parts); i++ {
			if parts[i] != "" {
				keys = append(keys, parts[i])
				continue
			}
			// An empty part is a + that joins nothing, the + key itself; "++" splits into two empty parts.
			if i+1 < len(parts) && parts[i+1] == "" {
				i++
			}
			keys = append(keys, "+")
		}
	}
	return keys
}

// keycapFace is the face keycaps are set in.
func keycapFace(th *theme.Live) *text.Face { return faceIn(Font, th) }

// keycapsWidth is how wide keys are drawn as keycaps, with the gaps between them.
func keycapsWidth(th *theme.Live, keys []text.Run) float32 {
	if len(keys) == 0 {
		return 0
	}
	pad, least, gap := PaletteKeyPadding.Get(th), PaletteKeyWidth.Get(th), PaletteKeyGap.Get(th)
	w := gap * float32(len(keys)-1)
	for _, k := range keys {
		w += max(least, k.Advance+2*pad)
	}
	return w
}

// paintKeycaps draws keys as keycaps, side by side, ending at end and centred down on mid, their words in ink: each
// a small box with an edge drawn inside it.
func paintKeycaps(p *paint.Painter, th *theme.Live, keys []text.Run, end, mid float32, ink color.NRGBA) {
	pad, least, gap := PaletteKeyPadding.Get(th), PaletteKeyWidth.Get(th), PaletteKeyGap.Get(th)
	h, radius := PaletteKeyHeight.Get(th), PaletteKeyRadius.Get(th)
	fill, edge := PaletteKeyFill.Get(th), PaletteKeyEdge.Get(th)
	x := end - keycapsWidth(th, keys)
	for _, k := range keys {
		w := max(least, k.Advance+2*pad)
		r := geom.Rc(x, mid-h/2, w, h)
		edged(p, r, radius, fill, edge, 1)
		k.Paint(p, geom.Pt(x+(w-k.Advance)/2, mid-k.Height()/2), ink)
		x += w + gap
	}
}

// sentenceCase returns s with its first letter in capitals, as an emoji's name heads the picker's foot.
func sentenceCase(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if n == 0 {
		return s
	}
	return text.Upper(string(r)) + s[n:]
}

// cutRunWith returns run cut to the glyphs that fit in room with ell, an ellipsis shaped in the same face and size,
// after them, and with no glyphs where even the ellipsis is wider than room. It cuts between glyphs, for a stretch
// of a [markedText], which has no string of its own to shape again. A whole line is cut with [text.Face.Fit].
func cutRunWith(run, ell text.Run, room float32) text.Run {
	avail := room - ell.Advance
	if avail < 0 {
		run.Glyphs, run.Advance = nil, 0
		return run
	}
	n := 0
	for n < len(run.Glyphs) {
		end := run.Advance
		if n+1 < len(run.Glyphs) {
			end = run.Glyphs[n+1].At.X
		}
		if end > avail {
			break
		}
		n++
	}
	if n == len(run.Glyphs) {
		return run
	}
	pen := float32(0)
	if n > 0 {
		pen = run.Glyphs[n].At.X
	}
	out := run
	out.Glyphs = make([]paint.Glyph, 0, n+len(ell.Glyphs))
	out.Glyphs = append(out.Glyphs, run.Glyphs[:n]...)
	for _, gl := range ell.Glyphs {
		gl.At.X += pen
		out.Glyphs = append(out.Glyphs, gl)
	}
	out.Advance = pen + ell.Advance
	return out
}
