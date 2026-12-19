package markdown

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"sort"
	"strings"
	"unicode"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/syntax"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// Link travels when the reader clicks a link, unless the view's OnLink says otherwise.
type Link struct{ URL string }

func init() { gunim.RegisterType[Link]("markdown.link") }

// Links is how a document's links show.
type Links uint8

const (
	// LinksOpen shows a link as its words, which a click opens.
	LinksOpen Links = iota
	// LinksShown shows the address after the words, where it is not the
	// words, so the reader sees where a link goes before a click.
	LinksShown
	// LinksPlain shows the address as LinksShown does, and makes neither a
	// link: for a document from someone the reader need not trust.
	LinksPlain
)

// View shows a Markdown document wrapped to its width. The reader selects its text with the mouse, across
// paragraphs, and copies it with Ctrl+C; a double click selects a word and a triple click a paragraph.
//
// A <details> is shut until the reader clicks its summary, or presses Space or Enter on it, and then glides open on
// [widget.FoldMotion], with what follows it gliding along.
//
// A preview of a file such as a README sets Density, and Highlight for colours in its code:
//
//	v := markdown.New(src)
//	v.Density = markdown.Document
//	v.Highlight = syntax.ForLang
type View struct {
	// Density is how much room the document gets: [Compact], for a message or a note among widgets, or [Document].
	Density Density
	// Highlight returns the highlighter for the language a block of code names, as [syntax.ForLang] does, or nil for
	// one it has none for. The code takes a code editor's colours. Unset, code is one colour. Set it before the view is
	// first laid out, or call [View.Refresh].
	Highlight func(lang string) syntax.Highlighter
	// Image returns the picture at an address in the document, or nil for one the program doesn't have, or doesn't have
	// yet: then the view shows the words for it on a chip. The view never fetches anything. It asks again whenever it
	// lays the document out; call [View.Refresh] once a picture has come.
	Image func(src string) *paint.Image
	// Breaks shows the text as a person typed it, as a chat does: a single line break in a paragraph breaks the line,
	// and tags and names of emoji stay as they are written.
	Breaks bool
	// Ink colours the text, and the theme's [widget.Ink] when unset.
	Ink theme.Token[color.NRGBA]
	// Links is how the links show.
	Links Links
	// OnLink turns a click on a link into an intent. Unset, the view sends [Link]. A link to a heading of the document,
	// such as #install, scrolls there instead, as [View.ShowHeading] does.
	OnLink func(url string) gunim.Intent
	// Group, when set, lets a selection run on from this view into the group's others, and Key names this view
	// in it.
	Group *Group
	Key   string

	src string
	// parsed is the source and the breaks the blocks come from.
	parsed parsedAs
	blocks []block
	// headings are the names of the headings, and tops where each was laid out, in the fold topFolds says.
	headings []string
	tops     []float32
	topFolds []*fold
	// goal is the heading to scroll to, or -1 for the top, or with goalAnchor one of the anchors, while going is set.
	// window is how much of the view's height showed when it was last drawn, and drawn whether it has been since it was
	// laid out.
	goal       int
	goalAnchor string
	going      bool
	window     float32
	drawn      bool

	// laidFor is what paras and marks were laid out for.
	laidFor struct {
		width  float32
		m      metrics
		asked  int
		parsed parsedAs
	}
	// asked counts the calls to Refresh.
	asked int
	// laidFrom tells when the fonts change what they were laid out as.
	laidFrom text.Stamp
	paras    []laidPara
	marks    []mark
	// reach and markReach are the lowest any paragraph and any mark reaches, up to each one. Paragraphs come top
	// first, and marks are sorted so, which with these finds those that reach a band of the view by binary search.
	reach, markReach []float32
	// size is the view's size as it is drawn, and full how tall it is with every part open.
	size geom.Size
	full float32
	// plain is the text of the paragraphs, one after another with a line break between two.
	plain []rune

	// panes are the parts that scroll sideways where they are wider than the view, blocks of code and tables, and
	// scrolls how far each is scrolled.
	panes   []pane
	scrolls []float32
	// rows counts the rows of the tables.
	rows int
	// lit is each block of code's text in colours, once it was laid out, and pics the pictures asked for in this layout.
	lit  [][]span
	pics map[string]*paint.Image

	// folds are the parts that open and shut, in order, roots those in no other, and known all the text has, by key.
	folds, roots []*fold
	known        map[string]*fold
	// toggles finds a frame's children by the toggle each is.
	toggles map[*toggle]gunim.Child
	// bands say where each stretch of the layout is drawn; see flow. moved says the folds moved in the last step, and
	// grew by how much that changed the view's height.
	bands []band
	moved bool
	grew  float32
	// anchors are where the footnotes and the places that name them were laid out.
	anchors map[string]place

	caret, anchor int
	held          bool
	// origin is where the view was last drawn, in the window's space, and drawnIn the frame, for its group.
	origin  geom.Point
	drawnIn uint64
	// hover is the link under the pointer, as a paragraph and a span, or -1.
	hover [2]int
}

