package widget

import (
	"image/color"
	"slices"
	"unicode/utf8"

	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// TextMarkInk is the colour of a part of a text a [TextMark] marks and gives no colour of its own: the letters a
// search matched in a result's name, as phone search pages show them. Unset, it is [Accent], taken toward [Ink] as
// little as reads at 4.5:1 on the window's ground, a card's, a panel's and a dialog's, and on a list row's fill
// under the pointer, pressed and picked on each. The default is what the dark theme draws so.
var TextMarkInk = theme.Foreground("text.mark.ink", color.NRGBA{R: 0x74, G: 0xa9, B: 0xff, A: 0xff})

// markGrounds are the grounds a marked text stands on, and markTints the fills of a row it can stand in on them.
var (
	markGrounds = [4]theme.Token[color.NRGBA]{Background, CardFill, PanelFill, DialogFill}
	markTints   = [3]theme.Token[color.NRGBA]{RowHover, RowPress, RowSelect}
)

// markInk is the colour of a mark where the theme leaves [TextMarkInk] unset. It is kept for the colours it was
// worked out from, and worked out again only as they change.
type markInk struct {
	from [9]color.NRGBA
	out  color.NRGBA
	made bool
}

// mark is the colour of a mark with none of its own in th: [TextMarkInk] where the theme sets it, without working
// out the colour of its own, and else that colour, the two blended through a switch between themes that do and don't.
func (c *markInk) mark(th *theme.Live) color.NRGBA {
	if TextMarkInk.Share(th) >= 1 {
		return TextMarkInk.Get(th)
	}
	return TextMarkInk.GetOr(th, c.of(th))
}

// of is the mark's colour in th where the theme leaves [TextMarkInk] unset.
func (c *markInk) of(th *theme.Live) color.NRGBA {
	from := [9]color.NRGBA{Accent.Get(th), Ink.Get(th)}
	for i, g := range markGrounds {
		from[2+i] = g.Get(th)
	}
	for i, t := range markTints {
		from[6+i] = RowInk(t, th)
	}
	if c.made && c.from == from {
		return c.out
	}
	c.from, c.made = from, true
	var under [16]float64
	for i, g := range from[2:6] {
		g.A = 0xff
		under[4*i] = paint.Luminance(g)
		for k, tint := range from[6:] {
			under[4*i+1+k] = paint.Luminance(laidOver(tint, g, tint.A))
		}
	}
	c.out = readableToward(from[0], from[1], under[:])
	return c.out
}

// TextMark colours a part of a text: the bytes from Start to End of a [Label]'s Text, or of a [ListRow]'s Title,
// as the offsets [strings.Index] gives. Color is its colour, and [TextMarkInk] when unset.
//
// A mark changes only the colour. The text is shaped, broken into lines, measured and cut with "…" as it is
// without marks, so a label with marks lays out as one without, and a screen reader reads it as before; a mark is
// not read out, so a part that means something of its own needs saying in words too. A glyph that draws several
// characters, as a ligature or a letter with its accent, takes the colour of the first mark that holds any of them,
// and the "…" of a cut text takes none. An offset inside a character counts from that character's start, a mark
// past the text's end is cut at it, one that holds nothing is left out, and where marks overlap, the first in the
// list colours the part they share. Marks keep to the bytes they name when the text changes, so set them again with
// the text they are for.
type TextMark struct {
	Start, End int
	Color      theme.Token[color.NRGBA]
}

// textMarks turns marks of a text into marks of the runes it shows, and keeps them while the text and the marks
// stay the same.
type textMarks struct {
	of    string
	upper bool
	marks []TextMark
	// runes are the marks in runes of the text shown, and out the same with their colours, made again each paint.
	// from is the mark each of runes was made from.
	runes, out []text.Mark
	from       []int
	// ink is the colour of a mark with none of its own.
	ink markInk
}

// runeMarks returns marks, given in bytes of s, in runes of the text shown, made in *m, which it makes on the first
// marks: a text that never has marks keeps none, and costs nothing more.
func runeMarks(m **textMarks, th *theme.Live, s string, upper bool, marks []TextMark) []text.Mark {
	if len(marks) == 0 {
		return nil
	}
	if *m == nil {
		*m = new(textMarks)
	}
	return (*m).in(th, s, upper, marks)
}

// in returns marks, given in bytes of s, in runes of the text shown, which is s in capitals where upper is set, each
// in its colour in th, or nil for none. Its result holds until the next call.
func (m *textMarks) in(th *theme.Live, s string, upper bool, marks []TextMark) []text.Mark {
	if len(marks) == 0 {
		return nil
	}
	if m.of != s || m.upper != upper || !slices.EqualFunc(m.marks, marks, sameMark) {
		m.of, m.upper, m.marks = s, upper, append(m.marks[:0], marks...)
		m.runes, m.from = m.runes[:0], m.from[:0]
		for i, k := range marks {
			start, end := markRune(s, k.Start, upper), markRune(s, k.End, upper)
			if start < end {
				m.runes, m.from = append(m.runes, text.Mark{Start: start, End: end}), append(m.from, i)
			}
		}
	}
	m.out = append(m.out[:0], m.runes...)
	for i, k := range m.from {
		if ink := marks[k].Color; ink.Key() != "" {
			m.out[i].Color = ink.Get(th)
		} else {
			m.out[i].Color = m.ink.mark(th)
		}
	}
	return m.out
}

// sameMark reports whether a and b mark the same bytes in the same colour.
func sameMark(a, b TextMark) bool {
	return a.Start == b.Start && a.End == b.End && a.Color.Key() == b.Color.Key()
}

// fadeMarks keeps the marks of a fading label's two texts: the text it shows, and the text before, fading out.
type fadeMarks struct {
	now, was textAndMarks
}

// textAndMarks is a text and its marks, as a label had them, and the marks in runes of the text shown.
type textAndMarks struct {
	text  string
	upper bool
	marks []TextMark
	runes *textMarks
}

// follow keeps the marks along with s, whose text shown was before at the layout before: when s took a new text
// and the one it showed fades out, the marks shown go with it. The marks shown are then marks of words.
func (m *fadeMarks) follow(s *textSwap, before, words string, upper bool, marks []TextMark) {
	if s.now != before && s.was == before {
		m.was, m.now = m.now, m.was
	}
	m.now.text, m.now.upper, m.now.marks = words, upper, append(m.now.marks[:0], marks...)
}

// markRune is the rune of the text shown that byte b of s starts: b held to s, and moved back to the start of the
// character it falls in. Where upper is set, the text shown is s in capitals, which can hold more runes than s, as
// "ß" shows as "SS".
func markRune(s string, b int, upper bool) int {
	b = min(max(b, 0), len(s))
	for b > 0 && b < len(s) && !utf8.RuneStart(s[b]) {
		b--
	}
	if upper {
		return utf8.RuneCountInString(text.Upper(s[:b]))
	}
	return utf8.RuneCountInString(s[:b])
}
