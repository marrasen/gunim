package widget

import (
	"image/color"
	"math"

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

// RadioGroup tokens.
var (
	// RadioSize is the circle's size, and RadioGap the room between two choices.
	RadioSize = theme.Length("radio.size", 18)
	RadioGap  = theme.Length("radio.gap", 8)
	// RadioPadding is the room inside a choice's card.
	RadioPadding = theme.Insets("radio.padding", geom.Insets{Top: 12, Right: 16, Bottom: 12, Left: 16})
	// RadioTint is how much of the accent fills the chosen card, from 0 to 1, and RadioHover how much of the button's
	// hover fill a card under the pointer takes.
	RadioTint  = theme.Number("radio.tint", 0.12)
	RadioHover = theme.Number("radio.hover", 0.5)
	// RadioDetailScale is the size of a choice's explanation against [TextSize], and RadioDetailGap the room above it.
	RadioDetailScale = theme.Number("radio.detail.scale", 0.93)
	RadioDetailGap   = theme.Length("radio.detail.gap", 2)
	// RadioLineHeight is the height of a line of a choice's label and detail, as CSS's line-height in px. Zero sets
	// them at the font's own spacing.
	RadioLineHeight = theme.TextRow("radio.line.height", 0)
	// RadioWidth is the group's width where it is given no bound.
	RadioWidth = theme.Length("radio.width", 360)
	// RadioMinWidth is the narrowest a card in a row may be. A row too narrow to give each card that much stacks
	// them in a column.
	RadioMinWidth = theme.Length("radio.min.width", 200)
	// RadioSide is the side of a card its circle stands on: [SideLeft], before the icon and the words, or
	// [SideRight], at the card's far edge.
	RadioSide = theme.Choice("radio.side", SideLeft)
	// RadioFill fills a card that is not chosen. It is clear unless a theme sets it.
	RadioFill = theme.Color("radio.fill", color.NRGBA{})
	// RadioEdge is a card's edge, RadioEdgeWidth how wide it is, and RadioEdgeChosen how wide the chosen card's edge
	// is, in the accent. RadioEdge is [FieldBorder] unless a theme sets it.
	RadioEdge       = theme.Color("radio.edge", color.NRGBA{R: 0x3a, G: 0x40, B: 0x50, A: 0xff})
	RadioEdgeWidth  = theme.Length("radio.edge.width", 1)
	RadioEdgeChosen = theme.Length("radio.edge.chosen", 2)
	// RadioTile is the size of the tile a choice's icon stands on, and RadioTileRadius how round it is.
	RadioTile       = theme.Length("radio.tile", 30)
	RadioTileRadius = theme.Length("radio.tile.radius", 8)
	// RadioTileFill fills an icon's tile, and RadioTileTint is how much of the accent fills the chosen card's tile,
	// from 0 to 1. RadioTileFill is [ButtonFill] unless a theme sets it.
	RadioTileFill = theme.Color("radio.tile.fill", color.NRGBA{R: 0x2b, G: 0x2f, B: 0x3a, A: 0xff})
	RadioTileTint = theme.Number("radio.tile.tint", 0.22)
	// RadioTileInk colours an icon, and RadioTileChosen the chosen card's icon. They are [Placeholder] and [Accent]
	// unless a theme sets them.
	RadioTileInk    = theme.Foreground("radio.tile.ink", color.NRGBA{R: 0x8a, G: 0x90, B: 0x9c, A: 0xff})
	RadioTileChosen = theme.Foreground("radio.tile.ink.chosen", color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff})
)

// Side is a side of a box something stands on.
type Side uint8

const (
	// SideLeft is the left side, the zero value.
	SideLeft Side = iota
	// SideRight is the right side.
	SideRight
)

// RadioItem is one choice of a [RadioGroup].
type RadioItem struct {
	// Label says the choice, and Detail explains it in a line or two under it.
	Label  string
	Detail string
	// Icon, where set, stands on a tile before the words. The chosen card's tile and icon take the accent.
	Icon *icon.Icon
}