// parsedAs is what the blocks come from.
type parsedAs struct {
	src    string
	breaks bool
	links  Links
}

// place is a height in the layout, in a fold or none.
type place struct {
	y    float32
	fold *fold
}

// pane is a part as wide as clip whose content is over wider, and scrolls sideways by as much.
type pane struct {
	clip geom.Rect
	over float32
	// bar is how far under clip its scroll bar may reach, inset how far from its sides the bar stays, and fold the part
	// that opens it is in.
	bar, inset float32
	fold       *fold
}

// laidPara is a paragraph laid out: where it sits, its lines, the spans its pieces come from, and where its text
// starts in the view's.
type laidPara struct {
	at    geom.Point
	p     text.SpanParagraph
	spans []span
	// top and bottom are where the paragraph starts and ends, or the table's row it is a cell of, which row counts
	// from 1.
	top, bottom float32
	row         int
	// left is where a table's cell starts, to the left of text set in its middle.
	left float32
	// pane is the part it scrolls with, counted from 1, and fold the part that opens it is in.
	pane int
	fold *fold
	// quiet sets it in the quieter ink, and alert in an alert's colour.
	quiet   bool
	alert   alert
	base, n int
}

// scrolled returns how far a pane is scrolled, by its number from 1.
func (v *View) scrolled(pane int) float32 {
	if pane == 0 || pane > len(v.scrolls) {
		return 0
	}
	return v.scrolls[pane-1]
}

// over returns how much wider than the view the content of a pane is.
func (v *View) over(pane int) float32 {
	if pane == 0 {
		return 0
	}
	return v.panes[pane-1].over
}

// mark is what a view draws besides its text.
type mark struct {
	kind  markKind
	r     geom.Rect
	run   text.Run
	icon  *icon.Icon
	alert alert
	done  bool
	quiet bool
	pane  int
	fold  *fold
}

type markKind uint8

const (
	codeBox markKind = iota
	tableHead
	quoteBar
	disc
	circle
	square
	number
	checkBox
	ruleLine
	headRule
	tableLine
	alertIcon
)

// New returns a view of the Markdown src.
func New(src string) *View { return &View{src: src, hover: [2]int{-1, -1}} }

// SetText replaces the document, and drops the selection. Call it from a view's update function.
func (v *View) SetText(src string) {
	if src == v.src {
		return
	}
	v.src = src
	v.caret, v.anchor = 0, 0
}

// Text returns the document's Markdown.
func (v *View) Text() string { return v.src }

// Selection returns the selected runes' range in the text the view shows, start before end. In a group, it is the
// part of the group's selection in this view.
func (v *View) Selection() (start, end int) {
	if v.Group != nil {
		return v.Group.selection(v)
	}
	n := len(v.plain)
	return min(v.caret, v.anchor, n), min(max(v.caret, v.anchor), n)
}

// SelectedText returns the selected text, without its Markdown. In a group, it is all the group's selection, a line
// break between two views.
func (v *View) SelectedText() string {
	if v.Group != nil {
		return v.Group.text()
	}
	start, end := v.Selection()
	return v.textIn(start, end)
}

// textIn returns the runes start to end of the view's text as they are copied: without what is in a part that is shut,
// and without pictures.
func (v *View) textIn(start, end int) string {
	if len(v.folds) == 0 {
		return strings.ReplaceAll(string(v.plain[start:end]), string(pictureRune), "")
	}
	var b strings.Builder
	from := sort.Search(len(v.paras), func(i int) bool { return v.paras[i].base+v.paras[i].n >= start })
	for _, lp := range v.paras[from:] {
		if lp.base > end {
			break
		}
		if lp.fold.hidden() {
			continue
		}
		// What comes before the paragraph parts it from the one before.
		a := max(start, lp.base)
		if b.Len() > 0 || start < lp.base {
			a = max(start, lp.base-1)
		}
		b.WriteString(string(v.plain[a:min(end, lp.base+lp.n)]))
	}
	return strings.ReplaceAll(b.String(), string(pictureRune), "")
}

