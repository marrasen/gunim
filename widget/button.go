// Package widget holds the widgets built on gunim's core.
//
// They are as much worked examples as they are a widget set: each one
// shows how the optional interfaces fit together. A widget animates by
// owning [anim] values and embedding [anim.Group]; it takes input by
// implementing [gunim.Handler]; it animates in and out by implementing
// [gunim.Transitioner].
package widget

import (
	"image/color"
	"math"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// Button is a labelled, clickable rectangle.
//
// Every visible reaction it has is a spring. Hovering warms the fill,
// pressing squashes it slightly, focusing grows a ring around it. All
// three can be part way through at once and stay independent, because
// each is its own value with its own motion. Each animates a state from
// 0 to 1, and the look comes from the theme every frame, so a theme
// switch lands in the middle of a hover without a jolt.
type Button struct {
	// Control gives the button Disabled, Tooltip and KeepFocus, and its
	// group makes it an Animator, so the engine steps its values and
	// knows to keep drawing while any of them is moving.
	Control

	Label string
	// Icon shows before the label, in the label's colour. A button with an icon and no label is square.
	Icon *icon.Icon
	// IconSize, when set, is the icon's size in place of [IconSize]; a button with an icon and no label then fits
	// the icon with [IconPadding] around it.
	IconSize theme.Token[float32]
	// Ink, when set, colours the label and the icon in place of the kind's ink.
	Ink theme.Token[color.NRGBA]
	// IconInk, when set, colours the icon at rest in place of the label's ink, for a design that dims it. Under the
	// pointer, held or open, the icon glides to [ButtonIconHover].
	IconInk theme.Token[color.NRGBA]
	// Face, when set, is the label's face in place of [ButtonFont], as a ghost button in regular weight beside
	// buttons in medium.
	Face theme.Token[*text.Face]
	// Small draws the button at the small size: [ButtonSmallHeight] high, with [ButtonSmallPadding] at its ends,
	// [ButtonSmallRadius] corners and a [ButtonSmallIcon] icon.
	Small bool
	// Active shows the button as on, as a toggle that is on does: its ink turns to [ButtonActiveInk], and a plain
	// button's fill and edge to [ButtonActiveFill] and [ButtonActiveEdge], [ButtonActiveHover] under the pointer. The
	// look fades in and out with the theme's Quick motion.
	Active bool
	// Ghost leaves the fill clear until the pointer is over the button. A danger button with Ghost and a label takes
	// [ButtonQuietDanger]'s colours, its red words on the ground and its faint red under the pointer, so its words
	// read on a clear fill.
	Ghost bool
	// Chevron draws a chevron at the button's end, after the label, in [ButtonChevron], for a button that opens a
	// menu or a list, as a [MenuButton] does. It turns over while the button holds its open look (SetOpen), and a
	// screen reader hears that the button has a popup.
	Chevron bool
	// Wrap sets a label too long for the width the button is given on more lines, broken between words and
	// centred, and the button grows taller to hold them, where it would end the label in "…". A word too wide for
	// a line of its own is broken between its letters. It is for a page of buttons as wide as the page, on a
	// phone whose text is large. A label that fits shows as without Wrap. Given too little height for every line,
	// the button shows the lines that fit, and the last ends in "…".
	Wrap bool
	// Kind says how much the button stands out: plain, primary for the
	// action a dialog expects, or danger for one that destroys, such as
	// Delete.
	Kind ButtonKind
	// OnClick runs on the UI goroutine when the button is clicked, or
	// pressed by Space or Enter, once however long the key is held. It may act in the window through u; a
	// non-nil result is sent to the application as the button's intent.
	// [Sends] makes one that only sends an intent.
	OnClick func(u *gunim.UI) gunim.Intent

	// size is the button's size at its last layout, for telling a
	// release over it from one outside.
	size geom.Size
	// walked runs from 0 to 1 while the keyboard is on the button by a
	// group's arrow keys: it lights as under the pointer, with no ring,
	// which is for Tab.
	walked *anim.Float
	// lit runs from 0 to 1 as Active turns on.
	lit *anim.Float
	// opened says the button holds its open look, as SetOpen sets it, and open glides the look in and out.
	opened bool
	open   *anim.Float
	// folded says the label is folded away, as SetLabelFolded sets it, and fold runs from 0, the label shown, to 1,
	// the icon alone.
	folded bool
	fold   *anim.Float
	// span is how much narrower the label folded away makes the button, as last laid out, and grew how far the
	// last Step widened it by the fold: a Flex keeps what follows against it (SizeMoved).
	span, grew float32
	// tone fades the colours from look was to look is, so a primary or
	// danger button comes up from the plain button's colours. A look is a
	// kind as [Button.look] gives it.
	tone    *anim.Float
	was, is ButtonKind
	click   Clicker
	text    shapedText
	// self is the node the button sends from, when it is part of a larger one.
	self gunim.Node
	// bare draws the button as a Ghost, for a menu button with an icon alone.
	bare bool
	// tool is the [Toolbar] the button is one of, or nil: the toolbar sizes it, and it lights by its fill alone.
	tool *Toolbar
	ell  fitText
	// lines is the label set on more lines by Wrap, and wrapped says the last layout needed them. maxLines is the
	// most lines the last layout had height for, 0 for no limit.
	lines    laidText
	wrapped  bool
	maxLines int
	// readableActive is the ink of the button on where the theme leaves [ButtonActiveInk] unset.
	readableActive activeInk
	// still makes the button take no press, by the pointer, a finger, the keys or a screen reader, and read as a
	// label, about its words: a crumb for the place that shows. It keeps the keyboard, for a group's arrows to pass
	// over it.
	still bool
	about string
}

// setStill makes the button still, or a button again; see still. A press under way, and its light, end.
func (b *Button) setStill(on bool, u *gunim.UI) {
	if on == b.still {
		return
	}
	b.still = on
	if !on {
		return
	}
	b.cancelPress(u, Bounce)
	b.over = false
	if u == nil {
		b.hover.Jump(0)
		return
	}
	b.hover.Animate(0, Settle.Get(u.Theme()))
}

// NewButton returns a button showing label.
func NewButton(label string) *Button {
	b := &Button{}
	b.init(label)
	return b
}

// init makes b a new button showing label, for a widget that is a button and more, as [MenuButton] is.
func (b *Button) init(label string) {
	*b = Button{
		Control: newControl(),
		Label:   label,
		walked:  anim.NewFloat(0),
		lit:     anim.NewFloat(0),
		open:    anim.NewFloat(0),
		fold:    anim.NewFloat(0),
		tone:    anim.NewFloat(1),
		// Every click counts, the fast second of a double click too, as for a + pressed again and again.
		click: Clicker{Repeats: true},
	}
	b.Add(b.walked, b.lit, b.open, b.fold, b.tone)
}

// Sends returns a callback for an OnClick that sends in and does
// nothing else, as most buttons do.
func Sends(in gunim.Intent) func(*gunim.UI) gunim.Intent {
	return func(*gunim.UI) gunim.Intent { return in }
}

// send sends in from n, when there is one.
func send(u *gunim.UI, n gunim.Node, in gunim.Intent) {
	if in != nil {
		u.Send(n, in)
	}
}

// Handle implements [gunim.Handler].
func (b *Button) Handle(e input.Event, u *gunim.UI) bool {
	if b.still {
		switch e.(type) {
		case input.PointerEnter, input.PointerMove, input.PointerLeave, input.PointerDown, input.PointerUp,
			input.KeyPress, input.KeyRelease:
			// What lies round it takes them, as a row that slides; nothing lights.
			return false
		}
	}
	b.showTip(e, u, b.node())
	th := u.Theme()
	if b.Disabled {
		if _, lost := e.(input.FocusLost); lost {
			b.walked.Animate(0, Settle.Get(th))
		}
		return b.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		b.hover.Animate(1, Quick.Get(th))
		// Coming back while still held presses it again.
		if b.held {
			b.squash.Animate(1, Quick.Get(th))
		}
	case input.PointerLeave:
		b.hover.Animate(0, Settle.Get(th))
		// The button keeps the pointer while it is held. Leaving eases
		// the press off, and releasing out here cancels it.
		b.squash.Animate(0, Bounce.Get(th))
	case input.PointerDown:
		// The primary button presses; the others pass by, so a right
		// click reaches a context menu round the button.
		if e.Button != input.ButtonPrimary {
			return false
		}
		b.held = true
		b.click.Press(e, 0)
		b.squashIn(th)
	case input.PointerUp:
		if !b.held {
			return false
		}
		b.held = false
		b.squash.Animate(0, Bounce.Get(th))
		if b.click.Release(e, over(e.Pos, b.size)) {
			b.fire(u)
		}
	case input.KeyPress, input.KeyRelease:
		// Keyboard activation runs the same squash, so the button looks pressed however it was reached.
		act, took := b.keyAct(e, u, true, Bounce)
		if act {
			b.fire(u)
		}
		return took
	case input.FocusGained:
		// In a group, the button with the keyboard is the one the group
		// has selected, lit however the keyboard came: the arrows, or
		// the application putting it there. The group's ring, if any,
		// says where the keyboard is.
		if e.Step != 0 || e.Grouped {
			b.walked.Animate(1, Quick.Get(th))
		}
		return false
	case input.FocusRing:
		if e.On && e.Grouped {
			// The group round it rings the whole; the button lights.
			b.ring.Animate(0, RingFade.Get(th))
			b.walked.Animate(1, Quick.Get(th))
			break
		}
		b.ring.Animate(ringTo(e), RingFade.Get(th))
	case input.FocusLost:
		b.keyAct(e, u, true, Bounce)
		b.ring.Animate(0, RingFade.Get(th))
		b.walked.Animate(0, Settle.Get(th))
	case input.WindowFocusLost:
		// The window's keys go with it, and Space held on the button lets go with nothing acting.
		b.keyAct(e, u, true, Bounce)
		return false
	default:
		return false
	}
	return true
}

// SetOpen holds the button in its open look while on, for as long as a menu or a list it opened shows: lit as under
// the pointer, with a line in [Accent] round its inside edge. [ContextMenu.ToggleBy] sets it as the menu it opens from
// the button opens and closes. Once the button is laid out, the look glides in and out with the theme's Quick motion;
// before, or with a nil u, it jumps.
func (b *Button) SetOpen(on bool, u *gunim.UI) {
	if on == b.opened {
		return
	}
	b.opened = on
	if !b.laid || u == nil {
		b.open.Jump(anim.OnOff(on))
		return
	}
	b.open.Animate(anim.OnOff(on), Quick.Get(u.Theme()))
	u.Invalidate()
}

// Open reports whether the button holds its open look.
func (b *Button) Open() bool { return b.opened }

// SetLabelFolded folds a button with an icon and a label down to its icon alone, or opens it out again, for a bar
// that gives its buttons less room as its window narrows. The button narrows to a square as its label fades, and the
// icon glides to the middle, with the theme's Quick motion once the button is laid out; before, or with a nil u, it
// jumps. The label stays the button's name, for a screen reader. A button with no icon, or no label, is as it was.
func (b *Button) SetLabelFolded(folded bool, u *gunim.UI) {
	if folded == b.folded {
		return
	}
	b.folded = folded
	if !b.laid || u == nil {
		b.fold.Jump(anim.OnOff(folded))
		return
	}
	b.fold.Animate(anim.OnOff(folded), Quick.Get(u.Theme()))
	u.Invalidate()
}

// Widths returns how wide the button is on one line with its label, and with the label folded away
// (SetLabelFolded), for a container that decides by the room it has which labels to fold. A button that does not
// fold, without an icon or a label, is as wide both ways.
func (b *Button) Widths(th *theme.Live) (label, folded float32) {
	h := b.height(th)
	switch {
	case b.Label != "" || b.Icon == nil || b.Chevron:
		label = b.content(th) + 2*b.padding(th) + b.chevronRoom(th)
	case b.tool != nil:
		label = h
	case b.IconSize.Key() != "":
		label = b.iconSize(th) + 2*IconPadding.Get(th)
	default:
		label = h
	}
	if b.Icon == nil || b.Label == "" {
		return label, label
	}
	return label, h + b.chevronRoom(th)
}

// LabelFolded reports whether the label is folded away (SetLabelFolded).
func (b *Button) LabelFolded() bool { return b.folded }

// Step implements [gunim.Animator], and keeps how far the fold moved the width.
func (b *Button) Step(dt time.Duration) bool {
	was := b.folding()
	moving := b.Control.Step(dt)
	b.grew = (was - b.folding()) * b.span
	return moving
}

// SizeMoved implements [gunim.SizeMover]: the button's width glides as its label folds away and back
// (SetLabelFolded), so what stands beside it in a [Flex] stays against it on every frame.
func (b *Button) SizeMoved() geom.Size { return geom.Sz(b.grew, 0) }

// folding is how far the label is folded away, from 0 to 1, for a button with an icon and a label.
func (b *Button) folding() float32 {
	if b.Icon == nil || b.Label == "" {
		return 0
	}
	return clamp01(b.fold.Value())
}

// fire runs OnClick, which acts in the window first, and sends its
// intent second.
//
// That order is the point of the whole arrangement: a button that
// closes a dialog closes it on this frame, and the application hears
// about it whenever it gets round to reading. The interface stays fluid
// while the work queues up behind it.
func (b *Button) fire(u *gunim.UI) {
	b.keys.Drop()
	act0(u, b.node(), gunim.CuePress, b.OnClick)
}

// Layout implements [gunim.Node].
func (b *Button) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	th := f.Theme
	// Given less height than it asks, as a floating button keeps its own while large text makes a button's taller,
	// the button is as tall as it is given: an icon alone stays square, and a label folds away to that square.
	h := b.height(th)
	if bounded(c.Max.H) {
		h = max(min(h, c.Max.H), 0)
	}
	w := h
	switch {
	case b.Label != "" || b.Icon == nil || b.Chevron:
		w = b.content(th) + 2*b.padding(th) + b.chevronRoom(th)
		b.wrapped, b.maxLines = false, 0
		b.span = max(0, w-h-b.chevronRoom(th))
		if t := b.folding(); t > 0 {
			// Folding, it narrows to the square it is with its icon alone, and its chevron's room, on one line.
			w += (h + b.chevronRoom(th) - w) * t
			break
		}
		if b.Wrap && b.Label != "" && bounded(c.Max.W) && w > c.Max.W {
			pad := b.wrapPad(th, h)
			para := b.wrap(f, c.Max.W)
			if room := c.Max.H - 2*pad; bounded(c.Max.H) && para.Size.H > room && para.LineHeight > 0 {
				// Only the lines that fit, the last ending in "…".
				b.maxLines = max(int(room/para.LineHeight), 1)
				para = b.wrap(f, c.Max.W)
			}
			b.wrapped = len(para.Lines) > 1
			if b.wrapped {
				w = c.Max.W
				h = max(h, para.Size.H+2*pad)
			}
		}
	case b.tool != nil:
		// Square at the toolbar's size, with the icon at its own.
	case b.IconSize.Key() != "":
		w = b.iconSize(th) + 2*IconPadding.Get(th)
		h = w
	}
	if on := float32(0); b.Active != (b.lit.Target() == 1) {
		if b.Active {
			on = 1
		}
		b.lit.Animate(on, Quick.Get(th))
	}
	b.follow(th)
	b.size = c.Constrain(geom.Sz(w, h))
	// The colours follow the look, so a danger button that turns Ghost, or gets or loses its label, fades too.
	if look := b.look(b.Kind); look != b.is {
		b.was, b.is = b.is, look
		b.tone.Jump(0)
		b.tone.Animate(1, anim.Tween{Duration: toneTime})
	}
	return b.size
}

