package widget

import (
	"image/color"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Label shows text, wrapped to the width it is given.
//
// Given no width, as a child of a row with room to spare, it sets each
// line unbroken; a row that runs short squeezes it, and it wraps.
//
// With Fades set, a new Text fades in as the text before fades out, the
// label's size gliding from the one to the other, and a new Color fades
// in from the one before, all on [Quick]. Without it, a change shows at
// once, as for a counter or a clock.
//
// Flash lights the text from behind in its own colour and fades it back,
// for the same words said again, as a second failure like the first.
type Label struct {
	Text string
	// Size and Color default to the theme's [TextSize] and [Ink]; set
	// them to tokens of your own for a heading or a caption.
	// Face is the face the text is set in, and the theme's [Font] when unset.
	Face  theme.Token[*text.Face]
	Size  theme.Token[float32]
	Color theme.Token[color.NRGBA]
	Align text.Align
	// MaxLines cuts the text after that many lines with an ellipsis.
	// Zero means no limit.
	MaxLines int
	// LineHeight is the distance from one line's top to the next's in
	// logical pixels, as CSS's line-height in px: 18 for 13 px body text
	// set at 18 px. Zero means the face's own spacing, rounded as Chrome
	// rounds `line-height: normal`. See [text.Style].
	LineHeight float32
	// Tracking is extra space after each character, in ems, as CSS's
	// letter-spacing: 0.06 for a small upper-case heading, -0.01 for a
	// large title. See [text.Style].
	Tracking float32
	// Features sets OpenType features, as [text.Style] does: "tnum" keeps
	// every digit one width, for a figure that changes.
	Features string
	// Upper shows the text in capitals, as CSS's text-transform:
	// uppercase, for a small heading. Text keeps its own case, and a
	// screen reader reads it so; a selection copies the capitals shown.
	// See [text.Upper].
	Upper bool
	// Selectable lets the mouse select the text and Ctrl+C copy it: a
	// drag selects a range, a double click a word and a triple click all.
	Selectable bool
	// NoWrap keeps each line whole, however long, for text whose lines
	// mean something as they are, such as a key or a table of columns.
	// The label is as wide as its longest line where there is room.
	// Where there is not, it shows what fits, fading out where it is cut,
	// and scrolls sideways with a sideways scroll, or Shift and the wheel.
	NoWrap bool
	// Fades, once laid out, fades a new Text in as the text before fades
	// out, the size gliding between them, and a new Color in from the one
	// before, over the time of a [Quick] spring. It is for text that
	// changes now and then, as a sentence that sums up a state. Leave it
	// off for text that changes many times a second, as a counter, a
	// clock or a progress figure: every change would start a fade, and
	// with two texts drawn at once the figure would read as a blur
	// trailing a frame behind.
	Fades bool
	// Marks colours parts of Text, given in its bytes, as the letters a search matched in a result's name. They change
	// only the colour: the label is laid out, cut and read out as without them. With Fades, the text before keeps
	// its marks as it fades out, and the new text's fade in with it. See [TextMark].
	Marks []TextMark

	// ink, when set, gives the text's colour in place of Color: for a
	// widget of this package that works its label's colour out each
	// frame, as a slider row's that brightens while the row is active.
	ink func(th *theme.Live) color.NRGBA
	// sized and faced, when set, give the text's size and face in place of Size and Face: for a widget of this
	// package whose labels follow tokens of its own, as a form's.
	sized func(th *theme.Live) float32
	faced func(th *theme.Live) *text.Face

	laid laidText
	// swap fades the text and its colour while Fades is set, and wasLaid
	// is the text before laid out.
	swap    *textSwap
	wasLaid laidText
	// flash runs from 1 down to 0 after Flash, lighting the text from
	// behind; nil until the first Flash.
	flash *anim.Float
	// room is the width the label was last laid out in, which a fading
	// label's texts are set to while its box glides.
	room float32
	sel  textSelection
	// marked is Marks in runes of the text shown, nil until it has some, and fading the marks of the text shown
	// and of the text before while Fades is set, nil until it has marks.
	marked *textMarks
	fading *fadeMarks
	// word is the width of the longest word, for the text, face and style
	// in wordOf.
	word   float32
	wordOf wordKey
	// capitals is Text in capitals, made from capitalsOf, while Upper is set.
	capitals, capitalsOf string
	// across is how far a NoWrap label is scrolled sideways, and over
	// how far it can be: its longest line's width past the box's.
	across, over float32
}

// wordKey is the text, face and style a label's widest word was measured for.
type wordKey struct {
	face  *text.Face
	s     string
	style text.Style
}

// textSelection is the selection in text that is read but not edited.
type textSelection struct {
	caret, anchor int
	// held is set while a press drags the selection.
	held bool
	// x is where the paragraph was last painted, across the node.
	x float32
}

// NewLabel returns a label showing s.
func NewLabel(s string) *Label { return &Label{Text: s, Size: TextSize, Color: Ink} }

// shown is the text the label draws: Text, in capitals where Upper is set.
func (l *Label) shown() string {
	if !l.Upper {
		return l.Text
	}
	if l.capitalsOf != l.Text {
		l.capitals, l.capitalsOf = text.Upper(l.Text), l.Text
	}
	return l.capitals
}

// style is how the label sets its text in f.
func (l *Label) style(f gunim.Frame) text.Style {
	st := f.TextStyle(l.sizeIn(f.Theme))
	st.LineHeight, st.Tracking, st.Features, st.Align, st.MaxLines = l.LineHeight, l.Tracking, l.Features, l.Align, l.MaxLines
	return st
}

func (l *Label) paragraph(f gunim.Frame, width float32) text.Paragraph {
	if l.NoWrap {
		// A width of zero sets each line unbroken.
		width = 0
	}
	return l.laid.layout(l.faceIn(f.Theme), l.shown(), l.style(f), width)
}

// MinWidth implements [Shrinker]. It is the width of the label's widest word: a row that runs short
// squeezes the label no narrower, where it can, so it wraps between
// words. A label that keeps its lines whole scrolls, and takes any width.
func (l *Label) MinWidth(f gunim.Frame) float32 {
	if l.NoWrap {
		return 0
	}
	face, st := l.faceIn(f.Theme), l.style(f)
	if key := (wordKey{face, l.shown(), st}); key != l.wordOf {
		words := strings.Fields(key.s)
		l.word = 0
		// The widest word is among the widest few by their characters' advances.
		for _, i := range widest(face, len(words), 8, func(i int) string { return words[i] }) {
			l.word = max(l.word, face.ShapeStyle(words[i], st).Advance)
		}
		l.wordOf = key
	}
	return l.word
}

// wasParagraph is the text before, fading out, laid out as the label's.
func (l *Label) wasParagraph(f gunim.Frame, width float32) text.Paragraph {
	if l.NoWrap {
		width = 0
	}
	return l.wasLaid.layout(l.faceIn(f.Theme), l.swap.was, l.style(f), width)
}

// Step implements [gunim.Animator]: a label with Fades moves while its
// text or colour fades.
func (l *Label) Step(dt time.Duration) bool {
	moving := l.flash != nil && l.flash.Step(dt)
	if l.swap == nil {
		return moving
	}
	return l.swap.Step(dt) || moving
}

// Flash lights the text from behind in its own colour, by [LabelFlash],
// and fades it back over flashTime: for the same words said again, which
// would otherwise show no change. u may be nil, before the label is laid
// out; it flashes all the same.
func (l *Label) Flash(u *gunim.UI) {
	if l.flash == nil {
		l.flash = anim.NewFloat(0)
	}
	l.flash.Jump(1)
	l.flash.Animate(0, anim.Tween{Duration: flashTime, Ease: anim.EaseInOut})
	if u != nil {
		u.Invalidate()
	}
}

// paintFlash lights the paragraph para wide and high at x from behind
// while a flash fades, inside the box.
func (l *Label) paintFlash(p *paint.Painter, f gunim.Frame, box, para geom.Size, x float32) {
	if l.flash == nil {
		return
	}
	t := clamp01(l.flash.Value())
	if t <= 0.001 || para.W <= 0 {
		return
	}
	c := l.color(f.Theme)
	c.A = uint8(float32(c.A)*LabelFlash.Get(f.Theme)*t + 0.5)
	// The light reaches up to LabelFlashPad past either end of the text,
	// as far as the box has room for at both, so it stays even about
	// the text and inside the box.
	pad := LabelFlashPad.Get(f.Theme)
	across := max(min(pad, x, box.W-x-para.W), 0)
	r := geom.Rc(x-across, 0, para.W+2*across, para.H)
	r.Min.X, r.Max.X, r.Max.Y = max(r.Min.X, 0), min(r.Max.X, box.W), min(r.Max.Y, box.H)
	if r.Empty() {
		return
	}
	p.RRect(r, min(pad/2, r.Size().H/2), paint.Solid(c))
}

// SizeMoved implements [gunim.SizeMover]: a label with Fades glides to
// the size of its new text.
func (l *Label) SizeMoved() geom.Size {
	if l.swap == nil {
		return geom.Size{}
	}
	return l.swap.grew
}

// Layout implements [gunim.Node].
func (l *Label) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	size := l.paragraph(f, c.Max.W).Size
	l.room = c.Max.W
	if l.Fades {
		if l.swap == nil {
			l.swap = newTextSwap()
		}
		before := l.swap.now
		size = l.swap.set(l.shown(), l.Color.Key(), size, f.Theme, false)
		if l.fading != nil || len(l.Marks) > 0 {
			if l.fading == nil {
				l.fading = new(fadeMarks)
			}
			l.fading.follow(l.swap, before, l.Text, l.Upper, l.Marks)
		}
	} else if l.swap != nil {
		l.swap, l.fading = nil, nil
	}
	return c.Constrain(size)
}