// RadioGroup is a column or a row of choices, one of them chosen, each in a card with a line of explanation under
// its label.
//
// The chosen card's border and fill turn to the accent, and its circle fills with a dot that springs in, while the
// card left fades back. A click on a card chooses it. With focus, Up and Down, or Left and Right, choose the choice
// before or after, and Home and End the first and the last; the focus ring glides to the chosen card. Disabled, it
// fades faint and takes no clicks or keys. Labels and explanations wrap, and the card grows to hold them. In a row,
// the cards share the width equally, and each is as tall as the tallest; a row too narrow for [RadioMinWidth] a
// card stacks its cards in a column.
type RadioGroup struct {
	Control
	// Axis lays the cards out down a column, [Vertical], which [NewRadioGroup] sets, or across a row,
	// [Horizontal]. A row is for a few choices: it measures all of them.
	Axis Axis
	// OnChange runs on the UI goroutine when the user chooses; a non-nil result is sent to the application as the
	// group's intent.
	OnChange func(i int, u *gunim.UI) gunim.Intent
	// OnPressChosen, when set, runs on the UI goroutine when the user presses the choice already chosen: by a click, a
	// tap or a screen reader, and with focus by Space. Enter goes on to what holds the group, as a dialog's main
	// button. A non-nil result is sent to the application as the group's intent. It is for a choice that does more when pressed again, as a sort that turns round. Without it, a
	// press on the chosen choice does nothing.
	OnPressChosen func(i int, u *gunim.UI) gunim.Intent

	items    []RadioItem
	selected int
	// on fills the chosen choice, and off empties the one left, was.
	was     int
	on, off *anim.Float
	// hot is the choice under the pointer, or -1; hotV lights it, and cold is the choice left, fading with coldV.
	hot, cold   int
	hotV, coldV *anim.Float
	// ringX, ringTop, ringW and ringH place the focus ring, gliding to the chosen card.
	ringX, ringTop, ringW, ringH *anim.Float
	click                        Clicker

	// heights holds each choice's card and the gap after it, and tree their running sums. A choice is measured as it
	// comes into view: gens holds the generation each was measured in, and gen moves on whenever look changes, so a
	// new width or theme costs nothing until a card shows. fresh says the items changed since the last estimate.
	heights []float32
	tree    fenwick
	gens    []uint32
	gen     uint32
	look    radioLook
	fresh   bool
	labels  []laidText
	details []laidText
	// view is the part of the group the last paint showed, and from and to the choices it painted.
	viewTop, viewBottom float32
	size                geom.Size
	// across says the last layout laid the cards out in a row, rowH tall.
	across   bool
	rowH     float32
	from, to int
	// measures counts the cards measured, for a test.
	measures int
}

// radioLook holds every value a card's measure reads.
type radioLook struct {
	w, size, detailScale, detailGap, gap, radio, ctlGap, tile float32
	pad                                                       geom.Insets
	bold, face                                                *text.Face
	// label and detail are the styles the label and the detail are set in.
	label, detail text.Style
}

// NewRadioGroup returns a group of items, the first chosen.
func NewRadioGroup(items ...RadioItem) *RadioGroup {
	g := &RadioGroup{Control: newControl(), Axis: Vertical, was: -1, hot: -1, cold: -1, on: anim.NewFloat(1),
		off: anim.NewFloat(0), hotV: anim.NewFloat(0), coldV: anim.NewFloat(0), ringX: anim.NewFloat(0),
		ringTop: anim.NewFloat(0), ringW: anim.NewFloat(0), ringH: anim.NewFloat(0), gen: 1, viewBottom: 2000}
	g.Add(g.on, g.off, g.hotV, g.coldV, g.ringX, g.ringTop, g.ringW, g.ringH)
	g.SetItems(items, nil)
	return g
}

// Items returns the choices.
func (g *RadioGroup) Items() []RadioItem { return g.items }

// SetItems makes items the choices, keeping the chosen one's place, and sends no intent.
func (g *RadioGroup) SetItems(items []RadioItem, u *gunim.UI) {
	g.items = items
	g.selected = min(max(g.selected, 0), max(len(items)-1, 0))
	g.labels = make([]laidText, len(items))
	g.details = make([]laidText, len(items))
	g.fresh = true
	u.Invalidate()
}

// Selected returns the chosen choice.
func (g *RadioGroup) Selected() int { return g.selected }

