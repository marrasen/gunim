package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Chip tokens.
var (
	ChipHeight = theme.TextRow("chip.height", 24)
	// ChipRadius rounds a chip's corners, its glow and its ring, at most half its height: the default, 999, makes it a
	// pill. A theme whose chips are squarer, as 8 for a filter chip on a phone, sets it.
	ChipRadius = theme.Length("chip.radius", 999)
	ChipFill   = theme.Color("chip.fill", color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff})
	ChipHover  = theme.Color("chip.hover", color.NRGBA{R: 0x3d, G: 0x45, B: 0x58, A: 0xff})
	// ChipPress fills a chip with OnClick while it is pressed.
	ChipPress = theme.Color("chip.press", color.NRGBA{R: 0x4a, G: 0x54, B: 0x6b, A: 0xff})
	// ChipBox is the height of a chip's box, what a press lands on, with the chip ChipHeight high in its middle. Unset,
	// 0, the box is the chip. A row of small chips on a phone sets ChipHeight to 32 and ChipBox to 48 round it, in a
	// [Themed] scope: each chip shows 32 high and takes a finger's press 48 high.
	ChipBox = theme.Length("chip.box", 0)
	// ChipInk colours a chip's label, and the keys of a chip that shows keys, where a theme sets it, and else [Ink].
	ChipInk = theme.Foreground("chip.ink", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// ChipIconInk colours a chip's icon where a theme sets it, and else the chip's ink at 70% of its strength.
	ChipIconInk = theme.Foreground("chip.icon.ink", color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff})
	// ChipCrossInk colours the cross that removes a chip at rest, and ChipCrossHover colours it while the pointer is
	// on it or the chip has the keyboard. Where a theme leaves them unset, the cross is the chip's ink at half its
	// strength, and brightens to the whole ink.
	ChipCrossInk   = theme.Foreground("chip.cross.ink", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	ChipCrossHover = theme.Foreground("chip.cross.hover", color.NRGBA{R: 0xec, G: 0xef, B: 0xf4, A: 0xff})
	// ChipField colours a chip's field, the dim word before its label, such as the field a filter is on.
	ChipField = theme.Color("chip.field", color.NRGBA{R: 0x8a, G: 0x93, B: 0xa6, A: 0xff})
	// ChipSize is the size of a chip's words. Its default, 0, makes them 0.9 of [TextSize], so they follow a theme's
	// text size.
	ChipSize = theme.FontSize("chip.size", 0)
	// ChipGap is the room between a chip's parts: its lead, icon, field and label. While a theme leaves it unset, it
	// follows [IconGap], whose default, 6, it shares.
	ChipGap = theme.Length("chip.gap", 6)
	// ChipPadding is the room at a chip's start, and at its end while the cross is hidden. While a theme leaves it
	// unset, it is half the chip's height, which makes the ends round; its default, 12, is half the default height. A lead keeps its own room: it sits as far from the chip's start as
	// from its top.
	ChipPadding = theme.Length("chip.padding", 12)
	// ChipEdge rings a chip inside its edge, ChipEdgeWidth wide. It is clear unless a theme sets it.
	ChipEdge      = theme.Color("chip.edge", color.NRGBA{})
	ChipEdgeWidth = theme.Length("chip.edge.width", 1)
	// ChipCap fills a key of a chip that shows keys, and ChipCapEdge is the heavier edge along its foot.
	ChipCap     = theme.Color("chip.cap", color.NRGBA{R: 0x3a, G: 0x40, B: 0x4f, A: 0xff})
	ChipCapEdge = theme.Color("chip.cap.edge", color.NRGBA{R: 0x15, G: 0x18, B: 0x1f, A: 0xff})
	// ChipCapPad is the room each side of a key's name, ChipCapGap the room between keys, and ChipCapRadius a key's corners.
	ChipCapPad    = theme.Length("chip.cap.pad", 7)
	ChipCapGap    = theme.Length("chip.cap.gap", 3)
	ChipCapRadius = theme.Length("chip.cap.radius", 4)
)