// placeX is where a paragraph para wide starts in a box w wide, by the
// label's alignment.
func (l *Label) placeX(w, para float32) float32 {
	switch l.Align {
	case text.AlignCenter:
		return (w - para) / 2
	case text.AlignEnd:
		return w - para
	case text.AlignStart:
	}
	return 0
}

// paintFade paints the text before fading out under the text now fading
// in, inside the box as it glides between their sizes. Each is set in
// the room the label was laid out in, so neither wraps afresh as the box
// glides. A NoWrap label keeps where it is scrolled sideways, and each
// text fades out where it is cut, as when it rests.
func (l *Label) paintFade(p *paint.Painter, f gunim.Frame, box geom.Size) {
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true})()
	ink := l.swap.ink(l.color(f.Theme))
	if a := l.swap.wasShown(); a > 0 {
		was := l.wasParagraph(f, l.room)
		across := l.across
		x, end := l.cut(p, f, box, was.Size.W, &across)
		var marks []text.Mark
		if l.fading != nil {
			w := &l.fading.was
			marks = runeMarks(&w.runes, f.Theme, w.text, w.upper, w.marks)
			for i := range marks {
				marks[i].Color = faded(marks[i].Color, a)
			}
		}
		was.PaintMarked(p, geom.Pt(x, 0), faded(ink, a), marks)
		end()
	}
	para := l.paragraph(f, l.room)
	if l.NoWrap {
		l.over = max(para.Size.W-box.W, 0)
	}
	// Each text is held to its own end here, and the scroll is left as
	// it is, for Paint to hold once the box rests.
	across := l.across
	x, end := l.cut(p, f, box, para.Size.W, &across)
	defer end()
	l.sel.x = x
	l.paintFlash(p, f, box, para.Size, x)
	a := l.swap.nowShown()
	marks := runeMarks(&l.marked, f.Theme, l.Text, l.Upper, l.Marks)
	for i := range marks {
		marks[i].Color = faded(marks[i].Color, a)
	}
	para.PaintMarked(p, geom.Pt(x, 0), faded(ink, a), marks)
}

