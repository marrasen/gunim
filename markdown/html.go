package markdown

import (
	"html"
	"strconv"
	"strings"
	"unicode"
)

// htmlToken is one piece of HTML: text, a tag, or something that shows nothing, as a comment.
type htmlToken struct {
	kind htmlKind
	// raw is the piece as it stands in the source.
	raw string
	// name is a tag's name in lower case, and attrs a start tag's attributes.
	name  string
	attrs map[string]string
}

type htmlKind uint8

const (
	htmlText htmlKind = iota
	htmlStart
	htmlEnd
	htmlNothing
)

// nextHTML returns the first piece of src, which is not empty. It never fails: what is no tag is text.
func nextHTML(src string) htmlToken {
	if src[0] != '<' {
		if i := strings.IndexByte(src, '<'); i > 0 {
			src = src[:i]
		}
		return htmlToken{kind: htmlText, raw: src}
	}
	until := func(end string) htmlToken {
		if i := strings.Index(src, end); i >= 0 {
			src = src[:i+len(end)]
		}
		return htmlToken{kind: htmlNothing, raw: src}
	}
	switch {
	case strings.HasPrefix(src, "<!--"):
		return until("-->")
	case strings.HasPrefix(src, "<!"), strings.HasPrefix(src, "<?"):
		return until(">")
	}
	t := htmlToken{kind: htmlStart}
	i := 1
	if i < len(src) && src[i] == '/' {
		t.kind = htmlEnd
		i++
	}
	from := i
	for i < len(src) && (isLetter(src[i]) || i > from && (src[i] >= '0' && src[i] <= '9' || src[i] == '-')) {
		i++
	}
	if i == from {
		return htmlToken{kind: htmlText, raw: src[:1]}
	}
	t.name = strings.ToLower(src[from:i])
	for i < len(src) && src[i] != '>' {
		if src[i] == '<' {
			return htmlToken{kind: htmlText, raw: src[:1]}
		}
		if isBlank(src[i]) || src[i] == '/' {
			i++
			continue
		}
		var name, value string
		name, value, i = attribute(src, i)
		if t.attrs == nil {
			t.attrs = map[string]string{}
		}
		if _, ok := t.attrs[name]; !ok {
			t.attrs[name] = value
		}
	}
	if i == len(src) {
		// A tag never closed is the text it looks like.
		return htmlToken{kind: htmlText, raw: src[:1]}
	}
	t.raw = src[:i+1]
	return t
}

// attribute reads the attribute of a tag at src[i:], and returns where it ends.
func attribute(src string, i int) (name, value string, end int) {
	from := i
	i++
	for i < len(src) && !isBlank(src[i]) && !strings.ContainsRune("=/>", rune(src[i])) {
		i++
	}
	name = strings.ToLower(src[from:i])
	j := i
	for j < len(src) && isBlank(src[j]) {
		j++
	}
	if j == len(src) || src[j] != '=' {
		return name, "", i
	}
	for j++; j < len(src) && isBlank(src[j]); j++ {
	}
	if j < len(src) && (src[j] == '"' || src[j] == '\'') {
		k := strings.IndexByte(src[j+1:], src[j])
		if k < 0 {
			return name, "", len(src)
		}
		return name, html.UnescapeString(src[j+1 : j+1+k]), j + k + 2
	}
	from = j
	for j < len(src) && !isBlank(src[j]) && src[j] != '>' {
		j++
	}
	return name, html.UnescapeString(src[from:j]), j
}

