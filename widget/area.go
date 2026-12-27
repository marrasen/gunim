package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// TextArea is editable text over several lines, wrapped to its width.
//
// It edits as [TextField] does, and adds lines: Enter starts one, Up and
// Down move between them toward the column the caret came from, Page Up
// and Page Down move by what shows, Home and End go to the ends of the
// line on screen and with Ctrl to the ends of the text. The caret glides
// between lines, and the text scrolls to keep it in view. Its edge lights
// as the pointer comes over it, turns the accent colour with a soft halo
// while it has the keyboard, and turns red over the words of Problem.
// Disabled, it takes [FieldDisabledFill] and [FieldDisabledEdge], its
// text fades faint, and it takes no clicks, keys or focus.
type TextArea struct {
	Control
	Placeholder string
	// Placeholders are shown in turn after Placeholder while the area is empty, each for [PlaceholderHold].
	Placeholders []string
	// Face is the face the text is set in, and the theme's [Font] when unset.
	Face theme.Token[*text.Face]
	// OnChange runs on the UI goroutine each time the user changes the text. A non-nil result is sent to the
	// application as the area's intent, as with the callbacks below.
	OnChange func(text string, u *gunim.UI) gunim.Intent
	// OnCommit, when set, runs when Enter is pressed, and Shift+Enter starts a line instead.
	OnCommit func(text string, u *gunim.UI) gunim.Intent
	// CommitCtrl has OnCommit wait for Ctrl+Enter, or Cmd+Enter, and Enter start a line, as for a text of several
	// paragraphs, where an Enter by habit should not send half of it.
	CommitCtrl bool
	// OnPasteImage, when set, runs with a picture pasted with Ctrl+V, as PNG. Without a picture on the clipboard,
	// Ctrl+V pastes text.
	OnPasteImage func(png []byte, u *gunim.UI) gunim.Intent
	// Triggers are the characters that begin a word to complete, such as "@:" for mentions and emoji, at the start
	// of the text or after a space. Complete, when set, returns what the word typed after the trigger may become.
	// The suggestions open in a list at the caret, and while it is open Up and Down move through them, Enter or Tab
	// puts one in, and Escape closes the list; the keyboard stays in the text.
	Triggers string
	Complete func(trigger rune, query string) []Completion
	// CompleteAbove opens the suggestions above the caret, for a message box along the bottom of a window.
	CompleteAbove bool
	// Rows is how many lines tall the area is. MaxRows, when above Rows, lets the area grow with its text up to
	// that many lines, and scroll past them, as a chat's message box does.
	Rows, MaxRows int
	// LineHeight is the distance from one line's top to the next's in logical pixels, as CSS's line-height in px.
	// Zero takes [FieldLine], and where that is zero too, the face's own spacing.
	LineHeight float32
	// Problem, when set, says what is wrong with the text, as [TextField.Problem] does: a red edge, and the words
	// under the area.
	Problem string

	editor
	// onPasted runs after a paste of the user's has reached the text, for the field [gunim.UI.Paste] opens.
	onPasted func(u *gunim.UI)

	focus   *anim.Float
	caretAt *anim.Point
	scroll  *anim.Float
	// lines carries how many lines tall the area is, as it grows and shrinks with its text; laid says it has been
	// laid out once.
	lines *anim.Float
	// grew is how far the last step took lines.
	grew  float32
	laid0 bool

	// para is the text as laid out, kept up as it changes, paraW the width it breaks
	// at, pad the room round it, and view how tall its window is, for navigating.
	para  areaText
	paraW float32
	// laidStyle is the style the last layout set the text in.
	laidStyle text.Style
	pad       float32
	view      float32
	// followed is the caret the view last scrolled to keep in sight.
	followed int
	// completing is the list of suggestions open at the caret, and dismissedAt where the trigger was of the word
	// Escape closed it for, or -1.
	completing  *completing
	dismissedAt int
	// marks are the word the list completes, first, kept while its ink fades out after the list closes, and the word
	// before it, while its ink fades out as a new word's fades in.
	marks [2]wordMark
	// shownFrom is when the placeholders started taking turns.
	shownFrom time.Time
	// trouble is the Problem shown, and below the room its words take under the area at the last layout.
	trouble fieldProblem
	below   float32
	// caretW is the caret's width at the last layout.
	caretW float32
	// phLaid are the placeholders laid out, each kept until its text, face, style or width changes.
	phLaid []laidText
}

