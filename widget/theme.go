package widget

import (
	"image/color"
	"math"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Tokens shared by every widget. Their defaults make the dark theme.
var (
	// Ink is the colour of text.
	Ink = theme.Foreground("ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// Accent marks focus and selection.
	Accent = theme.Color("accent", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// TextSize is the body text size.
	TextSize = theme.FontSize("text.size", 14)
	// Font is the face text is set in, MediumFont the face for text a design sets at weight 500, such as labels,
	// buttons and chosen items, BoldFont the face for strong text, ItalicFont and BoldItalicFont the faces for
	// emphasis, and MonoFont the face for code and logs. They default to Inter, at its regular, medium and semibold
	// weights, upright and italic, and to DejaVu Sans Mono, all built into the program. Each is parsed the first time
	// it is used.
	Font           = theme.LazyChoice("text.font", text.Default)
	MediumFont     = theme.LazyChoice("text.font.medium", text.InterMedium)
	BoldFont       = theme.LazyChoice("text.font.bold", text.InterSemiBold)
	ItalicFont     = theme.LazyChoice("text.font.italic", text.InterItalic)
	BoldItalicFont = theme.LazyChoice("text.font.bold.italic", text.InterSemiBoldItalic)
	MonoFont       = theme.LazyChoice("text.font.mono", text.DejaVuSansMono)
	// CodeFill is the fill behind code in text, and QuoteBar the bar beside a quote.
	CodeFill = theme.Color("text.code.fill", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x12})
	// InlineCodeEdge is the line inside the chip behind inline code, InlineCodeEdgeWidth wide, and InlineCodeRadius rounds the
	// chip. InlineCodePadding's Left and Right are room beside the code, in its line; its Top and Bottom are how far
	// the chip reaches past the code's letters, taking no room. InlineCodeScale sizes inline code against the text
	// round it, for a monospace face that looks larger than the text's at one size.
	InlineCodeEdge      = theme.Color("text.code.edge", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x14})
	InlineCodeEdgeWidth = theme.Length("text.code.edge.width", 1)
	InlineCodeRadius    = theme.Length("text.code.radius", 4)
	InlineCodePadding   = theme.Insets("text.code.padding", geom.Insets{Top: 1, Right: 5, Bottom: 1, Left: 5})
	InlineCodeScale     = theme.Number("text.code.scale", 0.92)
	QuoteBar            = theme.Color("text.quote.bar", color.NRGBA{R: 0x4a, G: 0x50, B: 0x60, A: 0xff})

	// Quick is the motion for direct feedback: hover, press, focus.
	Quick = theme.Spring("motion.quick", anim.Snappy)
	// Settle is the motion for things coming to rest or going away.
	Settle = theme.Spring("motion.settle", anim.Gentle)
	// Bounce is the motion for things arriving, with a visible
	// overshoot.
	Bounce = theme.Spring("motion.bounce", anim.Bouncy)
	// RingFade is the motion of a focus ring fading in and out: short,
	// so a Tab shows one ring at a time.
	RingFade = theme.Spring("motion.ring", anim.Spring{Response: 0.12, Damping: 1})
)

// Button tokens.
var (
	ButtonFill  = theme.Color("button.fill", color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff})
	ButtonHover = theme.Color("button.hover", color.NRGBA{R: 0x3d, G: 0x45, B: 0x58, A: 0xff})
	// ButtonPrimaryFill and ButtonDangerFill fill a primary button and a
	// dangerous one, lighter under the pointer, with ButtonStrongInk on
	// them.
	ButtonPrimaryFill  = theme.Color("button.primary", color.NRGBA{R: 0x3a, G: 0x6f, B: 0xd8, A: 0xff})
	ButtonPrimaryHover = theme.Color("button.primary.hover", color.NRGBA{R: 0x4d, G: 0x82, B: 0xe8, A: 0xff})
	ButtonDangerFill   = theme.Color("button.danger", color.NRGBA{R: 0xc2, G: 0x3f, B: 0x38, A: 0xff})
	// Lit under the pointer or a finger, a danger button darkens, so white on it reads at 4.5:1 or more.
	ButtonDangerHover = theme.Color("button.danger.hover", color.NRGBA{R: 0xb3, G: 0x36, B: 0x2f, A: 0xff})
	ButtonStrongInk   = theme.Foreground("button.strong.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// ButtonPrimaryInk is the ink on a primary button, for a theme that
	// wants it apart from a dangerous one's.
	ButtonPrimaryInk = theme.Foreground("button.primary.ink", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// ButtonInk is the ink on a plain button where a theme sets it, as a contrast theme does, and else [Ink].
	ButtonInk = theme.Foreground("button.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// ButtonShadow is the shadow a button casts down and to the right,
	// as a theme drawn in the old boxes of a text screen has. Clear, as
	// it is unless a theme sets it, casts none.
	ButtonShadow  = theme.Color("button.shadow", color.NRGBA{})
	ButtonRadius  = theme.Length("button.radius", 8)
	ButtonPadding = theme.Length("button.padding", 16)
	ButtonHeight  = theme.TextRow("button.height", 36)
	// ButtonSquash is how far a press shrinks the button, as a fraction
	// of its size.
	ButtonSquash = theme.Length("button.squash", 0.035)
	// ButtonFont is the face of a button's label. Unset, it is [MediumFont], or [Font] where a theme sets Font and
	// leaves MediumFont, so a theme that picks another family keeps its buttons in it.
	ButtonFont = theme.Choice[*text.Face]("button.font", nil)
	// ButtonEdge, ButtonPrimaryEdge and ButtonDangerEdge ring a plain, a primary and a dangerous button inside its
	// edge, ButtonEdgeWidth wide, as CSS's box-shadow: inset 0 0 0 1px does. They are clear unless a theme sets them.
	// A ghost button's ring comes and goes with its fill.
	ButtonEdge        = theme.Color("button.edge", color.NRGBA{})
	ButtonPrimaryEdge = theme.Color("button.primary.edge", color.NRGBA{})
	ButtonDangerEdge  = theme.Color("button.danger.edge", color.NRGBA{})
	ButtonEdgeWidth   = theme.Length("button.edge.width", 1)
	// ButtonGap is the room between a button's icon and its label. While a theme leaves it unset, it follows
	// [IconGap], whose default, 6, it shares.
	ButtonGap = theme.Length("button.gap", 6)
	// ButtonSmallHeight, ButtonSmallPadding, ButtonSmallRadius and ButtonSmallIcon are the height, the room at the
	// ends, the corners and the icon's size of a [Button] with Small set.
	ButtonSmallHeight  = theme.TextRow("button.small.height", 28)
	ButtonSmallPadding = theme.Length("button.small.padding", 10)
	ButtonSmallRadius  = theme.Length("button.small.radius", 7)
	ButtonSmallIcon    = theme.Length("button.small.icon", 14)
	// ButtonChevron colours the chevron at the end of a [Button] with Chevron, as a [MenuButton] has, where a theme
	// sets it. Unset, the chevron takes the label's ink 40% of the way to the button's fill: quieter than the words,
	// so they lead, and readable on any theme's colours.
	ButtonChevron = theme.Foreground("button.chevron", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	// ButtonChevronGap is the room between a button's label and its chevron's slot.
	ButtonChevronGap = theme.Length("button.chevron.gap", 10)
	// ButtonIconInk colours the icon of a plain button that shows an icon alone and no fill at rest, as an
	// [IconButton], a toolbar's button and a [MenuButton] with an icon alone do, while it rests. Unset, it is the
	// button's ink at 70% of its strength, so the icon brightens as the pointer comes over it.
	ButtonIconInk = theme.Foreground("button.icon.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xb3})
	// ButtonIconHover colours a plain button's icon under the pointer, held, or while its menu shows. Unset, it is
	// the label's ink.
	ButtonIconHover = theme.Foreground("button.icon.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// ButtonDangerIcon colours the icon of a [ButtonDanger] button that shows an icon alone and no fill at rest, as a
	// danger [IconButton] does, while it rests. Under the pointer the button fills with [ButtonDangerHover], and the
	// icon glides to [ButtonStrongInk] on it, as on a filled danger button. Unset, it is [ButtonQuietInk], the red a
	// theme draws danger's words in on its own grounds.
	ButtonDangerIcon = theme.Foreground("button.danger.icon", color.NRGBA{R: 0xef, G: 0x6b, B: 0x62, A: 0xff})
	// ButtonActiveInk colours the label, the icon and the chevron of a button with Active set. Unset, it is [Accent]
	// taken toward [Ink] as little as reads at 4.5:1 on the active fill and its hover, over the window's, a card's, a
	// toolbar's, a panel's and a dialog's fill. The default is what the dark theme draws so.
	ButtonActiveInk = theme.Foreground("button.active.ink", color.NRGBA{R: 0x88, G: 0xb6, B: 0xfe, A: 0xff})
	// ButtonActiveFill and ButtonActiveHover fill a plain button with Active set, at rest and under the pointer, and
	// ButtonActiveEdge rings it inside its edge. Unset, they are [Accent] at 14%, 22% and 55%. A toolbar's button
	// lights by its fill alone, on as at rest.
	ButtonActiveFill  = theme.Color("button.active", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
	ButtonActiveHover = theme.Color("button.active.hover", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x38})
	ButtonActiveEdge  = theme.Color("button.active.edge", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x8c})
	// ButtonQuietFill, ButtonQuietHover, ButtonQuietInk and ButtonQuietEdge are the fill, the fill under the pointer,
	// the ink and the ring of a [ButtonQuietDanger] button: red words and a red ring on a faint red, which fills in
	// more under the pointer.
	ButtonQuietFill  = theme.Color("button.quiet", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0x14})
	ButtonQuietHover = theme.Color("button.quiet.hover", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0x30})
	ButtonQuietInk   = theme.Foreground("button.quiet.ink", color.NRGBA{R: 0xf3, G: 0x8f, B: 0x88, A: 0xff})
	ButtonQuietEdge  = theme.Color("button.quiet.edge", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0x59})
)

// Dialog tokens.
var (
	DialogFill   = theme.Color("dialog.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	DialogBorder = theme.Color("dialog.border", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// DialogBorderLines is how many lines the rule round a dialog has:
	// 2 draws a double rule, as a text screen's double-line box does.
	DialogBorderLines = theme.Number("dialog.border.lines", 1)
	// DialogShadow is the colour of the shadow a floating part casts, such as a toast or a row lifted to move.
	DialogShadow = theme.Color("dialog.shadow", color.NRGBA{A: 0x80})
	// DialogShadows are the shadows a dialog casts, the first on top, as CSS lists them: a tight one that sets
	// the panel's edge off, and a wide soft one that lifts it off the page. A theme sets none for a flat look.
	// Where a theme sets DialogShadow and leaves DialogShadows, a dialog casts these in DialogShadow's colour,
	// each as much fainter as that colour is than its default. They glide on a theme switch, as [ToastShadows] do.
	DialogShadows = theme.Blended("dialog.shadows", []paint.Shadow{
		{Offset: geom.Pt(0, 2), Blur: 6, Color: color.NRGBA{A: 0x4d}},
		{Offset: geom.Pt(0, 16), Blur: 48, Color: color.NRGBA{A: 0x80}},
	}, mixShadows)
	Scrim = theme.Color("dialog.scrim", color.NRGBA{A: 0x66})
	// DialogProblem colours what stands in the way of confirming a dialog.
	DialogProblem = theme.Color("dialog.problem", color.NRGBA{R: 0xff, G: 0x8a, B: 0x80, A: 0xff})
	// DialogDangerInk colours the icon of a danger dialog, and DialogDangerTint the tile it stands on,
	// DialogMarkSize wide and high with DialogMarkRadius corners. Where a theme leaves DialogDangerTint unset, it is
	// DialogDangerInk, faint.
	DialogDangerInk  = theme.Color("dialog.danger", color.NRGBA{R: 0xe5, G: 0x5a, B: 0x52, A: 0xff})
	DialogDangerTint = theme.Color("dialog.danger.tint", color.NRGBA{R: 0xe5, G: 0x5a, B: 0x52, A: 0x24})
	DialogMarkSize   = theme.Length("dialog.mark.size", 28)
	DialogMarkRadius = theme.Length("dialog.mark.radius", 8)
	DialogRadius     = theme.Length("dialog.radius", 14)
	DialogPadding    = theme.Length("dialog.padding", 20)
	// DialogTitleFont and DialogTitleSize set the title in a dialog's header. Unset, the font is [BoldFont], or
	// [Font] where a theme sets Font and leaves BoldFont.
	DialogTitleFont = theme.Choice[*text.Face]("dialog.title.font", nil)
	DialogTitleSize = theme.FontSize("dialog.title.size", 15)
	// DialogBodyGap is the room between a dialog's header and its body.
	DialogBodyGap = theme.Length("dialog.body.gap", 6)
	// DialogProblemIcon is the size of the alert icon before what stands in the way of confirming a dialog.
	DialogProblemIcon = theme.Length("dialog.problem.icon", 14)
	// DialogProblemSize is the size of the words that say what stands in the way of confirming a dialog, a little
	// under the body's, so the form above them leads. Unset, it is [FieldErrorSize], the size a
	// field's own problem shows at.
	DialogProblemSize = theme.FontSize("dialog.problem.size", 0)
	// DialogGrow is the scale a dialog grows from as it arrives, and shrinks to as it goes.
	DialogGrow  = theme.Number("dialog.grow", 0.94)
	DialogWidth = theme.Length("dialog.width", 420)
	// DialogHeight is a dialog's height until its first layout, which
	// sizes it to its title bar, body and buttons.
	DialogHeight = theme.Length("dialog.height", 200)
	DialogGap    = theme.Length("dialog.gap", 10)
	// DialogMargin is the room a dialog leaves around itself when its
	// body is taller than the window.
	DialogMargin = theme.Length("dialog.margin", 48)
	// DialogBackdrop is how far the scrim blurs what is behind it, as a
	// blur's standard deviation: a touch, so the window behind stays
	// readable.
	DialogBackdrop = theme.Length("dialog.backdrop", 2)
)

// List tokens.
var (
	// ListSpacing is the gap between rows.
	ListSpacing = theme.Length("list.spacing", 6)
	// ListSelected fills the rows a [List] shows as picked. Unset, it is [RowSelect].
	ListSelected = theme.Color("list.selected", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x24})
)

// setOr returns t's value where a theme sets it, and else v: for a token that takes over from a value worked out
// from others, such as a pill's colour that is the accent until a theme says otherwise. Through a theme switch it
// glides between the two, as [theme.Token.GetOr] does.
func setOr[T any](t theme.Token[T], th *theme.Live, v T) T { return t.GetOr(th, v) }

// inkOr returns t in th where th sets it, and else [Ink], for text on a fill that only some themes make strong.
func inkOr(t theme.Token[color.NRGBA], th *theme.Live) color.NRGBA { return colorOr(t, Ink, th) }

// iconQuiet is how strong an icon's ink is beside the words it goes with, where a theme gives the icon no ink of its
// own: a menu item's icon, a chip's, and the cross that removes a chip at rest.
const iconQuiet = 0.7

// quietOr returns t in th where th sets it, and else ink at a of its strength: for a part drawn quieter than the
// words beside it, in their ink, until a theme gives it a colour.
func quietOr(t theme.Token[color.NRGBA], th *theme.Live, ink color.NRGBA, a float32) color.NRGBA {
	return t.GetOr(th, fadedBy(ink, a))
}

// colorOr returns t in th where th sets it, and else or, gliding between the two through a theme switch.
func colorOr(t, or theme.Token[color.NRGBA], th *theme.Live) color.NRGBA {
	return t.GetOr(th, or.Get(th))
}

// quietInk is ink faded towards ground by fade, from 0 to 1, as CSS's secondary inks are: by less where that would
// leave it under least, a contrast ratio, against ground, and not at all where ink itself is under it. The fade only
// lowers ink's alpha, so ink drawn on ground shows the faded colour, and an ink fading through clear in a theme switch
// fades the same way.
func quietInk(ink, ground color.NRGBA, fade, least float64) color.NRGBA {
	solid, g := opaque(ink), opaque(ground)
	at := func(a float64) float64 { return paint.ContrastRatio(overGround(solid, g, a), g) }
	a := 1 - fade
	if at(a) < least {
		if at(1) <= least {
			return ink
		}
		// The contrast grows with the alpha: find the least alpha that keeps it.
		lo, hi := a, 1.0
		for range 12 {
			mid := (lo + hi) / 2
			if at(mid) < least {
				lo = mid
			} else {
				hi = mid
			}
		}
		a = hi
	}
	// Up, so rounding keeps the contrast.
	ink.A = uint8(min(255, math.Ceil(float64(ink.A)*a-1e-9)))
	return ink
}

// opaque is c with no transparency.
func opaque(c color.NRGBA) color.NRGBA {
	c.A = 0xff
	return c
}

// overGround is c at alpha a laid over the opaque ground.
func overGround(c, ground color.NRGBA, a float64) color.NRGBA {
	mix := func(f, g uint8) uint8 { return uint8(math.Round(float64(f)*a + float64(g)*(1-a))) }
	return color.NRGBA{R: mix(c.R, ground.R), G: mix(c.G, ground.G), B: mix(c.B, ground.B), A: 0xff}
}

// covered returns how much of a span at top, h tall, a span at at, h2 tall, covers, from 0 to 1.
func covered(top, h, at, h2 float32) float32 {
	if h <= 0 {
		return 0
	}
	return max(0, min(top+h, at+h2)-max(top, at)) / h
}

// Light is a light theme. It changes more than colour: padding and
// radii grow and motion softens, so switching to it shows every kind of
// token animating.
func Light() theme.Theme {
	return theme.Make("light",
		theme.Set(Ink, color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}),
		theme.Set(ChipCap, color.NRGBA{R: 0xf4, G: 0xf5, B: 0xf8, A: 0xff}),
		theme.Set(ChipCapEdge, color.NRGBA{R: 0xc4, G: 0xc9, B: 0xd3, A: 0xff}),
		theme.Set(ChordInputRefused, color.NRGBA{R: 0xd0, G: 0x3a, B: 0x3a, A: 0xff}),
		theme.Set(ChordInputFill, color.NRGBA{R: 0xe4, G: 0xe7, B: 0xed, A: 0xff}),
		theme.Set(ChordInputPrompt, color.NRGBA{R: 0x5a, G: 0x63, B: 0x74, A: 0xff}),
		theme.Set(Accent, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(PressGlow, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x24}),
		theme.Set(PinDotEdge, color.NRGBA{R: 0x6a, G: 0x72, B: 0x82, A: 0xff}),
		theme.Set(HoldGlow, color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0x18}),
		theme.Set(KeyboardKeyEdge, color.NRGBA{R: 0x6a, G: 0x72, B: 0x82, A: 0xff}),
		theme.Set(CaptionInk, color.NRGBA{R: 0x5a, G: 0x62, B: 0x70, A: 0xff}),
		theme.Set(SideFaint, color.NRGBA{R: 0x5a, G: 0x62, B: 0x70, A: 0xff}),
		theme.Set(KeyboardFill, color.NRGBA{R: 0xd5, G: 0xd9, B: 0xe1, A: 0xff}),
		theme.Set(KeyboardKeyFill, color.NRGBA{R: 0xb8, G: 0xbf, B: 0xcc, A: 0xff}),
		theme.Set(TextSize, 15),
		theme.Set(StatusOn, color.NRGBA{R: 0x1f, G: 0x9a, B: 0x5e, A: 0xff}),
		theme.Set(ButtonQuietInk, color.NRGBA{R: 0xb3, G: 0x2d, B: 0x26, A: 0xff}),
		theme.Set(Quick, anim.Spring{Response: 0.35, Damping: 0.9}),
		theme.Set(Bounce, anim.Spring{Response: 0.5, Damping: 0.7}),
		theme.Set(ButtonFill, color.NRGBA{R: 0xe4, G: 0xe8, B: 0xf0, A: 0xff}),
		theme.Set(ButtonHover, color.NRGBA{R: 0xd2, G: 0xda, B: 0xe8, A: 0xff}),
		theme.Set(ButtonRadius, 18),
		theme.Set(ButtonPadding, 22),
		theme.Set(ButtonHeight, 40),
		theme.Set(DialogFill, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}),
		theme.Set(DialogBorder, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(DialogShadow, color.NRGBA{A: 0x40}),
		theme.Set(DialogShadows, []paint.Shadow{
			{Offset: geom.Pt(0, 2), Blur: 6, Color: color.NRGBA{A: 0x1f}},
			{Offset: geom.Pt(0, 16), Blur: 48, Color: color.NRGBA{A: 0x33}},
		}),
		theme.Set(PanelFill, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}),
		theme.Set(PanelBorder, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(DividerInk, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(PanelShadow, color.NRGBA{A: 0x40}),
		theme.Set(Scrim, color.NRGBA{R: 0xf0, G: 0xf2, B: 0xf6, A: 0x60}),
		theme.Set(DialogRadius, 22),
		theme.Set(DialogPadding, 28),
		theme.Set(DialogWidth, 460),
		theme.Set(DialogHeight, 220),
		theme.Set(ListSpacing, 10),
		theme.Set(LogViewLead, color.NRGBA{R: 0x6b, G: 0x73, B: 0x85, A: 0xff}),
		theme.Set(Background, color.NRGBA{R: 0xf3, G: 0xf5, B: 0xf9, A: 0xff}),
		theme.Set(Margin, geom.Uniform(24)),
		theme.Set(CardFill, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(CardRadius, 16),
		theme.Set(CardPadding, geom.Insets{Top: 14, Right: 16, Bottom: 14, Left: 20}),
		theme.Set(ScrollbarColor, color.NRGBA{A: 0x40}),
		theme.Set(ScrollbarHover, color.NRGBA{A: 0x80}),
		theme.Set(ScrollbarTrack, color.NRGBA{A: 0x0a}),
		theme.Set(ScrollTagFill, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(Gap, 12),
		theme.Set(HeadingSize, 24),
		theme.Set(FieldFill, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(FieldPressed, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x0c}),
		theme.Set(FieldError, color.NRGBA{R: 0xd0, G: 0x3a, B: 0x35, A: 0xff}),
		theme.Set(FieldErrorInk, color.NRGBA{R: 0xc0, G: 0x30, B: 0x2a, A: 0xff}),
		theme.Set(SegmentedTrack, color.NRGBA{R: 0xe4, G: 0xe8, B: 0xf0, A: 0xff}),
		theme.Set(FieldBorder, color.NRGBA{R: 0xc8, G: 0xd0, B: 0xdc, A: 0xff}),
		theme.Set(TabCountFill, color.NRGBA{A: 0x0f}),
		theme.Set(TabCountInk, color.NRGBA{R: 0x5b, G: 0x63, B: 0x72, A: 0xff}),
		theme.Set(Selection, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x40}),
		theme.Set(Placeholder, color.NRGBA{R: 0x80, G: 0x88, B: 0x96, A: 0xff}),
		theme.Set(FieldRadius, 12),
		theme.Set(FieldHeight, 40),
		theme.Set(MenuFill, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(MenuBorder, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(MenuShadow, color.NRGBA{A: 0x40}),
		theme.Set(MenuHot, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x30}),
		theme.Set(MenuRadius, 12),
		theme.Set(TooltipFill, color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xf0}),
		theme.Set(TooltipInk, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(MenuDanger, color.NRGBA{R: 0xc8, G: 0x34, B: 0x2c, A: 0xff}),
		theme.Set(SwitchOff, color.NRGBA{R: 0xc8, G: 0xd0, B: 0xdc, A: 0xff}),
		theme.Set(SliderRestMark, color.NRGBA{R: 0x6a, G: 0x72, B: 0x80, A: 0xc0}),
		theme.Set(SliderTickMark, color.NRGBA{R: 0xb4, G: 0xbc, B: 0xc8, A: 0xff}),
		theme.Set(SliderTickInk, color.NRGBA{R: 0x80, G: 0x88, B: 0x96, A: 0xff}),
		theme.Set(SliderRowInk, color.NRGBA{R: 0x5b, G: 0x63, B: 0x72, A: 0xff}),
		theme.Set(SliderRowActive, color.NRGBA{R: 0x3a, G: 0x6f, B: 0xd8, A: 0x1c}),
		theme.Set(CurveFill, color.NRGBA{R: 0xee, G: 0xf1, B: 0xf5, A: 0xff}),
		theme.Set(CurveGrid, color.NRGBA{A: 0x18}),
		theme.Set(HistogramFill, color.NRGBA{R: 0x2a, G: 0x2e, B: 0x36, A: 0xff}),
		theme.Set(Knob, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(KnobShadow, color.NRGBA{A: 0x40}),
		theme.Set(ColorPickerKnobShadow, knobShadowIn(color.NRGBA{A: 0x40})),
		theme.Set(FocusRadius, 8),
		theme.Set(CheckRadius, 6),
		theme.Set(ControlHeight, 32),
		theme.Set(FabItemFill, color.NRGBA{R: 0xe0, G: 0xe7, B: 0xfb, A: 0xff}),
		theme.Set(FabItemInk, color.NRGBA{R: 0x1d, G: 0x4f, B: 0xbf, A: 0xff}),
		theme.Set(FabLabelFill, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(FabLabelInk, color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}),
		theme.Set(SnackFill, color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff}),
		theme.Set(SnackInk, color.NRGBA{R: 0xf1, G: 0xf3, B: 0xf7, A: 0xff}),
		theme.Set(SnackActionInk, color.NRGBA{R: 0xa9, G: 0xc7, B: 0xff, A: 0xff}),
		theme.Set(ListRowLeadFill, color.NRGBA{R: 0xe0, G: 0xe7, B: 0xfb, A: 0xff}),
		theme.Set(ListRowLeadInk, color.NRGBA{R: 0x1d, G: 0x4f, B: 0xbf, A: 0xff}),
		theme.Set(ToastInfoInk, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(ToastSuccessInk, color.NRGBA{R: 0x1f, G: 0x8a, B: 0x4c, A: 0xff}),
		theme.Set(ToastWarningInk, color.NRGBA{R: 0xb7, G: 0x79, B: 0x1f, A: 0xff}),
		theme.Set(ToastErrorInk, color.NRGBA{R: 0xcc, G: 0x38, B: 0x33, A: 0xff}),
		theme.Set(ToolbarFill, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(ToolbarBorder, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(ToolbarShadow, color.NRGBA{A: 0x28}),
		theme.Set(CodeFill, color.NRGBA{A: 0x0b}),
		theme.Set(InlineCodeEdge, color.NRGBA{A: 0x14}),
		theme.Set(QuoteBar, color.NRGBA{R: 0xc8, G: 0xd0, B: 0xdc, A: 0xff}),
		theme.Set(TopBarTint, color.NRGBA{R: 0xe4, G: 0xe9, B: 0xfb, A: 0xff}),
		theme.Set(SearchBarFill, color.NRGBA{R: 0xe4, G: 0xe8, B: 0xf0, A: 0xff}),
		theme.Set(SearchBarHover, color.NRGBA{R: 0xda, G: 0xdf, B: 0xe9, A: 0xff}),
		theme.Set(SearchBarPress, color.NRGBA{R: 0xcc, G: 0xd3, B: 0xdf, A: 0xff}),
		theme.Set(SearchBarHintInk, color.NRGBA{R: 0x4f, G: 0x56, B: 0x64, A: 0xff}),
		theme.Set(TopBarTintInk, color.NRGBA{R: 0x1d, G: 0x4f, B: 0xbf, A: 0xff}),
		// The window's chrome.
		theme.Set(MenubarFill, color.NRGBA{R: 0xe1, G: 0xe5, B: 0xec, A: 0xff}),
		theme.Set(MenubarHot, color.NRGBA{A: 0x10}),
		theme.Set(WindowButtonHot, color.NRGBA{A: 0x14}),
		// Quiet text: hints, headers, crumbs.
		theme.Set(MenuHint, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(PaletteHint, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(PaletteKeyInk, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(PaletteKeyEdge, color.NRGBA{R: 0xc8, G: 0xce, B: 0xd8, A: 0xff}),
		theme.Set(TableHeader, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(ChipField, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(AddressCrumbInk, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(AddressChevron, color.NRGBA{R: 0x80, G: 0x88, B: 0x96, A: 0xff}),
		theme.Set(CrumbsLastInk, color.NRGBA{R: 0x1d, G: 0x4f, B: 0xbf, A: 0xff}),
		theme.Set(CrumbsLastFill, color.NRGBA{R: 0xe4, G: 0xe9, B: 0xfb, A: 0xff}),
		// Text and marks that say something is wrong.
		theme.Set(DialogProblem, color.NRGBA{R: 0xb4, G: 0x2a, B: 0x22, A: 0xff}),
		theme.Set(DialogDangerInk, color.NRGBA{R: 0xc8, G: 0x34, B: 0x2c, A: 0xff}),
		theme.Set(DropRefusedInk, color.NRGBA{R: 0xc8, G: 0x34, B: 0x2c, A: 0xff}),
		// Fills, lines and tracks.
		theme.Set(ChipFill, color.NRGBA{R: 0xe4, G: 0xe8, B: 0xf0, A: 0xff}),
		theme.Set(ChipHover, color.NRGBA{R: 0xd2, G: 0xda, B: 0xe8, A: 0xff}),
		theme.Set(ChipPress, color.NRGBA{R: 0xc3, G: 0xcd, B: 0xdf, A: 0xff}),
		theme.Set(ChipFilterEdge, color.NRGBA{R: 0x7c, G: 0x83, B: 0x90, A: 0xff}),
		theme.Set(ChipChosenFill, color.NRGBA{R: 0x3a, G: 0x64, B: 0xb4, A: 0xff}),
		theme.Set(ChipChosenInk, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(SplitLine, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(ProgressTrack, color.NRGBA{R: 0xd5, G: 0xdb, B: 0xe5, A: 0xff}),
		theme.Set(ProgressFillDisabled, color.NRGBA{R: 0xa0, G: 0xa7, B: 0xb4, A: 0xff}),
		theme.Set(SwatchRing, color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}),
		theme.Set(DropZoneFill, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfd, A: 0xff}),
		theme.Set(DropZoneEdge, color.NRGBA{R: 0xb8, G: 0xc0, B: 0xcc, A: 0xff}),
		theme.Set(OverviewFill, color.NRGBA{R: 0xe9, G: 0xec, B: 0xf2, A: 0xff}),
		theme.Set(OverviewHover, color.NRGBA{A: 0x40}),
		theme.Set(GridPending, color.NRGBA{A: 0x10}),
		// The accent's tints, from the light accent.
		theme.Set(LinkInk, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(TableStrong, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(SplitHot, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(SplitHandle, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
		theme.Set(GridRule, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x90}),
		theme.Set(PaletteMarkInk, color.NRGBA{R: 0x1f, G: 0x5c, B: 0xc8, A: 0xff}),
		theme.Set(PaletteChipInk, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(OverviewMark, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xe6}),
		theme.Set(OverviewBox, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x22}),
		theme.Set(OverviewBoxEdge, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x80}),
		theme.Set(BandFill, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x2a}),
		theme.Set(BandEdge, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xd0}),
		theme.Set(ReorderShadow, color.NRGBA{A: 0x29}),
		theme.Set(TreeGuide, color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0x16}),
		theme.Set(NavHover, color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0x0a}),
		theme.Set(NavSelected, color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0x12}),
		// Code, in the colours of a light editor.
		theme.Set(CodeEditorFill, color.NRGBA{R: 0xfa, G: 0xfb, B: 0xfc, A: 0xff}),
		theme.Set(CodeGutterFill, color.NRGBA{R: 0xf0, G: 0xf2, B: 0xf6, A: 0xff}),
		theme.Set(CodeGutterInk, color.NRGBA{R: 0x9d, G: 0xa5, B: 0xb4, A: 0xff}),
		theme.Set(CodeLineFill, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0x0c}),
		theme.Set(CodeProblem, color.NRGBA{R: 0xc8, G: 0x34, B: 0x2c, A: 0xff}),
		theme.Set(SyntaxKeyword, color.NRGBA{R: 0xa6, G: 0x26, B: 0xa4, A: 0xff}),
		theme.Set(SyntaxBuiltin, color.NRGBA{R: 0x01, G: 0x84, B: 0xbc, A: 0xff}),
		theme.Set(SyntaxType, color.NRGBA{R: 0xa0, G: 0x6c, B: 0x00, A: 0xff}),
		theme.Set(SyntaxFunction, color.NRGBA{R: 0x40, G: 0x78, B: 0xf2, A: 0xff}),
		theme.Set(SyntaxString, color.NRGBA{R: 0x50, G: 0xa1, B: 0x4f, A: 0xff}),
		theme.Set(SyntaxNumber, color.NRGBA{R: 0x98, G: 0x68, B: 0x01, A: 0xff}),
		theme.Set(SyntaxComment, color.NRGBA{R: 0x8a, G: 0x8f, B: 0x98, A: 0xff}),
		theme.Set(SyntaxOperator, color.NRGBA{R: 0x5f, G: 0x67, B: 0x75, A: 0xff}),
		theme.Set(SyntaxVariable, color.NRGBA{R: 0xe4, G: 0x56, B: 0x49, A: 0xff}),
		theme.Set(ColorPickerCheckLight, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}),
		theme.Set(ColorPickerCheckDark, color.NRGBA{R: 0xd5, G: 0xd9, B: 0xe1, A: 0xff}),
	)
}

// Dark is the default theme, with every token at its default.
func Dark() theme.Theme { return theme.Make("dark") }

// Layout tokens.
var (
	// Gap is the space between the children of a row or column.
	Gap = theme.Length("layout.gap", 8)
	// TitleGap is the room under a page's title, before its first group.
	TitleGap = theme.Length("layout.title.gap", 24)
	// GroupGap is the room round a group, a heading with what it holds, such as a question and its answers.
	GroupGap = theme.Length("layout.group.gap", 24)
	// FieldGap is the room between a field and the label of the field under it, well over [LabelGap].
	FieldGap = theme.Length("layout.field.gap", 16)
	// LabelGap is the room between a label and the field it names, under it.
	LabelGap = theme.Length("layout.label.gap", 4)
	// Reflow is the motion children spring to new places with when a
	// row or column gains or loses one.
	Reflow = theme.Spring("motion.reflow", anim.Snappy)
)

// Scroll tokens.
var (
	// ScrollbarColor is the bar's thumb while it shows: while the content moves, and while the pointer is over the
	// view.
	ScrollbarColor = theme.Color("scroll.bar", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x50})
	// ScrollbarRest is the thumb at rest, ScrollbarWidth wide. Clear, the default, hides the bar at rest, as a phone
	// does. A quiet colour keeps a thin thumb in view, as a desktop app's list shows that it scrolls.
	ScrollbarRest = theme.Color("scroll.bar.rest", color.NRGBA{})
	// ScrollbarHover is the thumb while the pointer is on the bar or drags it.
	ScrollbarHover = theme.Color("scroll.bar.hover", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xa0})
	// ScrollbarTrack is the strip under the thumb while the pointer is on the bar: ScrollbarGrabWidth wide, with
	// ScrollbarInset either side of the thumb, down the view's whole height.
	ScrollbarTrack = theme.Color("scroll.bar.track", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0c})
	// ScrollbarTrackEdge is a 1 px line down the track's inner side, toward the content, as CSS's box-shadow: inset
	// 1px 0 0 draws it. It comes and goes with the track. Clear, the default, draws none.
	ScrollbarTrackEdge = theme.Color("scroll.bar.track.edge", color.NRGBA{})
	ScrollbarWidth     = theme.Length("scroll.bar.width", 6)
	// ScrollbarGrabWidth is how wide the bar grows while the pointer is
	// on it.
	ScrollbarGrabWidth = theme.Length("scroll.bar.grab.width", 10)
	// ScrollbarInset is the room between the thumb and the view's edge. The strip the pointer takes for the bar is
	// ScrollbarGrabWidth and this room on both sides of the thumb.
	ScrollbarInset = theme.Length("scroll.bar.inset", 2)
	// ScrollbarMinLength is the shortest the thumb gets, however long the content.
	ScrollbarMinLength = theme.Length("scroll.bar.min.length", 24)
	// ScrollLine is how far an arrow key scrolls.
	ScrollLine = theme.Length("scroll.line", 40)
	// ScrollFade is how far in from its edge what scrolls fades where more of it lies past that edge: a scroll view,
	// a list, a menu, a row of tabs.
	ScrollFade = theme.Length("scroll.fade", 24)
	// TextFade is how far before its end text cut short fades out, where
	// a table's cell or a tab has less room than its text takes.
	TextFade = theme.Length("text.fade", 28)
	// LabelFlash is how strongly a label's Flash lights its text from
	// behind, as a part of the text's own colour, and LabelFlashPad how
	// far the light reaches past the text.
	LabelFlash    = theme.Number("label.flash", 0.22)
	LabelFlashPad = theme.Length("label.flash.pad", 6)
)

// Surface tokens.
var (
	// Background is the window's own colour, behind everything. It is
	// the token application code reads and themes set: the engine's
	// [gunim.WindowBackground], which lays it under a window's tree.
	Background = gunim.WindowBackground
	// Margin is the space Pad leaves around its child by default.
	Margin      = theme.Insets("layout.margin", geom.Uniform(16))
	CardFill    = theme.Color("card.fill", color.NRGBA{R: 0x22, G: 0x26, B: 0x30, A: 0xff})
	CardRadius  = theme.Length("card.radius", 10)
	CardPadding = theme.Insets("card.padding", geom.Insets{Top: 10, Right: 12, Bottom: 10, Left: 14})
	// CardEdge is the line drawn inside a card's edge, as a [Box]'s Edge,
	// CardEdgeWidth wide. It is clear, so a card has none, unless a theme
	// sets it.
	CardEdge      = theme.Color("card.edge", color.NRGBA{})
	CardEdgeWidth = theme.Length("card.edge.width", 1)
	// HeadingSize is the size of a heading's text.
	HeadingSize = theme.FontSize("text.heading.size", 22)
)

// Text field tokens.
var (
	FieldFill   = theme.Color("field.fill", color.NRGBA{R: 0x12, G: 0x14, B: 0x19, A: 0xff})
	FieldBorder = theme.Color("field.border", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	Selection   = theme.Color("field.selection", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x55})
	// SelectionRadius rounds a selection's two ends; where it runs on to another line its corners are square.
	SelectionRadius = theme.Length("field.selection.radius", 2)
	Placeholder     = theme.Foreground("field.placeholder", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	FieldHeight     = theme.TextRow("field.height", 36)
	FieldWidth      = theme.Length("field.width", 240)
	FieldPadding    = theme.Length("field.padding", 10)
	FieldRadius     = theme.Length("field.radius", 8)
	// FieldBorderWidth is how wide the field's edge is, drawn inside it. FieldBorderHover is the edge's colour while
	// the pointer is over the field. Unset, it is [FieldBorder] an eighth of the way to [Ink].
	FieldBorderWidth = theme.Length("field.border.width", 1)
	FieldBorderHover = theme.Color("field.border.hover", color.NRGBA{R: 0x4c, G: 0x53, B: 0x64, A: 0xff})
	// FieldFocusHalo is the soft band round a field that has the keyboard, FieldFocusWidth wide, outside its
	// edge, as CSS's box-shadow: 0 0 0 3px. The edge turns [Accent] under it. Unset, it is the accent at 28%.
	FieldFocusHalo  = theme.Color("field.focus.halo", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x47})
	FieldFocusWidth = theme.Length("field.focus.width", 3)
	// FieldError is the edge of a field with a Problem, FieldErrorHalo its halo while it has the keyboard (unset,
	// FieldError at 25%), and
	// FieldErrorInk the colour of the problem's words and icon under and in the field. FieldErrorSize is the size of
	// those words, and FieldErrorGap the room above them.
	FieldError     = theme.Color("field.error", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0xff})
	FieldErrorHalo = theme.Color("field.error.halo", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0x40})
	FieldErrorInk  = theme.Foreground("field.error.ink", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0xff})
	FieldErrorSize = theme.FontSize("field.error.size", 12)
	FieldErrorGap  = theme.Length("field.error.gap", 6)
	// FieldErrorIcon is the alert a field with a Problem shows at its end. Nil shows none.
	FieldErrorIcon = theme.Choice("field.error.icon", icon.CircleAlert)
	// FieldDisabledFill and FieldDisabledEdge are the fill and the edge of a disabled field, which stay whole while
	// what it holds fades faint. Unset, the fill is [FieldFill] a little toward [Ink], and the edge [FieldBorder]
	// part way to FieldFill, quieter than an enabled field's.
	FieldDisabledFill = theme.Color("field.disabled.fill", color.NRGBA{R: 0x1d, G: 0x20, B: 0x28, A: 0xff})
	FieldDisabledEdge = theme.Color("field.disabled.edge", color.NRGBA{R: 0x2a, G: 0x2f, B: 0x3a, A: 0xff})
	// FieldCaretWidth is how wide the caret is.
	FieldCaretWidth = theme.Length("field.caret.width", 1.5)
	// FieldPlaceholderGap is the room between the caret's edge and the placeholder of an empty field that has the
	// keyboard, so the caret stands clear of its first letter. The placeholder slides aside by it as the field takes
	// the keyboard, and back as it leaves. At the default caret the placeholder starts 2 px after the caret's middle.
	FieldPlaceholderGap = theme.Length("field.placeholder.gap", 1.25)
	// FieldSecretSize is how large a Secret field's dots are set, and FieldSecretSpacing the room after each dot, as
	// CSS's letter-spacing. The dots sit centred on the text's line, which keeps its height. Zero, as unset, follows
	// the text: [TextSize] times 15/13, so 13 px text gets 15 px dots.
	FieldSecretSize    = theme.FontSize("field.secret.size", 0)
	FieldSecretSpacing = theme.Length("field.secret.spacing", 2)
	// FieldLine is the distance from one line's top to the next's in a text area, as CSS's line-height in px. Zero
	// keeps the face's own spacing. A [TextArea]'s LineHeight wins over it.
	FieldLine = theme.Length("field.line", 0)
	// FieldPressed tints a number field while it is pressed or dragged
	// to change its value, as its edge turns [Accent]. It is laid over
	// the field's fill, so a see-through colour keeps the fill showing
	// through. The focus halo waits while the press holds, so a press
	// reads apart from focus, and comes in as the press ends.
	FieldPressed = theme.Color("field.pressed", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x10})
	// Caret is the motion the caret and the selection glide with.
	// Make it very stiff for a caret that jumps.
	Caret = theme.Spring("motion.caret", anim.Spring{Response: 0.09, Damping: 1})
	// FieldMenuCut and the three after it are the words of the edit
	// menu a text field's long press or right click opens: English
	// unless a theme says them in its own language. An app that
	// switches window themes sets them in a [NewThemed] scope around
	// its content, since a switch of the window's theme to, say,
	// [Light], brings the English words back.
	FieldMenuCut       = theme.Choice("field.menu.cut", "Cut")
	FieldMenuCopy      = theme.Choice("field.menu.copy", "Copy")
	FieldMenuPaste     = theme.Choice("field.menu.paste", "Paste")
	FieldMenuSelectAll = theme.Choice("field.menu.select.all", "Select all")
	// WordStops are the characters, besides spaces, that end a word in
	// text that edits or selects: Ctrl+Left and Ctrl+Right stop at them,
	// Ctrl+Backspace and Ctrl+Delete delete up to them, and a double
	// click selects the word between them. A run of them is passed over
	// like a space, so Ctrl+Left in /home/me/src stops before src, me
	// and home. The default is a code editor's: the ASCII punctuation
	// but the underscore. Empty ends words at spaces only. A theme sets
	// them for every text field; a [NewThemed] scope, for one.
	WordStops = theme.Choice("text.word.stops", "`~!@#$%^&*()-=+[{]}\\|;:'\",.<>/?")
)

