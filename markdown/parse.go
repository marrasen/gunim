// Package markdown shows Markdown as gunim text, which the reader can select and copy: GitHub's Markdown, with its
// tables, task lists, footnotes, alerts, emoji by name and the HTML people write in it, as <details> and <kbd>.
//
// A [View] shows a chat message, a note or a whole document, as its [View.Density] says.
package markdown

import (
	"html"
	"strconv"
	"strings"

	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	gtext "github.com/yuin/goldmark/text"
	"github.com/yuin/goldmark/util"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/syntax"
)

// kind is what a block is.
type kind uint8

const (
	paragraph kind = iota
	heading
	code
	quote
	list
	rule
	table
	// group is blocks set to one side by a tag round them.
	group
	// details is a part that opens and shuts under its summary.
	details
	// notes are a document's footnotes.
	notes
)

// block is one block of a document.
type block struct {
	kind kind
	// level is a heading's level, from 1.
	level int
	// spans are a paragraph's or a heading's text, or a part's summary.
	spans []span
	// text is a code block's text, and lang the language its fence names.
	text, lang string
	// kids are the blocks of a quote, a group or a part that opens, and alert what kind of alert a quote is.
	kids  []block
	alert alert
	// align is which side a group sets its blocks to.
	align align
	// open says a part starts open, and key tells it from the document's others.
	open bool
	key  string
	// items are a list's items, numbered from start when ordered, or the footnotes. A loose list has room between its
	// items.
	items   []item
	ordered bool
	loose   bool
	start   int
	// rows are a table's cells, the header first, and aligns how each column sets its text.
	rows   [][][]span
	aligns []align
}

// align is how a table's column sets its text.
type align uint8

const (
	alignStart align = iota
	alignCenter
	alignEnd
	// alignNone leaves the side to what is round it.
	alignNone
)

// alert is what kind of alert a quote is, as GitHub's > [!NOTE] makes one.
type alert uint8

const (
	noAlert alert = iota
	noteAlert
	tipAlert
	importantAlert
	warningAlert
	cautionAlert
)

// alerts are the first lines that make a quote an alert.
var alerts = map[string]alert{"[!NOTE]": noteAlert, "[!TIP]": tipAlert, "[!IMPORTANT]": importantAlert,
	"[!WARNING]": warningAlert, "[!CAUTION]": cautionAlert}

// title is the words over an alert.
func (a alert) title() string {
	return [...]string{"", "Note", "Tip", "Important", "Warning", "Caution"}[a]
}

// item is one item of a list: its blocks, and whether it is a task and done.
type item struct {
	blocks []block
	task   task
}

type task uint8

const (
	noTask task = iota
	openTask
	doneTask
)

// span is a piece of text in one style, and a link's address.
type span struct {
	text  string
	style style
	url   string
	// pic is the picture the text stands for.
	pic *picture
	// anchor names the span for a link to it, as a footnote links back to where it is named.
	anchor string
	// tok is what the text is in a code block.
	tok syntax.Kind
	// img is the picture shown in the place of the text, once laid out, and size its size.
	img  *paint.Image
	size geom.Size
}

// picture is a picture in the document: its address, the words for it, and its size where the document gives one.
type picture struct {
	src, alt string
	w, h     float32
}

// style is how a span is set.
type style uint16

const (
	bold style = 1 << iota
	italic
	mono
	strike
	// fenced marks a code block's text, set apart from inline code.
	fenced
	// sub and sup set text small, below the line and above it.
	sub
	sup
	// key is a key on a keyboard.
	key
	under
	marked
	small
)

// typed parses what a person types in a chat, with GitHub's extensions: strikethrough, task lists, bare addresses as
// links and tables. markdown parses a document, which has footnotes too.
var (
	typed = goldmark.New(goldmark.WithExtensions(extension.Strikethrough, extension.TaskList, extension.Linkify,
		extension.Table))
	markdown = goldmark.New(goldmark.WithExtensions(extension.Strikethrough, extension.TaskList, extension.Linkify,
		extension.Table, extension.Footnote))
)

// parse returns src's blocks. With breaks set, it reads src as a chat does, as a person typed it: a single line break
// in a paragraph breaks the line, where CommonMark would join the lines, a quote holds only the lines that start with
// >, and a tag, a backslash, an entity, a footnote or an emoji's name shows as it is written.
func parse(src string, breaks bool) []block { return parseLinks(src, breaks, LinksOpen) }