// PlaceholderHold is how long, in seconds, a text area shows each of its placeholders.
var PlaceholderHold = theme.Number("field.placeholder.hold", 15)

// placeholderTurn is how long one placeholder takes to give way to the next.
const placeholderTurn = 400 * time.Millisecond

// NewTextArea returns an empty text area five lines tall.
func NewTextArea() *TextArea {
	a := &TextArea{
		Control:     newControl(),
		dismissedAt: -1,
		Rows:        5,
		pad:         FieldPadding.Default(),
		focus:       anim.NewFloat(0),
		caretAt:     anim.NewPoint(geom.Point{}),
		scroll:      anim.NewFloat(0),
		lines:       anim.NewFloat(0),
		trouble:     newFieldProblem(),
		caretW:      FieldCaretWidth.Default(),
		marks:       [2]wordMark{{on: anim.NewFloat(0)}, {on: anim.NewFloat(0)}},
	}
	a.multiline = true
	a.pasteImage = func(u *gunim.UI) bool {
		if a.OnPasteImage == nil {
			return false
		}
		b, err := u.ClipboardImage()
		if err != nil || len(b) == 0 {
			// With no picture to read, the paste is the clipboard's text.
			return false
		}
		send(u, a, a.OnPasteImage(b, u))
		return true
	}
	a.changed = func(u *gunim.UI) {
		if a.OnChange != nil {
			send(u, a, a.OnChange(a.Text(), u))
		}
	}
	return a
}

// TakesText implements [gunim.TextTaker].
func (a *TextArea) TakesText() bool { return true }

// TextCaret implements [gunim.CaretReporter].
func (a *TextArea) TextCaret() geom.Rect {
	at := a.caretAt.Value().Add(a.origin())
	return geom.Rc(at.X, at.Y, a.caretW, a.para.lineHeight())
}

// caretRect returns where a caret before rune i would stand, in the
// area's space.
func (a *TextArea) caretRect(i int) geom.Rect {
	_, at := a.para.Caret(i)
	at = at.Add(a.origin())
	return geom.Rc(at.X, at.Y, a.caretW, a.para.lineHeight())
}

// hostIndex returns the rune a press at p in the area's space is before.
func (a *TextArea) hostIndex(p geom.Point, _ *gunim.UI) int { return a.indexAt(p) }

// Text returns the area's text.
func (a *TextArea) Text() string { return a.textString() }

// SetText replaces the text, puts the caret at its end, and sends no
// intent; see [TextField.SetText].
func (a *TextArea) SetText(s string, u *gunim.UI) {
	a.closeCompletion()
	a.dismissedAt = -1
	a.setText([]rune(s))
	a.set(len(a.text), false)
	a.forget()
	if u != nil {
		u.Invalidate()
	}
}

// Step implements [gunim.Animator].
func (a *TextArea) Step(dt time.Duration) bool {
	was := a.lines.Value()
	f, c, s, b, l := a.focus.Step(dt), a.caretAt.Step(dt), a.scroll.Step(dt), a.blink.step(dt), a.lines.Step(dt)
	a.grew = a.lines.Value() - was
	k := a.Control.Step(dt)
	pr := a.trouble.step(dt)
	m0, m1 := a.marks[0].on.Step(dt), a.marks[1].on.Step(dt)
	m := m0 || m1
	return f || c || s || b || l || k || pr || m
}

// SizeMoved implements [gunim.SizeMover]: the area grows and shrinks with
// its text, up to MaxRows, and as the words of a problem come and go.
func (a *TextArea) SizeMoved() geom.Size {
	moved := a.trouble.grew
	if a.MaxRows > a.Rows {
		moved += a.grew * a.para.LineHeight
	}
	return geom.Sz(0, moved)
}

