package widget

import (
	"image/color"
	"math"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Align places a child in room larger than itself. The zero Align
// stretches the child over the whole room. [AlignAt] and the named places,
// such as [AtCenter], keep the child at its own size.
type Align struct {
	x, y float32
	at   bool
}

// AlignAt returns the Align that puts a child x of the way across its room
// and y of the way down, at its own size. x and y each run from 0, the
// start, through 0.5, the middle, to 1, the end.
func AlignAt(x, y float32) Align { return Align{x: x, y: y, at: true} }

// At returns how far across and down its room a places a child, and false
// for the zero Align, which stretches it.
func (a Align) At() (x, y float32, ok bool) { return a.x, a.y, a.at }

// The nine places an [Align] names most often.
var (
	AtTopLeft     = AlignAt(0, 0)
	AtTop         = AlignAt(0.5, 0)
	AtTopRight    = AlignAt(1, 0)
	AtLeft        = AlignAt(0, 0.5)
	AtCenter      = AlignAt(0.5, 0.5)
	AtRight       = AlignAt(1, 0.5)
	AtBottomLeft  = AlignAt(0, 1)
	AtBottom      = AlignAt(0.5, 1)
	AtBottomRight = AlignAt(1, 1)
)

// Stretches reports whether a lays a child over its whole room.
func (a Align) Stretches() bool { return !a.at }

// within returns the constraints a child gets in room under a: the room
// itself where a stretches, and up to the room where it places.
func (a Align) within(room gunim.Constraints) gunim.Constraints {
	if a.Stretches() {
		return room
	}
	return gunim.Constraints{Max: room.Max}
}

// spot is where a child of size s goes in room, from the room's corner.
func (a Align) spot(room, s geom.Size) geom.Point {
	if a.Stretches() {
		return geom.Point{}
	}
	return geom.Pt((room.W-s.W)*a.x, (room.H-s.H)*a.y)
}

// Sides picks edges of a [Box].
type Sides uint8

// The four sides of a box.
const (
	EdgeTop Sides = 1 << iota
	EdgeRight
	EdgeBottom
	EdgeLeft
)

// Box is the box a design is built from, as a CSS div: padding round its
// child, a fill or a gradient, rounded corners, an edge drawn inside it,
// drop shadows under it, a fixed or least size, and the child aligned in
// what room is left.
//
// Each look is a token, so a theme can style a box and a theme switch
// glides it. A one-off value needs no declared token: [theme.Fixed] makes
// one, and a field left unset draws nothing.
//
//	b := widget.NewBox(widget.NewLabel("QW7P-3XKD"))
//	b.Fill, b.Radius = widget.FieldFill, theme.Fixed[float32](8)
//	b.Edge = theme.Fixed(line)                     // a 1 px ring inside the box
//	b.Padding = theme.Fixed(geom.Insets{Left: 10, Right: 10})
//	b.Height, b.Align = 28, widget.AtLeft          // 28 px tall, the label centred down its left
//
// A sidebar with a line down its right side takes Sides:
//
//	side := widget.NewBox(nav)
//	side.Fill, side.Edge, side.Sides = sideFill, widget.DividerInk, widget.EdgeRight
//
// It draws one rounded rectangle for its fill, edge and first shadow, and
// one more for each other shadow: a quad for the fill and the first
// shadow, and one or two for the edge. At rest it stands on whole device
// pixels, so a 1 px edge covers one row of pixels. It holds
// no springs: a box is carried from frame to frame while its child is
// (see [gunim.Steady]). It takes no input and has no part for a screen
// reader; its child has.
type Box struct {
	// Padding is the room between the box's edges and its child.
	Padding theme.Token[geom.Insets]
	// Fill fills the box. With FillEnd set as well, the fill runs down
	// the box from Fill at the top to FillEnd at the bottom.
	Fill, FillEnd theme.Token[color.NRGBA]
	// Radius rounds the box's corners.
	Radius theme.Token[float32]
	// Edge is the colour of a line drawn inside the box, over its fill and
	// under its child, EdgeWidth wide, or 1 px with EdgeWidth unset. It
	// runs all round, as CSS's box-shadow: inset 0 0 0 1px does, unless
	// Sides picks edges: then it runs along each of those, as CSS's
	// border-right does. Either way it follows rounded corners, and its
	// width rounds down to whole device pixels, one at least, as Chrome
	// rounds a border's: a 1 px edge covers one row of pixels at any scale.
	Edge      theme.Token[color.NRGBA]
	EdgeWidth theme.Token[float32]
	Sides     Sides
	// Shadows are drop shadows under the box, the first on top, as CSS
	// lists them. A shadow's Spread with no Blur is a ring outside the
	// box. Set Outside on a shadow under a see-through fill.
	Shadows []theme.Token[paint.Shadow]
	// Width and Height fix the box's size, where the room allows; zero
	// leaves it to the child and the padding. MinWidth and MinHeight are
	// the least it takes.
	Width, Height       float32
	MinWidth, MinHeight float32
	// Align places the child in the room inside the padding. The zero
	// Align stretches it over the room, as a padded panel does.
	Align Align

	child gunim.Node
	// grads are two gradients the box draws in turn, so a new one never
	// overwrites the one the frame before drew, and cur is the one drawn
	// last. A box keeps drawing one while its colours and size stay.
	grads [2]paint.Gradient
	cur   int
}

// NewBox returns a box round child, which may be nil for a box that only
// draws. Every look is unset: set the fields to give it one.
func NewBox(child gunim.Node) *Box { return &Box{child: child} }

// Children implements [gunim.Composite].
func (b *Box) Children() []gunim.Node {
	if b.child == nil {
		return nil
	}
	return []gunim.Node{b.child}
}

// SteadyKey implements [gunim.Steady]: a box draws the same while its
// child does, and an empty box always does.
func (b *Box) SteadyKey(f gunim.Frame) (any, bool) {
	if b.child == nil {
		return boxKey{}, true
	}
	if s, ok := b.child.(gunim.Steady); ok {
		return s.SteadyKey(f)
	}
	return nil, false
}

// boxKey is the key of a box with no child.
type boxKey struct{}

// limits are the constraints the box takes for itself within c: its fixed
// and least sizes, inside what c allows.
func (b *Box) limits(c gunim.Constraints) gunim.Constraints {
	fit := func(v, lo, hi float32) float32 {
		v = max(v, lo)
		if hi > 0 {
			v = min(v, hi)
		}
		return v
	}
	out := c
	out.Min.W = fit(b.MinWidth, c.Min.W, c.Max.W)
	out.Min.H = fit(b.MinHeight, c.Min.H, c.Max.H)
	if b.Width > 0 {
		w := fit(b.Width, out.Min.W, c.Max.W)
		out.Min.W, out.Max.W = w, w
	}
	if b.Height > 0 {
		h := fit(b.Height, out.Min.H, c.Max.H)
		out.Min.H, out.Max.H = h, h
	}
	return out
}

// Layout implements [gunim.Node].
func (b *Box) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	in := b.Padding.Get(f.Theme)
	dw, dh := in.Left+in.Right, in.Top+in.Bottom
	lim := b.limits(c)
	if kids.Len() == 0 {
		return lim.Constrain(geom.Sz(dw, dh))
	}
	shrink := func(v, by float32) float32 {
		if v <= 0 {
			return v // unbounded stays unbounded
		}
		return max(0, v-by)
	}
	room := gunim.Constraints{
		Min: geom.Sz(max(0, lim.Min.W-dw), max(0, lim.Min.H-dh)),
		Max: geom.Sz(shrink(lim.Max.W, dw), shrink(lim.Max.H, dh)),
	}
	kid := kids.At(0)
	s := kid.Layout(b.Align.within(room))
	size := lim.Constrain(geom.Sz(s.W+dw, s.H+dh))
	inner := geom.Sz(max(0, size.W-dw), max(0, size.H-dh))
	kid.Place(geom.Pt(in.Left, in.Top).Add(b.Align.spot(inner, s)))
	return size
}