// cut is where a paragraph w wide starts in the box, by the label's
// alignment. A NoWrap paragraph wider than the box starts across to the
// left of it, across held to how far it can scroll, and fades out over
// TextFade at either end it is cut, in a layer that end closes.
func (l *Label) cut(p *paint.Painter, f gunim.Frame, box geom.Size, w float32, across *float32) (x float32, end func()) {
	if !l.NoWrap {
		return l.placeX(box.W, w), func() {}
	}
	over := max(w-box.W, 0)
	*across = min(*across, over)
	if over <= 0 {
		return l.placeX(box.W, w), func() {}
	}
	fade := TextFade.Get(f.Theme)
	// Cut at either end, it fades out there over TextFade, so it reads
	// as going on rather than broken off.
	end = p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1, Clip: true,
		Fade: geom.Insets{Left: fadeFor(*across, fade), Right: fadeFor(over-*across, fade)}})
	return -*across, end
}

// sizeIn is the text's size in th: sized's, where it is set, and else Size's.
func (l *Label) sizeIn(th *theme.Live) float32 {
	if l.sized != nil {
		return l.sized(th)
	}
	return l.Size.Get(th)
}

// faceIn is the text's face in th: faced's, where it is set, and else Face's.
func (l *Label) faceIn(th *theme.Live) *text.Face {
	if l.faced != nil {
		return l.faced(th)
	}
	return faceIn(l.Face, th)
}

// color is the text's colour in th: ink's, where it is set, and else Color's.
func (l *Label) color(th *theme.Live) color.NRGBA {
	if l.ink != nil {
		return l.ink(th)
	}
	return l.Color.Get(th)
}

