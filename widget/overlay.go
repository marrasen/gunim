package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// Overlay lays children over a base, as CSS's position: absolute does: a
// badge on an avatar's corner, a ring over a control, a menu drawn open
// over a page. The overlay takes the base's size. Each child is laid out
// within it and placed at an [Align] of it, moved by an offset: at
// [AtTopRight] with an offset of (-8, 8) its top right corner sits 8 px in
// from the base's. A child placed with the zero Align covers the whole
// base, as a scrim does.
//
// The children take no part in the base's layout. They are drawn over it
// in the order they were added, the last on top, and a click goes to the
// topmost child under the pointer, then to the base. A child takes clicks
// only inside the overlay's box, so keep what it should take there; its
// shadow may reach past. A screen reader reads the base first, then the
// children in the order they were added, so add them in the order they
// read. The keyboard's Tab order is the same.
//
// [Overlay.Place] moves a child once it shows: it springs to its new
// place with the theme's [Reflow] motion. As the base changes size, the
// children keep to their places at once.
//
//	o := widget.NewOverlay(avatar)
//	o.Add(dot, widget.AtBottomRight, geom.Pt(2, 2))
type Overlay struct {
	base  gunim.Node
	nodes []gunim.Node
	items map[gunim.Node]*overlaid
	// size is the base's size as last laid out.
	size geom.Size
	laid bool
}

// overlaid is a child's place, the size it was last laid out at, and how
// far it has left to spring from where it was.
type overlaid struct {
	at    Align
	off   geom.Point
	size  geom.Size
	shift *anim.Point
}

// NewOverlay returns an overlay over base, with no children on it yet.
func NewOverlay(base gunim.Node) *Overlay {
	return &Overlay{base: base, nodes: []gunim.Node{base}, items: map[gunim.Node]*overlaid{}}
}

// Add puts n over the base at at, moved by offset, over the children
// added before it, and returns the overlay. Add before the overlay is
// mounted. Once it is, give a node its place with [Overlay.Place] and
// add it with [gunim.UI.Insert].
func (o *Overlay) Add(n gunim.Node, at Align, offset geom.Point) *Overlay {
	o.nodes = append(o.nodes, n)
	o.items[n] = &overlaid{at: at, off: offset, shift: anim.NewPoint(geom.Point{})}
	return o
}

// Place moves n, a child of the overlay, to at, moved by offset. Once the
// overlay has been laid out, n springs there from where it shows; before,
// it jumps. u may be nil.
func (o *Overlay) Place(n gunim.Node, at Align, offset geom.Point, u *gunim.UI) {
	it, ok := o.items[n]
	if !ok {
		it = &overlaid{shift: anim.NewPoint(geom.Point{})}
		o.items[n] = it
	}
	if o.laid {
		room := o.size
		was := it.at.spot(room, it.size).Add(it.off)
		now := at.spot(room, it.size).Add(offset)
		it.shift.Jump(it.shift.Value().Add(was.Sub(now)))
		it.shift.Animate(geom.Point{}, Reflow.Get(u.Theme()))
	}
	it.at, it.off = at, offset
	u.Invalidate()
}

// Children implements [gunim.Composite]: the base, then the children in
// the order they were added.
func (o *Overlay) Children() []gunim.Node { return o.nodes }

// Step implements [gunim.Animator].
func (o *Overlay) Step(dt time.Duration) bool {
	moving := false
	for _, it := range o.items {
		if it.shift.Step(dt) {
			moving = true
		}
	}
	return moving
}

// Layout implements [gunim.Node].
func (o *Overlay) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	var size geom.Size
	for kid := range kids.All {
		if kid.Node() == o.base {
			size = kid.Layout(c)
			kid.Place(geom.Point{})
			o.size = size
			break
		}
	}
	for kid := range kids.All {
		n := kid.Node()
		if n == o.base {
			continue
		}
		it, ok := o.items[n]
		if !ok {
			it = &overlaid{shift: anim.NewPoint(geom.Point{})}
			o.items[n] = it
		}
		it.size = kid.Layout(it.at.within(gunim.Tight(size)))
		kid.Place(it.at.spot(size, it.size).Add(it.off).Add(it.shift.Value()))
	}
	o.laid = true
	return size
}

// Paint implements [gunim.Node].
func (o *Overlay) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}
