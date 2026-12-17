package widget

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// TreeSpot is where about a row of a [Tree] a drop lands.
type TreeSpot uint8

const (
	// TreeInto is the row itself, as a folder takes what is dropped on it.
	TreeInto TreeSpot = iota
	// TreeBefore is the place just before the row, at its depth.
	TreeBefore
	// TreeAfter is the place just after the row, at its depth.
	TreeAfter
)

// treeCarry is a press on row, whose key is key, at in the row's space, which a move far enough makes a drag; on says
// it has.
type treeCarry struct {
	row       *treeRow
	key       Key
	at        geom.Point
	armed, on bool
}

// treeMark is the line between a tree's rows that shows where a drop lands. It fades in where it is first wanted,
// glides to each new place and fades out where it was.
type treeMark struct {
	// show is how far it has faded in, x where it starts and y its height in the rows' content.
	show, x, y *anim.Float
	// key and spot are the place it marks, depth how far in, and by the row the pointer is over, "" under the last.
	key   Key
	spot  TreeSpot
	depth int
	by    Key
	// fresh says it is to show at its place without gliding there.
	fresh bool
}

func newTreeMark() treeMark {
	return treeMark{show: anim.NewFloat(0), x: anim.NewFloat(0), y: anim.NewFloat(0)}
}

// at marks the place spot of key, at depth, for a drag over the row by.
func (m *treeMark) at(key Key, spot TreeSpot, depth int, by Key, th *theme.Live) {
	if m.show.Value() < 0.01 {
		m.fresh = true
	}
	m.key, m.spot, m.depth, m.by = key, spot, depth, by
	if m.show.Target() != 1 {
		m.show.Animate(1, Quick.Get(th))
	}
}

// hide fades the line out.
func (m *treeMark) hide(th *theme.Live) {
	if m.show.Target() != 0 {
		m.show.Animate(0, Settle.Get(th))
	}
}

// follow glides the line to the place it marks, as rows move under it.
func (m *treeMark) follow(t *Tree, th *theme.Live) {
	if m.show.Target() != 1 {
		return
	}
	r, ok := t.list.live[m.key]
	if !ok {
		return
	}
	y := r.y.Value()
	if m.spot == TreeAfter {
		y += r.height.Value()
	}
	x := RowInset.Get(th) + TreePadding.Get(th) + float32(m.depth)*TreeIndent.Get(th)
	if m.fresh {
		m.fresh = false
		m.x.Jump(x)
		m.y.Jump(y)
		return
	}
	if m.x.Target() != x {
		m.x.Animate(x, Quick.Get(th))
	}
	if m.y.Target() != y {
		m.y.Animate(y, Quick.Get(th))
	}
}

// paint draws the line: a ring at its start, which says how deep the place is, and a stroke to the right edge.
func (m *treeMark) paint(p *paint.Painter, t *Tree, box geom.Size, th *theme.Live) {
	a := min(max(m.show.Value(), 0), 1)
	if a <= 0.01 {
		return
	}
	w, ring := TreeMarkWidth.Get(th), TreeMarkRing.Get(th)
	ink := paint.Faded(colorOr(TreeMarkInk, Accent, th), a)
	// At the top and the bottom of the view the line keeps inside it.
	y := min(max(m.y.Value()-t.list.Offset(), ring/2), box.H-ring/2)
	x, end := m.x.Value(), box.W-RowInset.Get(th)
	p.RRectStroke(geom.Rc(x, y-ring/2, ring, ring), ring/2, paint.Fill{}, paint.Stroke{Width: w, Color: ink})
	if x+ring < end {
		p.RRect(geom.Rc(x+ring, y-w/2, end-x-ring, w), w/2, paint.Solid(ink))
	}
}

// carried reports whether key's row is being dragged.
func (t *Tree) carried(key Key) bool { return t.carry.on && t.carry.key == key }

// pickUp starts dragging r's row once the press on it has moved far enough.
func (t *Tree) pickUp(r *treeRow, e input.PointerMove, u *gunim.UI) bool {
	if d := e.Pos.Sub(t.carry.at); d.X*d.X+d.Y*d.Y < pickUp*pickUp {
		return true
	}
	data, ghost, grab := t.DragRow(r.key, t.fromRow(r, t.carry.at, u))
	if data == nil {
		t.carry = treeCarry{}
		return true
	}
	t.carry.on = true
	r.click.Cancel()
	r.twice = false
	r.press.end()
	r.press.down = false
	r.press.aim(false, u.Theme())
	t.tip.Handle(input.PointerLeave{}, u, r, "")
	u.StartDrag(t, data, ghost, grab)
	u.Invalidate()
	return true
}

// dragEnded ends the drag of a row.
func (t *Tree) dragEnded(e input.DragEnd, u *gunim.UI) bool {
	if !t.carry.on {
		return false
	}
	t.carry = treeCarry{}
	t.mark.hide(u.Theme())
	u.Invalidate()
	if t.OnDragEnd != nil {
		send(u, t, t.OnDragEnd(e, u))
	}
	return true
}

// fromRow returns p, in r's space, in the tree's.
func (t *Tree) fromRow(r *treeRow, p geom.Point, u *gunim.UI) geom.Point {
	rb, ok1 := u.Bounds(r)
	tb, ok2 := u.Bounds(t)
	if !ok1 || !ok2 {
		return p
	}
	return p.Add(rb.Min.Sub(tb.Min))
}

