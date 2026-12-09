package widget

import (
	"image/color"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Badge tokens.
var (
	// BadgeHeight is a badge's height, and BadgePadding the room at
	// its ends.
	BadgeHeight  = theme.TextRow("badge.height", 18)
	BadgePadding = theme.Length("badge.padding", 7)
	// BadgeSize is its words' size.
	BadgeSize = theme.FontSize("badge.size", 12)
	// BadgeTint is how much of a badge's colour fills it, from 0 to 1.
	BadgeTint = theme.Length("badge.tint", 0.17)
	// BadgeFont is the face of a badge's words. Unset, it is [MediumFont], or [Font] where a theme sets Font and
	// leaves MediumFont.
	BadgeFont = theme.Choice[*text.Face]("badge.font", nil)
	// BadgeEdge rings a badge inside its edge, BadgeEdgeWidth wide. It is clear unless a theme sets it.
	BadgeEdge      = theme.Color("badge.edge", color.NRGBA{})
	BadgeEdgeWidth = theme.Length("badge.edge.width", 1)
	// BadgeDot is the size of the dot before a badge's words where Dot is set, and BadgeDotGap the room after it.
	BadgeDot    = theme.Length("badge.dot", 6)
	BadgeDotGap = theme.Length("badge.dot.gap", 5)
)

// Badge is a small rounded label in a colour of its own, as a count of
// problems beside a row, or "new". It grows and fades in as it is
// shown, and shrinks and fades out as it is hidden, keeping its words
// while it goes; in a [Flex] with PartGaps, the gap beside it grows and
// shrinks with it. Once laid out, a new Text fades in as the words
// before fade out, its width gliding from theirs, and a new Ink fades
// in from the colour before, all on [Quick]. It takes no keys.
type Badge struct {
	anim.Group
	// Text is what it says.
	Text string
	// Ink colours its words and, faintly, its fill; unset, it is the
	// theme's [Accent].
	Ink theme.Token[color.NRGBA]
	// Back, when set, fills the badge solidly under its tint, for one
	// that stands over text or a picture, which shows through the tint
	// otherwise. It fades in and out with the rest of the badge.
	Back theme.Token[color.NRGBA]
	// Fill, when set, fills the badge in place of its ink at [BadgeTint], as a muted badge on a faint white.
	Fill theme.Token[color.NRGBA]
	// Face, when set, is its words' face in place of [BadgeFont].
	Face theme.Token[*text.Face]
	// Dot draws a dot in the ink before the words, as a status that is live.
	Dot bool

	// hidden says it is hidden, or on its way out; shown is how far it
	// has grown in.
	hidden bool
	shown  *anim.Float
	said   string
	shaped shapedText
	laid   bool
	// swap fades the words and the ink from what they were, and wasRun
	// holds the words before, shaped; grew is how far the last step took
	// the width.
	swap   *textSwap
	wasRun shapedText
	grew   float32
}

// NewBadge returns a badge saying words, shown.
func NewBadge(words string) *Badge {
	b := &Badge{Text: words, shown: anim.NewFloat(0), swap: newTextSwap()}
	b.Add(b.shown, b.swap)
	return b
}

// Hidden reports whether the badge is hidden.
func (b *Badge) Hidden() bool { return b.hidden }

// SetHidden hides the badge, or shows it again, and sends no intent.
// Once laid out, it shrinks and fades out, or grows and fades in; before,
// it is gone or there at once. u may be nil.
func (b *Badge) SetHidden(hidden bool, u *gunim.UI) {
	if b.hidden == hidden {
		return
	}
	b.hidden = hidden
	u.Invalidate()
}

// ink is the badge's colour.
func (b *Badge) ink(th *theme.Live) color.NRGBA {
	if b.Ink.Key() != "" {
		return b.Ink.Get(th)
	}
	return Accent.Get(th)
}

// Step implements [gunim.Animator], and keeps how far the width moved
// as the words changed.
func (b *Badge) Step(dt time.Duration) bool {
	moving := b.Group.Step(dt)
	b.grew = b.swap.grew.W * clamp01(b.shown.Value())
	return moving
}

// SizeMoved implements [gunim.SizeMover]: the badge's width glides as
// its words change, so what stands beside it in a [Flex] keeps beside
// it. Its growing in and out reaches a Flex through [Badge.Shown].
func (b *Badge) SizeMoved() geom.Size { return geom.Sz(b.grew, 0) }

// Layout implements [gunim.Node]: as wide as its words, times how far
// it has grown in.
func (b *Badge) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	on := !b.hidden && b.Text != ""
	if on {
		b.said = b.Text
	}
	to := float32(0)
	if on {
		to = 1
	}
	switch {
	case !b.laid:
		// There at once, the first time, as what is beside it is.
		b.shown.Jump(to)
	case b.shown.Target() == to:
		// On its way, or there: Animate would allocate for nothing.
	case on:
		b.shown.Animate(1, Quick.Get(th))
	default:
		b.shown.Animate(0, Settle.Get(th))
	}
	b.laid = true
	t := clamp01(b.shown.Value())
	if b.said == "" {
		return geom.Size{}
	}
	run := b.shaped.shape(b.face(th), b.said, BadgeSize.Get(th))
	h := BadgeHeight.Get(th)
	// Hidden, it takes its new words at once, and grows in with them.
	size := b.swap.set(b.said, b.Ink.Key(), geom.Sz(run.Advance+2*BadgePadding.Get(th)+b.dotRoom(th), h), th, t < 0.001)
	if t < 0.001 {
		return geom.Size{}
	}
	return c.Constrain(geom.Sz(size.W*t, h))
}