// wrap lays the label out on more lines, in a button width wide, with the padding Paint leaves, and no more than
// maxLines lines.
func (b *Button) wrap(f gunim.Frame, width float32) text.Paragraph {
	th := f.Theme
	room := width - 2*min(b.padding(th), width/4) - b.chevronRoom(th)
	if b.Icon != nil {
		room -= b.iconSize(th) + b.gap(th)
	}
	st := f.TextStyle(TextSize.Get(th))
	st.Align, st.MaxLines = text.AlignCenter, b.maxLines
	return b.lines.layout(b.face(th), b.Label, st, max(room, 1))
}

// wrapPad is the room above and below a wrapped label: what a button of one line h high leaves round its line.
func (b *Button) wrapPad(th *theme.Live, h float32) float32 {
	line := b.text.shape(b.face(th), b.Label, TextSize.Get(th)).Height()
	return max((h-line)/2, 4)
}

// node is the button as the tree knows it, which is the whole widget
// when the button is part of a larger one.
func (b *Button) node() gunim.Node {
	if b.self != nil {
		return b.self
	}
	return b
}

// Paint implements [gunim.Node].
func (b *Button) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer b.faint(p, box)()
	th := f.Theme
	r := geom.Rect{Max: box.Point()}
	radius := b.radius(th)

	// Squash toward the centre while held. Scaling about the middle is
	// what makes it read as a press.
	if s := 1 - ButtonSquash.Get(th)*b.squash.Value(); s != 1 {
		defer p.Push(paint.Scale(s, r.Center()))()
	}
	if !b.squash.Active() && (!b.Chevron || !b.open.Active()) {
		// Only colours fade: the button stays on whole pixels. A turning chevron glides.
		defer p.Still()()
	}

	// The focus ring grows outward from the button's edge. A toolbar's button draws it inside itself, over its
	// fill, as its neighbours and the toolbar's edge stand close round it.
	if b.tool == nil {
		b.paintRing(p, r, radius, th)
	}

	fromRest, fromHover, fromInk, fromEdge := kindColours(b.was)
	rest, hover, ink, edgeTok := kindColours(b.is)
	t := min(max(b.tone.Value(), 0), 1)
	mix := func(from, to theme.Token[color.NRGBA]) color.NRGBA {
		return anim.Mix(anim.ColorCodec, from.Get(th), to.Get(th), t)
	}
	restFill, hoverFill := mix(fromRest, rest), mix(fromHover, hover)
	ghost := b.Ghost || b.bare
	// A plain button in a toolbar lights by its fill alone, and its fill deepens as it is pressed.
	flat := b.tool != nil && b.is == ButtonPlain && b.was == ButtonPlain
	if flat {
		ghost = true
		hoverFill = fieldColor(ToolbarButtonHover, th, toolHover)
	}
	if ghost {
		restFill = hoverFill
		restFill.A = 0
	}
	open := min(max(b.open.Value(), 0), 1)
	lit := max(b.hover.Value(), min(b.walked.Value(), 1))
	hot := clamp01(max(lit, open))
	fill := anim.Mix(anim.ColorCodec, restFill, hoverFill, hot)
	// on is how far the button shows as on. A plain button's fill and edge then turn to the active ones, a tint of
	// the accent, so it reads as on at a glance: tinted is how far, faded with the kind as it changes.
	on := clamp01(b.lit.Value())
	tinted := on * (kindPlain(b.was)*(1-t) + kindPlain(b.is)*t)
	if tinted > 0 {
		active := anim.Mix(anim.ColorCodec, fieldColor(ButtonActiveFill, th, activeFill),
			fieldColor(ButtonActiveHover, th, activeHover), hot)
		fill = anim.Mix(anim.ColorCodec, fill, active, tinted)
	}
	if flat {
		// Pressed, a toolbar's button deepens, on or off.
		fill = anim.Mix(anim.ColorCodec, fill, fieldColor(ToolbarButtonPress, th, toolPress), clamp01(b.squash.Value()))
	}
	// While its popup shows, the edge turns to the accent: the button's open look.
	edge := mix(fromEdge, edgeTok)
	if tinted > 0 {
		edge = anim.Mix(anim.ColorCodec, edge, fieldColor(ButtonActiveEdge, th, activeEdge), tinted)
	}
	edge = anim.Mix(anim.ColorCodec, edge, Accent.Get(th), open)
	switch {
	case flat:
		// The open look keeps its accent line; the plain edge stays off, and on, the button lights by its fill and
		// ink, with [ToolbarActiveEdge] where a theme sets it.
		edge = paint.Faded(Accent.Get(th), open)
		if on := ToolbarActiveEdge.Get(th); on.A > 0 && tinted > 0 {
			edge = anim.Mix(anim.ColorCodec, paint.Faded(on, tinted), edge, open)
		}
	case ghost:
		edge = paint.Faded(edge, clamp01(max(lit, open, tinted)))
	}
	if shadow := ButtonShadow.Get(th); shadow.A > 0 && !ghost {
		// Cast down and to the right, and pressed into it while held.
		off := 4 * (1 - min(max(b.squash.Value(), 0), 1))
		p.RRect(geom.Rect{Min: geom.Pt(r.Min.X+off, r.Min.Y+off), Max: geom.Pt(r.Max.X+off, r.Max.Y+off)}, min(radius, box.H/2), paint.Solid(shadow))
	}
	edged(p, r, min(radius, box.H/2), fill, edge, ButtonEdgeWidth.Get(th))
	b.paintGlow(p, r, min(radius, box.H/2), th)
	if b.tool != nil {
		in := FocusGap.Get(th) + FocusWidth.Get(th)
		b.paintRing(p, r.Inset(geom.Uniform(in)), max(min(radius, box.H/2)-in, 0), th)
	}
	inked := mix(fromInk, ink)
	if b.Ink.Key() != "" {
		inked = b.Ink.Get(th)
	}
	var quiet color.NRGBA
	if ButtonChevron.Share(th) < 1 {
		// The label's ink, taken part way to the fill under it, so the chevron is quieter on any theme's colours.
		ground := mix(fromRest, rest)
		if ground.A < 0x80 {
			ground = Background.Get(th)
		}
		ground.A = 0xff
		quiet = anim.Mix(anim.ColorCodec, inked, ground, chevronQuiet)
	}
	chevInk := ButtonChevron.GetOr(th, quiet)
	iconInk := b.iconInk(th, inked, ghost, t, clamp01(max(hot, b.squash.Value())))
	if on > 0 {
		activeInk := ButtonActiveInk.GetOr(th, b.readableActive.of(th))
		chevInk = anim.Mix(anim.ColorCodec, chevInk, activeInk, on)
		inked = anim.Mix(anim.ColorCodec, inked, activeInk, on)
		iconInk = anim.Mix(anim.ColorCodec, iconInk, activeInk, on)
	}
	// Squeezed, the icon keeps to the button's left edge, and the label
	// ends in an ellipsis inside the padding, before the chevron.
	pad := min(b.padding(th), box.W/4)
	if b.Label == "" && !b.Chevron {
		pad = 0
	}
	chev := b.chevronRoom(th)
	if chev > 0 {
		// The chevron keeps to the button's end, and the label and icon centre in the room before it.
		c := geom.Pt(box.W-pad-chevron/2, box.H/2)
		ink := chevInk
		// Drawn last, after the icon and the label.
		defer func() {
			defer p.Push(paint.Rotate(math.Pi*open, c))()
			paintChevron(p, th, c, ink)
		}()
	}
	x := max((box.W-chev-b.content(th))/2, pad)
	end := box.W - pad - chev
	folding := b.folding()
	if b.Icon != nil {
		s := b.iconSize(th)
		if b.Label == "" {
			x = max((box.W-chev-s)/2, 0)
		} else if folding > 0 {
			// The icon glides from before the label to the middle.
			x += (max((box.W-chev-s)/2, 0) - x) * folding
		}
		drawIcon(p, th, b.Icon, geom.Rc(x, (box.H-s)/2, s, s), iconInk, 1)
		x += s + b.gap(th)
	}
	if folding > 0 {
		// The label fades as it is folded away, cut to the room left, as a squeezed one is.
		if folding >= 1 {
			return
		}
		inked = paint.Faded(inked, 1-folding)
	}
	if b.wrapped && b.Label != "" && x < end {
		para := b.wrap(f, box.W)
		if b.Icon == nil {
			x = (box.W - chev - para.Size.W) / 2
		}
		para.Paint(p, geom.Pt(x, (box.H-para.Size.H)/2), inked)
		return
	}
	if b.Label != "" && x < end {
		b.text.shape(b.face(th), b.Label, TextSize.Get(th))
		run := b.ell.fit(&b.text, end-x)
		run.Paint(p, geom.Pt(x, (box.H-run.Height())/2), inked)
	}
}

