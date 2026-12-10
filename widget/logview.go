package widget

import (
	"image/color"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// LogView tokens.
var (
	// LogViewHeight is a log view's height, LogViewSize its words', and
	// LogViewLine a line's height as a share of LogViewSize.
	LogViewHeight = theme.Length("logview.height", 440)
	LogViewSize   = theme.FontSize("logview.size", 12.5)
	LogViewLine   = theme.Length("logview.line", 1.55)
	// LogViewPadding is the room round its lines, and LogViewLeadGap the
	// room after a line's lead.
	LogViewPadding = theme.Length("logview.padding", 12)
	LogViewLeadGap = theme.Length("logview.lead.gap", 12)
	// LogViewLead colours a line's lead, such as its time.
	LogViewLead = theme.Foreground("logview.lead", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
)

// LogLine is one line of a [LogView]: a faint Lead, such as the time it
// was written, then its Text in Ink, the theme's [Ink] when unset.
type LogLine struct {
	Lead, Text string
	Ink        theme.Token[color.NRGBA]
}

// LogView shows lines as they are written, as a connection's log or a
// build's output, in the theme's mono face in a field's box, or in none
// when Plain, newest at the bottom.
//
// A line written while the newest is in view grows in at the bottom,
// and the view glides down to keep it there; scrolled up, the view
// stays on the lines it shows as more come. It scrolls as a [Scroll]
// does: the wheel, a finger and the keys glide it with a spring, and a
// thin bar shows while it moves. Only the lines in view are built, so a
// long log costs what a short one does.
//
// The mouse selects its text across lines: a drag selects a range, a
// double click a word and a triple click a line, and Shift with a click
// stretches the selection. A drag held past its top or bottom scrolls
// it. Ctrl+C copies the selection, each line whole as it was written
// however much of it shows, and Ctrl+A selects every line.
//
// The app gives it the lines with SetLines from its view's update.
type LogView struct {
	// Plain leaves the field's box out, and the room inside it: the
	// lines are the whole of the view, for a log that is a page of its
	// own.
	Plain bool
	// OnSeen runs from the view's layout, with the window's UI, as the
	// newest line comes into view: the end SetLines was given, so an app
	// can count the lines not read yet. A non-nil result is sent to the
	// application as the view's intent.
	OnSeen func(end int64, u *gunim.UI) gunim.Intent

	list  *VirtualList
	lines map[Key]LogLine
	// end is the number past the newest line, and seen the end OnSeen
	// was last told; listAt is where the lines start.
	end, seen int64
	listAt    geom.Point
	// inner is the room the lines take.
	inner geom.Size
	// anchor and caret are the ends of the selection, and held is set
	// while a press drags it.
	anchor, caret logPoint
	held          bool
}

// logPoint is a place in a log's text: a line's number, and a rune of
// its Text.
type logPoint struct {
	line int64
	at   int
}

// before reports whether p comes before q.
func (p logPoint) before(q logPoint) bool {
	return p.line < q.line || p.line == q.line && p.at < q.at
}

// NewLogView returns an empty log view.
func NewLogView() *LogView {
	v := &LogView{lines: map[Key]LogLine{}}
	v.list = NewVirtualList(func(k Key) gunim.Node { return &logRow{v: v, key: k} })
	// Each line reads as an item of the log.
	v.list.voice = listThrough
	v.list.StickToEnd = true
	v.list.Spacing = noSpacing
	return v
}

// noSpacing sets a log's lines against each other.
var noSpacing = theme.Length("logview.spacing", 0)

// End returns the number past the newest line, as SetLines was given.
func (v *LogView) End() int64 { return v.end }

// SetLines shows lines, oldest first, the newest numbered end-1, and
// sends no intent. The numbers say which lines are new: a line kept from
// before stays as it is, and a new one grows in. u may be nil.
func (v *LogView) SetLines(lines []LogLine, end int64, u *gunim.UI) {
	first := end - int64(len(lines))
	keys := make([]Key, len(lines))
	next := make(map[Key]LogLine, len(lines))
	for i, l := range lines {
		k := logKey(first + int64(i))
		keys[i], next[k] = k, l
	}
	v.lines, v.end = next, end
	v.list.SetKeys(keys, u)
}

// Children implements [gunim.Composite].
func (v *LogView) Children() []gunim.Node { return []gunim.Node{v.list} }

// Layout implements [gunim.Node]: the lines in a box LogViewHeight
// tall, LogViewPadding in from its edges.
func (v *LogView) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	size := c.Constrain(geom.Sz(c.Max.W, LogViewHeight.Get(th)))
	pad := LogViewPadding.Get(th)
	if v.Plain {
		pad = 0
	}
	inner := geom.Sz(max(size.W-2*pad, 0), max(size.H-2*pad, 0))
	v.inner = inner
	k := kids.At(0)
	k.Layout(gunim.Tight(inner))
	v.listAt = geom.Pt(pad, pad)
	k.Place(v.listAt)
	if v.OnSeen != nil && v.end > v.seen && v.list.AtEnd() {
		v.seen = v.end
		if in := v.OnSeen(v.end, f.UI()); in != nil {
			f.Send(v, in)
		}
	}
	return size
}

// Paint implements [gunim.Node]: a field's box, then the lines.
func (v *LogView) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	if v.Plain {
		kids.At(0).Paint(p)
		return
	}
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := FieldRadius.Get(th)
	p.RRect(r, radius, paint.Solid(FieldFill.Get(th)))
	p.RRectStroke(r.Inset(geom.Uniform(0.5)), radius, paint.Fill{}, paint.Stroke{Width: 1, Color: FieldBorder.Get(th)})
	kids.At(0).Paint(p)
}