// pictureRune stands in the view's text for a picture.
const pictureRune = '\uFFFC'

// Refresh lays the document out anew, asking Image for its pictures and Highlight for its highlighters again. Call it
// as a picture arrives.
func (v *View) Refresh(u *gunim.UI) {
	v.asked++
	v.lit = nil
	u.Invalidate()
}

// LineHeight returns how tall a line of the view's text is in f, for a part drawn beside its first one.
func (v *View) LineHeight(f gunim.Frame) float32 {
	m := metricsOf(v.Density, f.Theme, f.Scale)
	return m.height(m.size, m.line)
}

// parse parses the source, unless it already is.
func (v *View) parse() {
	if v.parsed == (parsedAs{v.src, v.Breaks, v.Links}) && v.blocks != nil {
		return
	}
	v.parsed, v.lit = parsedAs{v.src, v.Breaks, v.Links}, nil
	v.blocks = parseLinks(v.src, v.Breaks, v.Links)
	v.headings = headingIDs(v.blocks)
}

// lay lays the document out w wide, unless it already is.
func (v *View) lay(f gunim.Frame, w float32) {
	v.parse()
	m := metricsOf(v.Density, f.Theme, f.Scale)
	if !v.laidFrom.Moved() && v.laidFor.width == w && v.laidFor.m == m && v.laidFor.asked == v.asked &&
		v.laidFor.parsed == v.parsed && v.paras != nil {
		return
	}
	v.laidFor.width, v.laidFor.m, v.laidFor.asked, v.laidFor.parsed = w, m, v.asked, v.parsed
	v.paras, v.marks, v.plain, v.panes = v.paras[:0], v.marks[:0], v.plain[:0], v.panes[:0]
	v.tops, v.topFolds, v.drawn = v.tops[:0], v.topFolds[:0], false
	v.folds, v.roots, v.rows = v.folds[:0], v.roots[:0], 0
	v.anchors, v.pics = map[string]place{}, map[string]*paint.Image{}
	l := layout{v: v, th: f.Theme, m: m, style: f.TextStyle(m.size), align: alignNone}
	v.full = l.blocks(v.blocks, 0, 0, w, false)
	v.size.W = w
	for key, fd := range v.known {
		if !slices.Contains(v.folds, fd) {
			delete(v.known, key)
		}
	}
	v.flow()
	v.scrolls = v.scrolls[:min(len(v.scrolls), len(v.panes))]
	for len(v.scrolls) < len(v.panes) {
		v.scrolls = append(v.scrolls, 0)
	}
	for i, p := range v.panes {
		v.scrolls[i] = min(v.scrolls[i], p.over)
	}
	if v.paras == nil {
		v.paras = []laidPara{}
	}
	// A quote's bar or a table's box comes after what it holds: sorted by their tops, marks are found as paragraphs
	// are. Their order among themselves stays, for those drawn over each other.
	slices.SortStableFunc(v.marks, func(a, b mark) int { return cmp.Compare(a.r.Min.Y, b.r.Min.Y) })
	v.reach = reachOf(v.reach, len(v.paras), func(i int) float32 { return v.paras[i].bottom })
	v.markReach = reachOf(v.markReach, len(v.marks), func(i int) float32 { return v.marks[i].r.Max.Y })
}

// reachOf returns, in out, the lowest any of n things reaches up to each one, bottom(i) being where thing i ends.
func reachOf(out []float32, n int, bottom func(i int) float32) []float32 {
	out = out[:0]
	low := float32(math.Inf(-1))
	for i := range n {
		low = max(low, bottom(i))
		out = append(out, low)
	}
	return out
}

// within returns the run of n things, from and up to to, that may reach the band from y0 to y1: those after any
// that end above it, and before any that start below it. reach is from reachOf, and top(i) where thing i starts,
// which never goes up from one to the next.
func within(reach []float32, n int, top func(i int) float32, y0, y1 float32) (from, to int) {
	from = sort.Search(n, func(i int) bool { return reach[i] >= y0 })
	to = from + sort.Search(n-from, func(i int) bool { return top(from+i) > y1 })
	return from, to
}

// parasIn returns the run of paragraphs that may reach the band of the layout from y0 to y1.
func (v *View) parasIn(y0, y1 float32) (from, to int) {
	return within(v.reach, len(v.paras), func(i int) float32 { return v.paras[i].top }, y0, y1)
}