// iconSize is the size the button draws its icon at.
func (b *Button) iconSize(th *theme.Live) float32 {
	switch {
	case b.IconSize.Key() != "":
		return b.IconSize.Get(th)
	case b.Small:
		return ButtonSmallIcon.Get(th)
	}
	return IconSize.Get(th)
}

// height, padding and radius are the button's height, the room at its ends and its corners, at its size.
func (b *Button) height(th *theme.Live) float32 {
	if b.tool != nil {
		return b.tool.buttonSize(th)
	}
	if b.Small {
		return ButtonSmallHeight.Get(th)
	}
	return ButtonHeight.Get(th)
}

func (b *Button) padding(th *theme.Live) float32 {
	if b.Small {
		return ButtonSmallPadding.Get(th)
	}
	return ButtonPadding.Get(th)
}

func (b *Button) radius(th *theme.Live) float32 {
	if b.Small {
		return ButtonSmallRadius.Get(th)
	}
	return ButtonRadius.Get(th)
}

// gap is the room between the icon and the label.
func (b *Button) gap(th *theme.Live) float32 { return lengthOr(ButtonGap, IconGap, th) }

// face is the label's face.
func (b *Button) face(th *theme.Live) *text.Face { return widgetFace(b.Face, ButtonFont, th) }

// chevronQuiet is how far a chevron's ink goes from the label's toward the button's fill, where the theme leaves
// [ButtonChevron] unset.
const chevronQuiet = 0.4

