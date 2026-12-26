package markdown

import (
	"image/color"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// Density is how much room a view gives what it shows.
type Density uint8

const (
	// Compact suits a message in a chat, a note in a card and other short text among an app's widgets: its lines and its
	// blocks sit close, and its headings are little larger than its text.
	Compact Density = iota
	// Document suits a file read by itself, such as a README or a plan. It has the rhythm of GitHub's documents: open
	// lines, clear room round each block and more over a heading than under it, headings on a scale of their own with a
	// line under the two largest, quieter quotes, and tables with a tint on every second row.
	Document
)

// The view's lengths. Those called Number are in ems, parts of the text's size, so they follow [widget.TextSize] and the
// user's text size. A pair of them is for the two densities.
var (
	// LineHeight and CompactLineHeight are a line of text's height, CodeLineHeight a line's in a block of code, and
	// HeadingLineHeight a heading's, against the size each is set in.
	LineHeight        = theme.Number("markdown.line.height", 1.5)
	CompactLineHeight = theme.Number("markdown.compact.line.height", 1.4)
	CodeLineHeight    = theme.Number("markdown.code.line.height", 1.45)
	HeadingLineHeight = theme.Number("markdown.heading.line.height", 1.25)
	// BlockGap and CompactBlockGap are the room between two blocks, HeadingAbove and HeadingBelow the room round a
	// heading, and ItemGap the room between the items of a tight list. Where two blocks ask for different room, they get
	// the larger.
	BlockGap            = theme.Number("markdown.gap", 1)
	CompactBlockGap     = theme.Number("markdown.compact.gap", 0.6)
	HeadingAbove        = theme.Number("markdown.heading.above", 1.5)
	CompactHeadingAbove = theme.Number("markdown.compact.heading.above", 1)
	HeadingBelow        = theme.Number("markdown.heading.below", 1)
	CompactHeadingBelow = theme.Number("markdown.compact.heading.below", 0.4)
	ItemGap             = theme.Number("markdown.item.gap", 0.25)
	// HeadingSizes and CompactHeadingSizes are the sizes of the six levels of heading.
	HeadingSizes        = theme.Choice("markdown.heading.sizes", [6]float32{2, 1.5, 1.25, 1, 0.875, 0.85})
	CompactHeadingSizes = theme.Choice("markdown.compact.heading.sizes", [6]float32{1.45, 1.25, 1.1, 1, 1, 1})
	// HeadingPad is the room between the two largest headings and the line under them, against their own size, and
	// HeadingRuleWidth how thick the line is, in pixels.
	HeadingPad       = theme.Number("markdown.heading.pad", 0.3)
	HeadingRuleWidth = theme.Length("markdown.heading.rule.width", 1)
	// ListIndent and CompactListIndent are how far a list's text stands in from the text round it.
	ListIndent        = theme.Number("markdown.list.indent", 2)
	CompactListIndent = theme.Number("markdown.compact.list.indent", 1.6)
	// CodeScale sizes code in a document, against the text round it; compact text takes [widget.InlineCodeScale]. CodePad
	// and CompactCodePad are the room round a block of code, CodeRadius rounds it, and ChipReach is how far the chip
	// behind a document's inline code reaches over and under its letters, against the code's size.
	CodeScale      = theme.Number("markdown.code.scale", 0.85)
	CodePad        = theme.Number("markdown.code.pad", 1)
	CompactCodePad = theme.Number("markdown.compact.code.pad", 0.6)
	CodeRadius     = theme.Length("markdown.code.radius", 6)
	ChipReach      = theme.Number("markdown.chip.reach", 0.2)
	// QuoteBarWidth is how wide the bar beside a document's quote or alert is, and RuleHeight how thick a document's
	// rule is. Compact text draws them 3 pixels and 1 pixel thick.
	QuoteBarWidth = theme.Number("markdown.quote.bar.width", 0.25)
	RuleHeight    = theme.Number("markdown.rule.height", 0.25)
	// CellPadX and CellPadY are the room in a cell of a document's table, beside its text and over and under it.
	CellPadX = theme.Number("markdown.table.pad.x", 0.8125)
	CellPadY = theme.Number("markdown.table.pad.y", 0.375)
	// CompactCellPadX and CompactCellPadY are the same for compact text's table.
	CompactCellPadX = theme.Number("markdown.compact.table.pad.x", 0.5)
	CompactCellPadY = theme.Number("markdown.compact.table.pad.y", 0.375)
	// NoteSize sizes the footnotes.
	NoteSize = theme.Number("markdown.note.size", 0.8)
)

// The view's colours. The rest are the package widget's, as [widget.Ink], [widget.LinkInk], [widget.CodeFill] and
// [widget.QuoteBar]. Each of these but MarkFill follows one of them until a theme sets it, so a view suits any theme.
var (
	// QuietInk is the ink of quotes, footnotes and the smallest heading in a document. Unset, it is [widget.CaptionInk].
	QuietInk = theme.Foreground("markdown.quiet.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	// HeadingRule is the line under a document's two largest headings. Unset, it is [widget.DividerInk].
	HeadingRule = theme.Color("markdown.heading.rule", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// TableStripe tints every second row of a document's table. Unset, it is [widget.CodeFill] at half its
	// strength.
	TableStripe = theme.Color("markdown.table.stripe", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x09})
	// AlertNote, AlertTip, AlertImportant, AlertWarning and AlertCaution are the bar and the title of each kind of alert.
	// Unset, they are [widget.Accent], [widget.ToastSuccessInk], [widget.SyntaxKeyword], [widget.ToastWarningInk] and
	// [widget.ToastErrorInk].
	AlertNote      = theme.Color("markdown.alert.note", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	AlertTip       = theme.Color("markdown.alert.tip", color.NRGBA{R: 0x4c, G: 0xc3, B: 0x8a, A: 0xff})
	AlertImportant = theme.Color("markdown.alert.important", color.NRGBA{R: 0xc6, G: 0x78, B: 0xdd, A: 0xff})
	AlertWarning   = theme.Color("markdown.alert.warning", color.NRGBA{R: 0xe8, G: 0xb3, B: 0x4a, A: 0xff})
	AlertCaution   = theme.Color("markdown.alert.caution", color.NRGBA{R: 0xff, G: 0x6b, B: 0x66, A: 0xff})
	// MarkFill is behind words in a <mark>: a marker pen's yellow, thin enough for light ink and for dark.
	MarkFill = theme.Color("markdown.mark.fill", color.NRGBA{R: 0xff, G: 0xd3, B: 0x3d, A: 0x44})
)

// color returns the colour of an alert's bar and title in th.
func (a alert) color(th *theme.Live) color.NRGBA {
	switch a {
	case tipAlert:
		return AlertTip.GetOr(th, widget.ToastSuccessInk.Get(th))
	case importantAlert:
		return AlertImportant.GetOr(th, widget.SyntaxKeyword.Get(th))
	case warningAlert:
		return AlertWarning.GetOr(th, widget.ToastWarningInk.Get(th))
	case cautionAlert:
		return AlertCaution.GetOr(th, widget.ToastErrorInk.Get(th))
	case noAlert, noteAlert:
	}
	return AlertNote.GetOr(th, widget.Accent.Get(th))
}

// metrics is what the theme says of the sizes in a view, in logical pixels. Two that are equal lay a document out the
// same.
type metrics struct {
	doc bool
	// size is the text's size, code the code's, and scale the device's pixels to a logical pixel.
	size, code, scale float32
	// line, codeLine and headLine are heights of lines, against the size of their text.
	line, codeLine, headLine           float32
	gap, above, below, item            float32
	heads                              [6]float32
	headPad, headRule                  float32
	indent, codePad, codeRadius, reach float32
	bar, rule, cellX, cellY, note      float32
	chip                               geom.Insets
}

func metricsOf(d Density, th *theme.Live, scale float32) metrics {
	m := metrics{doc: d == Document, size: widget.TextSize.Get(th), scale: scale}
	if m.scale <= 0 {
		m.scale = 1
	}
	// em returns a token in ems as pixels: the document's, or the compact one.
	em := func(doc, compact theme.Token[float32]) float32 {
		if m.doc {
			return doc.Get(th) * m.size
		}
		return compact.Get(th) * m.size
	}
	m.line, m.codeLine, m.headLine = LineHeight.Get(th), CodeLineHeight.Get(th), HeadingLineHeight.Get(th)
	m.gap, m.above, m.below = em(BlockGap, CompactBlockGap), em(HeadingAbove, CompactHeadingAbove), em(HeadingBelow, CompactHeadingBelow)
	m.item, m.note = em(ItemGap, ItemGap), em(NoteSize, NoteSize)
	m.indent, m.codePad = em(ListIndent, CompactListIndent), em(CodePad, CompactCodePad)
	m.cellX, m.cellY = em(CellPadX, CompactCellPadX), em(CellPadY, CompactCellPadY)
	m.codeRadius, m.chip = CodeRadius.Get(th), widget.InlineCodePadding.Get(th)
	if m.doc {
		m.code, m.heads = em(CodeScale, CodeScale), HeadingSizes.Get(th)
		m.headPad, m.headRule, m.reach = HeadingPad.Get(th), HeadingRuleWidth.Get(th), ChipReach.Get(th)
		m.bar, m.rule = em(QuoteBarWidth, QuoteBarWidth), em(RuleHeight, RuleHeight)
		return m
	}
	m.line, m.code, m.heads = CompactLineHeight.Get(th), em(widget.InlineCodeScale, widget.InlineCodeScale), CompactHeadingSizes.Get(th)
	m.bar, m.rule = 3, 1
	return m
}

// height returns a line's height for text of size, k times it, in whole device pixels.
func (m metrics) height(size, k float32) float32 {
	return roundTo(size*k, m.scale)
}
