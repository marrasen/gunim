package widget

import (
	"slices"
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
// in the order they were added, the last on top. A click goes to the
// topmost child whose box holds the pointer, and to the base only where
// no child's box does: a child that covers the base takes every click on
// it. A child takes clicks only inside the overlay's box; its shadow may
// reach past it. A screen reader reads the base first, then the children
// in the order they were added, so add them in the order they read. The
// keyboard's Tab order is the same.
//
// [Overlay.Place] moves a child once it shows: it springs to its new
// place with the theme's [Reflow] motion, carrying on from where and how
// fast it moves. As the base changes size, the children keep to their
// places at once. A child that arrives shows at its place at once.
//
// While its base and every child are [gunim.Steady], up to seven
// children, the overlay is too: it is carried from frame to frame while
// all their keys hold.
//
//	o := widget.NewOverlay(avatar)
//	o.Add(dot, widget.AtBottomRight, geom.Pt(2, 2))
type Overlay struct {
	base  gunim.Node
	nodes []gunim.Node
	items map[gunim.Node]*overlaid
	// size is the base's size as last laid out, and pass counts layouts,
	// so one finds the children that have gone.
	size geom.Size
	pass uint64
}

// overlaid is a child's place, the size it was last laid out at, and how
// far it has left to spring from where it was.
type overlaid struct {
	at    Align
	off   geom.Point
	size  geom.Size
	shift *anim.Point
	// laid is set once the child has been laid out, and seen is the pass
	// that last laid it out.
	laid bool
	seen uint64
}

// NewOverlay returns an overlay over base, with no children on it yet.
func NewOverlay(base gunim.Node) *Overlay {
	return &Overlay{base: base, nodes: []gunim.Node{base}, items: map[gunim.Node]*overlaid{}}
}

// Add puts n over the base at at, moved by offset, over the children
// added before it, and returns the overlay. Add before the overlay is
// mounted; once it is, use [Overlay.Insert].
func (o *Overlay) Add(n gunim.Node, at Align, offset geom.Point) *Overlay {
	o.nodes = append(o.nodes, n)
	o.items[n] = &overlaid{at: at, off: offset, shift: anim.NewPoint(geom.Point{})}
	return o
}

// Insert puts n over the base at at, moved by offset, over the children
// there now, in an overlay that may be mounted. It shows at its place at
// once. Where u does not hold the overlay, as with a nil u, it is
// [Overlay.Add].
func (o *Overlay) Insert(n gunim.Node, at Align, offset geom.Point, u *gunim.UI) {
	if !u.Holds(o) {
		o.Add(n, at, offset)
		return
	}
	o.items[n] = &overlaid{at: at, off: offset, shift: anim.NewPoint(geom.Point{})}
	o.nodes = append(slices.Clip(o.nodes), n)
	u.Insert(o, n)
}

// Place moves n, a child of the overlay, to at, moved by offset. Once n
// has been laid out, it springs there from where it shows, carrying on
// from how fast it moves; before, it jumps. A node that is no child of the
// overlay is left alone. u may be nil.
func (o *Overlay) Place(n gunim.Node, at Align, offset geom.Point, u *gunim.UI) {
	it, ok := o.items[n]
	if !ok {
		return
	}
	if it.laid {
		was := it.at.spot(o.size, it.size).Add(it.off)
		now := at.spot(o.size, it.size).Add(offset)
		if was == now {
			it.at, it.off = at, offset
			return
		}
		anim.Shift(it.shift, was.Sub(now))
		it.shift.Retarget(geom.Point{}, Reflow.Get(u.Theme()))
	}
	it.at, it.off = at, offset
	u.Invalidate()
}

// Children implements [gunim.Composite]: the base, then the children in
// the order they were added.
func (o *Overlay) Children() []gunim.Node { return o.nodes }

// overlayKey holds the keys of an overlay's base and children.
type overlayKey [8]any

// SteadyKey implements [gunim.Steady]: an overlay draws the same while its
// base and every child do, up to seven children.
func (o *Overlay) SteadyKey(f gunim.Frame) (any, bool) {
	var key overlayKey
	if len(o.nodes) > len(key) {
		return nil, false
	}
	for i, n := range o.nodes {
		s, ok := n.(gunim.Steady)
		if !ok {
			return nil, false
		}
		if key[i], ok = s.SteadyKey(f); !ok {
			return nil, false
		}
	}
	return key, true
}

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
	o.pass++
	var size geom.Size
	for kid := range kids.All {
		if kid.Node() == o.base {
			size = kid.Layout(c)
			kid.Place(geom.Point{})
			break
		}
	}
	o.size = size
	gone := false
	for kid := range kids.All {
		n := kid.Node()
		if n == o.base {
			continue
		}
		it, ok := o.items[n]
		if !ok {
			// A child inserted with UI.Insert alone covers the base.
			it = &overlaid{shift: anim.NewPoint(geom.Point{})}
			o.items[n] = it
			o.nodes = append(slices.Clip(o.nodes), n)
		}
		it.size = kid.Layout(it.at.within(gunim.Tight(size)))
		kid.Place(it.at.spot(size, it.size).Add(it.off).Add(it.shift.Value()))
		it.laid, it.seen = true, o.pass
	}
	for _, it := range o.items {
		gone = gone || it.seen != o.pass
	}
	if gone {
		o.forget()
	}
	return size
}

// forget drops the children the last layout no longer held: removed, or
// added and never inserted. It makes a new list of nodes, as the window
// may hold the one Children gave.
func (o *Overlay) forget() {
	for n, it := range o.items {
		if it.seen != o.pass {
			delete(o.items, n)
		}
	}
	o.nodes = slices.DeleteFunc(slices.Clone(o.nodes), func(n gunim.Node) bool {
		_, ok := o.items[n]
		return n != o.base && !ok
	})
}

// Paint implements [gunim.Node].
func (o *Overlay) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}