// menu asks for the menu of key's row, or of the room under the rows for "".
func (t *Tree) menu(key Key, at geom.Point, u *gunim.UI) {
	send(u, t, t.OnMenu(key, at, u))
}

// menuKey asks for the menu of the cursor's row, under the row's text, as the Menu key does.
func (t *Tree) menuKey(u *gunim.UI) {
	key := Key("")
	if _, on := t.on(); on {
		key = t.cursor
	}
	t.menu(key, t.MenuSpot(u), u)
}

// MenuSpot is where a menu of the cursor's row opens from the keyboard, in the tree's space: under the row's text as it
// is scrolled now, kept inside the tree, or by the tree's top with the cursor on none. The Menu key asks [Tree.OnMenu]
// there, and an application opens a menu of its own there for a key of its own.
func (t *Tree) MenuSpot(u *gunim.UI) geom.Point {
	th := u.Theme()
	at := geom.Pt(RowInset.Get(th)+TreePadding.Get(th), TreePadding.Get(th))
	i, on := t.on()
	if !on {
		return at
	}
	if top, h, ok := t.list.drawnNear(t.cursor, i); ok {
		at.Y = top + h
		if b, ok := u.Bounds(t); ok {
			at.Y = min(max(at.Y, 0), b.Size().H)
		}
	}
	return at
}

// spotAt returns where a drop of data at y down r's row lands, and whether the tree takes it there. Refused
// everywhere, it is the place under the pointer.
func (t *Tree) spotAt(r *treeRow, y float32, data any) (key Key, spot TreeSpot, ok bool) {
	into := t.AcceptDropAt(r.key, TreeInto, data)
	edge := r.box.H / 2
	if into {
		edge = r.box.H / 4
	}
	switch {
	case y < edge:
		key, spot = r.key, TreeBefore
	case y >= r.box.H-edge:
		key, spot = t.after(r)
	default:
		return r.key, TreeInto, into
	}
	if t.AcceptDropAt(key, spot, data) {
		return key, spot, true
	}
	if into {
		return r.key, TreeInto, true
	}
	return key, spot, false
}

// after is the place just after r's row: before the first of the rows under it, where it has some.
func (t *Tree) after(r *treeRow) (Key, TreeSpot) {
	if i, ok := r.place(); ok && i+1 < len(t.keys) && t.item(t.keys[i+1]).Depth > t.item(r.key).Depth {
		return t.keys[i+1], TreeBefore
	}
	return r.key, TreeAfter
}

// dragOver answers a drag over r's row, where drops can land between rows.
func (t *Tree) dragOver(r *treeRow, e input.DragOver, u *gunim.UI) bool {
	th := u.Theme()
	key, spot, ok := t.spotAt(r, e.Pos.Y, e.Data)
	var hint any
	if t.HintDropAt != nil {
		hint = t.HintDropAt(key, spot, e)
		if hint == nil && !ok && spot != TreeInto {
			// Nothing to say of the place between rows: why the row itself takes none.
			hint = t.HintDropAt(r.key, TreeInto, e)
		}
	}
	r.drop.aim(ok && spot == TreeInto, th)
	if ok && spot != TreeInto {
		t.mark.at(key, spot, t.item(key).Depth, r.key, th)
	} else {
		t.mark.hide(th)
	}
	u.Invalidate()
	if hint != nil {
		u.AnswerDrag(hint)
	}
	return ok || hint != nil
}

// dropped takes a drop on r's row, where drops can land between rows.
func (t *Tree) dropped(r *treeRow, e input.Drop, u *gunim.UI) bool {
	r.drop.aim(false, u.Theme())
	t.mark.hide(u.Theme())
	u.Invalidate()
	key, spot, ok := t.spotAt(r, e.Pos.Y, e.Data)
	if !ok {
		return false
	}
	if t.OnDropAt != nil {
		send(u, t, t.OnDropAt(key, spot, e, u))
	}
	return true
}

// dropUnder takes a drag over the room under the last row, where drops can land between rows. The line shows under
// the last row, at the outermost depth.
func (t *Tree) dropUnder(e input.Event, u *gunim.UI) bool {
	if t.AcceptDropAt == nil {
		return false
	}
	th := u.Theme()
	under := func(p geom.Point) bool {
		_, on := t.list.drawnAt(p.Y)
		return !on
	}
	switch e := e.(type) {
	case input.DragOver:
		if !under(e.Pos) {
			return false
		}
		ok := t.AcceptDropAt("", TreeInto, e.Data)
		var hint any
		if t.HintDropAt != nil {
			hint = t.HintDropAt("", TreeInto, e)
		}
		if n := len(t.keys); ok && n > 0 {
			t.mark.at(t.keys[n-1], TreeAfter, 0, "", th)
		} else {
			t.mark.hide(th)
		}
		u.Invalidate()
		if hint != nil {
			u.AnswerDrag(hint)
		}
		return ok || hint != nil
	case input.DragLeave:
		if t.mark.by == "" {
			t.mark.hide(th)
			u.Invalidate()
		}
		return true
	case input.Drop:
		t.mark.hide(th)
		u.Invalidate()
		if !under(e.Pos) || !t.AcceptDropAt("", TreeInto, e.Data) {
			return false
		}
		if t.OnDropAt != nil {
			send(u, t, t.OnDropAt("", TreeInto, e, u))
		}
		return true
	}
	return false
}