// Chip is a small rounded label with a cross that removes it, such as
// a filter in force. The cross sits at the chip's end; given less room
// than its text takes, the text before it ends in an ellipsis.
//
// The chip warms as the pointer comes over the cross, and a click on the
// cross removes it. It takes the keyboard by Tab, a ring fades in round the
// cross, and Delete or Backspace removes it. Disabled, it fades faint and
// takes no clicks, keys or focus.
//
// With OnClick, the chip is also a button, as a chip that opens a place: it lights under the pointer and deeper as
// it is pressed, a finger's press glows from where it landed, and a press on it, or Enter or Space, runs OnClick. The
// ring goes round the whole chip, and a screen reader hears a button named by its label, with Remove as a second
// action while it shows its cross. A [ChipRow] holds a row of them that slides sideways where they don't fit.
type Chip struct {
	Control
	// Lead is a node at the chip's start, such as an [Avatar] or a [StatusDot], as far from the chip's start as
	// from its top. It is read once, as the chip is mounted.
	Lead gunim.Node
	// Field is drawn dim before the label, as the field a filter is on.
	Field string
	Label string
	// Icon shows after the lead and before the field and the label, in [ChipIconInk].
	Icon *icon.Icon
	// Keys, when set, draws the chip as a row of keys on a keyboard, one for each name, in place of the lead, the
	// label and the fill. The room for the cross is kept whether it shows or not, so nothing moves as it fades. The
	// label is still its name for a screen reader.
	Keys []string
	// Outline draws the keys as outlines alone, for keys offered and not yet taken.
	Outline bool
	// OnRemove runs on the UI goroutine when the cross is clicked, or Delete or Backspace is pressed; a non-nil
	// result is sent to the application as the chip's intent.
	OnRemove func(u *gunim.UI) gunim.Intent
	// OnClick, when set, runs on the UI goroutine as the chip is pressed outside its cross, or Enter or Space is
	// pressed on it; a non-nil result is sent to the application as the chip's intent.
	OnClick func(u *gunim.UI) gunim.Intent

	fieldText, labelText shapedText
	fieldEll, labelEll   fitText
	// leadW is the room the lead and the gap after it take, from the last layout.
	leadW float32
	// size is the chip's box and crossX the middle of its cross, from
	// the last layout or paint.
	size   geom.Size
	crossX float32
	// face is the chip's own height in its box, from the last layout.
	face  float32
	click Clicker
	// cross is how far the cross has faded in, grew how far the last step took it, and laid that the chip has been
	// laid out.
	cross *anim.Float
	grew  float32
	laid  bool
	// caps are the keys' names, shaped, and capsW how wide they all are.
	caps  []shapedText
	capsW float32
}

// NewChip returns a chip showing field and label.
func NewChip(field, label string) *Chip {
	c := &Chip{Control: newControl(), Field: field, Label: label, cross: anim.NewFloat(1)}
	c.Add(c.cross)
	return c
}

// SetCross shows or hides the cross and sends no intent, for a row of chips that keeps quiet until it is wanted. The
// text stays where it is, and the chip's end glides out to make room as the cross fades in. Delete and Backspace still
// remove it. Once the chip is laid out it glides; before that, or with a nil u, it jumps.
func (c *Chip) SetCross(show bool, u *gunim.UI) {
	to := float32(0)
	if show {
		to = 1
	}
	if !c.laid || u == nil {
		c.cross.Jump(to)
		return
	}
	if c.cross.Target() != to {
		c.cross.Animate(to, Quick.Get(u.Theme()))
		u.Invalidate()
	}
}

// crossShown is how much of the cross's room the chip gives it, from 0 to 1.
func (c *Chip) crossShown() float32 { return min(max(c.cross.Value(), 0), 1) }

// Step implements [gunim.Animator].
func (c *Chip) Step(dt time.Duration) bool {
	was := c.crossShown()
	moving := c.Control.Step(dt)
	c.grew = c.crossShown() - was
	return moving
}