// Handle implements [gunim.Handler].
func (a *TextArea) Handle(e input.Event, u *gunim.UI) bool {
	a.showTip(e, u, a)
	if _, lost := e.(input.FocusLost); a.Disabled && !lost {
		return a.handleDisabled(e, u, nil)
	}
	if a.blink.windowFocus(e, u) {
		return false
	}
	switch e := e.(type) {
	case input.PointerEnter:
		a.hover.Animate(1, Quick.Get(u.Theme()))
		return false
	case input.PointerLeave:
		a.hover.Animate(0, Settle.Get(u.Theme()))
		return false
	case input.FocusGained:
		a.focus.Animate(1, Quick.Get(u.Theme()))
		a.blink.restart(u)
	case input.FocusLost:
		a.focus.Animate(0, Settle.Get(u.Theme()))
		a.blink.halt()
		a.anchor = a.caret
		a.preedit = nil
		a.closeCompletion()
		a.closeMenu()
		a.wording = false
		a.closeHandles()
	case input.PointerDown:
		if e.Button == input.ButtonSecondary {
			a.closeCompletion()
			a.contextPress(a, a.indexAt(e.Pos), e.Pos, e.Touch, u)
			break
		}
		if a.fingerDown(e) {
			break
		}
		a.closeHandles()
		a.press(a.indexAt(e.Pos), e.Clicks, e.Mods.Has(input.ModShift), WordStops.Get(u.Theme()))
		a.held = true
		a.complete(u)
	case input.PointerMove:
		if a.wording {
			a.dragWords(a.indexAt(e.Pos), WordStops.Get(u.Theme()))
			break
		}
		if !a.held {
			return false
		}
		a.set(a.indexAt(e.Pos), true)
	case input.PointerUp:
		a.held = false
		if a.endWords(a, e.Pos, u) {
			break
		}
		if d, ok := a.tapped(e.Pos); ok {
			a.closeHandles()
			a.press(a.indexAt(d.Pos), d.Clicks, d.Mods.Has(input.ModShift), WordStops.Get(u.Theme()))
		} else if e.Pos == input.Away {
			break
		}
		a.complete(u)
	case input.Scroll:
		to := max(0, min(a.scroll.Target()-e.Delta.Y, a.para.Size.H-a.view))
		if to == a.scroll.Target() {
			return false // at an end: for whatever scrolls outside
		}
		if e.Touch {
			// A finger's scroll moves the text with the finger.
			a.scroll.Jump(to)
			break
		}
		a.scroll.Animate(to, Quick.Get(u.Theme()))
	case input.TextInput:
		a.commit(e.Text, u)
		a.complete(u)
	case input.Composing:
		a.closeCompletion()
		a.compose(e)
	case input.TextEdit:
		a.edit(e, u)
		if len(a.preedit) > 0 {
			a.closeCompletion()
		} else {
			a.complete(u)
		}
		if e.Pasted && a.onPasted != nil {
			a.onPasted(u)
		}
	case input.KeyPress:
		if a.completionKey(e, u) {
			return true
		}
		if a.submits(e) {
			if e.Repeat {
				// Held down, the key sends once.
				return true
			}
			send(u, a, a.OnCommit(a.Text(), u))
			return true
		}
		// Keys come faster than frames: a key moves through the text as it is now.
		if a.laid0 {
			a.reflow(u.Theme(), a.paraW)
		}
		if !a.key(e, u, areaNav{a}) {
			return false
		}
		a.complete(u)
	default:
		return false
	}
	if _, lost := e.(input.FocusLost); !lost {
		a.blink.restart(u)
	}
	u.Invalidate()
	return true
}

// submits reports whether k is an Enter that runs OnCommit.
func (a *TextArea) submits(k input.KeyPress) bool {
	enter := k.Key == input.KeyEnter || k.Key == input.KeyKPEnter
	if !enter || a.OnCommit == nil || len(a.preedit) > 0 {
		return false
	}
	if a.CommitCtrl {
		return k.Mods.Has(input.ModControl) || k.Mods.Has(input.ModSuper)
	}
	return !k.Mods.Has(input.ModShift)
}