// linesIn returns the run of lp's lines that reach the band from y0 to y1, in the space lp.at is in.
func linesIn(lp laidPara, y0, y1 float32) []text.SpanLine {
	ls := lp.p.Lines
	from := sort.Search(len(ls), func(i int) bool { return lp.at.Y+ls[i].Top+ls[i].Height >= y0 })
	to := from + sort.Search(len(ls)-from, func(i int) bool { return lp.at.Y+ls[from+i].Top > y1 })
	return ls[from:to]
}

// Layout implements [gunim.Node].
func (v *View) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	v.lay(f, c.Max.W)
	v.placeToggles(f, kids)
	return c.Constrain(v.size)
}

// ink is the view's ink in th, or with quiet the one for quotes and footnotes.
func (v *View) ink(th *theme.Live, quiet bool) color.NRGBA {
	switch {
	case v.Ink.Key() != "" && quiet:
		c := v.Ink.Get(th)
		c.A = uint8(float32(c.A) * 0.75)
		return c
	case v.Ink.Key() != "":
		return v.Ink.Get(th)
	case quiet:
		return QuietInk.GetOr(th, widget.CaptionInk.Get(th))
	}
	return widget.Ink.Get(th)
}

// Paint implements [gunim.Node].
func (v *View) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	v.lay(f, box.W)
	if v.Group != nil {
		v.Group.drawn(v, f.Number(), p.Transform().Apply(geom.Point{}))
	}
	// What the clips around the view let through, in its own space: a
	// paragraph, line or mark outside it is not drawn, as a long document
	// in a scroll shows a screenful of its thousands of lines. They are
	// found by binary search, so a frame costs what the screenful does.
	shown, cull := p.Visible()
	if !cull {
		shown = geom.Rect{Min: geom.Pt(0, float32(math.Inf(-1))), Max: geom.Pt(0, float32(math.Inf(1)))}
	}
	v.window, v.drawn = 0, true
	if cull {
		v.window = shown.Max.Y - shown.Min.Y
	}
	if u := f.UI(); v.going && u != nil {
		u.After(0, v.reachGoal)
	}
	// The same band in the layout, where the folds shut are open.
	y0, y1 := v.laidAt(shown.Min.Y), v.laidAt(shown.Max.Y)
	s := scene{v: v, p: p, th: th, shown: shown}
	m0, m1 := within(v.markReach, len(v.marks), func(i int) float32 { return v.marks[i].r.Min.Y }, y0, y1)
	for _, m := range v.marks[m0:m1] {
		if m.kind <= tableHead && s.enter(m.fold, m.pane) {
			s.mark(m)
		}
	}
	start, end := v.Selection()
	sel := widget.Selection.Get(th)
	from, to := v.parasIn(y0, y1)
	for i := from; i < to; i++ {
		lp := v.paras[i]
		if !s.enter(lp.fold, lp.pane) {
			continue
		}
		lp.at.Y += v.offset(lp.top)
		if lp.at.Y+lp.p.Size.H < shown.Min.Y || lp.at.Y > shown.Max.Y {
			continue
		}
		lp.at.X -= v.scrolled(lp.pane)
		if start != end && end >= lp.base && start <= lp.base+lp.n {
			shape := widget.NewSelectionShape(p, th, sel)
			lp.p.Select(start-lp.base, end-lp.base, func(r geom.Rect) { shape.Line(r.Add(lp.at)) })
			shape.Done()
		}
		for _, l := range linesIn(lp, shown.Min.Y, shown.Max.Y) {
			s.fills(lp, l.Pieces)
			for _, pc := range l.Pieces {
				s.piece(lp, i, l, pc)
			}
		}
	}
	for _, m := range v.marks[m0:m1] {
		if m.kind > tableHead && s.enter(m.fold, m.pane) {
			s.mark(m)
		}
	}
	s.leave()
	for i, pn := range v.panes {
		if pn.over > 0 {
			s.scrollBar(i + 1)
		}
	}
	for k := range kids.All {
		t, ok := k.Node().(*toggle)
		if !ok || v.known[t.fold.key] != t.fold || t.fold.parent.hidden() {
			continue
		}
		y := v.drawnAt(t.fold.row.Min.Y)
		if y <= shown.Max.Y && y+t.fold.row.Size().H >= shown.Min.Y && s.enter(t.fold.parent, 0) {
			k.Paint(p)
		}
	}
	s.leave()
}