// SizeMoved implements [gunim.SizeMover]: the chip's end glides as the cross comes and goes.
func (c *Chip) SizeMoved() geom.Size {
	if len(c.Keys) > 0 {
		return geom.Size{}
	}
	return geom.Sz(c.grew*c.size.H/2, 0)
}

// Children implements [gunim.Composite]: the lead, where there is one.
func (c *Chip) Children() []gunim.Node {
	if c.Lead == nil {
		return nil
	}
	return []gunim.Node{c.Lead}
}

// pad is the room at the chip's start, and at its end while the cross is hidden, in a chip h high.
func (c *Chip) pad(th *theme.Live, h float32) float32 {
	return ChipPadding.GetOr(th, h/2)
}

// Layout implements [gunim.Node].
func (c *Chip) Layout(cs gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	h := ChipHeight.Get(th)
	box := max(ChipBox.Get(th), h)
	top := (box - h) / 2
	c.face = h
	size := ChipSize.Get(th)
	if size <= 0 {
		size = TextSize.Get(th) * 0.9
	}
	gap := lengthOr(ChipGap, IconGap, th)
	c.laid = true
	c.follow(th)
	c.leadW = 0
	for kid := range kids.All {
		s := kid.Layout(gunim.Loose(geom.Sz(cs.Max.W, h)))
		in := max((h-s.H)/2, 0)
		kid.Place(geom.Pt(in, top+(h-s.H)/2))
		c.leadW = in + s.W + gap
	}
	if len(c.Keys) > 0 {
		if len(c.caps) != len(c.Keys) {
			c.caps = make([]shapedText, len(c.Keys))
		}
		pad, gap := ChipCapPad.Get(th), ChipCapGap.Get(th)
		c.capsW = gap * float32(len(c.Keys)-1)
		for i, k := range c.Keys {
			c.capsW += c.caps[i].shape(faceIn(Font, th), k, size).Advance + 2*pad
		}
		c.size = cs.Constrain(geom.Sz(c.leadW+c.capsW+h, box))
		c.crossX = c.size.W - h/2
		return c.size
	}
	pad := c.pad(th, h)
	w := pad
	if c.leadW > 0 {
		w = c.leadW
	}
	if c.Icon != nil {
		w += IconSize.Get(th) + gap
	}
	if c.Field != "" {
		w += c.fieldText.shape(faceIn(BoldFont, th), c.Field, size).Advance + gap
	}
	w += c.labelText.shape(faceIn(Font, th), c.Label, size).Advance
	shown := c.crossShown()
	c.size = cs.Constrain(geom.Sz(w+pad+shown*(h-pad), box))
	c.crossX = c.size.W - h/2
	return c.size
}

