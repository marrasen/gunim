package widget

import (
	"image/color"
	"math"
	"sort"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// StickyFill is the ground under a header held at the top of a [VirtualList] or a [TileGrid] while what it heads
// scrolls under it. Unset, it is [Background].
var StickyFill = theme.Color("sticky.fill", color.NRGBA{R: 0x17, G: 0x18, B: 0x1c, A: 0xff})

// stickyFill is the ground under a header held at the top.
func stickyFill(th *theme.Live) color.NRGBA { return setOr(StickyFill, th, Background.Get(th)) }

// Restick asks Sticky again for every row, at the next layout, for a Sticky that changed its answers.
func (l *VirtualList) Restick(u *gunim.UI) {
	l.stick = nil
	l.dirty = true
	u.Invalidate()
}

// indexHeads finds which rows are headers, from Sticky: those of the part of the order that changed, or of all of it,
// and their places.
func (l *VirtualList) indexHeads() {
	if l.Sticky == nil {
		l.stick, l.heads = nil, nil
		return
	}
	if l.whole || len(l.stick) != len(l.order) || len(l.entry) != len(l.order) {
		l.stick = l.stick[:0]
		for _, k := range l.order {
			l.stick = append(l.stick, l.Sticky(k))
		}
	} else {
		for i := l.from; i < l.to; i++ {
			l.stick[i] = l.Sticky(l.order[i])
		}
	}
	l.heads = l.heads[:0]
	for i, on := range l.stick {
		if on {
			l.heads = append(l.heads, i)
		}
	}
}

// headAbove returns the place of the last header at or above row i, or -1.
func (l *VirtualList) headAbove(i int) int {
	j := sort.Search(len(l.heads), func(j int) bool { return l.heads[j] > i }) - 1
	if j < 0 {
		return -1
	}
	return l.heads[j]
}

// pin holds the header of the rows at the top of the view there, building it where it scrolled away, and pushed up by
// the next header as it comes. It returns the offset, moved where the header's height changed.
func (l *VirtualList) pin(offset, width float32, keep map[Key]bool, children map[*row]gunim.Child, kids gunim.Children,
	f gunim.Frame) float32 {
	l.pinned = nil
	if l.Sticky == nil || len(l.heads) == 0 || len(l.order) == 0 {
		return offset
	}
	h := l.headAbove(l.tops.find(float64(max(offset, 0))))
	if h < 0 || l.gone[l.order[h]] {
		return offset
	}
	top := float32(l.tops.sum(h))
	if top >= offset {
		// The header shows where it stands.
		return offset
	}
	k := l.order[h]
	r, built := l.live[k]
	if !built {
		r = newRow(k, l.build(k))
		r.bare = l.voice != listSpeaks
		r.instant = true
		r.fade.Jump(1)
		r.slide.Jump(1)
		l.live[k] = r
		children[r] = kids.Build(r)
	}
	kid := children[r]
	r.at = h
	if !keep[k] {
		keep[k] = true
		r.presence = kid.Presence()
		l.tell(r)
		size := kid.Layout(gunim.Constraints{Min: geom.Sz(width, 0), Max: geom.Sz(width, 0)})
		l.heights[k] = r.inner
		if e := l.entryOf(size.H, r); e != l.entry[h] {
			// Above the view, its height moves the view with it, as any row's above it does.
			d := e - l.entry[h]
			l.entry[h] = e
			l.tops.add(h, float64(d))
			offset += d
			l.shift(d)
			top += d
		}
		r.y.Jump(top)
	}
	at := onPixels(offset, f.Scale)
	pinY := float32(0)
	if j := sort.SearchInts(l.heads, h+1); j < len(l.heads) {
		pinY = min(0, float32(l.tops.sum(l.heads[j]))-at-r.inner)
	}
	kid.Place(geom.Pt(0, pinY))
	l.pinned, l.pinY = r, pinY
	// It stands over the rows, so it takes the pointer before them: it goes last among them. The children kids
	// holds are those of the layout's start, so rows built since, it among them as a row in view on the first layout,
	// may stand after it whatever kids says: it goes last again then too.
	var lastRow gunim.Node
	for c := range kids.All {
		if _, ok := c.Node().(*row); ok {
			lastRow = c.Node()
		}
	}
	if u := f.UI(); u != nil && (l.builtRows || lastRow != nil && lastRow != gunim.Node(r)) {
		u.InsertAt(l, math.MaxInt32, r)
	}
	return offset
}

// paintPinned draws the header held at the top, over the rows, on [StickyFill].
func (l *VirtualList) paintPinned(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	if l.pinned == nil || l.live[l.pinned.key] != l.pinned {
		return
	}
	kid := kids.Of(l.pinned)
	if kid.Node() == nil {
		return
	}
	h := kid.Size().H
	if l.pinY+h <= 0 {
		return
	}
	p.RRect(geom.Rc(0, l.pinY, box.W, h), 0, paint.Solid(stickyFill(f.Theme)))
	kid.Paint(p)
}

// pinnedAt reports whether y, in the view, is on the header held at the top.
func (l *VirtualList) pinnedAt(y float32) (Key, bool) {
	if l.pinned == nil || l.live[l.pinned.key] != l.pinned || y < l.pinY || y >= l.pinY+l.pinned.inner {
		return "", false
	}
	return l.pinned.key, true
}

// pinRoom is how much of the top of the view a header held there would cover over row i: the header's height where
// a header stands above i, and nothing for a header itself.
func (l *VirtualList) pinRoom(i int) float32 {
	if l.Sticky == nil || i < 0 || i >= len(l.stick) || l.stick[i] {
		return 0
	}
	h := l.headAbove(i)
	if h < 0 {
		return 0
	}
	return l.height(l.order[h])
}

// underHeld grows r, in the view, by the header a sticky list would hold over it at the top, for Reveal to bring it
// to rest under the header as RevealKey does. Where the focus is in the header held itself, r stays as it is: what
// decides is the node, as a control in a row under the header stands where the header is.
func (l *VirtualList) underHeld(r geom.Rect, u *gunim.UI) geom.Rect {
	if l.Sticky == nil || len(l.stick) == 0 {
		return r
	}
	if p := l.pinned; p != nil && l.live[p.key] == p && u != nil && u.HasFocus(p) {
		return r
	}
	i := l.tops.find(float64(r.Center().Y + l.offset.Value()))
	room := l.pinRoom(min(i, len(l.order)-1))
	return geom.Rect{Min: geom.Pt(r.Min.X, r.Min.Y-room), Max: r.Max}
}

// underHeld grows r, in the view, by the header a sticky grid holds at the top, for Reveal to bring a tile to rest
// under it as the keys do. Where the focus is in the header held itself, r stays as it is: what decides is the node,
// as a control in a tile under the header stands where the header is.
func (g *TileGrid) underHeld(r geom.Rect, u *gunim.UI) geom.Rect {
	if !g.sticks() {
		return r
	}
	if g.stuck != nil && u != nil && u.HasFocus(g.stuck) {
		return r
	}
	if g.placeAt(r.Center()) < 0 {
		// Not a tile: a header in its own place.
		return r
	}
	return geom.Rect{Min: geom.Pt(r.Min.X, r.Min.Y-g.lay.head), Max: r.Max}
}

// sticks reports whether the grid holds a header at the top: with StickyHeaders, and groups under headers.
func (g *TileGrid) sticks() bool {
	return g.StickyHeaders && g.Header != nil && g.lay.head > 0 && g.n > 0
}

// stuckAt returns the group whose header is held at the top of a view scrolled to offset, and where the header
// stands in the content, pushed up by the next; -1 where no header is held, as at a group's head.
func (g *TileGrid) stuckAt(offset float32) (k int, y float32) {
	l := g.lay
	if !g.sticks() || !l.laid() {
		return -1, 0
	}
	k = max(0, sort.Search(len(l.starts), func(k int) bool { return l.headerY(k) > offset })-1)
	if l.headerY(k) >= offset {
		return -1, 0
	}
	y = offset
	if k+1 < len(l.starts) {
		y = min(y, l.headerY(k+1)-l.head)
	}
	return k, y
}

// onStuck reports whether p, in the grid's space, is on the header held at the top.
func (g *TileGrid) onStuck(p geom.Point) bool {
	return g.stuck != nil && p.Y >= g.stuckY && p.Y < g.stuckY+g.lay.head
}

// raiseStuck puts the header held at the top last among the tiles and headers, so it takes the pointer before the
// tiles under it. The children kids holds are those of the layout's start, so where tiles or headers were built
// since, as all of them on the first layout, it goes last whatever kids says.
func (g *TileGrid) raiseStuck(kids gunim.Children, u *gunim.UI) {
	if g.stuck == nil || u == nil {
		return
	}
	if g.builtCells {
		u.InsertAt(g, math.MaxInt32, g.stuck)
		return
	}
	var last gunim.Node
	for c := range kids.All {
		switch c.Node().(type) {
		case *tileCell, *headerCell:
			last = c.Node()
		}
	}
	if last != nil && last != gunim.Node(g.stuck) {
		u.InsertAt(g, math.MaxInt32, g.stuck)
	}
}

// paintStuck draws the header held at the top, over the tiles, on [StickyFill].
func (g *TileGrid) paintStuck(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	if g.stuck == nil {
		return
	}
	kid := kids.Of(g.stuck)
	if kid.Node() == nil {
		return
	}
	p.RRect(geom.Rc(0, g.stuckY, box.W, g.lay.head), 0, paint.Solid(stickyFill(f.Theme)))
	kid.Paint(p)
}

// AccessOrder implements [gunim.AccessOrderer]: a screen reader reads the block above the tiles first, and with
// StickyHeaders each group's header before its tiles, and the tiles in their order, whatever order they were built
// in.
func (g *TileGrid) AccessOrder(child gunim.Node) int {
	if child != nil && child == g.topBuilt {
		// The block above the tiles comes first.
		return math.MinInt
	}
	if !g.StickyHeaders {
		return 0
	}
	switch c := child.(type) {
	case *tileCell:
		return 2*c.i + 1
	case *headerCell:
		for k, h := range g.headers {
			if h == c && k < len(g.lay.starts) {
				return 2 * g.lay.starts[k]
			}
		}
	}
	return math.MaxInt
}