// parseLinks is parse, with the links as links says.
func parseLinks(src string, breaks bool, links Links) []block {
	with := markdown
	if breaks {
		src, with = endQuotes(src), typed
	}
	b := []byte(src)
	doc := with.Parser().Parse(gtext.NewReader(b))
	p := parser{src: b, breaks: breaks, links: links}
	out := p.blocks(doc)
	nameParts(out, map[string]int{})
	return out
}

// nameParts gives each part that opens a key: its summary, and how many before it have the same. A part so keeps its
// state when the text round it changes.
func nameParts(bs []block, seen map[string]int) {
	for i := range bs {
		b := &bs[i]
		if b.kind == details {
			words := textOf(b.spans)
			b.key = words + "#" + strconv.Itoa(seen[words])
			seen[words]++
		}
		nameParts(b.kids, seen)
		for _, it := range b.items {
			nameParts(it.blocks, seen)
		}
	}
}

// textOf is the text of spans.
func textOf(spans []span) string {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(s.text)
	}
	return b.String()
}

// endQuotes puts a blank line after each quote, before the first line after it that does not start with >, so
// that line is not part of the quote. Code blocks stay as they are.
func endQuotes(src string) string {
	lines := strings.Split(src, "\n")
	out := make([]string, 0, len(lines))
	fence, quoted := "", false
	for _, line := range lines {
		trimmed := strings.TrimLeft(line, " ")
		switch {
		case fence != "":
			if strings.HasPrefix(trimmed, fence) {
				fence = ""
			}
		case strings.HasPrefix(trimmed, "```"), strings.HasPrefix(trimmed, "~~~"):
			fence = trimmed[:3]
		case quoted && trimmed != "" && !strings.HasPrefix(trimmed, ">"):
			out = append(out, "")
		}
		out = append(out, line)
		quoted = fence == "" && strings.HasPrefix(trimmed, ">")
	}
	return strings.Join(out, "\n")
}

type parser struct {
	src    []byte
	breaks bool
	links  Links
}

// blocks returns the blocks among n's children.
func (p parser) blocks(n ast.Node) []block {
	b := p.newBuilder()
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Paragraph, *ast.TextBlock:
			if spans := p.text(c); len(spans) > 0 {
				b.add(block{kind: paragraph, spans: spans})
			}
		case *ast.Heading:
			b.add(block{kind: heading, level: c.Level, spans: p.text(c)})
		case *ast.FencedCodeBlock:
			b.add(block{kind: code, text: expandTabs(p.lines(c)), lang: string(c.Language(p.src))})
		case *ast.CodeBlock:
			b.add(block{kind: code, text: expandTabs(p.lines(c))})
		case *ast.HTMLBlock:
			src := p.lines(c)
			if c.HasClosure() {
				src += "\n" + string(c.ClosureLine.Value(p.src))
			}
			if p.breaks {
				b.add(block{kind: paragraph, spans: []span{{text: strings.TrimRight(src, "\n")}}})
				continue
			}
			b.html(src)
		case *ast.Blockquote:
			b.add(p.quote(c))
		case *ast.List:
			l := block{kind: list, ordered: c.IsOrdered(), start: c.Start, loose: !c.IsTight}
			for it := c.FirstChild(); it != nil; it = it.NextSibling() {
				l.items = append(l.items, p.item(it))
			}
			b.add(l)
		case *ast.ThematicBreak:
			b.add(block{kind: rule})
		case *east.Table:
			b.add(p.table(c))
		case *east.FootnoteList:
			l := block{kind: notes, ordered: true, start: 1}
			for it := c.FirstChild(); it != nil; it = it.NextSibling() {
				l.items = append(l.items, item{blocks: p.blocks(it)})
			}
			// They come last, outside any tag still open.
			return append(b.end(), l)
		}
	}
	return b.end()
}

// text returns the text of a block, with its emoji named by their names in their place.
func (p parser) text(n ast.Node) []span {
	spans := p.inlines(n, 0, "")
	if p.breaks {
		return spans
	}
	return shortcodes(spans)
}

// quote returns a quote, or the alert its first line makes it.
func (p parser) quote(n *ast.Blockquote) block {
	q := block{kind: quote, kids: p.blocks(n)}
	first, ok := n.FirstChild().(*ast.Paragraph)
	if !ok || first.Lines().Len() == 0 {
		return q
	}
	line := first.Lines().At(0)
	mark := strings.ToUpper(strings.TrimSpace(string(line.Value(p.src))))
	kind := alerts[mark]
	if kind == noAlert || first.Lines().Len() == 1 && len(q.kids) == 1 {
		return q
	}
	spans := q.kids[0].spans
	if len(spans[0].text) < len(mark) || !strings.EqualFold(spans[0].text[:len(mark)], mark) {
		return q
	}
	spans[0].text = spans[0].text[len(mark):]
	q.alert = kind
	if spans = trimSpans(spans); len(spans) == 0 {
		q.kids = q.kids[1:]
	} else {
		q.kids[0].spans = spans
	}
	return q
}

