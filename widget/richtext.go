package widget

import (
	"image/color"
	"slices"
	"strings"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// RichSpan is a piece of a [RichText] in a style of its own.
type RichSpan struct {
	Text string
	// Icon shows beside the text, as tall as the text and in its colour: before it, or after it with IconAfter,
	// as an external link's mark is read after the words. A span with an icon and no text shows the icon alone.
	// The icon wraps with the word it touches, and is part of the span's link.
	Icon      *icon.Icon
	IconAfter bool
	// Face, Size and Ink default to the theme's [Font], [TextSize] and
	// [Ink], and to [LinkInk] for a link.
	Face theme.Token[*text.Face]
	Size theme.Token[float32]
	Ink  theme.Token[color.NRGBA]
	// Code sets the span as inline code: in [MonoFont] at [InlineCodeScale] of the text's size where Face and Size
	// are unset, on a chip of [InlineCodePadding], kept on one line. [CodeChip] draws the chip.
	Code bool
	// Mark, when set, colours the span's background.
	Mark      theme.Token[color.NRGBA]
	Underline bool
	// OnClick makes the span a link. It runs on the UI goroutine when the
	// span is clicked; a non-nil result is sent as the text's intent.
	OnClick func(u *gunim.UI) gunim.Intent
	// Visited shows a link in [LinkVisited], for one the program knows was followed.
	Visited bool
}

// RichText is text in several styles, wrapped to the width it is given:
// bold within a sentence, a word in code, a link.
//
// A link lightens to [LinkHover] under the pointer as its underline
// fades in, and darkens to [LinkPress] while pressed, on [Quick]; it
// fades back on [Settle].
type RichText struct {
	Spans []RichSpan
	Align text.Align
	// LineHeight is each line's height in logical pixels, as in
	// [text.Style]. Zero means the tallest span's own spacing, scaled by
	// LineScale.
	LineHeight float32
	// LineScale scales the lines' own spacing where LineHeight is zero.
	// Zero means 1.
	LineScale float32

	// Group steps the springs that light its links.
	anim.Group

	laid text.SpanParagraph
	// key is the spans and style laid out, and next the spans built for this frame, kept to be built into again.
	key, next []text.Span
	style     text.Style
	width     float32
	// fonts tells when the fonts change what it was laid out as.
	fonts text.Stamp
	// from holds the index in Spans of each span laid out, and icon whether that span is the icon's box.
	from []int
	icon []bool
	// hot is the link under the pointer, or -1, lit by lit; was is the link it left, fading by fade. pressed is
	// the link pressed, held down by press.
	hot, was, pressed int
	lit, fade, press  *anim.Float
	click             Clicker
}

// NewRichText returns text made of spans.
func NewRichText(spans ...RichSpan) *RichText {
	r := &RichText{Spans: spans, hot: -1, was: -1, pressed: -1, lit: anim.NewFloat(0), fade: anim.NewFloat(0),
		press: anim.NewFloat(0)}
	r.Add(r.lit, r.fade, r.press)
	return r
}

// spanSize is s's text size in th.
func spanSize(s RichSpan, th *theme.Live) float32 {
	switch {
	case s.Size.Key() != "":
		return s.Size.Get(th)
	case s.Code:
		return TextSize.Get(th) * InlineCodeScale.Get(th)
	}
	return TextSize.Get(th)
}

// paragraph returns the spans laid out width wide in f. It builds the spans into a list it keeps, and lays them out
// again only when they, the style, the width or the fonts change.
func (r *RichText) paragraph(f gunim.Frame, width float32) text.SpanParagraph {
	th := f.Theme
	spans := r.next[:0]
	r.from, r.icon = r.from[:0], r.icon[:0]
	box := func(i int, s RichSpan, face *text.Face, size float32) {
		w := size
		if s.Text != "" {
			w += IconGap.Get(th)
		}
		spans = append(spans, text.Span{Face: face, Size: size, Box: w})
		r.from, r.icon = append(r.from, i), append(r.icon, true)
	}
	for i, s := range r.Spans {
		size := spanSize(s, th)
		face := faceIn(s.Face, th)
		if s.Code && s.Face.Key() == "" {
			face = MonoFont.Get(th)
		}
		if s.Icon != nil && !s.IconAfter {
			box(i, s, face, size)
		}
		if s.Text != "" || s.Icon == nil {
			ts := text.Span{Text: s.Text, Face: face, Size: size}
			if s.Code {
				ts.Pad, ts.NoWrap = InlineCodePadding.Get(th), true
			}
			spans = append(spans, ts)
			r.from, r.icon = append(r.from, i), append(r.icon, false)
		}
		if s.Icon != nil && s.IconAfter {
			box(i, s, face, size)
		}
	}
	r.next = spans
	// The spans carry their own sizes; the style holds the lines' spacing and the frame's scale.
	st := f.TextStyle(0)
	st.Align, st.LineHeight, st.LineScale = r.Align, r.LineHeight, r.LineScale
	if r.fonts.Moved() || !slices.Equal(spans, r.key) || st != r.style || width != r.width {
		r.key, r.next, r.style, r.width = spans, r.key, st, width
		r.laid = text.LayoutSpans(spans, st, width)
	}
	return r.laid
}

// Layout implements [gunim.Node].
func (r *RichText) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(r.paragraph(f, c.Max.W).Size)
}

// span returns the index in Spans of a piece laid out, whether the piece is an icon, and false for a piece of
// no span.
func (r *RichText) span(pc text.Piece) (i int, isIcon, ok bool) {
	if pc.Span < 0 || pc.Span >= len(r.from) || r.from[pc.Span] >= len(r.Spans) {
		return 0, false, false
	}
	return r.from[pc.Span], r.icon[pc.Span], true
}