// chevronRoom is the room the chevron takes at the button's end, with [ButtonChevronGap] before it, or 0 without one.
func (b *Button) chevronRoom(th *theme.Live) float32 {
	if !b.Chevron {
		return 0
	}
	return chevron + ButtonChevronGap.Get(th)
}

// iconInk is the icon's ink in th, hot of the way from its ink at rest to its ink under the pointer, where inked is
// the label's ink. A plain button that shows an icon alone and no fill at rest, as an [IconButton] or a toolbar's
// button, rests in the quieter [ButtonIconInk], and a danger one in [ButtonDangerIcon]. Where the program sets the
// button's Ink, the icon keeps it at rest.
func (b *Button) iconInk(th *theme.Live, inked color.NRGBA, ghost bool, t, hot float32) color.NRGBA {
	// Another kind's icon keeps to its kind's colour: only a plain one takes the theme's own icon inks. An icon at
	// rest in the label's ink stays in it under the pointer, so the icon and the words stay one colour.
	plain := kindPlain(b.was)*(1-t) + kindPlain(b.is)*t
	rest, lit := inked, inked
	quieted := false
	switch {
	case b.IconInk.Key() != "":
		rest, quieted = b.IconInk.Get(th), true
	case b.Ink.Key() != "":
	case ghost && b.Label == "":
		quiet := fadedBy(inked, iconQuiet)
		rest, quieted = anim.Mix(anim.ColorCodec, quiet, ButtonIconInk.GetOr(th, quiet), plain), true
		// A danger icon on no fill takes danger's red: the strong ink a danger button's fill carries would sit on
		// the ground beside it.
		if danger := kindDanger(b.was)*(1-t) + kindDanger(b.is)*t; danger > 0 {
			rest = anim.Mix(anim.ColorCodec, rest, ButtonDangerIcon.GetOr(th, ButtonQuietInk.Get(th)), danger)
		}
	}
	if quieted && plain > 0 {
		lit = anim.Mix(anim.ColorCodec, inked, ButtonIconHover.GetOr(th, inked), plain)
	}
	if hot <= 0 {
		return rest
	}
	return anim.Mix(anim.ColorCodec, rest, lit, hot)
}