// table returns a table's rows of cells and its columns' alignments.
func (p parser) table(n *east.Table) block {
	t := block{kind: table}
	for _, a := range n.Alignments {
		switch a {
		case east.AlignCenter:
			t.aligns = append(t.aligns, alignCenter)
		case east.AlignRight:
			t.aligns = append(t.aligns, alignEnd)
		case east.AlignLeft:
			t.aligns = append(t.aligns, alignStart)
		default:
			t.aligns = append(t.aligns, alignNone)
		}
	}
	for row := n.FirstChild(); row != nil; row = row.NextSibling() {
		var cells [][]span
		for cell := row.FirstChild(); cell != nil; cell = cell.NextSibling() {
			cells = append(cells, p.text(cell))
		}
		t.rows = append(t.rows, cells)
	}
	return t
}

// item returns a list item's blocks, taking a task's box off the front of its first paragraph.
func (p parser) item(n ast.Node) item {
	it := item{}
	if first := n.FirstChild(); first != nil {
		if box, ok := first.FirstChild().(*east.TaskCheckBox); ok {
			it.task = openTask
			if box.IsChecked {
				it.task = doneTask
			}
		}
	}
	it.blocks = p.blocks(n)
	if it.task != noTask && len(it.blocks) > 0 && len(it.blocks[0].spans) > 0 {
		s := &it.blocks[0].spans[0]
		s.text = strings.TrimLeft(s.text, " ")
	}
	return it
}

// lines returns a block's lines as one text, without the break after the last.
func (p parser) lines(n ast.Node) string {
	var b strings.Builder
	lines := n.Lines()
	for i := range lines.Len() {
		seg := lines.At(i)
		b.Write(seg.Value(p.src))
	}
	return strings.TrimRight(b.String(), "\n")
}

// tabStop is how many columns apart a code block's tab stops are.
const tabStop = 4

// expandTabs replaces each tab in code with the spaces that take the
// line to its next tab stop, so code indented with tabs, as Go is,
// shows indented.
func expandTabs(code string) string {
	if !strings.Contains(code, "\t") {
		return code
	}
	var b strings.Builder
	col := 0
	for _, r := range code {
		switch r {
		case '\t':
			n := tabStop - col%tabStop
			b.WriteString(strings.Repeat(" ", n))
			col += n
		case '\n':
			b.WriteRune(r)
			col = 0
		default:
			b.WriteRune(r)
			col++
		}
	}
	return b.String()
}

// inlines returns the spans of n's inline children, in style st and linking to url.
func (p parser) inlines(n ast.Node, st style, url string) []span {
	r := run{p: p, st: st, url: url}
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		switch c := c.(type) {
		case *ast.Text:
			s := string(c.Segment.Value(p.src))
			if st&mono == 0 && !c.IsRaw() && !p.breaks {
				s = unescape(s)
			}
			r.add(s, r.st, r.url)
			switch {
			case c.HardLineBreak(), c.SoftLineBreak() && p.breaks:
				r.add("\n", r.st, r.url)
			case c.SoftLineBreak():
				r.space()
			}
		case *ast.String:
			r.add(string(c.Value), r.st, r.url)
		case *ast.CodeSpan:
			r.addAll(p.inlines(c, r.st|mono, r.url))
		case *ast.Emphasis:
			with := italic
			if c.Level >= 2 {
				with = bold
			}
			r.addAll(p.inlines(c, r.st|with, r.url))
		case *east.Strikethrough:
			r.addAll(p.inlines(c, r.st|strike, r.url))
		case *ast.Link:
			url := string(c.Destination)
			r.link(p.inlines(c, r.st, url), url)
		case *ast.AutoLink:
			u := string(c.URL(p.src))
			label := string(c.Label(p.src))
			if c.AutoLinkType == ast.AutoLinkEmail && !strings.HasPrefix(u, "mailto:") {
				u = "mailto:" + u
			}
			r.link([]span{{text: label, style: r.st, url: u}}, u)
		case *ast.Image:
			if p.breaks {
				// In a chat, a picture shows as the words that describe it.
				r.addAll(p.inlines(c, r.st|italic, r.url))
				continue
			}
			r.picture(picture{src: string(c.Destination), alt: textOf(p.inlines(c, 0, ""))})
		case *ast.RawHTML:
			var raw strings.Builder
			for i := range c.Segments.Len() {
				seg := c.Segments.At(i)
				raw.Write(seg.Value(p.src))
			}
			if p.breaks {
				r.add(raw.String(), r.st, r.url)
				continue
			}
			r.tag(nextHTML(raw.String()))
		case *east.FootnoteLink:
			n := strconv.Itoa(c.Index)
			r.out = append(r.out, span{text: "[" + n + "]", style: r.st | sup, url: noteLink + n,
				anchor: backLink + n + "." + strconv.Itoa(c.RefIndex)})
		case *east.FootnoteBacklink:
			r.space()
			r.add("↩", r.st, backLink+strconv.Itoa(c.Index)+"."+strconv.Itoa(c.RefIndex))
		case *east.TaskCheckBox:
			// A task's box shows beside its item.
		default:
			r.addAll(p.inlines(c, r.st, r.url))
		}
	}
	return r.end()
}