// Paint implements [gunim.Node].
func (b *Badge) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	t := min(max(b.shown.Value(), 0), 1)
	if t < 0.001 || box.W <= 0 {
		return
	}
	th := f.Theme
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t})()
	ink := b.swap.ink(b.ink(th))
	fill := ink
	fill.A = uint8(float32(fill.A) * min(max(BadgeTint.Get(th), 0), 1))
	if b.Fill.Key() != "" {
		fill = b.Fill.Get(th)
	}
	whole := geom.Rect{Max: box.Point()}
	if b.Back.Key() != "" {
		p.RRect(whole, box.H/2, paint.Solid(b.Back.Get(th)))
	}
	edged(p, whole, box.H/2, fill, BadgeEdge.Get(th), BadgeEdgeWidth.Get(th))
	pad := BadgePadding.Get(th)
	if b.Dot {
		if d := BadgeDot.Get(th); pad+d <= box.W {
			p.RRect(geom.Rc(pad, (box.H-d)/2, d, d), d/2, paint.Solid(ink))
		}
	}
	x := pad + b.dotRoom(th)
	room, fade := max(box.W-x, 0), TextFade.Get(th)
	if a := b.swap.wasShown(); a > 0 {
		was := b.wasRun.shape(b.face(th), b.swap.was, BadgeSize.Get(th))
		was.PaintFaded(p, geom.Pt(x, box.H/2-was.Height()/2), faded(ink, a), room, fade)
	}
	run := b.shaped.shape(b.face(th), b.swap.now, BadgeSize.Get(th))
	run.PaintFaded(p, geom.Pt(x, box.H/2-run.Height()/2), faded(ink, b.swap.nowShown()), room, fade)
}

// face is the face of the badge's words.
func (b *Badge) face(th *theme.Live) *text.Face { return widgetFace(b.Face, BadgeFont, th) }

// dotRoom is the room the dot and the gap after it take, or 0 without a dot.
func (b *Badge) dotRoom(th *theme.Live) float32 {
	if !b.Dot {
		return 0
	}
	return BadgeDot.Get(th) + BadgeDotGap.Get(th)
}

// Shown implements [Partial]: how far the badge has grown in, from 0 to
// 1, so a [Flex] with PartGaps opens the gap beside it as it grows, and a
// badge hidden takes none.
func (b *Badge) Shown() float32 {
	if b.said == "" {
		return 0
	}
	return min(max(b.shown.Value(), 0), 1)
}

// Access implements [gunim.Accessible]: a badge reads as its words.
func (b *Badge) Access() access.Info {
	if b.hidden {
		return access.Info{Role: access.RoleLabel}
	}
	return access.Info{Role: access.RoleLabel, Name: b.Text}
}