// Paint implements [gunim.Node].
func (c *Chip) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	defer c.faint(p, box)()
	// Its springs fade colours and the cross; the chip stays on whole pixels.
	defer p.Still()()
	th := f.Theme
	// The chip stands in the middle of its box, which may be taller, for a finger's press.
	outer := box
	if fh := c.face; fh > 0 && fh < box.H {
		box.H = fh
	}
	top := (outer.H - box.H) / 2
	c.size, c.crossX = outer, box.W-box.H/2
	if len(c.Keys) > 0 {
		for kid := range kids.All {
			kid.Paint(p)
		}
		defer p.Push(paint.Translate(geom.Pt(0, top)))()
		c.paintKeys(p, th, box)
		return
	}
	shift := p.Push(paint.Translate(geom.Pt(0, top)))
	// The text has the room up to the cross, which takes a square at the end, and takes less of it as it fades.
	shown := c.crossShown()
	pad, gap := c.pad(th, box.H), lengthOr(ChipGap, IconGap, th)
	end := box.W - pad - shown*(box.H-pad)
	fill := anim.Mix(anim.ColorCodec, ChipFill.Get(th), ChipHover.Get(th), c.hover.Value())
	if c.OnClick != nil {
		fill = anim.Mix(anim.ColorCodec, fill, ChipPress.Get(th), min(max(c.squash.Value(), 0), 1))
	}
	radius := chipRadius(th, box.H)
	edged(p, geom.Rect{Max: box.Point()}, radius, fill, ChipEdge.Get(th), ChipEdgeWidth.Get(th))
	shift()
	// The glow and the lead are where the press and the layout put them, in the whole box.
	c.paintGlow(p, geom.Rc(0, top, box.W, box.H), radius, th)
	for kid := range kids.All {
		kid.Paint(p)
	}
	defer p.Push(paint.Translate(geom.Pt(0, top)))()
	x := pad
	if c.leadW > 0 {
		x = c.leadW
	}
	ink := colorOr(ChipInk, Ink, th)
	if c.Icon != nil {
		if s := IconSize.Get(th); x+s <= end {
			drawIcon(p, th, c.Icon, geom.Rc(x, (box.H-s)/2, s, s), quietOr(ChipIconInk, th, ink, iconQuiet), 1)
			x += s + gap
		}
	}
	if c.Field != "" && x < end {
		run := c.fieldEll.fit(&c.fieldText, end-x)
		run.Paint(p, geom.Pt(x, (box.H-run.Height())/2), ChipField.Get(th))
		x += run.Advance + gap
	}
	if x < end {
		run := c.labelEll.fit(&c.labelText, end-x)
		run.Paint(p, geom.Pt(x, (box.H-run.Height())/2), ink)
	}
	// The ring goes round the cross, which is what the keys act on, or round the whole chip where it is a button.
	r := box.H / 2.6
	if c.OnClick != nil {
		c.paintRing(p, geom.Rect{Max: box.Point()}, radius, th)
	}
	if shown > 0.01 {
		if c.OnClick == nil {
			c.paintRing(p, geom.Rc(c.crossX-r, box.H/2-r, 2*r, 2*r), r, th)
		}
		paintCross(p, th, geom.Pt(c.crossX, box.H/2), box.H/3, fadedBy(c.crossInk(th, ink), shown))
	}
}

// chipRadius is a chip's corners' radius in th, for a chip h high: [ChipRadius], at most h/2.
func chipRadius(th *theme.Live, h float32) float32 { return max(min(ChipRadius.Get(th), h/2), 0) }

// crossInk is the cross's ink on a chip whose words are in ink: quiet at rest, and brightening as the pointer comes
// over it or the keyboard's ring comes round it.
func (c *Chip) crossInk(th *theme.Live, ink color.NRGBA) color.NRGBA {
	rest := quietOr(ChipCrossInk, th, ink, 0.5)
	hot := quietOr(ChipCrossHover, th, ink, 1)
	return anim.Mix(anim.ColorCodec, rest, hot, min(max(c.hover.Value(), c.ring.Value(), 0), 1))
}

// paintKeys draws the chip as keys on a keyboard, then the cross after them on a soft round that warms under the pointer.
func (c *Chip) paintKeys(p *paint.Painter, th *theme.Live, box geom.Size) {
	pad, gap, radius := ChipCapPad.Get(th), ChipCapGap.Get(th), ChipCapRadius.Get(th)
	ink := colorOr(ChipInk, Ink, th)
	x := c.leadW
	for i := range c.caps {
		if i >= len(c.Keys) {
			break
		}
		run := c.caps[i].run
		w := run.Advance + 2*pad
		if c.Outline {
			p.RRectStroke(geom.Rc(x+0.5, 0.5, w-1, box.H-2.5), radius, paint.Fill{}, paint.Stroke{Width: 1, Color: ChipCap.Get(th)})
		} else {
			p.RRect(geom.Rc(x, 0, w, box.H), radius, paint.Solid(ChipCapEdge.Get(th)))
			p.RRect(geom.Rc(x, 0, w, box.H-1.5), radius, paint.Solid(ChipCap.Get(th)))
		}
		run.Paint(p, geom.Pt(x+pad, (box.H-1.5-run.Height())/2), ink)
		x += w + gap
	}
	shown := c.crossShown()
	if shown < 0.01 {
		return
	}
	r := box.H / 2.6
	round := ChipHover.Get(th)
	round.A = uint8(float32(round.A) * min(max(c.hover.Value(), 0), 1))
	at := geom.Pt(c.crossX, box.H/2)
	p.RRect(geom.Rc(at.X-r, at.Y-r, 2*r, 2*r), r, paint.Solid(round))
	c.paintRing(p, geom.Rc(at.X-r, at.Y-r, 2*r, 2*r), r, th)
	paintCross(p, th, at, box.H*0.42, fadedBy(c.crossInk(th, ink), shown))
}