// SetSelected chooses choice i and sends no intent. Once laid out, its dot springs in and the old one's fades; before
// that, or with a nil u, it jumps.
func (g *RadioGroup) SetSelected(i int, u *gunim.UI) {
	if i < 0 || i >= len(g.items) || i == g.selected {
		return
	}
	g.was, g.selected = g.selected, i
	if !g.laid || u == nil {
		g.was = -1
		g.on.Jump(1)
		g.off.Jump(0)
		g.placeRing(nil)
		return
	}
	th := u.Theme()
	g.ensure(i)
	g.off.Jump(g.on.Value())
	g.off.Animate(0, Settle.Get(th))
	g.on.Jump(0)
	g.on.Animate(1, Bounce.Get(th))
	g.placeRing(th)
	u.Invalidate()
}

// press takes a press on choice i: it chooses i, or tells the application of a press on the choice already chosen.
func (g *RadioGroup) press(i int, u *gunim.UI) {
	if i == g.selected && i >= 0 && i < len(g.items) && g.OnPressChosen != nil {
		act(u, g, gunim.CuePress, g.OnPressChosen, i)
		return
	}
	g.choose(i, u)
}

// choose chooses i and tells the application.
func (g *RadioGroup) choose(i int, u *gunim.UI) {
	if i < 0 || i >= len(g.items) || i == g.selected {
		return
	}
	g.SetSelected(i, u)
	act(u, g, gunim.CueSelect, g.OnChange, i)
}

// placeRing moves the focus ring to the chosen card, gliding with th's motion, or at once for a nil th.
func (g *RadioGroup) placeRing(th *theme.Live) {
	r := g.card(g.selected)
	if th == nil {
		g.ringX.Jump(r.Min.X)
		g.ringTop.Jump(r.Min.Y)
		g.ringW.Jump(r.Size().W)
		g.ringH.Jump(r.Size().H)
		return
	}
	m := Quick.Get(th)
	g.ringX.Animate(r.Min.X, m)
	g.ringTop.Animate(r.Min.Y, m)
	g.ringW.Animate(r.Size().W, m)
	g.ringH.Animate(r.Size().H, m)
}

// card returns choice i's card, as last measured: in a row, its share of the width, as tall as the tallest.
func (g *RadioGroup) card(i int) geom.Rect {
	if i < 0 || i >= len(g.heights) {
		return geom.Rect{}
	}
	if g.across {
		return geom.Rc(float32(i)*(g.look.w+g.look.gap), 0, g.look.w, g.rowH)
	}
	top, h := g.span(i)
	return geom.Rc(0, top, g.size.W, h)
}

// span returns choice i's top and height, as last measured.
func (g *RadioGroup) span(i int) (top, h float32) {
	if i < 0 || i >= len(g.heights) {
		return 0, 0
	}
	return float32(g.tree.sum(i)), g.heights[i] - g.look.gap
}

// lead implements [leader]: the group leads with its first choice's label's first line, so a [Form] sets its label
// level with that line.
func (g *RadioGroup) lead() (geom.Rect, bool) {
	if len(g.items) == 0 || len(g.gens) == 0 || g.gens[0] != g.gen {
		return geom.Rect{}, false
	}
	card := g.card(0)
	h := g.labels[0].p.LineHeight
	return geom.Rc(card.Min.X, card.Min.Y+g.look.pad.Top, card.Size().W, h), h > 0
}

// at returns the choice at pt, or -1 for none, as in a gap.
func (g *RadioGroup) at(pt geom.Point) int {
	if len(g.heights) == 0 || pt.X < 0 || pt.X >= g.size.W || pt.Y < 0 {
		return -1
	}
	if g.across {
		step := g.look.w + g.look.gap
		i := int(pt.X / step)
		if pt.Y >= g.rowH || i >= len(g.heights) || pt.X-float32(i)*step >= g.look.w {
			return -1
		}
		return i
	}
	y := pt.Y
	i := g.tree.find(float64(y))
	if i >= len(g.heights) {
		return -1
	}
	if top, h := g.span(i); y >= top+h {
		return -1
	}
	return i
}