// origin returns where the paragraph's top-left sits in the area.
func (a *TextArea) origin() geom.Point {
	return geom.Pt(a.pad, a.pad-a.scroll.Value())
}

// indexAt returns the rune index a pointer at p, in the area's space,
// puts the caret at.
func (a *TextArea) indexAt(p geom.Point) int {
	return a.para.Index(p.Sub(a.origin()))
}

// areaNav navigates an area's lines.
type areaNav struct{ a *TextArea }

func (n areaNav) caretX(i int) float32 {
	_, at := n.a.para.Caret(i)
	return at.X
}

func (n areaNav) beside(i int, x float32, right bool) (next int, nextX float32) {
	p := &n.a.para
	line, _ := p.Caret(i)
	if line >= p.count() {
		return i, x
	}
	run, base, at := p.line(line)
	j, lx := run.Beside(i-base, x-at.X, right)
	if j != i-base || lx != x-at.X {
		return base + j, lx + at.X
	}
	// At the edge of the line, carry on through the text.
	switch {
	case right && i < len(n.a.text):
		i++
	case !right && i > 0:
		i--
	default:
		return i, x
	}
	return i, n.caretX(i)
}

func (n areaNav) lineStart(i int) int {
	line, _ := n.a.para.Caret(i)
	if line >= n.a.para.count() {
		return 0
	}
	run, base, _ := n.a.para.line(line)
	return base + run.Start
}

// lineEnd returns the end of i's line on screen. A wrapped line ends
// where the next begins, which is where a caret shows on the next line,
// so the end of a wrapped line is one rune short: before the space the
// line broke at.
func (n areaNav) lineEnd(i int) int {
	p := &n.a.para
	line, _ := p.Caret(i)
	if line >= p.count() {
		return len(n.a.text)
	}
	l, base, _ := p.line(line)
	if line+1 < p.count() && l.End > l.Start {
		if next, nextBase, _ := p.line(line + 1); nextBase+next.Start == base+l.End {
			return base + l.End - 1
		}
	}
	return base + l.End
}

func (n areaNav) vertical(i int, x float32, lines int) (int, bool) {
	p := &n.a.para
	line, _ := p.Caret(i)
	to := line + lines
	switch {
	case to < 0:
		return 0, true
	case to >= p.count():
		return len(n.a.text), true
	}
	run, base, at := p.line(to)
	j, _ := run.Hit(x - at.X)
	return base + j, true
}

func (n areaNav) page() int {
	if n.a.para.LineHeight <= 0 {
		return 1
	}
	return max(1, int(n.a.view/n.a.para.LineHeight)-1)
}

// reflow brings the paragraph up to the text, breaking lines at width.
// It sets the text in the style the last layout found.
func (a *TextArea) reflow(th *theme.Live, width float32) {
	shown, _ := a.shown()
	head, tail, was, changed := a.shownChange()
	a.para.update(faceIn(a.Face, th), a.laidStyle, width, shown, head, tail, was, changed)
}

// style is how the area sets its text in f: at the theme's text size, its lines LineHeight apart.
func (a *TextArea) style(f gunim.Frame) text.Style {
	lh := a.LineHeight
	if lh <= 0 {
		lh = FieldLine.Get(f.Theme)
	}
	st := f.TextStyle(TextSize.Get(f.Theme))
	st.LineHeight = max(lh, 0)
	return st
}