// noteLink and backLink start the address of a footnote, and of the place that names one. No heading has such a name.
const (
	noteLink = "#:note:"
	backLink = "#:back:"
)

// unescape returns text with its backslash escapes and its entities, as \* and &copy;, read.
func unescape(s string) string {
	if !strings.ContainsAny(s, `\&`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		switch {
		case s[i] == '\\' && i+1 < len(s) && util.IsPunct(s[i+1]):
			i++
			b.WriteByte(s[i])
		case s[i] == '&':
			if j := strings.IndexByte(s[i:], ';'); j > 0 && j < 40 {
				// Only a whole name is read: html takes the start of one it doesn't know, as &not in &notify;.
				if c := html.UnescapeString(s[i : i+j+1]); c == ";" || !strings.HasSuffix(c, ";") {
					b.WriteString(c)
					i += j
					continue
				}
			}
			b.WriteByte(s[i])
		default:
			b.WriteByte(s[i])
		}
	}
	return b.String()
}

// link adds a link's spans, to url, as the parser's links say.
func (r *run) link(spans []span, url string) {
	var b strings.Builder
	for _, s := range spans {
		b.WriteString(s.text)
		if r.p.links == LinksPlain && !strings.HasPrefix(s.url, "#") {
			s.url = ""
		}
		r.addAll([]span{s})
	}
	if r.p.links == LinksOpen || url == "" || strings.HasPrefix(url, "#") {
		return
	}
	// An address that is the words already is not said twice.
	said := b.String()
	if _, rest, _ := strings.Cut(url, "://"); said == url || said == rest || "mailto:"+said == url {
		return
	}
	r.add(" ("+url+")", r.st, "")
}

// Plain returns src's text without its Markdown: what a reader sees, with each block on a line of its own. It
// suits a preview, such as a quote of a message.
func Plain(src string) string {
	return strings.TrimRight(plainOf(parse(src, true), nil), "\n")
}

// plainOf returns the text of bs, a line for each block. Of a part that opens it takes the summary and what is under it,
// or, with open, only what is under it, and only where open says the part is open.
func plainOf(bs []block, open func(b block) bool) string {
	var b strings.Builder
	line := func(spans []span) {
		for _, s := range spans {
			if !strings.HasPrefix(s.url, backLink) {
				b.WriteString(s.text)
			}
		}
		b.WriteByte('\n')
	}
	var walk func([]block)
	walk = func(bs []block) {
		for _, bl := range bs {
			switch bl.kind {
			case paragraph, heading:
				line(bl.spans)
			case code:
				b.WriteString(bl.text)
				b.WriteByte('\n')
			case quote:
				if bl.alert != noAlert {
					line([]span{{text: bl.alert.title()}})
				}
				walk(bl.kids)
			case group:
				walk(bl.kids)
			case details:
				if open == nil {
					line(bl.spans)
				}
				if open == nil || open(bl) {
					walk(bl.kids)
				}
			case list, notes:
				for _, it := range bl.items {
					walk(it.blocks)
				}
			case table:
				for _, row := range bl.rows {
					for i, cell := range row {
						if i > 0 {
							b.WriteByte('\t')
						}
						b.WriteString(textOf(cell))
					}
					b.WriteByte('\n')
				}
			case rule:
			}
		}
	}
	walk(bs)
	return b.String()
}