// kindPlain is 1 for the plain kind of button and 0 for the others.
func kindPlain(k ButtonKind) float32 {
	if k == ButtonPlain {
		return 1
	}
	return 0
}

// kindDanger is 1 for the danger kind of button and 0 for the others.
func kindDanger(k ButtonKind) float32 {
	if k == ButtonDanger {
		return 1
	}
	return 0
}

// activeInk is the ink of an active button where the theme leaves [ButtonActiveInk] unset: [Accent], taken toward
// [Ink] as little as reads at [readable] on the active fill and its hover, each laid over every ground a button
// stands on. It is kept for the colours it was worked out from, and worked out again only as they change.
type activeInk struct {
	from [9]color.NRGBA
	out  color.NRGBA
	made bool
}

// activeGrounds are the grounds a button stands on, under its active fill.
var activeGrounds = [5]theme.Token[color.NRGBA]{Background, CardFill, ToolbarFill, PanelFill, DialogFill}

// of is the active ink in th.
func (c *activeInk) of(th *theme.Live) color.NRGBA {
	from := [9]color.NRGBA{Accent.Get(th), Ink.Get(th), fieldColor(ButtonActiveFill, th, activeFill),
		fieldColor(ButtonActiveHover, th, activeHover)}
	for i, g := range activeGrounds {
		from[4+i] = g.Get(th)
	}
	if c.made && c.from == from {
		return c.out
	}
	c.from, c.made = from, true
	accent, ink, tints := from[0], from[1], from[2:4]
	var under [10]float64
	for i, g := range from[4:] {
		g.A = 0xff
		for k, tint := range tints {
			under[2*i+k] = paint.Luminance(laidOver(tint, g, tint.A))
		}
	}
	c.out = readableToward(accent, ink, under[:])
	return c.out
}