// Handle implements [gunim.Handler].
func (g *RadioGroup) Handle(e input.Event, u *gunim.UI) bool {
	g.showTip(e, u, g)
	th := u.Theme()
	if g.Disabled {
		g.setHot(-1, th)
		return g.handleDisabled(e, u, nil)
	}
	switch e := e.(type) {
	case input.PointerEnter:
		g.setHot(g.at(e.Pos), th)
	case input.PointerMove:
		g.setHot(g.at(e.Pos), th)
	case input.PointerLeave:
		g.setHot(-1, th)
	case input.PointerDown:
		if e.Button != input.ButtonPrimary {
			return false
		}
		g.click.Press(e, g.at(e.Pos))
	case input.PointerUp:
		if i := g.at(e.Pos); g.click.Release(e, i) {
			g.press(i, u)
		}
	case input.KeyPress:
		if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModSuper) {
			return false
		}
		switch e.Key {
		case input.KeyUp, input.KeyLeft:
			g.choose(g.selected-1, u)
		case input.KeyDown, input.KeyRight:
			g.choose(g.selected+1, u)
		case input.KeyHome:
			g.choose(0, u)
		case input.KeyEnd:
			g.choose(len(g.items)-1, u)
		case input.KeySpace:
			if g.OnPressChosen == nil {
				return false
			}
			g.press(g.selected, u)
		default:
			return false
		}
	default:
		if !g.ringFollows(e, th) {
			return false
		}
	}
	u.Invalidate()
	return true
}

// setHot lights choice i under the pointer, or none for -1: it lights quickly, and the one left fades more slowly.
func (g *RadioGroup) setHot(i int, th *theme.Live) {
	if i == g.hot {
		return
	}
	if g.hot >= 0 {
		g.cold = g.hot
		g.coldV.Jump(g.hotV.Value())
		g.coldV.Animate(0, Settle.Get(th))
	}
	g.hot = i
	g.hotV.Jump(0)
	if i >= 0 {
		g.hotV.Animate(1, Quick.Get(th))
	}
}

// room is how wide the label and detail run in a card, after the circle, and the tile where the choice has an icon.
func (l radioLook) room(tile bool) float32 {
	r := l.w - l.pad.Left - l.pad.Right - l.radio - l.ctlGap
	if tile {
		r -= l.tile + l.ctlGap
	}
	// A width of zero would set the words unwrapped, past the card's edge, so the least is one pixel.
	return max(1, r)
}

// lookIn gathers the values a card's measure reads, for a card w wide in f.
func lookIn(w float32, f gunim.Frame) radioLook {
	th := f.Theme
	l := radioLook{w: w, size: TextSize.Get(th), detailScale: RadioDetailScale.Get(th),
		detailGap: RadioDetailGap.Get(th), gap: RadioGap.Get(th), radio: RadioSize.Get(th), ctlGap: ControlGap.Get(th),
		tile: RadioTile.Get(th), pad: RadioPadding.Get(th), bold: faceIn(BoldFont, th), face: faceIn(Font, th)}
	l.label, l.detail = f.TextStyle(l.size), f.TextStyle(l.size*l.detailScale)
	l.label.LineHeight = RadioLineHeight.Get(th)
	l.detail.LineHeight = l.label.LineHeight
	return l
}

// estimate is a card's height and gap before it is measured: one line of label.
func (l radioLook) estimate() float32 {
	return l.pad.Top + max(l.radio, l.size*1.25) + l.pad.Bottom + l.gap
}

// ensure measures choice i where its measure is older than the look.
func (g *RadioGroup) ensure(i int) {
	if i < 0 || i >= len(g.heights) || g.gens[i] == g.gen {
		return
	}
	g.measures++
	l, it := g.look, g.items[i]
	room := l.room(it.Icon != nil)
	h := g.labels[i].layout(l.bold, it.Label, l.label, room).Size.H
	if it.Detail != "" {
		h += l.detailGap + g.details[i].layout(l.face, it.Detail, l.detail, room).Size.H
	}
	h = max(h, l.radio)
	if it.Icon != nil {
		h = max(h, l.tile)
	}
	h = l.pad.Top + h + l.pad.Bottom + l.gap
	g.tree.add(i, float64(h-g.heights[i]))
	g.heights[i], g.gens[i] = h, g.gen
}

// ensureView measures the choices from top to bottom.
func (g *RadioGroup) ensureView(top, bottom float32) (from, to int) {
	from = min(g.tree.find(float64(max(top, 0))), max(len(g.heights)-1, 0))
	to = from - 1
	for i := from; i < len(g.heights); i++ {
		if t, _ := g.span(i); t >= bottom {
			break
		}
		g.ensure(i)
		to = i
	}
	return from, to
}