// Paint implements [gunim.Node].
func (b *Box) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	b.paintLook(p, f.Theme, box)
	if kids.Len() > 0 {
		kids.At(0).Paint(p)
	}
}

// paintLook draws the box's shadows, fill and edge in box.
func (b *Box) paintLook(p *paint.Painter, th *theme.Live, box geom.Size) {
	r := geom.Rect{Max: box.Point()}
	radius := b.Radius.Get(th)
	for i := len(b.Shadows) - 1; i >= 1; i-- {
		if sh := b.Shadows[i].Get(th); sh.Color.A > 0 {
			p.ShadowRRect(r, radius, paint.Fill{}, sh)
		}
	}
	op := paint.RRectOp{Rect: r, Radius: radius, Fill: paint.Solid(b.Fill.Get(th))}
	if end := b.FillEnd.Get(th); end.A > 0 {
		op.Fill = paint.Fill{Gradient: b.gradient(op.Fill.Solid, end, box.H)}
	}
	if len(b.Shadows) > 0 {
		op.Shadow = b.Shadows[0].Get(th)
	}
	width := float32(1)
	if b.EdgeWidth.Key() != "" {
		width = b.EdgeWidth.Get(th)
	}
	if edge := b.Edge.Get(th); edge.A > 0 && width > 0 {
		op.Inset = edgeInsets(b.Sides, devicePixels(p, width), edge)
		if radius == 0 {
			op.Inset = squareEnds(op.Inset)
		}
	}
	if op.Fill.Solid.A > 0 || op.Fill.Gradient != nil || op.Shadow.Color.A > 0 || op.Inset[0].Color.A > 0 {
		p.DrawRRect(op)
	}
}