// readableToward is accent taken toward ink as little as reads at [readable] on every ground of the luminances
// under, and at ink's alpha, so it fades with [Ink] through a theme switch as the words do.
func readableToward(accent, ink color.NRGBA, under []float64) color.NRGBA {
	solid := ink
	solid.A = 0xff
	reads := func(t float32) bool {
		at := anim.Mix(anim.ColorCodec, accent, solid, t)
		at.A = 0xff
		l := paint.Luminance(at)
		for _, bg := range under {
			if (max(l, bg)+0.05)/(min(l, bg)+0.05) < readable {
				return false
			}
		}
		return true
	}
	t := float32(0)
	if !reads(0) {
		lo, hi := float32(0), float32(1)
		for range 12 {
			if mid := (lo + hi) / 2; reads(mid) {
				hi = mid
			} else {
				lo = mid
			}
		}
		t = hi
	}
	out := anim.Mix(anim.ColorCodec, accent, solid, t)
	out.A = uint8(int(out.A) * int(ink.A) / 0xff)
	return out
}

// activeFill, activeHover and activeEdge are an active button's fill, its fill under the pointer and its edge, made
// from [Accent] where the theme leaves their tokens unset.
func activeFill(th *theme.Live) color.NRGBA { return alpha(Accent.Get(th), 0x24) }