// Layout implements [gunim.Node]. The area fills the width it is given,
// or the theme's [AreaWidth], and is Rows lines tall.
func (a *TextArea) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	a.follow(th)
	a.caretW = FieldCaretWidth.Get(th)
	pad := FieldPadding.Get(th)
	a.pad = pad
	w := c.Max.W
	if w <= 0 {
		w = AreaWidth.Get(th)
	}
	a.trouble.follow(a.Problem, a.laid, f, w)
	a.paraW = w - 2*pad
	a.laidStyle = a.style(f)
	a.reflow(th, a.paraW)
	rows := float32(max(a.Rows, 1))
	if a.MaxRows > a.Rows {
		want := float32(min(max(a.para.count(), a.Rows, 1), a.MaxRows))
		if !a.laid0 {
			a.lines.Jump(want)
		} else {
			a.lines.Animate(want, Quick.Get(th))
		}
		rows = a.lines.Value()
	}
	a.laid0 = true
	h := rows*a.para.LineHeight + 2*pad
	whole := c.Constrain(geom.Sz(w, h+a.trouble.below()))
	// The words of a problem take the room under the area that the constraints leave.
	a.below = min(a.trouble.below(), max(whole.H-h, 0))
	own := geom.Sz(whole.W, whole.H-a.below)
	a.view = own.H - 2*pad

	// Aim the caret, then scroll so its line shows.
	motion := Caret.Get(th)
	caret, _ := a.drawnCaret()
	line, at := a.para.Caret(caret)
	if a.hinted && len(a.preedit) == 0 && line < a.para.count() {
		if run, base, lat := a.para.line(line); run.Places(caret-base, a.hintX-lat.X) {
			at.X = a.hintX
		}
	}
	if a.edited {
		a.caretAt.Jump(at)
	} else if a.caretAt.Target() != at {
		a.caretAt.Animate(at, motion)
	}

	// Follow the caret only when it has moved or the text has changed,
	// so the wheel can scroll away from it; the next keystroke brings
	// it back into view.
	scroll := a.scroll.Target()
	if a.edited || caret != a.followed {
		switch {
		case at.Y < scroll:
			scroll = at.Y
		case at.Y+a.para.LineHeight > scroll+a.view:
			scroll = at.Y + a.para.LineHeight - a.view
		}
	}
	a.followed = caret
	a.aim(a.scroll, max(0, min(scroll, a.para.Size.H-a.view)), motion)
	a.edited = false
	a.followTrigger(th)
	a.markWord(th)
	a.placeHandles(a)
	return whole
}

// paintPlaceholder draws the placeholder at o, and with several, turns to the next after each hold, the old one
// rising away as the new one rises into its place.
func (a *TextArea) paintPlaceholder(p *paint.Painter, f gunim.Frame, o geom.Point, width float32) {
	th := f.Theme
	first := 0
	if a.Placeholder != "" {
		first = 1
	}
	n := first + len(a.Placeholders)
	if len(a.phLaid) != n {
		a.phLaid = make([]laidText, n)
	}
	show := func(i int, at geom.Point, alpha float32) {
		s := a.Placeholder
		if i >= first {
			s = a.Placeholders[i-first]
		}
		c := Placeholder.Get(th)
		c.A = uint8(float32(c.A)*alpha + 0.5)
		a.phLaid[i].layout(faceIn(a.Face, th), s, a.style(f), width).Paint(p, at, c)
	}
	hold := time.Duration(PlaceholderHold.Get(th) * float32(time.Second))
	switch {
	case n == 0:
		return
	case n == 1 || hold <= placeholderTurn:
		show(0, o, 1)
		return
	}
	if a.shownFrom.IsZero() {
		a.shownFrom = f.Now
	}
	was, now, t, next := placeholderTurnAt(n, hold, f.Now.Sub(a.shownFrom))
	f.RedrawAt(a.shownFrom.Add(next))
	if t >= 1 {
		show(now, o, 1)
		return
	}
	const rise = 8
	show(was, o.Add(geom.Pt(0, -rise*t)), 1-t)
	show(now, o.Add(geom.Pt(0, rise*(1-t))), t)
}

// placeholderTurnAt returns which of n placeholders held for hold each show since after they start: the one giving
// way and the one taking over, how far the turn has got, eased from 0 to 1, and when, since the start, to draw next.
func placeholderTurnAt(n int, hold, since time.Duration) (was, now int, t float32, next time.Duration) {
	k := int(since / hold)
	in := since - time.Duration(k)*hold
	now = k % n
	if k == 0 || in >= placeholderTurn {
		return now, now, 1, time.Duration(k+1) * hold
	}
	t = float32(in) / float32(placeholderTurn)
	return (k - 1) % n, now, t * t * (3 - 2*t), since
}