// Layout implements [gunim.Node]: as wide as it is given, and as tall as its cards.
func (g *RadioGroup) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	if g.Disabled {
		// A press made before the group was disabled acts on no release, even once it is enabled again.
		g.click.Cancel()
	}
	th := f.Theme
	w := c.Max.W
	if w <= 0 {
		w = RadioWidth.Get(th)
	}
	n := len(g.items)
	g.across = g.Axis == Horizontal && n > 1
	cw := w
	if g.across {
		cw = (w - RadioGap.Get(th)*float32(n-1)) / float32(n)
		if cw < RadioMinWidth.Get(th) {
			g.across, cw = false, w
		}
	}
	if l := lookIn(cw, f); l != g.look || g.fresh {
		g.look = l
		g.gen++
	}
	if g.fresh || len(g.heights) != len(g.items) {
		g.fresh = false
		est := g.look.estimate()
		g.heights = make([]float32, len(g.items))
		for i := range g.heights {
			g.heights[i] = est
		}
		g.gens = make([]uint32, len(g.items))
		g.tree.reset(g.heights)
	}
	h := float32(0)
	if g.across {
		g.rowH = 0
		for i := range g.heights {
			g.ensure(i)
			g.rowH = max(g.rowH, g.heights[i]-g.look.gap)
		}
		h = g.rowH
	} else {
		g.ensureView(g.viewTop, g.viewBottom)
		g.ensure(g.selected)
		if n := len(g.heights); n > 0 {
			h = float32(g.tree.sum(n)) - g.look.gap
		}
	}
	g.size = c.Constrain(geom.Sz(w, h))
	first := !g.laid
	g.follow(th)
	if first || !g.ringTop.Active() && !g.ringX.Active() {
		g.placeRing(nil)
	}
	return g.size
}

// Paint implements [gunim.Node]: the cards in view, then the focus ring round the chosen one.
func (g *RadioGroup) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	defer g.faint(p, box)()
	th := f.Theme
	top, bottom := float32(0), box.H
	// The next layout measures all the clip shows, however far the cards grow; with no clip, all of them.
	g.viewTop, g.viewBottom = 0, float32(math.Inf(1))
	if v, ok := p.Visible(); ok {
		top, bottom = max(top, v.Min.Y), min(bottom, v.Max.Y)
		g.viewTop, g.viewBottom = v.Min.Y, v.Max.Y
	}
	if g.across {
		g.from, g.to = 0, len(g.heights)-1
	} else {
		g.from, g.to = g.ensureView(top, bottom)
	}
	for i := g.from; i <= g.to; i++ {
		g.paintCard(p, th, i)
	}
	radius := CardRadius.Get(th)
	g.paintRing(p, geom.Rc(g.ringX.Value(), g.ringTop.Value(), g.ringW.Value(), g.ringH.Value()), radius, th)
}