func isLetter(b byte) bool { return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z' }

func isBlank(b byte) bool { return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f' }

// inlineTags are the styles of the tags that only set their words apart.
var inlineTags = map[string]style{
	"b": bold, "strong": bold, "i": italic, "em": italic, "cite": italic, "dfn": italic, "var": italic,
	"code": mono, "tt": mono, "samp": mono, "kbd": key, "sub": sub, "sup": sup, "s": strike, "del": strike,
	"strike": strike, "ins": under, "u": under, "mark": marked, "small": small, "a": 0,
}

// silentTags are HTML's other tags. They show nothing of their own, and what they hold shows as it would without them.
// A tag that is in neither, as <T> or <your name>, is no HTML and shows as written, so no words are lost.
var silentTags = func() map[string]bool {
	m := map[string]bool{}
	for _, name := range strings.Fields(`abbr address area article aside audio base bdi bdo big blink blockquote body button
		canvas caption center col colgroup data datalist dd details dialog div dl dt embed fieldset figcaption figure font
		footer form h1 h2 h3 h4 h5 h6 head header hgroup hr html iframe input label legend li link main map math menu meta
		meter nav noscript object ol optgroup option output p param picture pre progress q rp rt ruby search section select
		slot source span style summary svg table tbody td template textarea tfoot th thead time title tr track ul video
		wbr script`) {
		m[name] = true
	}
	return m
}()

// hiddenTags hold something other than words to read, and are left out with all they hold.
var hiddenTags = map[string]bool{"script": true, "style": true, "template": true, "svg": true, "title": true, "iframe": true}

// run gathers inline text while tags open and close in it.
type run struct {
	p   parser
	out []span
	// st and url are the style of the text to come, and its link.
	st  style
	url string
	// open are the tags not closed yet.
	open []openTag
}

// openTag is a tag not closed yet: the style and the link to go back to, and how many spans came before it.
type openTag struct {
	name string
	st   style
	url  string
	at   int
}

// add adds text, joined to the span before it where they look alike.
func (r *run) add(text string, st style, url string) {
	if text == "" {
		return
	}
	k := len(r.out) - 1
	if k >= 0 && r.out[k].style == st && r.out[k].url == url && r.out[k].pic == nil && r.out[k].anchor == "" {
		r.out[k].text += text
		return
	}
	r.out = append(r.out, span{text: text, style: st, url: url})
}

// space adds a space, unless the text stands at the start of a line.
func (r *run) space() {
	if !strings.HasSuffix(r.last(), "\n") {
		r.add(" ", r.st, r.url)
	}
}

// last is the text of the last span.
func (r *run) last() string {
	if len(r.out) == 0 {
		return ""
	}
	return r.out[len(r.out)-1].text
}

// addAll adds spans made elsewhere.
func (r *run) addAll(spans []span) {
	for _, s := range spans {
		if s.pic != nil || s.anchor != "" {
			r.out = append(r.out, s)
			continue
		}
		r.add(s.text, s.style, s.url)
	}
}

// picture adds a picture, which shows as its words until the view has it.
func (r *run) picture(pic picture) {
	if pic.alt = strings.Join(strings.Fields(pic.alt), " "); pic.alt == "" {
		pic.alt = "picture"
		if i := strings.LastIndexByte(pic.src, '/'); i >= 0 && i+1 < len(pic.src) {
			pic.alt = pic.src[i+1:]
		}
	}
	r.out = append(r.out, span{text: pic.alt, style: r.st, url: r.url, pic: &pic})
}

// tag takes a tag among text, and shows one that is no HTML as it is written.
func (r *run) tag(t htmlToken) {
	switch {
	case t.kind == htmlNothing:
	case t.name == "br":
		r.add("\n", r.st, r.url)
	case t.name == "img" && t.kind == htmlStart:
		r.picture(picture{src: t.attrs["src"], alt: t.attrs["alt"], w: pixels(t.attrs["width"]), h: pixels(t.attrs["height"])})
	case t.name == "q":
		r.add(map[htmlKind]string{htmlStart: "“", htmlEnd: "”"}[t.kind], r.st, r.url)
	default:
		st, inline := inlineTags[t.name]
		switch {
		case !inline && silentTags[t.name]:
		case !inline:
			r.add(t.raw, r.st, r.url)
		case t.kind == htmlEnd:
			r.close(t.name)
		case len(r.open) < maxNesting:
			r.open = append(r.open, openTag{name: t.name, st: r.st, url: r.url, at: len(r.out)})
			r.st |= st
			if t.name == "a" && t.attrs["href"] != "" {
				r.url = t.attrs["href"]
			}
		}
	}
}

// close closes the last open tag called name, after those opened in it.
func (r *run) close(name string) {
	i := len(r.open) - 1
	for i >= 0 && r.open[i].name != name {
		i--
	}
	for i >= 0 && len(r.open) > i {
		o := r.open[len(r.open)-1]
		r.open = r.open[:len(r.open)-1]
		url := r.url
		r.st, r.url = o.st, o.url
		if o.name == "a" && url != o.url {
			in := append([]span(nil), r.out[o.at:]...)
			r.out = r.out[:o.at]
			r.link(in, url)
		}
	}
}

// end closes what is still open and returns the text.
func (r *run) end() []span {
	for len(r.open) > 0 {
		r.close(r.open[len(r.open)-1].name)
	}
	return r.out
}

// pixels reads a length in pixels, as a tag's width, and 0 for one in other units.
func pixels(s string) float32 {
	v, err := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(s), "px"), 32)
	if err != nil || v <= 0 || v > 1e5 {
		return 0
	}
	return float32(v)
}