// Paint implements [gunim.Node]. Given more width than its text needs,
// it places the text by its alignment.
func (l *Label) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	if l.swap != nil && (l.swap.fading() || l.swap.size.Active()) {
		l.paintFade(p, f, box)
		return
	}
	para := l.paragraph(f, box.W)
	if l.NoWrap {
		l.over = max(para.Size.W-box.W, 0)
	}
	x, end := l.cut(p, f, box, para.Size.W, &l.across)
	defer end()
	l.sel.x = x
	l.paintFlash(p, f, box, para.Size, x)
	if start, end := l.Selection(); start != end {
		sel := NewSelectionShape(p, f.Theme, Selection.Get(f.Theme))
		paraSpans(para, start, end, func(r geom.Rect) { sel.Line(r.Add(geom.Pt(x, 0))) })
		sel.Done()
	}
	ink := l.color(f.Theme)
	if l.swap != nil {
		ink = l.swap.ink(ink)
	}
	para.PaintMarked(p, geom.Pt(x, 0), ink, runeMarks(&l.marked, f.Theme, l.Text, l.Upper, l.Marks))
}

// Selection returns the selected runes' range, start before end.
func (l *Label) Selection() (start, end int) {
	n := utf8.RuneCountInString(l.shown())
	return min(l.sel.caret, l.sel.anchor, n), min(max(l.sel.caret, l.sel.anchor), n)
}

// SelectedText returns the selected text, as shown.
func (l *Label) SelectedText() string {
	start, end := l.Selection()
	return string([]rune(l.shown())[start:end])
}

// Focusable implements [gunim.Focusable]: a selectable label takes
// focus from a click, so Ctrl+C reaches it.
func (l *Label) Focusable() bool { return l.Selectable }

// SkipsTab implements [gunim.TabSkipper].
func (l *Label) SkipsTab() {}

// DragHeld implements [gunim.DragHolder], so a scroll view scrolls
// while a selection is dragged past its edge.
func (l *Label) DragHeld() bool { return l.sel.held }

// Handle implements [gunim.Handler]: on a selectable label, the mouse
// selects, Ctrl+C copies and Ctrl+A selects all.
func (l *Label) Handle(e input.Event, u *gunim.UI) bool {
	if s, ok := e.(input.Scroll); ok {
		return l.scrollAcross(s, u)
	}
	if !l.Selectable {
		return false
	}
	switch e := e.(type) {
	case input.FocusLost:
		l.sel.anchor, l.sel.held = l.sel.caret, false
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		i := l.laid.p.Index(e.Pos.Sub(geom.Pt(l.sel.x, 0)))
		if e.Clicks < 2 && e.Mods.Has(input.ModShift) {
			l.sel.caret = i
		} else {
			l.sel.anchor, l.sel.caret = clickRange([]rune(l.shown()), i, e.Clicks, WordStops.Get(u.Theme()))
		}
		l.sel.held = true
	case input.PointerMove:
		if !l.sel.held {
			return false
		}
		l.sel.caret = l.laid.p.Index(e.Pos.Sub(geom.Pt(l.sel.x, 0)))
	case input.PointerUp:
		if !l.sel.held {
			return false
		}
		l.sel.held = false
	case input.KeyPress:
		if l.NoWrap && !e.Typed && e.Mods == 0 && l.keyAcross(e.Key, u) {
			return true
		}
		if e.Typed || e.Mods != input.ModControl && e.Mods != input.ModSuper {
			return false
		}
		switch start, end := l.Selection(); {
		case e.Key == input.KeyC && start != end:
			u.SetClipboard(l.SelectedText())
		case e.Key == input.KeyA:
			l.sel.anchor, l.sel.caret = 0, utf8.RuneCountInString(l.shown())
		default:
			return false
		}
	default:
		return false
	}
	u.Invalidate()
	return true
}

// scrollAcross scrolls a NoWrap label wider than its box sideways, for
// a sideways scroll or Shift with the wheel, and reports false at its
// end, or with nothing to scroll, for whatever scrolls outside.
func (l *Label) scrollAcross(e input.Scroll, u *gunim.UI) bool {
	dx := e.Delta.X
	if dx == 0 && e.Mods.Has(input.ModShift) {
		dx = e.Delta.Y
	}
	if !l.NoWrap || dx == 0 || l.over <= 0 {
		return false
	}
	to := max(0, min(l.across-dx, l.over))
	if to == l.across {
		return false
	}
	l.across = to
	u.Invalidate()
	return true
}

// keyAcross scrolls a NoWrap label sideways from the keyboard, for
// whoever reads it without a wheel: Left and Right a step, Home and End
// to either end. It reports whether the key moved it.
func (l *Label) keyAcross(k input.Key, u *gunim.UI) bool {
	const step = 40
	to := l.across
	switch k {
	case input.KeyLeft:
		to -= step
	case input.KeyRight:
		to += step
	case input.KeyHome:
		to = 0
	case input.KeyEnd:
		to = l.over
	default:
		return false
	}
	to = max(0, min(to, l.over))
	if to == l.across {
		return false
	}
	l.across = to
	u.Invalidate()
	return true
}
