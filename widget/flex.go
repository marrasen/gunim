package widget

import (
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Axis is the direction a [Flex] lays its children along.
type Axis uint8

const (
	// Horizontal lays children out left to right, as a row.
	Horizontal Axis = iota
	// Vertical lays children out top to bottom, as a column.
	Vertical
)

// Justify places children along a [Flex]'s main axis when they leave
// space over.
type Justify uint8

const (
	// JustifyStart packs children against the start.
	JustifyStart Justify = iota
	// JustifyCenter packs them in the middle.
	JustifyCenter
	// JustifyEnd packs them against the end.
	JustifyEnd
	// JustifyBetween spreads the space over between them.
	JustifyBetween
)

// Cross places each child across a [Flex]'s main axis.
type Cross uint8

const (
	// CrossStart puts a child against the start of the cross axis: the
	// top of a row, the left of a column.
	CrossStart Cross = iota
	// CrossCenter centres it.
	CrossCenter
	// CrossEnd puts it against the end.
	CrossEnd
	// CrossStretch makes it fill the cross axis: the Flex's whole height in
	// a row, its whole width in a column. Where the Flex has no bound
	// across, it fills the extent of the largest child, so two cards side
	// by side take the height of the taller.
	CrossStretch
)

// Flex lays its children out in a row or a column.
//
// A child can grow to share the space over, in proportion to the weight
// [Flex.Grow] gives it. Each child sits across the axis as [Flex.Cross]
// says, or as [Flex.Align] says for that child alone.
//
// When the children want more room than a bounded Flex has, those that do
// not grow shrink in proportion to their natural size, as in CSS flexbox,
// a label no narrower than its widest word while the others can give room:
// each is laid out again within its share, so a label wraps and a button
// shortens its label. A growing child then gets a sliver. A child that
// will not shrink, such as one with a fixed size, ends at the Flex's far
// edge, so every child stays inside, where a click can reach it.
//
// With [Flex.Shrink] off, as CSS's flex-shrink: 0, every child keeps its
// natural size, and those that do not fit run past the Flex's far edge,
// drawn there and cut by whatever clips round the Flex. What runs past the
// edge takes no clicks, and the user cannot reach it. Content taller than
// its window belongs in a [Scroll] instead: a Column in a Scroll is never
// short of room, so it keeps every child whole and lets the user scroll
// to the ones below.
//
// A child is laid out once a frame, so a [gunim.Steady] child can be
// carried from the frame before, except in a Flex short of room, which
// lays the children it shrinks out a second time.
//
// When a child arrives or leaves, or changes size at once, the others
// spring to their new places with the theme's [Reflow] motion. A child
// whose size moves by itself, as a [Fold] opening, a [List] growing a row
// or any [gunim.SizeMover] inside it, takes the others along as it goes:
// each stays against the one before on every frame, with whatever way it
// has left to spring on top. When the Flex itself changes size, as a window
// does while it is resized, they move with it at once, so nothing trails
// behind the edge being dragged.
type Flex struct {
	Axis    Axis
	Justify Justify
	Cross   Cross
	// Gap is the space between children. It defaults to the theme's
	// [Gap]; set it to a token of your own, or to a length in pixels
	// with [theme.Fixed]: row.Gap = theme.Fixed[float32](6).
	Gap theme.Token[float32]
	// Shrink squeezes children that want more room than a bounded Flex
	// has, as the doc of [Flex] tells. It is on in a Flex from [Row] or
	// [Column]. Off, each child keeps its natural size and those that do
	// not fit run past the far edge, where they take no clicks: put the
	// Flex in a [Scroll] for the user to reach them.
	Shrink bool
	// PartGaps gives a child only partly there, a [Partial] as a [Fold] or
	// a [Badge] growing in or shrinking out, only as much of a gap beside
	// it as it shows: one shut or hidden takes none, and one arriving opens
	// its gap as it grows, what follows it staying against it.
	PartGaps bool

	kids  []gunim.Node
	grow  map[gunim.Node]float32
	align map[gunim.Node]Cross
	// at springs each child to its place; last is the size the Flex
	// was last given, so a change of it moves children at once.
	at   map[gunim.Node]*flexSpot
	last gunim.Constraints
	laid bool
	// first is the box the last layout gave the first child, at the place it springs to: where a [Form]'s label
	// beside a column lines up, and firstNode that child.
	first     geom.Rect
	firstNode gunim.Node
	// gen counts layouts, so a child not seen in the last one is
	// forgotten.
	gen uint32
	// The working space of a layout, kept so a frame allocates nothing.
	sizes, wants, then        []geom.Size
	gaps0, gaps1, rooms, fits []float32
	least                     []float32
	frozen                    []bool
	places, moved             []geom.Point
	// measured are the constraints a child stretched later was measured
	// at.
	measured []gunim.Constraints // for a Steady child; zero for the rest
}

// flexSpot is a child's place, the size it was last laid out at, and the
// size it took with all the room it wanted.
type flexSpot struct {
	*anim.Point
	size, want geom.Size
	// shown is how much of a [Partial] showed.
	shown float32
	// seen is the layout that last placed the child.
	seen uint32
}

// Row returns a Flex that lays kids out left to right, each centred
// down the row ([CrossCenter]), as most rows of a UI want: an icon, a
// label and a switch on one middle line. Kids too wide for the row
// together shrink in proportion to their width, each down to its
// [Shrinker.MinWidth] where it has one.
func Row(kids ...gunim.Node) *Flex {
	f := newFlex(Horizontal, kids)
	f.Cross = CrossCenter
	return f
}

// Column returns a Flex that lays kids out top to bottom, each against
// the left ([CrossStart]). Kids too tall for the column together shrink
// in proportion to their height; set [Flex.Shrink] off to keep them
// whole. A [Shrinker] counts in a row alone: a column shrinks its kids by
// height.
func Column(kids ...gunim.Node) *Flex { return newFlex(Vertical, kids) }

func newFlex(axis Axis, kids []gunim.Node) *Flex {
	return &Flex{
		Axis:   axis,
		Gap:    Gap,
		Shrink: true,
		kids:   kids,
		grow:   map[gunim.Node]float32{},
		align:  map[gunim.Node]Cross{},
		at:     map[gunim.Node]*flexSpot{},
	}
}

// Grow makes n take a share of the space the other children leave, in
// proportion to weight, and returns the Flex. A child that grows is laid
// out at exactly its share.
func (f *Flex) Grow(n gunim.Node, weight float32) *Flex {
	f.grow[n] = weight
	return f
}

// Align places n across the main axis as cross says, in place of
// [Flex.Cross], as CSS's align-self, and returns the Flex. A button in a
// row of tall cards takes Align(button, CrossCenter) to stand in the
// middle; a child given [CrossStretch] fills the Flex across.
func (f *Flex) Align(n gunim.Node, cross Cross) *Flex {
	f.align[n] = cross
	return f
}

// crossOf is how n sits across the main axis.
func (f *Flex) crossOf(n gunim.Node) Cross {
	if c, ok := f.align[n]; ok {
		return c
	}
	return f.Cross
}

// Children implements [gunim.Composite], so a Flex arrives with the
// children it was built with. More can be added with UI.Insert.
func (f *Flex) Children() []gunim.Node { return f.kids }

// Step implements [gunim.Animator].
func (f *Flex) Step(dt time.Duration) bool {
	moving := false
	for _, p := range f.at {
		if p.Step(dt) {
			moving = true
		}
	}
	return moving
}

// main and cross split a size or point along the Flex's axes.
func (f *Flex) main(s geom.Size) float32 {
	if f.Axis == Horizontal {
		return s.W
	}
	return s.H
}

func (f *Flex) cross(s geom.Size) float32 {
	if f.Axis == Horizontal {
		return s.H
	}
	return s.W
}

// size builds a size, or a point, from a main and a cross extent.
func (f *Flex) size(m, c float32) geom.Size {
	if f.Axis == Horizontal {
		return geom.Sz(m, c)
	}
	return geom.Sz(c, m)
}

// squeezed is the least room a child is given on a bounded main axis, so
// it sees a bound to fit, however little space is left: a main-axis
// maximum of 0 means unbounded.
const squeezed = 1.0 / 64

// Layout implements [gunim.Node].
//
// A zero maximum on the main axis means unbounded, as inside a scroll
// view: children then get their natural size, and growing children get
// nothing extra.
func (f *Flex) Layout(c gunim.Constraints, fr gunim.Frame, kids gunim.Children) geom.Size {
	gap := f.Gap.Get(fr.Theme)
	maxMain, maxCross := f.main(c.Max), f.cross(c.Max)
	n := kids.Len()

	// Measure the children that keep their natural size, and total the
	// weight of those that grow.
	f.sizes = scratch(f.sizes, n)
	sizes := f.sizes
	f.measured = scratch(f.measured, n)
	var used, natural, weight float32
	for i := range n {
		kid := kids.At(i)
		if w := f.grow[kid.Node()]; w > 0 && maxMain > 0 {
			weight += w
			continue
		}
		sizes[i] = f.lay(i, kid, f.childConstraints(kid.Node(), 0, maxCross), maxCross)
		natural += f.main(sizes[i])
	}
	f.gaps0 = f.gaps(f.gaps0, kids, gap, false)
	gs := f.gaps0
	gaps := sum32(gs)
	used = natural + gaps

	// On a bounded main axis, children that do not fit shrink in
	// proportion to their natural size, and are laid out again within
	// their share: a label wraps, a button shortens its label.
	wants := sizes
	var rooms []float32
	if f.Shrink && maxMain > 0 && used > maxMain && natural > 0 {
		f.wants = scratch(f.wants, n)
		copy(f.wants, sizes)
		wants = f.wants
		f.rooms = f.shrink(f.rooms, kids, sizes, fr, max(0, maxMain-gaps))
		rooms = f.rooms
		used = gaps
		for i := range n {
			kid := kids.At(i)
			if f.grow[kid.Node()] > 0 {
				continue
			}
			sizes[i] = f.lay(i, kid, f.within(kid.Node(), max(squeezed, rooms[i]), maxCross), maxCross)
			used += f.main(sizes[i])
		}
	}

	// Share out what is left among the children that grow.
	free := max(0, maxMain-used)
	for i := range n {
		kid := kids.At(i)
		if w := f.grow[kid.Node()]; w > 0 && maxMain > 0 {
			share := max(squeezed, free*w/weight)
			sizes[i] = f.lay(i, kid, f.childConstraints(kid.Node(), share, maxCross), maxCross)
			used += f.main(sizes[i])
		}
	}

	f.stretch(c, kids, sizes)
	f.places = f.spread(f.places, c, kids, sizes, gs, weight)
	own, at := f.ownSize(c, sizes, gs, weight), f.places
	// A new room moves children at once, as a window being resized or a
	// Fold beside the Flex opening gives it, unless a child arrived or
	// left: the others glide to their new places.
	resized := !f.laid || c != f.last && !f.cameOrWent(kids)
	var moved []geom.Point
	if !resized {
		f.gaps1 = f.gaps(f.gaps1, kids, gap, true)
		was := f.gaps1
		if before := f.before(kids, fr, sizes, wants, rooms, sum32(was), maxMain); before != nil {
			// What the children's own motion moved, each place moves with it.
			f.moved = f.spread(f.moved, c, kids, before, was, weight)
			moved = f.moved
			for i := range moved {
				moved[i] = at[i].Sub(moved[i])
			}
		}
	}
	if !fr.Measuring() {
		f.place(fr, kids, sizes, wants, at, moved, resized)
		f.last, f.laid = c, true
	}
	return own
}

// cameOrWent reports whether a child arrived or left since the last
// layout.
func (f *Flex) cameOrWent(kids gunim.Children) bool {
	if len(f.at) != kids.Len() {
		return true
	}
	for kid := range kids.All {
		if _, ok := f.at[kid.Node()]; !ok {
			return true
		}
	}
	return false
}

// lay lays kid out within cs. A [gunim.Steady] child that [Flex.stretch]
// lays out later, at the Flex's extent across, is only measured, so it is
// laid out once a frame and can be carried. Any other child is laid out
// now, and again by stretch only where the line is longer: a measure would
// cost it a layout of its own.
func (f *Flex) lay(i int, kid gunim.Child, cs gunim.Constraints, maxCross float32) geom.Size {
	f.measured[i] = gunim.Constraints{}
	if f.stretchesLater(kid.Node(), maxCross) {
		if _, steady := kid.Node().(gunim.Steady); steady {
			f.measured[i] = cs
			return kid.Measure(cs)
		}
	}
	return kid.Layout(cs)
}

// stretchesLater reports whether n stretches across a Flex whose cross
// axis is maxCross long, or unbounded at 0, to an extent known only once
// every child is measured.
func (f *Flex) stretchesLater(n gunim.Node, maxCross float32) bool {
	return f.crossOf(n) == CrossStretch && (f.Cross != CrossStretch || maxCross <= 0)
}

// scratch returns s at length n and cleared, growing it only when it is
// too short.
func scratch[T any](s []T, n int) []T {
	if cap(s) < n {
		return make([]T, n)
	}
	s = s[:n]
	clear(s)
	return s
}

// stretch lays out, at the Flex's extent across, each child that
// [CrossStretch] stretches to an extent known only now: one in a Flex with
// no bound across, or one stretched alone by [Flex.Align]. A Steady child
// was only measured so far, and is laid out now; any other is laid out
// again only where the line is longer than it.
func (f *Flex) stretch(c gunim.Constraints, kids gunim.Children, sizes []geom.Size) {
	line := f.line(c, sizes)
	for i, s := range sizes {
		kid := kids.At(i)
		if !f.stretchesLater(kid.Node(), f.cross(c.Max)) {
			continue
		}
		_, steady := kid.Node().(gunim.Steady)
		if abs32(f.cross(s)-line) < sameSpot {
			if steady {
				// As long as the line already: laid out as measured, which
				// carries it where it was carried before.
				sizes[i] = kid.Layout(f.measured[i])
			}
			continue // laid out already
		}
		var cs gunim.Constraints
		cs.Min = f.size(room(f.main(s)), room(line))
		cs.Max = cs.Min
		sizes[i] = kid.Layout(cs)
	}
}

// line is the Flex's extent across, with its children at sizes: all of a
// bounded cross axis where it stretches, or else the largest child's,
// within c.
func (f *Flex) line(c gunim.Constraints, sizes []geom.Size) float32 {
	var cross float32
	for _, s := range sizes {
		cross = max(cross, f.cross(s))
	}
	if maxCross := f.cross(c.Max); f.Cross == CrossStretch && maxCross > 0 {
		cross = maxCross
	}
	return f.cross(c.Constrain(f.size(0, cross)))
}

// Partial is a child of a [Flex] only partly there, as one growing in or
// shrinking out. Shown is how much of it there is, from 0 to 1, and the
// gap the Flex puts beside it is as much of a gap.
type Partial interface {
	Shown() float32
}

// gaps returns the gap before each child, the first none. With
// [Flex.PartGaps], it is gap times how much shows of the child and of the
// most shown child before it, so a child shown in part has only that part
// of its gap; as each showed when last laid out, where was is set.
func (f *Flex) gaps(out []float32, kids gunim.Children, gap float32, was bool) []float32 {
	n := kids.Len()
	out = scratch(out, n)
	before := float32(0)
	for i := range n {
		shown := float32(1)
		if p, ok := kids.At(i).Node().(Partial); ok && f.PartGaps {
			shown = min(max(p.Shown(), 0), 1)
			if sp, laid := f.at[kids.At(i).Node()]; laid && was {
				shown = sp.shown
			}
		}
		if i > 0 {
			out[i] = gap * shown * before
		}
		before = max(before, shown)
	}
	return out
}

// sum32 adds up xs.
func sum32(xs []float32) float32 {
	var t float32
	for _, x := range xs {
		t += x
	}
	return t
}

// ownSize is the size of the Flex, with the children at sizes, gaps
// before them, and the growing ones weighing weight in all. It fills a
// bounded main axis when it has space to hand out or to spread, and
// otherwise hugs its children.
func (f *Flex) ownSize(c gunim.Constraints, sizes []geom.Size, gaps []float32, weight float32) geom.Size {
	var used float32
	for _, s := range sizes {
		used += f.main(s)
	}
	used += sum32(gaps)
	mainSize := used
	if maxMain := f.main(c.Max); maxMain > 0 && (weight > 0 || f.Justify != JustifyStart) {
		mainSize = maxMain
	}
	return c.Constrain(f.size(mainSize, f.line(c, sizes)))
}

// spread returns where each child belongs in out, with the children at
// sizes, gaps before them, and the growing ones weighing weight in all.
func (f *Flex) spread(out []geom.Point, c gunim.Constraints, kids gunim.Children, sizes []geom.Size, gaps []float32, weight float32) []geom.Point {
	own := f.ownSize(c, sizes, gaps, weight)
	var used float32
	for _, s := range sizes {
		used += f.main(s)
	}
	used += sum32(gaps)
	n := len(sizes)
	pos, between := f.justify(f.main(own)-used, n)
	out = scratch(out, n)
	for i, s := range sizes {
		if i > 0 {
			pos += gaps[i] + between
		}
		var cross float32
		switch f.crossOf(kids.At(i).Node()) {
		case CrossCenter:
			cross = (f.cross(own) - f.cross(s)) / 2
		case CrossEnd:
			cross = f.cross(own) - f.cross(s)
		case CrossStart, CrossStretch:
		}
		// A child that would end past the Flex's edge, where it can be
		// seen and never clicked, comes back to end at the edge, unless
		// the Flex lets its children run past it.
		along := pos
		if end := f.main(own) - f.main(s); along > end && f.Shrink {
			along = max(0, end)
		}
		out[i] = f.size(along, cross).Point()
		pos += f.main(s)
	}
	return out
}

// before returns the sizes the children would have in this frame, had none
// of those that move their own size moved it, or nil where none did. wants
// are the sizes they take with all the room they want, rooms, where that
// is more than there is, the room each was shrunk to, and gaps the room
// between them all.
func (f *Flex) before(kids gunim.Children, fr gunim.Frame, sizes, wants []geom.Size, rooms []float32, gaps, maxMain float32) []geom.Size {
	var out []geom.Size
	for i, s := range sizes {
		kid := kids.At(i)
		sp, ok := f.at[kid.Node()]
		if !ok || sp.size == s && sp.want == wants[i] {
			continue
		}
		grew, shrank := kid.SizeMoved()
		by := f.size(
			min(max(f.main(wants[i])-f.main(sp.want), f.main(shrank)), f.main(grew)),
			min(max(f.cross(s)-f.cross(sp.size), f.cross(shrank)), f.cross(grew)))
		if f.growing(kid.Node(), maxMain) {
			// As long as its share, which follows from the others.
			by = f.size(0, f.cross(by))
		}
		if by == (geom.Size{}) {
			continue
		}
		if out == nil {
			f.then = scratch(f.then, len(sizes))
			out = f.then
			for j := range out {
				// For now, as long as each would want to be, and the growing
				// ones no length.
				out[j] = f.size(f.main(wants[j]), f.cross(sizes[j]))
				if f.growing(kids.At(j).Node(), maxMain) {
					out[j] = f.size(0, f.cross(sizes[j]))
				}
			}
		}
		out[i] = geom.Sz(out[i].W-by.W, out[i].H-by.H)
	}
	if out == nil || maxMain <= 0 {
		return out
	}
	if len(sizes) > 1 {
		maxMain = max(squeezed, maxMain-gaps)
	}

	// Shrunk to fit as they would have been.
	var natural, now, was, weight float32
	for i, s := range out {
		if node := kids.At(i).Node(); f.grow[node] > 0 {
			weight += f.grow[node]
		} else {
			natural += f.main(s)
		}
	}
	var fit []float32
	if natural > maxMain && f.Shrink {
		f.fits = f.shrink(f.fits, kids, out, fr, maxMain)
		fit = f.fits
	}
	for i, s := range out {
		if f.grow[kids.At(i).Node()] > 0 {
			continue
		}
		long, shown := f.main(s), f.main(sizes[i])
		switch {
		case len(rooms) > 0 && abs32(shown-max(squeezed, rooms[i])) > sameSpot:
			// Shorter than its room, or longer, it goes by itself.
			long = shown
			if sp, ok := f.at[kids.At(i).Node()]; ok {
				grew, shrank := kids.At(i).SizeMoved()
				long -= min(max(shown-f.main(sp.size), f.main(shrank)), f.main(grew))
			}
		case fit != nil:
			long = min(long, max(squeezed, fit[i]))
		}
		out[i] = f.size(long, f.cross(s))
		now += shown
		was += long
	}
	// The growing ones share what that leaves.
	for i, s := range out {
		if w := f.grow[kids.At(i).Node()]; w > 0 {
			share := max(squeezed, max(0, maxMain-was)*w/weight) - max(squeezed, max(0, maxMain-now)*w/weight)
			out[i] = f.size(f.main(sizes[i])+share, f.cross(s))
		}
	}
	return out
}

// growing reports whether n takes a share of the space over on a main axis
// maxMain long, or unbounded at 0.
func (f *Flex) growing(n gunim.Node, maxMain float32) bool { return f.grow[n] > 0 && maxMain > 0 }

// Shrinker is a node that knows the least width it takes in a row
// before it looks broken, such as a [Label]'s widest word. A row short
// of room squeezes it no narrower than MinWidth, where the others can
// give room, and lays it out again at its share. An app's node says how
// narrow it can go by implementing it.
type Shrinker interface {
	// MinWidth returns the least width the node takes, in logical
	// pixels, in the theme of f.
	MinWidth(f gunim.Frame) float32
}

var _ Shrinker = (*Label)(nil)

// shrink shares room among the children that do not grow, given their
// natural sizes, as CSS flexbox does: each shrinks in proportion to its
// size, down to its least width, and those at their least leave the rest
// to shrink further. Where the least widths alone are too wide, every
// child shrinks in proportion to its size.
func (f *Flex) shrink(rooms []float32, kids gunim.Children, sizes []geom.Size, fr gunim.Frame, room float32) []float32 {
	n := len(sizes)
	rooms = scratch(rooms, n)
	f.least = scratch(f.least, n)
	least := f.least
	var natural, floor float32
	for i := range n {
		if f.grow[kids.At(i).Node()] > 0 {
			continue
		}
		natural += f.main(sizes[i])
		if s, ok := kids.At(i).Node().(Shrinker); ok && f.Axis == Horizontal {
			least[i] = min(s.MinWidth(fr), f.main(sizes[i]))
		}
		floor += least[i]
	}
	if floor >= room {
		for i := range n {
			rooms[i] = f.main(sizes[i]) * room / natural
		}
		return rooms
	}
	f.frozen = scratch(f.frozen, n)
	frozen := f.frozen
	for {
		// Share what the children at their least leave among the rest.
		left, flexible := room, float32(0)
		for i := range n {
			if frozen[i] {
				left -= rooms[i]
			} else {
				flexible += f.main(sizes[i])
			}
		}
		froze := false
		for i := range n {
			if frozen[i] {
				continue
			}
			rooms[i] = 0
			if flexible > 0 {
				rooms[i] = f.main(sizes[i]) * left / flexible
			}
			if rooms[i] < least[i] {
				rooms[i], frozen[i], froze = least[i], true, true
			}
		}
		if !froze {
			return rooms
		}
	}
}

// within are the constraints for a child that does not grow, squeezed to
// at most main long.
func (f *Flex) within(n gunim.Node, main, maxCross float32) gunim.Constraints {
	cs := f.childConstraints(n, 0, maxCross)
	cs.Max = f.size(main, f.cross(cs.Max))
	return cs
}

// childConstraints are what child n is laid out within: exactly main
// long when main is set, and within the cross extent, all of it where the
// Flex and n stretch.
func (f *Flex) childConstraints(n gunim.Node, main, maxCross float32) gunim.Constraints {
	var cs gunim.Constraints
	cs.Max = f.size(main, maxCross)
	if main > 0 {
		cs.Min = f.size(main, 0)
	}
	if f.Cross == CrossStretch && f.crossOf(n) == CrossStretch && maxCross > 0 {
		cs.Min = f.size(f.main(cs.Min), maxCross)
	}
	return cs
}

// justify returns where the first child starts along the main axis,
// and the extra space between each pair, given the space left over.
func (f *Flex) justify(spare float32, n int) (start, between float32) {
	if spare <= 0 {
		return 0, 0
	}
	switch f.Justify {
	case JustifyCenter:
		return spare / 2, 0
	case JustifyEnd:
		return spare, 0
	case JustifyBetween:
		if n > 1 {
			return 0, spare / float32(n-1)
		}
	case JustifyStart:
	}
	return 0, 0
}

// sameSpot is how near two places are, in logical pixels, to be one: what
// adding up the same sizes twice may lose.
const sameSpot = 0.01

// place positions each child, at where it belongs, springing it there when
// the Flex kept its size and a child moved, and jumping when the Flex
// itself was resized. moved, when set, is how far each child's place moved
// with the children that move their own size, which it follows at once.
func (f *Flex) place(fr gunim.Frame, kids gunim.Children, sizes, wants []geom.Size, at, moved []geom.Point, resized bool) {
	motion := Reflow.Get(fr.Theme)
	f.gen++
	f.first, f.firstNode = geom.Rect{}, nil
	for i, target := range at {
		kid := kids.At(i)
		node := kid.Node()
		if i == 0 {
			f.first = geom.Rect{Min: target, Max: geom.Pt(target.X+sizes[0].W, target.Y+sizes[0].H)}
			f.firstNode = node
		}
		p, ok := f.at[node]
		switch {
		case !ok:
			p = &flexSpot{Point: anim.NewPoint(target)}
			f.at[node] = p
		case resized:
			p.Jump(target)
		default:
			if moved != nil {
				by := moved[i]
				if all := target.Sub(p.Target()); abs32(all.X-by.X) < sameSpot && abs32(all.Y-by.Y) < sameSpot {
					by = all
				}
				anim.Shift(p.Point, by)
			}
			// Only a new target: handing the spring over allocates.
			if p.Target() != target {
				p.Animate(target, motion)
			}
		}
		p.size, p.want, p.seen = sizes[i], wants[i], f.gen
		if pt, ok := node.(Partial); ok {
			p.shown = min(max(pt.Shown(), 0), 1)
		}
		kid.Place(p.Value())
	}
	// Forget children that have left.
	for node, p := range f.at {
		if p.seen != f.gen {
			delete(f.at, node)
		}
	}
}

// lead implements [leader]: a column leads with its first child, or with that child's own lead where it has one, as a
// checkbox with a detail leads with its label's first line.
func (f *Flex) lead() (geom.Rect, bool) {
	if f.Axis != Vertical || f.first.Size().H <= 0 {
		return geom.Rect{}, false
	}
	if in, ok := leadOf(f.firstNode); ok {
		return in.Add(f.first.Min), true
	}
	return f.first, true
}

// Paint implements [gunim.Node].
func (f *Flex) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for kid := range kids.All {
		kid.Paint(p)
	}
}

// Spacer is an empty node, for a [Flex] to grow into the space between
// children.
//
//	sp := widget.NewSpacer()
//	row := widget.Row(title, sp, button).Grow(sp, 1)
type Spacer struct {
	// Size is the space it takes when it does not grow.
	Size geom.Size
}

// NewSpacer returns a spacer of no size of its own.
func NewSpacer() *Spacer { return &Spacer{} }

// Layout implements [gunim.Node].
func (s *Spacer) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(s.Size)
}

// Paint implements [gunim.Node].
func (s *Spacer) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}