// paintCross draws icon.X centred on at, with strokes size long and as thick as an icon's.
func paintCross(p *paint.Painter, th *theme.Live, at geom.Point, size float32, c color.NRGBA) {
	s := size * math.Sqrt2
	paintSmallIcon(p, th, icon.X, geom.Rc(at.X-s/2, at.Y-s/2, s, s), c)
}

// Handle implements [gunim.Handler]: a click on the cross removes the
// chip, and so do Delete and Backspace.
func (c *Chip) Handle(e input.Event, u *gunim.UI) bool {
	c.showTip(e, u, c)
	th := u.Theme()
	if c.Disabled {
		return c.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerMove:
		to := float32(0)
		if c.OnClick != nil || e.Pos.X >= c.crossX-c.faceH()/2 {
			to = 1
		}
		c.hover.Animate(to, Quick.Get(th))
	case input.PointerLeave:
		c.hover.Animate(0, Settle.Get(th))
		c.squash.Animate(0, Settle.Get(th))
	case input.PointerDown:
		at := c.target(e.Pos)
		if e.Button != input.ButtonPrimary || at < 0 {
			return false
		}
		c.click.Press(e, at)
		if at == chipBody {
			c.held = true
			c.squashIn(th)
		}
		return true
	case input.PointerUp:
		// A disable on the way drops held, and the body's press then acts on nothing.
		held := c.held
		c.held = false
		c.squash.Animate(0, Settle.Get(th))
		if c.click.Release(e, c.target(e.Pos)) {
			if c.click.at == chipBody {
				if held {
					c.fire(u)
				}
			} else {
				c.remove(u)
			}
		}
		return true
	case input.KeyPress:
		if (e.Key == input.KeyDelete || e.Key == input.KeyBackspace) && e.Mods == 0 {
			c.remove(u)
			return true
		}
		return c.clickKey(e, u)
	case input.KeyRelease:
		return c.clickKey(e, u)
	case input.FocusLost, input.WindowFocusLost:
		if c.OnClick != nil {
			c.keyAct(e, u, true, Settle)
		}
	}
	return c.ringFollows(e, th)
}

// The chip's targets: its cross, and its body where it has OnClick.
const (
	chipCross = 0
	chipBody  = 1
)

// target is the chip's target at pos: the cross, the body where it has OnClick, or -1 for none.
func (c *Chip) target(pos geom.Point) int {
	switch {
	case c.onCross(pos) >= 0:
		return chipCross
	case c.OnClick != nil && over(pos, c.size) == 0:
		return chipBody
	}
	return -1
}

// clickKey follows Enter and Space on a chip with OnClick, which press it, and reports whether it took e.
func (c *Chip) clickKey(e input.Event, u *gunim.UI) bool {
	if c.OnClick == nil {
		return false
	}
	act, took := c.keyAct(e, u, true, Settle)
	if act {
		c.fire(u)
	}
	return took
}

// fire runs OnClick.
func (c *Chip) fire(u *gunim.UI) {
	c.keys.Drop()
	act0(u, c, gunim.CuePress, c.OnClick)
}

// faceH is the chip's own height, in its box.
func (c *Chip) faceH() float32 {
	if c.face > 0 {
		return c.face
	}
	return c.size.H
}

// onCross is the cross's target: 0 for pos on it, and -1 elsewhere.
func (c *Chip) onCross(pos geom.Point) int {
	if pos.X < c.crossX-c.faceH()/2 || c.cross.Target() == 0 {
		return -1
	}
	return over(pos, c.size)
}

func (c *Chip) remove(u *gunim.UI) { act0(u, c, gunim.CuePress, c.OnRemove) }