// scene draws a view's parts, inside the clips of the fold and the pane each is in.
type scene struct {
	v     *View
	p     *paint.Painter
	th    *theme.Live
	shown geom.Rect
	// fold and pane are those entered, and undo leaves them.
	fold *fold
	pane int
	undo []func()
}

// leave leaves the fold and the pane entered.
func (s *scene) leave() {
	for i := len(s.undo) - 1; i >= 0; i-- {
		s.undo[i]()
	}
	s.undo, s.fold, s.pane = s.undo[:0], nil, 0
}

// enter clips what follows to a fold on its way, which fades too, and to a pane wider than the view. It reports whether
// anything in the fold shows.
func (s *scene) enter(f *fold, pane int) bool {
	if f.hidden() {
		return false
	}
	if pane > 0 && s.v.panes[pane-1].over <= 0 {
		pane = 0
	}
	if f == s.fold && pane == s.pane {
		return true
	}
	s.leave()
	s.fold, s.pane = f, pane
	for o := f; o != nil; o = o.parent {
		t := o.part()
		if t > 0.999 {
			continue
		}
		top := s.v.drawnAt(o.top)
		r := geom.Rc(0, top, s.v.size.W, s.v.drawnAt(o.bottom)-top)
		s.undo = append(s.undo, s.p.Layer(paint.LayerOpts{Bounds: r, Opacity: t * t, Clip: true}))
	}
	if pane > 0 {
		r := s.v.panes[pane-1].clip
		r = r.Add(geom.Pt(0, s.v.offset(r.Min.Y)))
		s.undo = append(s.undo, s.p.Layer(paint.LayerOpts{Bounds: r, Opacity: 1, Clip: true}))
	}
	return true
}

// scrollBar draws a thin bar along the bottom of a pane that scrolls sideways, showing how far it is.
func (s *scene) scrollBar(n int) {
	pn := s.v.panes[n-1]
	y := s.v.drawnAt(pn.clip.Max.Y)
	if pn.fold.hidden() || y < s.shown.Min.Y || y-pn.clip.Size().H > s.shown.Max.Y || !s.enter(pn.fold, 0) {
		return
	}
	track := geom.Rc(pn.clip.Min.X+pn.inset, y+pn.bar-5, pn.clip.Size().W-2*pn.inset, 3)
	w := max(track.Size().W*pn.clip.Size().W/(pn.clip.Size().W+pn.over), 24)
	x := track.Min.X + (track.Size().W-w)*s.v.scrolled(n)/pn.over
	s.p.RRect(geom.Rc(x, track.Min.Y, w, track.Size().H), 1.5, paint.Solid(widget.QuoteBar.Get(s.th)))
}

// fills draws what lies behind the words on a line of pieces, one for each run of pieces of a span: the chip behind
// inline code, a key's cap, a mark, and the chip round the words of a picture.
func (s *scene) fills(lp laidPara, pieces []text.Piece) {
	const filled = mono | key | marked
	m := s.v.laidFor.m
	for i := 0; i < len(pieces); {
		pc := pieces[i]
		j := i + 1
		for j < len(pieces) && pieces[j].Span == pc.Span {
			j++
		}
		last := pieces[j-1]
		i = j
		sp := lp.spans[pc.Span]
		alt := sp.pic != nil && sp.img == nil
		if !alt && (sp.style&filled == 0 || sp.style&fenced != 0) {
			continue
		}
		x0, x1 := pc.At.X-pc.Lead+lp.at.X, last.At.X+last.Run.Advance+last.Trail+lp.at.X
		r := geom.Rc(x0, pc.At.Y+lp.at.Y, x1-x0, pc.Run.Height())
		if sp.style&marked != 0 {
			s.p.RRect(r, 2, paint.Solid(MarkFill.Get(s.th)))
		}
		if grow := m.reach*pc.Run.Size - m.chip.Top; grow > 0 {
			r.Min.Y -= grow
			r.Max.Y += grow
		}
		switch {
		case sp.style&key != 0:
			s.keyCap(r)
		case alt:
			edge := widget.QuoteBar.Get(s.th)
			s.p.DrawRRect(paint.RRectOp{Rect: r, Radius: widget.InlineCodeRadius.Get(s.th),
				Inset: [2]paint.Shadow{{Spread: 1, Color: edge}}})
			if pc.Lead > 0 {
				size := pc.Run.Size
				at := geom.Rc(x0+size*0.45, r.Center().Y-size/2, size, size)
				widget.PaintIcon(s.p, s.th, icon.Image, at, s.v.ink(s.th, true))
			}
		case sp.style&mono != 0:
			widget.CodeChip(s.p, s.th, r)
		}
	}
}