// lightOf returns how lit link i is, under the pointer, and how pressed, each from 0 to 1.
func (r *RichText) lightOf(i int) (lit, press float32) {
	switch i {
	case r.hot:
		lit = r.lit.Value()
	case r.was:
		lit = r.fade.Value()
	}
	if i == r.pressed {
		press = r.press.Value()
	}
	return min(max(lit, 0), 1), min(max(press, 0), 1)
}

// Paint implements [gunim.Node].
func (r *RichText) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	th := f.Theme
	laid := r.paragraph(f, box.W)
	// The springs only fade the links' inks and underlines, so the text stays on whole pixels.
	defer p.Still()()
	// Lines the clips hide are left out, with a line's room kept above
	// and below for strokes past the box.
	shown, cull := p.Visible()
	for _, l := range laid.Lines {
		if cull && (l.Top+2*l.Height < shown.Min.Y || l.Top-l.Height > shown.Max.Y) {
			continue
		}
		r.paintChips(p, th, l.Pieces)
		for _, pc := range l.Pieces {
			i, isIcon, ok := r.span(pc)
			if !ok {
				continue
			}
			s := r.Spans[i]
			ink := Ink.Get(th)
			var lit, press float32
			if s.OnClick != nil {
				lit, press = r.lightOf(i)
				ink = LinkColor(th, s.Visited, lit, press)
			}
			if s.Ink.Key() != "" {
				ink = s.Ink.Get(th)
			}
			if s.Mark.Key() != "" {
				p.RRect(geom.Rc(pc.At.X, pc.At.Y, pc.Run.Advance, pc.Run.Height()), 2, paint.Solid(s.Mark.Get(th)))
			}
			if isIcon {
				size, x := pc.Run.Size, pc.At.X
				if s.IconAfter && s.Text != "" {
					x += IconGap.Get(th)
				}
				drawIcon(p, th, s.Icon, geom.Rc(x, pc.At.Y+(pc.Run.Height()-size)/2, size, size), ink, 1)
				continue
			}
			pc.Run.Paint(p, pc.At, ink)
			under := LinkUnderlineAlpha.Get(th) * max(lit, press)
			if s.Underline {
				under = 1
			}
			LinkUnderline(p, th, pc.At.X, pc.At.Y+pc.Run.Ascent, pc.Run.Advance, ink, under)
		}
	}
}

// paintChips draws the chip behind each run of a code span's pieces on a line, one rounded rectangle a run.
func (r *RichText) paintChips(p *paint.Painter, th *theme.Live, pieces []text.Piece) {
	for k := 0; k < len(pieces); {
		pc := pieces[k]
		n := k + 1
		for n < len(pieces) && pieces[n].Span == pc.Span {
			n++
		}
		if i, isIcon, ok := r.span(pc); ok && !isIcon && r.Spans[i].Code {
			last := pieces[n-1]
			x0, x1 := pc.At.X-pc.Lead, last.At.X+last.Run.Advance+last.Trail
			CodeChip(p, th, geom.Rc(x0, pc.At.Y, x1-x0, pc.Run.Height()))
		}
		k = n
	}
}

// linkAt returns the link span under pt, or -1.
func (r *RichText) linkAt(pt geom.Point) int {
	for _, l := range r.laid.Lines {
		for _, pc := range l.Pieces {
			if i, _, ok := r.span(pc); ok && r.Spans[i].OnClick != nil &&
				geom.Rc(pc.At.X, pc.At.Y, pc.Run.Advance, pc.Run.Height()).Contains(pt) {
				return i
			}
		}
	}
	return -1
}

// Cursor implements [gunim.CursorShaper]: a hand over a link.
func (r *RichText) Cursor(pt geom.Point) input.Cursor {
	if r.linkAt(pt) >= 0 {
		return input.CursorHand
	}
	return input.CursorArrow
}

// light lights link at, or none for -1, as the pointer comes over it: the link it leaves fades out as at lights.
func (r *RichText) light(at int, u *gunim.UI) {
	if at == r.hot {
		return
	}
	th := u.Theme()
	from := float32(0)
	if at >= 0 && at == r.was {
		from = r.fade.Value()
	}
	if r.hot >= 0 {
		r.was = r.hot
		r.fade.Jump(r.lit.Value())
		r.fade.Animate(0, Settle.Get(th))
	}
	r.hot = at
	r.lit.Jump(from)
	if at >= 0 {
		r.lit.Animate(1, Quick.Get(th))
	}
	u.Invalidate()
}

// Handle implements [gunim.Handler]: a click on a link sends it.
func (r *RichText) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerMove:
		r.light(r.linkAt(e.Pos), u)
	case input.PointerLeave:
		r.light(-1, u)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		if at := r.linkAt(e.Pos); at >= 0 {
			r.click.Press(e, at)
			if at != r.pressed {
				r.press.Jump(0)
			}
			r.pressed = at
			r.press.Animate(1, Quick.Get(u.Theme()))
			return true
		}
	case input.PointerUp:
		if r.pressed >= 0 {
			r.press.Animate(0, Settle.Get(u.Theme()))
		}
		// A click follows the link it lets go on, the one it pressed.
		if at := r.linkAt(e.Pos); r.click.Release(e, at) {
			send(u, r, r.Spans[at].OnClick(u))
			return true
		}
	}
	return false
}

// Access implements [gunim.Accessible]: the text, read as a label. An icon shown without text, as a link, is read
// by its name.
func (r *RichText) Access() access.Info {
	var b strings.Builder
	for _, s := range r.Spans {
		if s.Text == "" && s.Icon != nil && s.OnClick != nil {
			b.WriteString(iconName(s.Icon))
			continue
		}
		b.WriteString(s.Text)
	}
	return access.Info{Role: access.RoleLabel, Name: b.String()}
}