// Access implements [gunim.Accessible]: the chip reads as a button that
// removes it, or, with OnClick, as a button named by its label, which offers Remove too while it shows its cross.
func (c *Chip) Access() access.Info {
	name := c.Label
	if c.Field != "" {
		name = c.Field + " " + c.Label
	}
	if c.OnClick != nil {
		info := access.Info{Role: access.RoleButton, Name: c.accessName(name), State: c.accessState(),
			Actions: []string{access.ActionPress}}
		if c.cross.Target() > 0 {
			info.Actions = append(info.Actions, chipRemove)
		}
		return c.accessHeld(info)
	}
	return c.accessHeld(access.Info{Role: access.RoleButton, Name: "Remove " + name, State: c.accessState(),
		Actions: []string{access.ActionPress}})
}

// chipRemove is the screen reader's action that removes a chip with OnClick, whose press opens it.
const chipRemove = "Remove"

// AccessAct implements [gunim.AccessActor].
func (c *Chip) AccessAct(r access.Request, u *gunim.UI) bool {
	if c.Disabled {
		return false
	}
	switch {
	case r.Action == access.ActionPress && c.OnClick != nil:
		c.keyPress(u, Settle)
		c.fire(u)
	case r.Action == access.ActionPress, r.Action == chipRemove && c.OnClick != nil:
		c.remove(u)
	default:
		return false
	}
	return true
}

// Wrap sets its children in a row, and starts a new row where the next
// child would pass its width, as words wrap. It arrives with the
// children it was built with, and more come and go with
// [gunim.UI.Insert] and [gunim.UI.Remove].
type Wrap struct {
	// Gap is the space between children, and the theme's [Gap] when
	// unset.
	Gap theme.Token[float32]
	// Justify packs each line at the start, or with JustifyEnd at the end. The rest read as the start.
	Justify Justify
	// Cross puts each child at the top of its line, or with CrossCenter or CrossEnd in its middle or at its bottom.
	Cross Cross

	kids []gunim.Node
	// lines is how many rows the last layout made, wide the width of its widest and tall their height together.
	lines      int
	wide, tall float32
}

// NewWrap returns a wrap of kids.
func NewWrap(kids ...gunim.Node) *Wrap { return &Wrap{Gap: Gap, kids: kids} }

// Children implements [gunim.Composite].
func (w *Wrap) Children() []gunim.Node { return w.kids }

// Layout implements [gunim.Node]. The wrap is as wide as it is given,
// and as tall as its rows.
func (w *Wrap) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	gap := float32(0)
	if w.Gap.Key() != "" {
		gap = w.Gap.Get(f.Theme)
	}
	width := c.Max.W
	var x, y, line float32
	// start is the first child of the line being filled, and at and sizes where each child goes and how big it is
	start := 0
	var at []geom.Point
	var sizes []geom.Size
	w.lines, w.wide = 0, 0
	endLine := func() {
		if start < len(at) {
			w.lines, w.wide = w.lines+1, max(w.wide, x-gap)
		}
		var spare float32
		if w.Justify == JustifyEnd && start < len(at) {
			spare = max(0, width-(x-gap))
		}
		for i := start; i < len(at); i++ {
			at[i].X += spare
			switch w.Cross {
			case CrossCenter:
				at[i].Y += (line - sizes[i].H) / 2
			case CrossEnd:
				at[i].Y += line - sizes[i].H
			case CrossStart, CrossStretch:
			}
		}
		start = len(at)
	}
	for kid := range kids.All {
		s := kid.Layout(gunim.Loose(geom.Sz(width, 0)))
		if x > 0 && x+s.W > width {
			endLine()
			x, y, line = 0, y+line+gap, 0
		}
		at, sizes = append(at, geom.Pt(x, y)), append(sizes, s)
		x += s.W + gap
		line = max(line, s.H)
	}
	endLine()
	i := 0
	for kid := range kids.All {
		kid.Place(at[i])
		i++
	}
	w.tall = y + line
	return c.Constrain(geom.Sz(width, w.tall))
}

// Paint implements [gunim.Node].
func (w *Wrap) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}