// Access implements [gunim.Accessible]: a list of lines.
func (v *LogView) Access() access.Info { return access.Info{Role: access.RoleList, Name: "Log"} }

// Selection returns the ends of the selection, start before end, each as a line's number and a rune of its Text.
func (v *LogView) Selection() (startLine int64, startAt int, endLine int64, endAt int) {
	a, b := v.ordered()
	return a.line, a.at, b.line, b.at
}

// ordered returns the ends of the selection, the first one first.
func (v *LogView) ordered() (start, end logPoint) {
	if v.caret.before(v.anchor) {
		return v.caret, v.anchor
	}
	return v.anchor, v.caret
}

// SelectedText returns the selected text, a line to each line of it. A line selected from its start brings its
// Lead with it, a space after it.
func (v *LogView) SelectedText() string {
	start, end := v.ordered()
	if start == end {
		return ""
	}
	var b strings.Builder
	for n := max(start.line, v.end-int64(len(v.lines))); n <= end.line && n < v.end; n++ {
		l, ok := v.lines[logKey(n)]
		if !ok {
			continue
		}
		rs := []rune(l.Text)
		from, to := 0, len(rs)
		if n == start.line {
			from = min(start.at, len(rs))
		}
		if n == end.line {
			to = min(end.at, len(rs))
		}
		if b.Len() > 0 {
			b.WriteByte('\n')
		}
		if from == 0 && l.Lead != "" && (n < end.line || to > 0) {
			b.WriteString(l.Lead)
			b.WriteByte(' ')
		}
		b.WriteString(string(rs[from:max(from, to)]))
	}
	return b.String()
}

// logKey is the list's key for line n.
func logKey(n int64) Key { return Key(strconv.FormatInt(n, 10)) }

// Focusable implements [gunim.Focusable]: a click gives the view the keyboard, so Ctrl+C reaches it.
func (v *LogView) Focusable() bool { return true }

// SkipsTab implements [gunim.TabSkipper].
func (v *LogView) SkipsTab() {}

// DragHeld implements [gunim.DragHolder], so the lines scroll while a selection is dragged past their edge.
func (v *LogView) DragHeld() bool { return v.held }

// EdgeScroll implements [gunim.EdgeScroller]: a selection held near the top or the bottom scrolls the lines.
func (v *LogView) EdgeScroll(p geom.Point, dt time.Duration, u *gunim.UI) geom.Point {
	return v.list.EdgeScroll(p.Sub(v.listAt), dt, u)
}

// Cursor implements [gunim.CursorShaper]: the I-beam over the lines.
func (v *LogView) Cursor(geom.Point) input.Cursor { return input.CursorText }

// pointAt returns the place in the text at p, in the view's space. Above the lines it is the top line's, below them
// the bottom line's, and under the newest line the newest line's end.
func (v *LogView) pointAt(p geom.Point) (logPoint, bool) {
	if len(v.lines) == 0 {
		return logPoint{}, false
	}
	p = p.Sub(v.listAt)
	key, _, _, ok := v.list.drawnAt(max(0, min(p.Y, v.inner.H-0.5)))
	if !ok {
		last := v.end - 1
		return logPoint{last, utf8.RuneCountInString(v.lines[logKey(last)].Text)}, true
	}
	n, err := strconv.ParseInt(string(key), 10, 64)
	if err != nil {
		return logPoint{}, false
	}
	at := 0
	if node, ok := v.list.Row(key); ok {
		if r, ok := node.(*logRow); ok && r.text.ok {
			at = r.text.run.Index(p.X - r.x)
		}
	}
	return logPoint{n, at}, true
}