// paintCard paints choice i's card.
func (g *RadioGroup) paintCard(p *paint.Painter, th *theme.Live, i int) {
	it := g.items[i]
	card := g.card(i)
	radius := CardRadius.Get(th)
	chosen := float32(0)
	switch i {
	case g.selected:
		chosen = g.on.Value()
	case g.was:
		chosen = g.off.Value()
	}
	chosen = min(max(chosen, 0), 1)
	lit := float32(0)
	switch i {
	case g.hot:
		lit = g.hotV.Value()
	case g.cold:
		lit = g.coldV.Value()
	}
	accent := Accent.Get(th)
	fill := overColor(RadioFill.Get(th), paint.Faded(accent, min(max(RadioTint.Get(th), 0), 1)*chosen))
	if lit > 0.01 {
		fill = anim.Mix(anim.ColorCodec, fill, ButtonHover.Get(th), min(lit, 1)*(1-chosen)*RadioHover.Get(th))
	}
	border := anim.Mix(anim.ColorCodec, colorOr(RadioEdge, FieldBorder, th), accent, chosen)
	// The edge runs inside the card, as a Box's does: whole device pixels at rest, and the chosen card's ring as wide
	// as it is asked for, as CSS's inset ring is.
	edge := devicePixels(p, RadioEdgeWidth.Get(th))
	edge += (RadioEdgeChosen.Get(th) - edge) * chosen
	op := paint.RRectOp{Rect: card, Radius: radius, Fill: paint.Solid(fill)}
	if border.A > 0 && edge > 0 {
		op.Inset = edgeInsets(0, edge, border)
	}
	p.DrawRRect(op)

	l := g.look
	in := card.Inset(l.pad)
	label := g.labels[i].p
	cy := in.Min.Y + max(0, label.LineHeight-l.radio)/2
	x := in.Min.X
	var circle geom.Rect
	if RadioSide.Get(th) == SideRight {
		circle = geom.Rc(in.Max.X-l.radio, cy, l.radio, l.radio)
	} else {
		circle = geom.Rc(x, cy, l.radio, l.radio)
		x += l.radio + l.ctlGap
	}
	ring := anim.Mix(anim.ColorCodec, Placeholder.Get(th), accent, chosen)
	p.RRectStroke(circle.Inset(geom.Uniform(1)), l.radio/2-1, paint.Solid(paint.Faded(accent, chosen)),
		paint.Stroke{Width: 2, Color: ring})
	if chosen > 0.01 {
		dot := l.radio * 0.4 * max(chosen, 0)
		c := circle.Center()
		p.RRect(geom.Rc(c.X-dot/2, c.Y-dot/2, dot, dot), dot/2, paint.Solid(ButtonStrongInk.Get(th)))
	}

	if it.Icon != nil {
		tile := geom.Rc(x, in.Min.Y, l.tile, l.tile)
		tint := min(max(RadioTileTint.Get(th), 0), 1) * chosen
		p.RRect(tile, RadioTileRadius.Get(th), paint.Solid(anim.Mix(anim.ColorCodec, colorOr(RadioTileFill, ButtonFill, th),
			accent, tint)))
		ink := anim.Mix(anim.ColorCodec, colorOr(RadioTileInk, Placeholder, th), colorOr(RadioTileChosen, Accent, th), chosen)
		s := IconSize.Get(th)
		c := tile.Center()
		PaintIcon(p, th, it.Icon, geom.Rc(c.X-s/2, c.Y-s/2, s, s), ink)
		x += l.tile + l.ctlGap
	}
	label.Paint(p, geom.Pt(x, in.Min.Y), Ink.Get(th))
	if it.Detail != "" {
		g.details[i].p.Paint(p, geom.Pt(x, in.Min.Y+label.Size.H+l.detailGap), Placeholder.Get(th))
	}
}

// overColor returns top laid over bottom, as a painter lays one fill over another.
func overColor(bottom, top color.NRGBA) color.NRGBA {
	ta, ba := float32(top.A)/255, float32(bottom.A)/255
	a := ta + ba*(1-ta)
	if a <= 0 {
		return color.NRGBA{}
	}
	ch := func(t, b uint8) uint8 {
		return uint8((float32(t)*ta+float32(b)*ba*(1-ta))/a + 0.5)
	}
	return color.NRGBA{R: ch(top.R, bottom.R), G: ch(top.G, bottom.G), B: ch(top.B, bottom.B), A: uint8(a*255 + 0.5)}
}

// Access implements [gunim.Accessible]: a group with a radio button for each choice in view, the chosen one
// checked.
func (g *RadioGroup) Access() access.Info {
	info := access.Info{Role: access.RoleGroup, Name: g.Tooltip, State: g.accessState()}
	// Active counts the parts, which start at the first choice in view.
	if g.selected >= g.from && g.selected <= g.to {
		info.Active = g.selected - g.from + 1
	}
	for i := g.from; i <= g.to && i < len(g.items); i++ {
		it := g.items[i]
		part := access.Info{Role: access.RoleRadioButton, Name: it.Label, Description: it.Detail, Key: uint64(i) + 1,
			State: g.accessState(), Actions: []string{access.ActionPress}, Bounds: g.card(i)}
		if i == g.selected {
			part.State |= access.StateChecked
		}
		info.Parts = append(info.Parts, part)
	}
	return g.accessHeld(info)
}

// AccessAct implements [gunim.AccessActor]: pressing a choice chooses it, or presses the choice already chosen.
func (g *RadioGroup) AccessAct(r access.Request, u *gunim.UI) bool {
	i := g.from + r.Part
	if r.Action != access.ActionPress || r.Part < 0 || i > g.to || i >= len(g.items) || g.Disabled {
		return false
	}
	g.press(i, u)
	return true
}