// keyCap draws a key on a keyboard in r: a chip with an edge, thicker at its foot.
func (s *scene) keyCap(r geom.Rect) {
	edge := widget.QuoteBar.Get(s.th)
	s.p.DrawRRect(paint.RRectOp{Rect: r, Radius: widget.InlineCodeRadius.Get(s.th), Fill: paint.Solid(widget.CodeFill.Get(s.th)),
		Inset: [2]paint.Shadow{{Spread: 1, Color: edge}, {Offset: geom.Pt(0, -2), Color: edge}}})
}

// piece draws one piece of the text of paragraph i, on line l.
func (s *scene) piece(lp laidPara, i int, l text.SpanLine, pc text.Piece) {
	p, th := s.p, s.th
	sp := lp.spans[pc.Span]
	at := pc.At.Add(lp.at)
	c := s.v.ink(th, lp.quiet)
	hot := sp.url != "" && s.v.hover == [2]int{i, pc.Span}
	switch {
	case lp.alert != noAlert:
		// Closer to the ink than its bar is, so it reads on a light background too.
		c = mix(lp.alert.color(th), widget.Ink.Get(th), 0.25)
	case sp.url != "":
		c = widget.LinkColor(th, false, anim.OnOff(hot), 0)
	case sp.tok != syntax.Plain:
		c = widget.SyntaxInk(sp.tok).Get(th)
	case sp.pic != nil:
		c = s.v.ink(th, true)
	}
	if sp.img != nil {
		r := geom.Rc(at.X, lp.at.Y+l.Top+(l.Height-sp.size.H)/2, sp.size.W, sp.size.H)
		p.Image(sp.img, r, paint.ImageOpts{Opacity: 1})
		return
	}
	pc.Run.Paint(p, at, c)
	w := pc.Run.Advance
	// A line under or through words stops where they do, short of the space the text breaks at.
	first := l.Pieces[0]
	w = min(w, first.At.X-first.Lead+l.Width-pc.At.X)
	if sp.style&strike != 0 {
		p.RRect(geom.Rc(at.X, at.Y+pc.Run.Ascent*0.62, w, 1), 0, paint.Solid(c))
	}
	if sp.style&under != 0 {
		widget.LinkUnderline(p, th, at.X, at.Y+pc.Run.Ascent, w, c, 1)
	}
	if hot {
		widget.LinkUnderline(p, th, at.X, at.Y+pc.Run.Ascent, w, c, widget.LinkUnderlineAlpha.Get(th))
	}
}

// mark draws what goes beside or behind the text: the fill of a block of code and of a table's rows, bullets, numbers,
// boxes, the bars beside quotes, and lines.
func (s *scene) mark(m mark) {
	p, th := s.p, s.th
	off := s.v.offset(m.r.Min.Y)
	end := s.v.drawnAt(m.r.Max.Y)
	m.r = m.r.Add(geom.Pt(-s.v.scrolled(m.pane), off))
	if m.kind == quoteBar || m.kind == codeBox {
		// A bar beside a part that is shut ends where the part does.
		m.r.Max.Y = end
	}
	ink := s.v.ink(th, m.quiet)
	switch m.kind {
	case codeBox:
		p.RRect(m.r, s.v.laidFor.m.codeRadius, paint.Solid(widget.CodeFill.Get(th)))
	case tableHead:
		c := widget.CodeFill.Get(th)
		if s.v.laidFor.m.doc {
			c.A /= 2
			c = TableStripe.GetOr(th, c)
		}
		p.RRect(m.r, 0, paint.Solid(c))
	case quoteBar:
		c := widget.QuoteBar.Get(th)
		if m.alert != noAlert {
			c = m.alert.color(th)
		}
		p.RRect(m.r, 1.5, paint.Solid(c))
	case ruleLine, tableLine:
		p.RRect(m.r, 0, paint.Solid(widget.QuoteBar.Get(th)))
	case headRule:
		p.RRect(m.r, 0, paint.Solid(HeadingRule.GetOr(th, widget.DividerInk.Get(th))))
	case disc:
		p.RRect(m.r, m.r.Size().W/2, paint.Solid(ink))
	case circle:
		p.RRectStroke(m.r.Inset(geom.Uniform(0.5)), m.r.Size().W/2, paint.Fill{}, paint.Stroke{Width: 1, Color: ink})
	case square:
		p.RRect(m.r, 0, paint.Solid(ink))
	case number:
		m.run.Paint(p, m.r.Min, ink)
	case alertIcon:
		widget.PaintIcon(p, th, m.icon, m.r, m.alert.color(th))
	case checkBox:
		radius := m.r.Size().W * 0.25
		if !m.done {
			p.RRectStroke(m.r.Inset(geom.Uniform(0.75)), radius, paint.Fill{}, paint.Stroke{Width: 1.5, Color: s.v.ink(th, true)})
			return
		}
		p.RRect(m.r, radius, paint.Solid(widget.Accent.Get(th)))
		tick := widget.BoldFont.Get(th).Shape("✓", m.r.Size().H*0.85)
		c := m.r.Center()
		tick.Paint(p, geom.Pt(c.X-tick.Advance/2, c.Y-tick.Height()/2), widget.ButtonStrongInk.Get(th))
	}
}