// maxNesting is how deep tags nest before the rest are left out, far past any document made by hand.
const maxNesting = 64

// frame is a block in the making: the blocks in a tag not closed yet, or in the document itself.
type frame struct {
	tag    string
	align  align
	blocks []block
	// summary is the words of a <details>, and open whether it starts open.
	summary []span
	open    bool
	// items and start are a list's.
	items []item
	start int
}

// builder gathers blocks while the tags round them open and close: a <details> opens in one piece of HTML and closes in
// another, with Markdown between the two.
type builder struct {
	frames []*frame
	run    run
	// level is the heading the text is in, or 0, pre whether its spaces count, and summary whether it is a summary's.
	level   int
	pre     bool
	summary bool
}

func (p parser) newBuilder() *builder { return &builder{frames: []*frame{{}}, run: run{p: p}} }

func (b *builder) top() *frame { return b.frames[len(b.frames)-1] }

func (b *builder) add(bs ...block) { b.top().blocks = append(b.top().blocks, bs...) }

// flush makes the text so far a block of its own.
func (b *builder) flush() {
	spans := trimSpans(b.run.end())
	b.run = run{p: b.run.p}
	if len(spans) == 0 {
		return
	}
	switch {
	case b.pre:
		var s strings.Builder
		for _, sp := range spans {
			s.WriteString(sp.text)
		}
		b.add(block{kind: code, text: expandTabs(strings.Trim(s.String(), "\n"))})
	case b.level > 0:
		b.add(block{kind: heading, level: b.level, spans: shortcodes(spans)})
	default:
		b.add(block{kind: paragraph, spans: shortcodes(spans)})
	}
}

// close closes the frame on top and puts what it holds into the one under it.
func (b *builder) close() {
	f := b.top()
	b.frames = b.frames[:len(b.frames)-1]
	switch {
	case f.tag == "details":
		if len(f.summary) == 0 {
			f.summary = []span{{text: "Details"}}
		}
		b.add(block{kind: details, spans: f.summary, kids: f.blocks, open: f.open})
	case f.tag == "blockquote":
		b.add(block{kind: quote, kids: f.blocks})
	case f.tag == "ul" || f.tag == "ol":
		if len(f.blocks) > 0 {
			f.items = append(f.items, item{blocks: f.blocks})
		}
		b.add(block{kind: list, ordered: f.tag == "ol", start: f.start, items: f.items})
	case f.tag == "li":
		if up := b.top(); up.tag == "ul" || up.tag == "ol" {
			up.items = append(up.items, item{blocks: f.blocks})
			return
		}
		b.add(f.blocks...)
	case f.align != alignNone && len(f.blocks) > 0:
		b.add(block{kind: group, align: f.align, kids: f.blocks})
	default:
		b.add(f.blocks...)
	}
}

// end closes every frame and returns the blocks.
func (b *builder) end() []block {
	b.flush()
	for len(b.frames) > 1 {
		b.close()
	}
	return b.top().blocks
}

// html reads a piece of HTML that stands as a block of its own.
func (b *builder) html(src string) {
	for src != "" {
		t := nextHTML(src)
		src = src[len(t.raw):]
		switch {
		case t.kind == htmlText && b.pre:
			b.run.add(html.UnescapeString(t.raw), b.run.st, b.run.url)
		case t.kind == htmlText:
			b.text(t.raw)
		case t.kind == htmlStart && hiddenTags[t.name]:
			src = fromEnd(src, t.name)
		default:
			b.tag(t)
		}
	}
	if !b.summary {
		b.flush()
	}
}