// gradient returns a gradient down a box h tall, from start to end: the
// one drawn last where it is the same, or else the other of the box's two.
func (b *Box) gradient(start, end color.NRGBA, h float32) *paint.Gradient {
	want := paint.Gradient{To: geom.Pt(0, h), Start: start, End: end}
	if b.grads[b.cur].Equal(&want) {
		return &b.grads[b.cur]
	}
	b.cur = 1 - b.cur
	b.grads[b.cur] = want
	return &b.grads[b.cur]
}

// devicePixels is w rounded down to whole device pixels, one at least,
// where p snaps what it draws, as Chrome rounds a border's width: a 1 px
// edge is one device pixel at a scale of 1.5. Where p draws at fractions,
// as a box tilted, it is w.
func devicePixels(p *paint.Painter, w float32) float32 {
	sc := p.Snap().Scale
	t := p.Transform()
	if sc <= 0 || t.B != 0 || t.D != 0 || t.A <= 0 {
		return w
	}
	k := t.A * sc
	return max(1, float32(math.Floor(float64(w*k)+1e-3))) / k
}

// squareEnds has edge shadows on a square box reach past its ends: each
// shadow's box, moved off the sides it draws, grows past the box along
// the sides it leaves alone. Moved along one way only, the box and its
// moved copy meet on the other sides, and where those lie between device
// pixels, as on a box gliding, both cover the pixel there in part, which
// leaves a faint line down a side that has no edge.
func squareEnds(in [2]paint.Shadow) [2]paint.Shadow {
	const past = 4
	for i, sh := range in {
		if sh.Color.A == 0 || sh.Offset == (geom.Point{}) || sh.Spread != 0 {
			continue
		}
		away := func(v float32) float32 {
			switch {
			case v > 0:
				return v + past
			case v < 0:
				return v - past
			}
			return 0
		}
		in[i].Offset = geom.Pt(away(sh.Offset.X), away(sh.Offset.Y))
		in[i].Spread = -past
	}
	return in
}

// edgeInsets are the inset shadows that draw an edge w wide in colour c
// along sides, all round where sides is zero. An inset shadow lies where
// the box, moved by its offset, leaves it: moved left by w, the box leaves
// a line w wide down its right side, curved round its corners as a CSS
// border is. Two sides that meet take one shadow moved both ways, and two
// sides apart take one each. Three take one moved both ways for the middle
// side and one of its neighbours, and one for the other neighbour alone,
// so the two meet only in a corner: a see-through edge is no darker along
// the middle side than along the others.
func edgeInsets(sides Sides, w float32, c color.NRGBA) [2]paint.Shadow {
	sides &= EdgeTop | EdgeRight | EdgeBottom | EdgeLeft
	if sides == 0 || sides == EdgeTop|EdgeRight|EdgeBottom|EdgeLeft {
		return [2]paint.Shadow{{Spread: w, Color: c}}
	}
	away := func(s Sides) geom.Point {
		var d geom.Point
		if s&EdgeTop != 0 {
			d.Y += w
		}
		if s&EdgeBottom != 0 {
			d.Y -= w
		}
		if s&EdgeLeft != 0 {
			d.X += w
		}
		if s&EdgeRight != 0 {
			d.X -= w
		}
		return d
	}
	shadow := func(s Sides) paint.Shadow { return paint.Shadow{Offset: away(s), Color: c} }
	if sides == EdgeTop|EdgeBottom || sides == EdgeLeft|EdgeRight {
		one := sides & (EdgeTop | EdgeLeft)
		return [2]paint.Shadow{shadow(one), shadow(sides &^ one)}
	}
	for _, middle := range []Sides{EdgeTop, EdgeRight, EdgeBottom, EdgeLeft} {
		// Three sides: the middle one and its two neighbours.
		var others Sides
		switch middle {
		case EdgeTop, EdgeBottom:
			others = EdgeLeft | EdgeRight
		default:
			others = EdgeTop | EdgeBottom
		}
		if sides == middle|others {
			one, two := others&(EdgeTop|EdgeLeft), others&(EdgeBottom|EdgeRight)
			return [2]paint.Shadow{shadow(middle | one), shadow(two)}
		}
	}
	// One side, or two that meet.
	return [2]paint.Shadow{shadow(sides)}
}