// Text area tokens. The frame, colours and padding are the text
// field's.
var (
	// AreaWidth is a text area's width when it is given none.
	AreaWidth = theme.Length("area.width", 320)
)

// Menu tokens, for menus, drop-down lists and tooltips.
var (
	MenuFill   = theme.Color("menu.fill", color.NRGBA{R: 0x24, G: 0x28, B: 0x33, A: 0xff})
	MenuBorder = theme.Color("menu.border", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	MenuShadow = theme.Color("menu.shadow", color.NRGBA{A: 0x90})
	// MenuHot is the highlight behind the item under the pointer or the keys, with the row mark, [RowMark], at its
	// left, and MenuHotInk colours the item on it where a theme sets it, as a contrast theme does, and else [Ink]. A
	// palette's lit row takes both too.
	MenuHot    = theme.Color("menu.hot", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x48})
	MenuHotInk = theme.Foreground("menu.hot.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// MenuHint colours an item's hint, such as its shortcut.
	MenuHint   = theme.Color("menu.hint", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	MenuRadius = theme.Length("menu.radius", 8)
	// MenuPadding is the space between a menu's edge and its items.
	MenuPadding    = theme.Length("menu.padding", 4)
	MenuRowHeight  = theme.TextRow("menu.row.height", 28)
	MenuRowPadding = theme.Length("menu.row.padding", 12)
	// MenuMargin is the room a menu or a tooltip leaves around its card for its shadow, in a popup and in the tree.
	MenuMargin = theme.Length("menu.margin", 14)
	// MenuDanger colours the text and icon of an item that destroys something, as "Delete share" does: a
	// [MenuItem] with Danger.
	MenuDanger = theme.Foreground("menu.danger", color.NRGBA{R: 0xef, G: 0x5b, B: 0x52, A: 0xff})
	// MenuCheckInk colours the tick of a checked item where a theme sets it, as a design that draws it in the
	// accent does, and else the tick takes its row's ink.
	MenuCheckInk = theme.Foreground("menu.check.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// MenuIconInk colours an item's icon where a theme sets it. Else the icon takes its row's ink at 70% of its
	// strength, so it reads under its words. A danger item's icon keeps [MenuDanger], and the hot row's icon
	// follows [MenuHotInk] where a theme sets that. A [Dropdown] draws its chosen item's icon in the same ink.
	MenuIconInk = theme.Foreground("menu.icon.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
	// MenuIconGap is the room between an item's icon and its words, in a menu and on a [Dropdown]. Its default, 0,
	// follows [ControlGap], as a [NavList] row does.
	MenuIconGap = theme.Length("menu.icon.gap", 0)
	// MenuMinWidth is the narrowest a menu opened from a button gets, as a [MenuButton]'s or one
	// [ContextMenu.ToggleBy] opens. The menu is at least as wide as the button too, and as wide as its items.
	MenuMinWidth = theme.Length("menu.min.width", 180)
	// MenuCaptionSize is the size of a caption over a group of items, in MenuCaptionFont, or the menu's [Font] where
	// the theme leaves that nil. MenuCaptionTracking spaces its letters, in ems, as CSS's letter-spacing does, and
	// MenuCaptionUpper shows it in capitals.
	MenuCaptionSize     = theme.FontSize("menu.caption.size", 12)
	MenuCaptionFont     = theme.Choice[*text.Face]("menu.caption.font", nil)
	MenuCaptionTracking = theme.Number("menu.caption.tracking", 0)
	MenuCaptionUpper    = theme.Choice("menu.caption.upper", false)
	// MenuMarkFont sets the letters of an item that what was typed matched, as a [Completion]'s At marks them. It
	// falls back to [BoldFont]. MenuMarkInk colours them where a theme sets it, and else they take the item's ink.
	MenuMarkFont = theme.Choice[*text.Face]("menu.mark.font", nil)
	MenuMarkInk  = theme.Foreground("menu.mark.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// MenuLeadSize is the width and height of the room an item's [MenuItem.Lead] is laid out in, such as an avatar.
	MenuLeadSize = theme.TextRow("menu.lead.size", 20)
	// CompleteTriggerInk colours the word a [TextArea] completes, its trigger included, while the list of
	// suggestions is open, so the text shows what the list matches. It fades in and out with the list. Unset, it is
	// [Accent]. CompleteGap is the room between the word's line and the list, above or below it.
	CompleteTriggerInk = theme.Foreground("complete.trigger.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	CompleteGap        = theme.Length("complete.gap", 6)

	TooltipFill    = theme.Color("tooltip.fill", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xf4})
	TooltipInk     = theme.Foreground("tooltip.ink", color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0xff})
	TooltipSize    = theme.FontSize("tooltip.size", 12.5)
	TooltipRadius  = theme.Length("tooltip.radius", 6)
	TooltipPadding = theme.Insets("tooltip.padding", geom.Insets{Top: 4, Right: 8, Bottom: 5, Left: 8})
	// TooltipMaxWidth is as wide as a tooltip's words run before they wrap.
	TooltipMaxWidth = theme.Length("tooltip.max.width", 480)
	// TooltipBorder is a line round a tooltip's card. Its default is clear.
	TooltipBorder = theme.Color("tooltip.border", color.NRGBA{})
	// TooltipArrow is how far a tooltip's arrow stands out from its card, pointing at what it is about. Its base is
	// twice as wide. Zero, the default, draws no arrow.
	TooltipArrow = theme.Length("tooltip.arrow", 0)
	// TooltipGap is the room between a tooltip and what it is about: from its arrow's point, or from its card's edge
	// where it has no arrow. Under the pointer it is the room past the pointer's arrow.
	TooltipGap = theme.Length("tooltip.gap", 4)

	// DropdownFill fills a closed [Dropdown], and DropdownHover fills it under the pointer, where a theme sets them,
	// and else [ButtonFill] and [ButtonHover]. DropdownChevron colours its chevron where a theme sets it, and else
	// [Ink].
	DropdownFill    = theme.Color("dropdown.fill", color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff})
	DropdownHover   = theme.Color("dropdown.hover", color.NRGBA{R: 0x3d, G: 0x45, B: 0x58, A: 0xff})
	DropdownChevron = theme.Foreground("dropdown.chevron", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// DropdownNone is the line a [Dropdown]'s list shows, and a screen reader hears, where the text typed finds no
	// choice, and DropdownFound what a screen reader hears where it finds some: %d is how many. See
	// [Dropdown.TypeToFind].
	DropdownNone  = theme.Choice("dropdown.none", "No matches")
	DropdownFound = theme.Choice("dropdown.found", "Matches: %d")
)

// Crossfade is the motion an [Image] fades with.
var Crossfade = theme.Spring("motion.crossfade", anim.Gentle)

// Control tokens, for checkboxes, switches, sliders and tabs.
var (
	// ControlHeight is the least height a control takes, so a row of
	// them lines up with buttons and fields.
	ControlHeight = theme.TextRow("control.height", 28)
	// ControlGap is the space between a control and its label.
	ControlGap  = theme.Length("control.gap", 8)
	CheckSize   = theme.Length("check.size", 18)
	CheckRadius = theme.Length("check.radius", 5)
	// CheckMark is the colour of a checkbox's tick.
	CheckMark = theme.Color("check.mark", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff})
	// CheckFont is the face of a checkbox's label, and SwitchFont of a switch's. Unset, they are [MediumFont], or
	// [Font] where a theme sets Font and leaves MediumFont, as a button's label is.
	CheckFont  = theme.Choice[*text.Face]("check.font", nil)
	SwitchFont = theme.Choice[*text.Face]("switch.font", nil)
	// CheckLineHeight is the height of a line of a checkbox's label and detail, as CSS's line-height in px. Zero
	// sets them at the font's own spacing.
	CheckLineHeight = theme.TextRow("check.line.height", 0)
	// CheckDetailScale is the size of a checkbox's detail against [TextSize], CheckDetailGap the room above the
	// detail, CheckBelowGap the room above what goes under the label, and CheckEndGap the room before what stands at
	// its end.
	CheckDetailScale = theme.Number("check.detail.scale", 0.93)
	CheckDetailGap   = theme.Length("check.detail.gap", 2)
	CheckBelowGap    = theme.Length("check.below.gap", 8)
	CheckEndGap      = theme.Length("check.end.gap", 16)
	SwitchWidth      = theme.Length("switch.width", 40)
	SwitchHeight     = theme.Length("switch.height", 22)
	// SwitchInset is the room between a switch's track and its knob, which is as tall as the track less twice it.
	SwitchInset = theme.Length("switch.inset", 3)
	// SwitchOff is the track of a switch that is off, and of a slider
	// past its knob.
	SwitchOff = theme.Color("switch.off", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	// Knob is the colour of a switch's and a slider's knob, and KnobShadow of the shadow it casts.
	Knob       = theme.Color("knob", color.NRGBA{R: 0xf4, G: 0xf6, B: 0xfa, A: 0xff})
	KnobShadow = theme.Color("knob.shadow", color.NRGBA{A: 0x58})
	KnobSize   = theme.Length("knob.size", 18)
	// KnobHalo is how wide a ring of the slider's fill colour lies round its knob, at KnobHaloTint of its strength,
	// as a design marks the knob a slider is set by. Zero draws none.
	KnobHalo     = theme.Length("knob.halo", 0)
	KnobHaloTint = theme.Number("knob.halo.tint", 0.2)
	SliderTrack  = theme.Length("slider.track", 4)
	// SliderInset, where a theme sets it, is how far in from each end of a slider its track starts and ends; the
	// knob's middle runs the track from end to end. Unset, it is half the knob, so the knob stays inside the slider. A
	// design whose track spans the slider sets it to 0, and the knob reaches half its size past each end. The knob
	// takes the pointer there too, where no neighbour's box lies, as in CSS. A clip round the slider, as a Scroll's,
	// cuts the knob off at its box, so inside one give the slider half the knob of room on each side.
	SliderInset = theme.Length("slider.inset", 9)
	// SliderTickMark colours the small mark under the track at each of a slider's ticks, SliderTickLength long, and
	// SliderTickInk and SliderTickSize colour and size the ticks' labels, which sit SliderTickGap under the slider's
	// row and keep SliderTickGap apart from each other.
	SliderTickMark   = theme.Color("slider.tick.mark", color.NRGBA{R: 0x4a, G: 0x51, B: 0x60, A: 0xff})
	SliderTickLength = theme.Length("slider.tick.length", 6)
	SliderTickInk    = theme.Foreground("slider.tick.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	SliderTickSize   = theme.FontSize("slider.tick.size", 12)
	SliderTickGap    = theme.Length("slider.tick.gap", 6)
	// SliderRestMark marks a slider's resting value on its track.
	SliderRestMark = theme.Color("slider.rest", color.NRGBA{R: 0xa4, G: 0xab, B: 0xbb, A: 0xc0})
	TabHeight      = theme.TextRow("tab.height", 38)
	// TabPadding is the room round a tab's icon, title and count inside the part a click on it takes: Left and Right
	// either side, and Top and Bottom above and below, inside [TabHeight]. Two tabs side by side are Right and Left
	// apart, and the line under the chosen one spans its icon, title and count, without the padding.
	TabPadding = theme.Insets("tab.padding", geom.Insets{Left: 14, Right: 14})
	// TabGap is the room between the line under a [Tabs]' titles and its
	// page.
	TabGap = theme.Length("tab.gap", 14)
	// TabRule is the 1 px line along the bottom of the titles where a theme sets it, and else it is [FieldBorder].
	// TabLine is how thick the accent line under the chosen title is.
	TabRule = theme.Color("tab.rule", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	TabLine = theme.Length("tab.line", 2)
	// TabSelectedFont is the face of the chosen tab's title. Unset, it is [MediumFont], or [Font] where a theme sets
	// Font and leaves MediumFont, as a button's label is. The others are in [Font]. Each title takes the room of the wider of the two, so the titles keep their places as the
	// choice moves.
	TabSelectedFont = theme.Choice[*text.Face]("tab.font.selected", nil)
	// TabCountFill fills the badge a tab's count sits in, and TabCountInk is the count's colour. The badge takes
	// [BadgeHeight], [BadgePadding] and [BadgeSize].
	TabCountFill = theme.Color("tab.count.fill", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x10})
	TabCountInk  = theme.Foreground("tab.count.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
	// FocusRadius rounds the focus ring round a control with no corners of its own, such as a link or a tab's
	// title.
	FocusRadius = theme.Length("focus.radius", 5)
	// FocusInk colours the focus ring round a control, and the fainter ring round a group that has the keyboard.
	// Unset, it is [Accent].
	FocusInk = theme.Color("focus.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0xff})
	// FocusWidth is how wide the focus ring is, and FocusGap how far it stands out from the control's edge, as CSS's
	// outline-width and outline-offset.
	FocusWidth = theme.Length("focus.width", 2)
	FocusGap   = theme.Length("focus.gap", 2)
	// FocusPad is how far the ring stands out from text that has no box round it, such as a link, on top of
	// FocusGap.
	FocusPad = theme.Length("focus.pad", 2)
	// FocusGroupInk colours the ring round a group or a view with a cursor of its own that has the keyboard
	// ([GroupRing]). Unset, it is [FocusInk] at 40%, so it stays quieter than the ring of the control inside it.
	// FocusGroupWidth is how wide that ring is, and FocusGroupGap how far inside the view's edge it stands.
	// FocusGroupRadius rounds it where the view gives no radius of its own, as a table or a grid does.
	FocusGroupInk    = theme.Color("focus.group.ink", color.NRGBA{R: 0x5e, G: 0x9c, B: 0xff, A: 0x66})
	FocusGroupWidth  = theme.Length("focus.group.width", 1)
	FocusGroupGap    = theme.Length("focus.group.gap", 0)
	FocusGroupRadius = theme.Length("focus.group.radius", 0)
)

// HeroMotion is the motion a [Hero] flies with.
var HeroMotion = theme.Spring("motion.hero", anim.Spring{Response: 0.42, Damping: 0.86})

// wholePixels returns v rounded to whole device pixels at scale, so an edge v in from a box on whole pixels lands on
// whole pixels too.
func wholePixels(v, scale float32) float32 {
	if scale <= 0 {
		return v
	}
	return float32(math.Round(float64(v*scale))) / scale
}