// mix returns a taken t of the way to b, t from 0 to 1.
func mix(a, b color.NRGBA, t float32) color.NRGBA {
	at := func(x, y uint8) uint8 { return uint8(float32(x) + (float32(y)-float32(x))*t + 0.5) }
	return color.NRGBA{R: at(a.R, b.R), G: at(a.G, b.G), B: at(a.B, b.B), A: at(a.A, b.A)}
}

// index returns the rune of the view's text a caret put at pt sits before.
func (v *View) index(pt geom.Point) int {
	pt.Y = v.laidAt(pt.Y)
	// The first paragraph that ends below pt: pt is in it, or above it.
	i := sort.Search(len(v.paras), func(i int) bool { return v.reach[i] > pt.Y })
	if i == len(v.paras) {
		return len(v.plain)
	}
	lp := v.paras[i]
	if pt.Y < lp.top {
		return lp.base
	}
	// A table's cells sit side by side: the caret goes in the cell pt is over.
	if lp.row > 0 {
		for _, q := range v.paras[i+1:] {
			if q.row != lp.row {
				break
			}
			if pt.X+v.scrolled(q.pane) >= q.left {
				lp = q
			}
		}
	}
	return lp.base + lp.p.Index(pt.Sub(lp.at).Add(geom.Pt(v.scrolled(lp.pane), 0)))
}

// linkAt returns the link under pt, as a paragraph and a span, or -1s.
func (v *View) linkAt(pt geom.Point) [2]int {
	pt.Y = v.laidAt(pt.Y)
	from, to := v.parasIn(pt.Y, pt.Y)
	for i := from; i < to; i++ {
		lp := v.paras[i]
		if lp.pane > 0 && v.over(lp.pane) > 0 && !v.panes[lp.pane-1].clip.Contains(pt) || lp.fold.hidden() {
			continue
		}
		for _, l := range linesIn(lp, pt.Y, pt.Y) {
			for _, pc := range l.Pieces {
				sp := lp.spans[pc.Span]
				if sp.url == "" {
					continue
				}
				at := pc.At.Add(lp.at).Sub(geom.Pt(v.scrolled(lp.pane), 0))
				r := geom.Rc(at.X, at.Y, pc.Run.Advance, pc.Run.Height())
				if sp.pic != nil {
					r = geom.Rc(at.X-pc.Lead, lp.at.Y+l.Top, pc.Lead+pc.Run.Advance+pc.Trail, l.Height)
				}
				if r.Contains(pt) {
					return [2]int{i, pc.Span}
				}
			}
		}
	}
	return [2]int{-1, -1}
}

// Focusable implements [gunim.Focusable]: a click gives the view the keyboard, so Ctrl+C reaches it.
func (v *View) Focusable() bool { return true }

// SkipsTab implements [gunim.TabSkipper].
func (v *View) SkipsTab() {}

// DragHeld implements [gunim.DragHolder], so a scroll view scrolls while a selection is dragged past its edge.
func (v *View) DragHeld() bool { return v.held }

// Cursor implements [gunim.CursorShaper]: a hand over a link, and a text cursor over text.
func (v *View) Cursor(pt geom.Point) input.Cursor {
	if v.linkAt(pt)[0] >= 0 {
		return input.CursorHand
	}
	return input.CursorText
}