// Handle implements [gunim.Handler]: the mouse selects, Ctrl+C copies and Ctrl+A selects every line. Other keys
// scroll the lines.
func (v *LogView) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.FocusLost:
		v.anchor, v.held = v.caret, false
	case input.PointerDown:
		// A finger scrolls the lines rather than selecting them.
		if e.Button != input.ButtonPrimary || e.Touch {
			return false
		}
		at, ok := v.pointAt(e.Pos)
		if !ok {
			return false
		}
		switch rs := []rune(v.lines[logKey(at.line)].Text); {
		case e.Clicks < 2 && e.Mods.Has(input.ModShift):
			v.caret = at
		case e.Clicks == 2:
			a, c := wordAt(rs, at.at, WordStops.Get(u.Theme()))
			v.anchor, v.caret = logPoint{at.line, a}, logPoint{at.line, c}
		case e.Clicks >= 3:
			v.anchor, v.caret = logPoint{at.line, 0}, logPoint{at.line, len(rs)}
		default:
			v.anchor, v.caret = at, at
		}
		v.held = true
	case input.PointerMove:
		if !v.held {
			return false
		}
		if at, ok := v.pointAt(e.Pos); ok {
			v.caret = at
		}
	case input.PointerUp:
		if !v.held {
			return false
		}
		v.held = false
	case input.KeyPress:
		if e.Typed || !e.Mods.Has(input.ModControl) && !e.Mods.Has(input.ModSuper) || e.Mods.Has(input.ModShift) {
			return v.list.Handle(e, u)
		}
		switch e.Key {
		case input.KeyC:
			if picked := v.SelectedText(); picked != "" {
				u.SetClipboard(picked)
			}
		case input.KeyA:
			if len(v.lines) == 0 {
				return true
			}
			last := v.end - 1
			v.anchor = logPoint{v.end - int64(len(v.lines)), 0}
			v.caret = logPoint{last, utf8.RuneCountInString(v.lines[logKey(last)].Text)}
		default:
			return v.list.Handle(e, u)
		}
	default:
		return false
	}
	u.Invalidate()
	return true
}

// logRow is one line of a log view.
type logRow struct {
	v    *LogView
	key  Key
	lead shapedText
	text shapedText
	// x is where the text was last painted, after the lead.
	x float32
}

// Layout implements [gunim.Node]: one line.
func (r *logRow) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	return c.Constrain(geom.Sz(c.Max.W, LogViewSize.Get(th)*LogViewLine.Get(th)))
}

// Paint implements [gunim.Node]: the lead faint, then the words in the
// line's colour, faded where they are cut.
func (r *logRow) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	l, ok := r.v.lines[r.key]
	if !ok {
		return
	}
	th := f.Theme
	face, size := faceIn(MonoFont, th), LogViewSize.Get(th)
	x := float32(0)
	if l.Lead != "" {
		run := r.lead.shape(face, l.Lead, size)
		run.Paint(p, geom.Pt(0, box.H/2-run.Height()/2), LogViewLead.Get(th))
		x = run.Advance + LogViewLeadGap.Get(th)
	}
	ink := Ink.Get(th)
	if l.Ink.Key() != "" {
		ink = l.Ink.Get(th)
	}
	run := r.text.shape(face, l.Text, size)
	r.x = x
	r.paintSelection(p, th, box, run)
	run.PaintFaded(p, geom.Pt(x, box.H/2-run.Height()/2), ink, max(box.W-x, 0), TextFade.Get(th))
}

// paintSelection paints the part of the selection on this line: from its start, lead and all, where the selection
// came from the line before, and to the end of its text where it goes on to the next.
func (r *logRow) paintSelection(p *paint.Painter, th *theme.Live, box geom.Size, run text.Run) {
	start, end := r.v.ordered()
	if start == end {
		return
	}
	n, err := strconv.ParseInt(string(r.key), 10, 64)
	if err != nil || n < start.line || n > end.line {
		return
	}
	x0, x1 := float32(0), r.x+run.Advance
	if n == start.line && start.at > 0 {
		x0 = r.x + run.CaretX(start.at)
	}
	if n == end.line {
		x1 = r.x + run.CaretX(end.at)
	}
	x1 = min(x1, box.W)
	if x1 <= x0 {
		return
	}
	sel := NewSelectionShape(p, th, Selection.Get(th))
	sel.draw(geom.Rc(x0, 0, x1-x0, box.H), n == start.line, n == end.line)
}

// Access implements [gunim.Accessible]: an item of the log, read as the line's words.
func (r *logRow) Access() access.Info {
	l := r.v.lines[r.key]
	name := l.Text
	if l.Lead != "" {
		name = l.Lead + " " + l.Text
	}
	return access.Info{Role: access.RoleListItem, Name: name}
}