// fromEnd returns src from the end tag called name on, or nothing where there is none. It reads no further than that tag,
// so a document of many such tags takes no longer than its length.
func fromEnd(src, name string) string {
	for {
		i := strings.Index(src, "</")
		if i < 0 {
			return ""
		}
		src = src[i:]
		if len(src) >= 2+len(name) && strings.EqualFold(src[2:2+len(name)], name) {
			return src
		}
		src = src[2:]
	}
}

// text adds words of HTML, whose line breaks and runs of spaces count as one space.
func (b *builder) text(s string) {
	r := &b.run
	words := strings.FieldsFunc(s, func(c rune) bool { return c < 0x80 && unicode.IsSpace(c) })
	if len(words) == 0 || isBlank(s[0]) {
		if last := r.last(); last != "" && !strings.HasSuffix(last, " ") {
			r.space()
		}
	}
	if len(words) == 0 {
		return
	}
	text := html.UnescapeString(strings.Join(words, " "))
	if isBlank(s[len(s)-1]) {
		text += " "
	}
	r.add(text, r.st, r.url)
}

// tag takes a tag of a piece of HTML that stands as a block.
func (b *builder) tag(t htmlToken) {
	if b.summary {
		// What a summary holds is one line of text.
		ends := t.name == "summary" && t.kind == htmlEnd
		if !ends && t.name != "details" {
			b.run.tag(t)
			return
		}
		b.endSummary()
		if ends {
			return
		}
	}
	level := 0
	if len(t.name) == 2 && t.name[0] == 'h' && t.name[1] >= '1' && t.name[1] <= '6' {
		level = int(t.name[1] - '0')
	}
	switch {
	case t.name == "hr":
		b.flush()
		b.add(block{kind: rule})
	case t.name == "summary" && t.kind == htmlStart && b.top().tag == "details":
		b.flush()
		b.summary = true
	case t.name == "pre":
		b.flush()
		b.pre = t.kind == htmlStart
	case level > 0, t.name == "p", t.name == "div", t.name == "center", t.name == "details", t.name == "blockquote",
		t.name == "ul", t.name == "ol", t.name == "li":
		b.flush()
		if t.kind == htmlEnd {
			b.level = 0
			b.closeTag(t.name)
			return
		}
		b.level = level
		if len(b.frames) >= maxNesting {
			return
		}
		if b.top().tag == "p" || t.name == "li" && b.top().tag == "li" {
			b.close()
		}
		_, open := t.attrs["open"]
		f := &frame{tag: t.name, align: alignNone, open: open, start: 1}
		if n, err := strconv.Atoi(t.attrs["start"]); err == nil {
			f.start = n
		}
		switch al := strings.ToLower(t.attrs["align"]); {
		case al == "center" || t.name == "center":
			f.align = alignCenter
		case al == "right":
			f.align = alignEnd
		}
		b.frames = append(b.frames, f)
	case t.name == "tr", t.name == "table", t.name == "section", t.name == "article", t.name == "dt", t.name == "dd":
		b.flush()
	case t.name == "td", t.name == "th":
		b.run.space()
	default:
		b.run.tag(t)
	}
}

// closeTag closes the last frame that tag opened, and those in it, and does nothing where there is none.
func (b *builder) closeTag(tag string) {
	for i := len(b.frames) - 1; i > 0; i-- {
		if b.frames[i].tag == tag {
			for len(b.frames) > i {
				b.close()
			}
			return
		}
	}
}

// endSummary makes the text so far the words of the <details> on top.
func (b *builder) endSummary() {
	b.summary = false
	b.top().summary = shortcodes(trimSpans(b.run.end()))
	b.run = run{p: b.run.p}
}

// trimSpans takes the blank ends off spans.
func trimSpans(spans []span) []span {
	for len(spans) > 0 && spans[0].pic == nil {
		if spans[0].text = strings.TrimLeft(spans[0].text, " \n"); spans[0].text != "" {
			break
		}
		spans = spans[1:]
	}
	for len(spans) > 0 && spans[len(spans)-1].pic == nil {
		s := &spans[len(spans)-1]
		if s.text = strings.TrimRight(s.text, " \n"); s.text != "" {
			break
		}
		spans = spans[:len(spans)-1]
	}
	return spans
}