// Paint implements [gunim.Node].
func (a *TextArea) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	focus := a.focus.Value()
	field := geom.Sz(box.W, max(box.H-a.below, 0))
	paintFieldBox(p, th, geom.Rect{Max: field.Point()}, fieldLook{hover: a.hover.Value(), focus: focus,
		problem: a.trouble.shown(), dim: a.dim.Value()})
	defer a.faint(p, box)()
	a.trouble.paint(p, th, field.H, box)
	box = field

	pad := a.pad
	inner := geom.Rect{Min: geom.Pt(pad/2, pad/2), Max: geom.Pt(box.W-pad/2, box.H-pad/2)}
	defer p.Layer(paint.LayerOpts{Bounds: inner, Opacity: 1, Clip: true})()

	o := a.origin()
	if len(a.text) == 0 && len(a.preedit) == 0 {
		// The placeholder slides clear of the caret as the area takes the keyboard. It is laid out at the width it has
		// once aside, so its lines keep their breaks and its layout stays cached through the slide.
		full := placeholderAside(th, text.AlignStart, 1)
		a.paintPlaceholder(p, f, o.Add(geom.Pt(full*min(max(focus, 0), 1), 0)), box.W-2*pad-full)
	}

	// Only the lines in view take a selection or an underline.
	from, to := a.para.shown(p, o)
	caret, anchor := a.drawnCaret()
	if start, end := min(caret, anchor), max(caret, anchor); start != end && focus > 0 {
		sel := Selection.Get(th)
		sel.A = uint8(float32(sel.A) * min(focus, 1))
		shape := NewSelectionShape(p, th, sel)
		a.para.spans(start, end, from, to, func(r geom.Rect) { shape.Line(r.Add(o)) })
		shape.Done()
	}
	ink := Ink.Get(th)
	// The word being completed shows in the trigger's ink while its list is open.
	var inks [2]runeInk
	marked := 0
	for i := range a.marks {
		if start, end, on := a.markedWord(i); on > 0 {
			mark := anim.Mix(anim.ColorCodec, ink, CompleteTriggerInk.GetOr(th, Accent.Get(th)), on)
			inks[marked] = runeInk{start: start, end: end, ink: mark}
			marked++
		}
	}
	a.para.PaintMarked(p, o, ink, inks[:marked])
	if len(a.preedit) > 0 {
		// Underline the composition, as input methods expect.
		_, at := a.shown()
		a.para.spans(at, at+len(a.preedit), from, to, func(r geom.Rect) {
			p.RRect(geom.Rc(r.Min.X+o.X, r.Max.Y+o.Y-2, r.Size().W, 1), 0, paint.Solid(ink))
		})
	}

	if focus > 0.01 {
		c := Accent.Get(th)
		c.A = uint8(float32(c.A) * min(focus, 1) * a.blink.value())
		at := a.caretAt.Value().Add(o)
		w := FieldCaretWidth.Get(th)
		p.RRect(geom.Rc(at.X-w/2, at.Y, w, a.para.lineHeight()), w/2, paint.Solid(c))
	}
}

// paraSpans calls fn with the rectangle, in the paragraph's space, that
// runes start to end cover on each line they touch. A span that carries
// on past a newline covers a little more, standing for the line break;
// past a line that wraps it ends with the line's letters.
func paraSpans(p text.Paragraph, start, end int, fn func(geom.Rect)) {
	const lineBreak = 6
	for k, l := range p.Lines {
		s0, s1 := max(start, l.Run.Start), min(end, l.Run.End)
		if s0 > s1 || (s0 == s1 && end <= l.Run.End) {
			continue
		}
		x0, x1 := l.Run.CaretX(s0), l.Run.CaretX(s1)
		if x0 > x1 {
			x0, x1 = x1, x0
		}
		wraps := k+1 < len(p.Lines) && p.Lines[k+1].Run.Start == l.Run.End
		if end > l.Run.End && !wraps {
			x1 += lineBreak
		}
		fn(geom.Rc(l.At.X+x0, l.At.Y, x1-x0, l.Run.Height()))
	}
}