// Handle implements [gunim.Handler]: a click on a link sends it, or scrolls to the heading it names, the mouse
// selects, Ctrl+C copies and Ctrl+A selects everything.
func (v *View) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.FocusLost:
		v.anchor, v.held = v.caret, false
		// The view with the keyboard is where the group's selection started.
		if g := v.Group; g != nil && g.anchor.key == v.Key {
			g.on = false
		}
	case input.PointerMove:
		if at := v.linkAt(e.Pos); at != v.hover {
			v.hover = at
			u.Invalidate()
		}
		if !v.held {
			return false
		}
		v.caret = v.index(e.Pos)
		if g := v.Group; g != nil {
			if at, ok := g.at(v.origin.Add(e.Pos)); ok {
				g.caret = at
			}
		}
	case input.Scroll:
		return v.scrollCode(e, u)
	case input.PointerLeave:
		if v.hover[0] >= 0 {
			v.hover = [2]int{-1, -1}
			u.Invalidate()
		}
		return false
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if at := v.linkAt(e.Pos); at[0] >= 0 && e.Clicks < 2 && !e.Mods.Has(input.ModShift) {
			url := v.paras[at[0]].spans[at[1]].url
			if v.follow(url, u) {
				return true
			}
			var in gunim.Intent = Link{URL: url}
			if v.OnLink != nil {
				in = v.OnLink(url)
			}
			u.Send(v, in)
			return true
		}
		i := v.index(e.Pos)
		switch {
		case e.Clicks < 2 && e.Mods.Has(input.ModShift):
			v.caret = i
		case e.Clicks == 2:
			v.anchor, v.caret = wordAround(v.plain, i)
		case e.Clicks >= 3:
			v.anchor, v.caret = lineAround(v.plain, i)
		default:
			v.anchor, v.caret = i, i
		}
		v.held = true
		if g := v.Group; g != nil {
			if !g.on || e.Clicks >= 2 || !e.Mods.Has(input.ModShift) {
				g.anchor = point{v.Key, v.anchor}
			}
			g.caret, g.on = point{v.Key, v.caret}, true
		}
	case input.PointerUp:
		if !v.held {
			return false
		}
		v.held = false
	case input.KeyPress:
		if e.Typed || !e.Mods.Has(input.ModControl) && !e.Mods.Has(input.ModSuper) {
			return false
		}
		switch e.Key {
		case input.KeyC:
			if picked := v.SelectedText(); picked != "" {
				u.SetClipboard(picked)
			}
		case input.KeyA:
			v.anchor, v.caret = 0, len(v.plain)
			if g := v.Group; g != nil {
				g.anchor, g.caret, g.on = point{v.Key, 0}, point{v.Key, len(v.plain)}, true
			}
		default:
			return false
		}
	default:
		return false
	}
	u.Invalidate()
	return true
}

// scrollCode scrolls the code block or the table under the pointer sideways, for a sideways scroll or Shift with the wheel,
// and reports false when there is none or it is at its end, for whatever scrolls outside.
func (v *View) scrollCode(e input.Scroll, u *gunim.UI) bool {
	dx := e.Delta.X
	if dx == 0 && e.Mods.Has(input.ModShift) {
		dx = e.Delta.Y
	}
	if dx == 0 {
		return false
	}
	at := geom.Pt(e.Pos.X, v.laidAt(e.Pos.Y))
	for i, p := range v.panes {
		if p.over <= 0 || !p.clip.Contains(at) || p.fold.hidden() {
			continue
		}
		to := max(0, min(v.scrolls[i]-dx, p.over))
		if to == v.scrolls[i] {
			return false
		}
		v.scrolls[i] = to
		u.Invalidate()
		return true
	}
	return false
}

// wordAround returns the word at rune i of rs.
func wordAround(rs []rune, i int) (start, end int) {
	i = max(0, min(i, len(rs)))
	start, end = i, i
	for start > 0 && !unicode.IsSpace(rs[start-1]) {
		start--
	}
	for end < len(rs) && !unicode.IsSpace(rs[end]) {
		end++
	}
	return start, end
}

// lineAround returns the line, which is a paragraph or a line of one broken by hand, that holds rune i of rs.
func lineAround(rs []rune, i int) (start, end int) {
	i = max(0, min(i, len(rs)))
	start, end = i, i
	for start > 0 && rs[start-1] != '\n' {
		start--
	}
	for end < len(rs) && rs[end] != '\n' {
		end++
	}
	return start, end
}

// Access implements [gunim.Accessible]: the text, without its Markdown, read as a label. The parts that open read as
// buttons of their own, and what is in one that is shut reads as it opens.
func (v *View) Access() access.Info {
	v.parse()
	words := plainOf(v.blocks, func(b block) bool {
		if f := v.known[b.key]; f != nil {
			return f.open
		}
		return b.open
	})
	return access.Info{Role: access.RoleLabel, Name: strings.TrimSpace(words)}
}