func activeHover(th *theme.Live) color.NRGBA { return alpha(Accent.Get(th), 0x38) }

func activeEdge(th *theme.Live) color.NRGBA { return alpha(Accent.Get(th), 0x8c) }

// content is the width of the button's icon and label, side by side.
func (b *Button) content(th *theme.Live) float32 {
	w := float32(0)
	if b.Label != "" || b.Icon == nil {
		w = b.text.shape(b.face(th), b.Label, TextSize.Get(th)).Advance
	}
	if b.Icon != nil {
		w += b.iconSize(th)
		if b.Label != "" {
			w += b.gap(th)
		}
	}
	return w
}

// toneTime is how long a button takes to fade into a new kind's colours.
const toneTime = 350 * time.Millisecond

// look is the kind whose colours a button of kind k takes: a danger button with Ghost and a label takes the quiet
// danger colours, as the strong ink a danger button's fill carries would sit on the ground under its clear fill.
func (b *Button) look(k ButtonKind) ButtonKind {
	if k == ButtonDanger && b.Ghost && b.Label != "" {
		return ButtonQuietDanger
	}
	return k
}

// kindColours returns the rest fill, hover fill, ink and edge of a kind.
func kindColours(k ButtonKind) (rest, hover, ink, edge theme.Token[color.NRGBA]) {
	switch k {
	case ButtonPrimary:
		return ButtonPrimaryFill, ButtonPrimaryHover, buttonPrimaryInk, ButtonPrimaryEdge
	case ButtonDanger:
		return ButtonDangerFill, ButtonDangerHover, ButtonStrongInk, ButtonDangerEdge
	case ButtonQuietDanger:
		return ButtonQuietFill, ButtonQuietHover, ButtonQuietInk, ButtonQuietEdge
	case ButtonPlain:
	}
	return ButtonFill, ButtonHover, buttonInk, ButtonEdge
}

var (
	// buttonPrimaryInk is a primary button's ink: its own where the theme sets one, and else the strong ink a theme
	// may have set for both before there was one.
	buttonPrimaryInk = ButtonPrimaryInk.Or(ButtonStrongInk)
	// buttonInk is a plain button's ink: its own where the theme sets one, and else [Ink].
	buttonInk = ButtonInk.Or(Ink)
)

// ButtonKind says how much a [Button] stands out.
type ButtonKind uint8

// The kinds of button.
const (
	// ButtonPlain is the usual button.
	ButtonPlain ButtonKind = iota
	// ButtonPrimary is the action a dialog expects, in the accent colour.
	ButtonPrimary
	// ButtonDanger is an action that destroys, such as Delete, in red.
	ButtonDanger
	// ButtonQuietDanger is an action that destroys but stands back, such as one at the foot of a sidebar: red words
	// and a red ring on a faint red, which fills in more under the pointer.
	ButtonQuietDanger
)
