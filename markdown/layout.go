package markdown

import (
	"math"
	"strconv"
	"strings"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/syntax"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// layout lays a view's blocks out. Its fields past style say what is round the blocks, and change on the way in.
type layout struct {
	v  *View
	th *theme.Live
	m  metrics
	// style is the style the paragraphs are set in, at the frame's scale.
	style text.Style

	// align is which side the text is set to, and quiet whether it takes the quieter ink.
	align align
	quiet bool
	// bullets and numbers count the lists round the blocks, whose marks change with how deep they are.
	bullets, numbers int
	fold             *fold
	// pane is the pane the blocks scroll with, and row the row of a table they are a cell of, both counted from 1.
	pane int
	row  int
}

// blocks lays bs out from y, between x and x+w, and returns where they end. The room between two is the larger of what
// the first asks for under it and the second over it, as CSS's margins collapse; tight says they are the text of an item
// in a tight list, which asks for none.
func (l layout) blocks(bs []block, x, y, w float32, tight bool) float32 {
	for i, b := range bs {
		if i > 0 {
			y += max(l.under(bs[i-1], tight), l.over(b))
		}
		y = l.block(b, x, y, w)
	}
	return y
}

// over is the room b asks for above it.
func (l layout) over(b block) float32 {
	switch b.kind {
	case heading:
		return l.m.above
	case group:
		if len(b.kids) > 0 {
			return l.over(b.kids[0])
		}
	case rule:
		if l.m.doc {
			return l.m.above
		}
	case list:
		switch {
		case b.loose:
			return l.m.gap
		case !l.m.doc:
			return l.m.item
		}
	case notes:
		return l.m.gap
	case code, quote, table, details:
		// Under the one line of an item in a tight list, they stand a little off it.
		return l.m.gap / 2
	case paragraph:
	}
	return 0
}

// under is the room b asks for below it.
func (l layout) under(b block, tight bool) float32 {
	switch b.kind {
	case paragraph:
		if tight {
			return 0
		}
	case heading:
		return l.m.below
	case group:
		if n := len(b.kids); n > 0 {
			return l.under(b.kids[n-1], tight)
		}
	case rule:
		if l.m.doc {
			return l.m.above
		}
	case list:
		// A list within an item asks for what its last line does.
		if n := len(b.items); tight && n > 0 {
			return l.underItem(b, n-1)
		}
	case code, quote, table, details, notes:
	}
	return l.m.gap
}

// underItem is the room item i of list b asks for below it.
func (l layout) underItem(b block, i int) float32 {
	if bs := b.items[i].blocks; len(bs) > 0 {
		return l.under(bs[len(bs)-1], !b.loose)
	}
	return 0
}

func (l layout) block(b block, x, y, w float32) float32 {
	switch b.kind {
	case paragraph:
		return l.text(b.spans, x, y, w, l.m.size, l.m.line, 0)
	case heading:
		return l.heading(b, x, y, w)
	case code:
		return l.code(b, x, y, w)
	case table:
		return l.table(b, x, y, w)
	case quote:
		if b.alert != noAlert {
			return l.alert(b, x, y, w)
		}
		indent := l.m.size
		if l.m.doc {
			indent += l.m.bar
			l.quiet = true
		}
		end := l.blocks(b.kids, x+indent, y, w-indent, false)
		l.bar(x, y, end, noAlert)
		return end
	case group:
		l.align = b.align
		return l.blocks(b.kids, x, y, w, false)
	case details:
		return l.details(b, x, y, w)
	case list:
		return l.list(b, x, y, w)
	case notes:
		return l.notes(b, x, y, w)
	case rule:
		if !l.m.doc {
			l.mark(mark{kind: ruleLine, r: geom.Rc(x, y+l.m.size*0.1, w, l.m.rule)})
			return y + l.m.size*0.2
		}
		l.mark(mark{kind: ruleLine, r: geom.Rc(x, y, w, l.m.rule)})
		return y + l.m.rule
	}
	return y
}

// mark adds m to the view's marks.
func (l layout) mark(m mark) {
	m.fold, m.pane, m.quiet = l.fold, l.pane, m.quiet || l.quiet
	l.v.marks = append(l.v.marks, m)
}

// bar adds the bar beside a quote or an alert from y to end.
func (l layout) bar(x, y, end float32, a alert) {
	if !l.m.doc && a == noAlert {
		x += 2
	}
	l.mark(mark{kind: quoteBar, r: geom.Rc(x, y, l.m.bar, end-y), alert: a})
}

func (l layout) heading(b block, x, y, w float32) float32 {
	l.v.tops = append(l.v.tops, y)
	l.v.topFolds = append(l.v.topFolds, l.fold)
	level := min(max(b.level, 1), 6)
	size := l.m.heads[level-1] * l.m.size
	l.quiet = l.quiet || l.m.doc && level == 6
	end := l.text(b.spans, x, y, w, size, l.m.headLine, bold)
	if l.m.doc && level <= 2 && l.m.headRule > 0 {
		end = roundTo(end+size*l.m.headPad, l.m.scale)
		l.mark(mark{kind: headRule, r: geom.Rc(x, end, w, l.m.headRule)})
		end += l.m.headRule
	}
	return end
}

// code lays a block of code out, its lines unwrapped on a box that scrolls sideways where they are wider than it.
func (l layout) code(b block, x, y, w float32) float32 {
	n := len(l.v.panes)
	for len(l.v.lit) <= n {
		l.v.lit = append(l.v.lit, nil)
	}
	if l.v.lit[n] == nil {
		l.v.lit[n] = l.colours(b)
	}
	pad := l.m.codePad
	l.pane = n + 1
	l.v.panes = append(l.v.panes, pane{inset: pad / 2, fold: l.fold})
	l.align = alignNone
	end := l.para(l.v.lit[n], x+pad, y+pad, 0, l.m.size, l.m.codeLine*l.m.code/l.m.size, 0, '\n')
	box := geom.Rc(x, y, w, end-y+pad)
	pn := &l.v.panes[n]
	pn.clip = box
	pn.over = max(0, l.v.paras[len(l.v.paras)-1].p.Size.W-(w-2*pad))
	l.pane = 0
	l.mark(mark{kind: codeBox, r: box})
	return end + pad
}

// colours returns a block of code's text in spans, one for each token its language's highlighter tells apart.
func (l layout) colours(b block) []span {
	plain := span{text: b.text, style: mono | fenced}
	if l.v.Highlight == nil || b.lang == "" {
		return []span{plain}
	}
	h := l.v.Highlight(b.lang)
	if h == nil {
		return []span{plain}
	}
	var out []span
	rs, at := []rune(b.text), 0
	add := func(to int, k syntax.Kind) {
		if to > at {
			out = append(out, span{text: string(rs[at:to]), style: mono | fenced, tok: k})
			at = to
		}
	}
	for _, t := range h(b.text) {
		if t.Start < at || t.End > len(rs) {
			continue
		}
		add(t.Start, syntax.Plain)
		add(t.End, t.Kind)
	}
	add(len(rs), syntax.Plain)
	if out == nil {
		return []span{plain}
	}
	return out
}

// alertIcons are the icons over each kind of alert.
var alertIcons = [...]*icon.Icon{nil, icon.Info, icon.Lightbulb, icon.MessageSquareWarning, icon.TriangleAlert, icon.OctagonAlert}

// alert lays an alert out: a bar in its colour, an icon and its title, and its text under them.
func (l layout) alert(b block, x, y, w float32) float32 {
	size := l.m.size
	pad, in := size*0.5, l.m.bar+size
	if !l.m.doc {
		pad = size * 0.2
	}
	ty := y + pad
	gap := size * 1.5
	end := l.para([]span{{text: b.alert.title()}}, x+in+gap, ty, max(w-in-gap, 0), size, 1, bold, '\n')
	lp := &l.v.paras[len(l.v.paras)-1]
	lp.alert = b.alert
	l.mark(mark{kind: alertIcon, icon: alertIcons[b.alert], alert: b.alert, r: geom.Rc(x+in, ty+(end-ty-size)/2, size, size)})
	end = l.blocks(b.kids, x+in, end+l.m.below, w-in, false) + pad
	l.bar(x, y, end, b.alert)
	return end
}

// details lays a part that opens out, open, under its summary.
func (l layout) details(b block, x, y, w float32) float32 {
	indent := l.m.size * 1.15
	first := len(l.v.paras)
	end := l.text(b.spans, x+indent, y, w-indent, l.m.size, l.m.line, 0)
	f := l.v.foldFor(b)
	f.row, f.line = geom.Rc(x, y, w, end-y), l.m.height(l.m.size, l.m.line)
	if lines := l.v.paras[first].p.Lines; len(lines) > 0 {
		f.line = lines[0].Height
	}
	f.parent, f.top = l.fold, end
	l.v.folds = append(l.v.folds, f)
	if l.fold != nil {
		l.fold.kids = append(l.fold.kids, f)
	} else {
		l.v.roots = append(l.v.roots, f)
	}
	l.fold = f
	if len(b.kids) > 0 {
		end = l.blocks(b.kids, x, end+l.m.gap/2, w, false)
	}
	f.bottom = end
	return end
}

// list lays a list out, with each item's bullet, number or box beside its first line.
func (l layout) list(b block, x, y, w float32) float32 {
	if b.ordered {
		l.numbers++
	} else {
		l.bullets++
	}
	indent := l.m.indent
	for i, it := range b.items {
		if i > 0 {
			gap := max(l.m.item, l.underItem(b, i-1))
			y += gap
		}
		first := len(l.v.paras)
		end := l.blocks(it.blocks, x+indent, y, w-indent, !b.loose)
		l.itemMark(b, it, i, first, x+indent, y)
		y = max(end, y+l.m.height(l.m.size, l.m.line))
	}
	return y
}

// itemMark adds the mark of item i of list b, whose text starts at x, y with paragraph first.
func (l layout) itemMark(b block, it item, i, first int, x, y float32) {
	size := l.m.size
	line, baseline := l.m.height(size, l.m.line), float32(-1)
	if first < len(l.v.paras) && len(l.v.paras[first].p.Lines) > 0 {
		lp := l.v.paras[first]
		ln := lp.p.Lines[0]
		y, line = lp.at.Y, ln.Height
		if len(ln.Pieces) > 0 && ln.Pieces[0].Run.Size > 0 {
			baseline = y + ln.Pieces[0].At.Y + ln.Pieces[0].Run.Ascent
		}
	}
	mid := y + line/2
	switch {
	case it.task != noTask:
		s := roundTo(size, l.m.scale)
		l.mark(mark{kind: checkBox, r: geom.Rc(x-s-size*0.45, roundTo(mid-s/2, l.m.scale), s, s), done: it.task == doneTask})
	case b.ordered:
		run := widget.Font.Get(l.th).Shape(numeral(b.start+i, l.numbers+l.bullets)+".", size)
		top := mid - run.Height()/2
		if baseline >= 0 {
			top = baseline - run.Ascent
		}
		l.mark(mark{kind: number, r: geom.Rc(x-size*0.4-run.Advance, top, run.Advance, run.Height()), run: run})
	default:
		kind := []markKind{disc, circle, square}[min(l.bullets+l.numbers, 3)-1]
		d := roundTo(size*0.36, l.m.scale)
		l.mark(mark{kind: kind, r: geom.Rc(roundTo(x-size*0.57-d, l.m.scale), roundTo(mid-d/2, l.m.scale), d, d)})
	}
}

// numeral writes n as a list depth deep numbers its items: in figures, then in Roman numerals and then in letters.
func numeral(n, depth int) string {
	switch {
	case depth <= 1 || n < 1 || n > 3999:
		return strconv.Itoa(n)
	case depth == 2:
		var b strings.Builder
		for _, r := range [...]struct {
			n int
			s string
		}{{1000, "m"}, {900, "cm"}, {500, "d"}, {400, "cd"}, {100, "c"}, {90, "xc"}, {50, "l"}, {40, "xl"}, {10, "x"},
			{9, "ix"}, {5, "v"}, {4, "iv"}, {1, "i"}} {
			for ; n >= r.n; n -= r.n {
				b.WriteString(r.s)
			}
		}
		return b.String()
	}
	var s string
	for ; n > 0; n = (n - 1) / 26 {
		s = string(rune('a'+(n-1)%26)) + s
	}
	return s
}

// notes lays the footnotes out, small and quiet, under a line.
func (l layout) notes(b block, x, y, w float32) float32 {
	l.mark(mark{kind: headRule, r: geom.Rc(x, roundTo(y, l.m.scale), w, 1)})
	y += l.m.gap
	if l.m.doc {
		l.quiet = true
	}
	// They are a small document of their own.
	k := l.m.note / l.m.size
	for _, v := range []*float32{&l.m.size, &l.m.code, &l.m.gap, &l.m.above, &l.m.below, &l.m.item, &l.m.indent, &l.m.codePad} {
		*v *= k
	}
	for i, it := range b.items {
		n := strconv.Itoa(i + 1)
		if i > 0 {
			y += l.m.gap
		}
		l.v.anchors[noteLink+n] = place{y, l.fold}
		first := len(l.v.paras)
		end := l.blocks(it.blocks, x+l.m.indent, y, w-l.m.indent, false)
		l.itemMark(b, it, i, first, x+l.m.indent, y)
		y = max(end, y+l.m.height(l.m.size, l.m.line))
	}
	return y
}

// table lays a table out: each column as wide as its widest cell, narrowed where the table would run wider than w, its
// header bold, and lines between the rows and the columns. One that cannot be narrowed enough without breaking its words
// scrolls sideways.
func (l layout) table(b block, x, y, w float32) float32 {
	padX, padY, size := l.m.cellX, l.m.cellY, l.m.size
	cols := len(b.aligns)
	for _, row := range b.rows {
		cols = max(cols, len(row))
	}
	if cols == 0 {
		return y
	}
	widths, least := make([]float32, cols), make([]float32, cols)
	for r, row := range b.rows {
		for c, cell := range row {
			_, ts := l.spans(cell, size, 0, header(r))
			widths[c] = max(widths[c], text.LayoutSpans(ts, l.style, 0).Size.W+2*padX)
			least[c] = max(least[c], text.MinWidth(ts)+2*padX)
		}
	}
	for c := range widths {
		// A column of text keeps room for a few words, and one long word takes no more than half the table.
		widths[c] = float32(math.Ceil(float64(widths[c])))
		least[c] = float32(math.Ceil(float64(min(max(least[c], size*5), max(w/2, size*5), widths[c]))))
	}
	// The line at the right edge is within w too.
	room := float32(math.Floor(float64(w))) - 1
	var low float32
	for _, lw := range least {
		low += lw
	}
	// One that all but fits gives up a little of the room in its cells rather than scroll.
	if less := float32(math.Ceil(float64((low - room) / float32(cols)))); less > 0 && less <= padX/2 {
		padX -= less / 2
		for c := range widths {
			widths[c] -= less
			least[c] -= less
		}
	}
	widths = fitColumns(widths, least, room)
	// The columns' edges fall on whole pixels, so the lines there are sharp and the widths add up.
	var sum, total float32
	for c, cw := range widths {
		sum += cw
		edge := roundTo(sum, 1)
		widths[c], total = edge-total, edge
	}
	n := len(l.v.panes)
	l.v.panes = append(l.v.panes, pane{over: max(0, total+1-w), bar: size * 0.5, fold: l.fold})
	l.pane = n + 1
	top := y
	for r, row := range b.rows {
		y = l.tableRow(b, row, r, widths, x, y, total, padX, padY)
	}
	for _, at := range []float32{top, y} {
		l.mark(mark{kind: tableLine, r: geom.Rc(x, at, total+1, 1)})
	}
	cx := x
	for c := range cols + 1 {
		l.mark(mark{kind: tableLine, r: geom.Rc(cx, top, 1, y-top)})
		if c < cols {
			cx += widths[c]
		}
	}
	pn := &l.v.panes[n]
	pn.clip = geom.Rc(x, top, min(total+1, w), y-top+1)
	if pn.over > 0 {
		return y + 1 + size*0.5
	}
	return y + 1
}

// tableRow lays row r of a table out from y on and returns where the next one starts. Its cells stand in the middle of
// the row's height.
func (l layout) tableRow(b block, row [][]span, r int, widths []float32, x, y, total, padX, padY float32) float32 {
	l.v.rows++
	l.row = l.v.rows
	first := len(l.v.paras)
	inner := l.m.height(l.m.size, l.m.line)
	cx := x + 1
	for c, cw := range widths {
		var cell []span
		if c < len(row) {
			cell = row[c]
		}
		sep := '\t'
		if c == 0 {
			sep = '\n'
		}
		at := alignNone
		if c < len(b.aligns) {
			at = b.aligns[c]
		}
		if at == alignNone && r == 0 && l.m.doc {
			at = alignCenter
		}
		l.align = at
		top := y + 1 + padY
		end := l.para(cell, cx+padX, top, cw-2*padX, l.m.size, l.m.line, header(r), sep)
		l.v.paras[len(l.v.paras)-1].left = cx
		inner = max(inner, end-top)
		cx += cw
	}
	end := y + 1 + inner + 2*padY
	for i := first; i < len(l.v.paras); i++ {
		lp := &l.v.paras[i]
		lp.at.Y += roundTo((inner-lp.p.Size.H)/2, l.m.scale)
		lp.top, lp.bottom = y, end
	}
	if r > 0 {
		l.mark(mark{kind: tableLine, r: geom.Rc(x, y, total, 1)})
	}
	if l.m.doc && r > 0 && r%2 == 0 || !l.m.doc && r == 0 {
		l.mark(mark{kind: tableHead, r: geom.Rc(x, y, total, end-y)})
	}
	return end
}

// header returns the style a table's row r adds to its cells: bold for the header.
func header(r int) style {
	if r == 0 {
		return bold
	}
	return 0
}

// fitColumns narrows columns that take more than w in all, each to no less than its least: all of them by the same part
// of what they have to give, as a browser does.
func fitColumns(widths, least []float32, w float32) []float32 {
	var total, low float32
	for i, cw := range widths {
		total += cw
		low += least[i]
	}
	if total <= w {
		return widths
	}
	if low >= w {
		return least
	}
	out := make([]float32, len(widths))
	for i, cw := range widths {
		out[i] = least[i] + (cw-least[i])*(w-low)/(total-low)
	}
	return out
}

// text lays the text of a block out as [layout.para] does, with a picture taller than a couple of its lines on a line of
// its own.
func (l layout) text(spans []span, x, y, w, size, line float32, extra style) float32 {
	if l.v.Image == nil {
		return l.para(spans, x, y, w, size, line, extra, '\n')
	}
	var part []span
	n := 0
	put := func(part []span) {
		if len(part) == 0 {
			return
		}
		if n > 0 {
			y += l.m.gap / 2
		}
		y = l.para(part, x, y, w, size, line, extra, '\n')
		n++
	}
	for _, s := range spans {
		if s.pic != nil {
			if _, shown := l.picture(s.pic, w); shown.H > 2.5*size*line {
				put(trimSpans(part))
				put([]span{s})
				part = nil
				continue
			}
		}
		part = append(part, s)
	}
	put(trimSpans(part))
	if n == 0 {
		y = l.para(spans, x, y, w, size, line, extra, '\n')
	}
	return y
}

// picture returns the picture to show for pic, or nil, and its size: its own or the one the document gives it, shrunk to
// be no wider than w.
func (l layout) picture(pic *picture, w float32) (*paint.Image, geom.Size) {
	if l.v.Image == nil || pic.src == "" {
		return nil, geom.Size{}
	}
	img, asked := l.v.pics[pic.src]
	if !asked {
		img = l.v.Image(pic.src)
		l.v.pics[pic.src] = img
	}
	if img == nil {
		return nil, geom.Size{}
	}
	iw, ih := img.Size()
	s := geom.Sz(float32(iw), float32(ih))
	if s.W <= 0 || s.H <= 0 {
		return nil, geom.Size{}
	}
	switch {
	case pic.w > 0 && pic.h > 0:
		s = geom.Sz(pic.w, pic.h)
	case pic.w > 0:
		s = geom.Sz(pic.w, s.H*pic.w/s.W)
	case pic.h > 0:
		s = geom.Sz(s.W*pic.h/s.H, pic.h)
	}
	if w > 0 && s.W > w {
		s = geom.Sz(w, s.H*w/s.W)
	}
	return img, s
}

// wholeCode is how many characters of inline code with spaces in it stay on one line. Longer code breaks at its spaces,
// and code with none only where it is wider than the line.
const wholeCode = 24

// spans returns spans with extra style on top of each one's own, and the text spans that set them in size on lines w
// wide, or of any width for a w of 0.
func (l layout) spans(spans []span, size, w float32, extra style) ([]span, []text.Span) {
	laid := make([]span, len(spans))
	ts := make([]text.Span, len(spans))
	codeScale := l.m.code / l.m.size
	for i, s := range spans {
		s.style |= extra
		t := text.Span{Text: s.text, Face: faceFor(s.style).Get(l.th), Size: size}
		switch {
		case s.pic != nil:
			if s.img, s.size = l.picture(s.pic, w); s.img != nil {
				s.text = string(pictureRune)
				t.Text, t.Box = "", s.size.W
				break
			}
			// The words for a picture that isn't there stand on a chip, after an icon.
			t.Size = size * 0.9
			t.Pad = geom.Insets{Left: t.Size * 1.8, Right: t.Size * 0.5}
			t.NoWrap = l.fits(t, w)
		case s.style&key != 0:
			t.Size = size * 0.76
			t.Pad, t.NoWrap = geom.Insets{Left: t.Size * 0.45, Right: t.Size * 0.45}, true
		case s.style&mono != 0:
			t.Size = size * codeScale
			if s.style&fenced == 0 {
				// Inline code sits on a chip, kept on one line.
				t.Pad = l.m.chip
				long := strings.Contains(s.text, " ") && len(s.text) > wholeCode
				t.NoWrap = !l.m.doc || !long && l.fits(t, w)
			}
		}
		switch {
		case s.style&(sub|sup) != 0:
			t.Size *= 0.75
		case s.style&small != 0:
			t.Size *= 0.9
		}
		laid[i], ts[i] = s, t
	}
	return laid, ts
}

// fits reports whether t, set on one line, is no wider than w.
func (l layout) fits(t text.Span, w float32) bool {
	return w <= 0 || t.Face.Shape(t.Text, t.Size).Advance+t.Pad.Left+t.Pad.Right <= w
}

// para lays spans out as a paragraph at x, y, w wide, or unwrapped for a w of 0, in size, on lines line times as tall,
// and with extra style on top of each span's own. In the view's text, sep comes before it: a line break, or a tab
// between table cells.
func (l layout) para(spans []span, x, y, w, size, line float32, extra style, sep rune) float32 {
	laid, ts := l.spans(spans, size, w, extra)
	st := l.style
	st.LineHeight = l.m.height(size, line)
	for _, s := range laid {
		if s.img != nil {
			st.LineHeight = max(st.LineHeight, float32(math.Ceil(float64(s.size.H))))
		}
	}
	switch l.align {
	case alignCenter:
		st.Align = text.AlignCenter
	case alignEnd:
		st.Align = text.AlignEnd
	case alignStart, alignNone:
	}
	p := text.LayoutSpans(ts, st, w)
	v := l.v
	for k := range p.Lines {
		ln := &p.Lines[k]
		for j := range ln.Pieces {
			pc := &ln.Pieces[j]
			switch s := laid[pc.Span]; {
			case s.style&sup != 0:
				pc.At.Y -= pc.Run.Size * 0.5
			case s.style&sub != 0:
				pc.At.Y += pc.Run.Size * 0.25
			case s.style&key != 0:
				pc.At.Y -= (size - pc.Run.Size) * 0.35
			}
			if s := laid[pc.Span]; s.anchor != "" {
				v.anchors[s.anchor] = place{y + ln.Top, l.fold}
			}
		}
	}
	base := len(v.plain)
	if len(v.paras) > 0 {
		base++
		v.plain = append(v.plain, sep)
	}
	n := 0
	for _, s := range laid {
		rs := []rune(s.text)
		v.plain = append(v.plain, rs...)
		n += len(rs)
	}
	at := geom.Pt(x, y)
	switch l.align {
	case alignCenter:
		at.X += (w - p.Size.W) / 2
	case alignEnd:
		at.X += w - p.Size.W
	case alignStart, alignNone:
	}
	v.paras = append(v.paras, laidPara{at: at, p: p, spans: laid, top: y, bottom: y + p.Size.H, row: l.row, pane: l.pane,
		fold: l.fold, quiet: l.quiet, base: base, n: n})
	return y + p.Size.H
}

// faceFor returns the face a style sets text in.
func faceFor(st style) theme.Token[*text.Face] {
	switch {
	case st&(mono|key) != 0:
		return widget.MonoFont
	case st&bold != 0 && st&italic != 0:
		return widget.BoldItalicFont
	case st&bold != 0:
		return widget.BoldFont
	case st&italic != 0:
		return widget.ItalicFont
	}
	return widget.Font
}

// roundTo rounds v to a whole device pixel, at scale of them to a logical one.
func roundTo(v, scale float32) float32 {
	return float32(math.Round(float64(v*scale))) / scale
}
