package widget

import (
	"image/color"
	"math"
	"slices"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A Key identifies an item across updates.
//
// Keys are what turn a fresh slice of data into animation. With them,
// [Sync] can tell an item that arrived from one that moved, so a new
// row grows into place, a departed row collapses while its neighbours
// close the gap, and everything else springs to its new position.
// Reach for whatever your data already uses: a database ID, a path, a
// job name.
type Key string

// List lays rows out in a column and animates every change to the set.
//
// It is the piece that makes published state worth animating. Hand it a
// slice with [Sync] and it works out the difference against what is on
// screen, rather than rebuilding and letting the result pop.
//
// With OnActivate or Multi set, the list takes focus and keeps a cursor on a row:
// Up, Down, Home and End move it, and Enter or Space clicks its row.
// With OnReorder set too, Alt+Up and Alt+Down move the cursor's row a
// place, as a drag would.
//
// A list that takes clicks lights the row under the pointer with
// [RowHover]. The row picked, from SetSelected, sits on a fill of
// [ListSelected], or [RowSelect] where a theme leaves it unset, with
// the row mark, [RowMark], at its left, and both glide from row to row. With Multi the list picks rows itself, and
// shows each run of rows picked next to each other as one band, with a
// mark at the left of each row in it. A row
// whose node is a [RowStater] learns whether it is picked, under the
// pointer and under the keys' cursor, to light its own text and icon.
//
// The list shows it has the keyboard with one mark: a ring of
// [RowCursor] inside the cursor's row, and a [GroupRing] round the list
// only while it has no cursor row. With SetEmpty, a node stands in the
// list while it has no rows, such as words that say what goes there.
//
// Its look and motion come from the theme: [ListSpacing] between rows,
// [RowRadius] round their fills, [Quick] to carry rows in and to their
// new places, and [Settle] to carry them out, gentler because something
// on its way out should get out of the way.
type List struct {
	anim.Group

	// OnReorder, when set, lets the pointer drag rows into a new order,
	// and runs on the UI goroutine with the order a drop leaves. See
	// [List.Handle].
	OnReorder func(keys []Key, u *gunim.UI) gunim.Intent
	// ReorderGroup, when set with OnReorder, says which rows move
	// together, as a list's profiles under their heading: a row moves
	// only among the rows of its own group, and one whose group is ""
	// does not move. Unset, every row moves anywhere.
	ReorderGroup func(key Key) string
	// OnActivate, when set, runs on a click on a row that nothing inside
	// the row takes, so a row can be both clicked and dragged, and on
	// Enter or Space on the cursor's row. Like OnReorder, a non-nil
	// result is sent to the application as the list's intent.
	OnActivate func(key Key, u *gunim.UI) gunim.Intent
	// ClickOnce takes the presses of a double or triple click on a row
	// as one click, as a link takes them, so a row that goes somewhere
	// goes there once.
	ClickOnce bool
	// SkipFocus passes the keyboard by a list with OnActivate, for rows that
	// take it themselves: Tab goes past the list, a click leaves the
	// keyboard where it is, and the keys go on to what holds the list.
	// The pointer still clicks and drags the rows. [Button.KeepFocus] is
	// the milder option: Tab still reaches what has it.
	SkipFocus bool
	// Multi has the list pick rows itself, any number of them: a click
	// picks its row alone, Ctrl with a click adds a row or takes it away,
	// and Shift with a click picks the rows from the one picked last.
	// From the keys, Shift with Up, Down, Home or End picks the rows the
	// cursor passes, Ctrl+Space adds the cursor's row or takes it away,
	// Ctrl+A picks every row and Escape lets them go. A click with Ctrl
	// or Shift runs no OnActivate.
	Multi bool
	// OnSelect, with Multi, runs as the user changes the rows picked, with
	// them in the order shown.
	OnSelect func(keys []Key, u *gunim.UI) gunim.Intent
	// TouchSelect, with Multi, works the list as a phone's list does. A
	// finger's tap opens a row, through OnActivate, and picks nothing, and a
	// long press starts selecting and picks its row. A drag on from the long
	// press picks the run of rows from there to the finger, and scrolls what
	// holds the list near its ends. While selecting, the rows move aside for
	// a round check box at their left, [SelectCheckSize] across, and a tap or
	// a click adds a row or takes it away. Taking the last one away, Escape
	// and Back stop selecting. With the mouse, a click with Ctrl or Shift
	// that picks starts selecting too. A screen reader hears how many rows
	// are picked as that changes. Unset, a long press goes on to what holds
	// the list, as a right click does.
	TouchSelect bool
	// OnSelecting reports, with TouchSelect, that the user started selecting
	// or stopped, as to show a bar of what to do with the rows picked.
	OnSelecting func(on bool, u *gunim.UI) gunim.Intent
	// NoHover leaves the hover to rows that light themselves: the list
	// draws no fill under the row under the pointer. A [RowStater] row is
	// still told it is Hot.
	NoHover bool
	// Grips, with OnReorder, puts a grip at the end of each row, [ListGripWidth] wide, as on a phone's list put in
	// order by a finger. A finger or the mouse that presses a grip lifts its row at once, and the row follows it; a
	// finger anywhere else on the row scrolls what holds the list, or taps the row, as ever. The views round the
	// list scroll as the row nears their edges. A drag that the system or a second finger calls off puts the row
	// back. A screen reader hears each grip as a button named by GripName, with Move up and Move down
	// ([ListMoveUp], [ListMoveDown]). Set it before the first [Sync]: the rows built before keep no grip.
	Grips bool
	// GripName names a row's grip for a screen reader, as "Move Song title".
	GripName func(key Key) string

	rows   map[Key]*row
	order  []Key
	height float32

	// slots holds each row's place from the last layout, for finding
	// the row under the pointer.
	slots map[Key][2]float32
	// drag is the row the pointer is dragging, and lift carries it up
	// off the list and back down.
	drag reorder
	lift *anim.Float
	// spacing is the gap between rows at the last layout.
	spacing float32

	// cursor is the row the keys work on; ring rises while the list shows it has the keyboard, and mark carries it to
	// the cursor. whole says the list draws the ring round all of itself too, as no group round it does.
	cursor Key
	ring   *anim.Float
	whole  bool
	// keyed rises while the list has the keyboard.
	keyed *anim.Float
	// shownWas is how far the cursor showed at the last layout: a mark that showed nothing then jumps to its row,
	// as the springs step before the layout that follows the keyboard's arrival.
	shownWas float32
	// walk shows the cursor while the arrow keys move it, with no focus ring showing, until a click.
	walk *anim.Float
	mark *anim.Rect
	// selected is the row shown as picked; sel is where the selection's
	// fill is, gliding to selected's row, and selShown how far it has
	// faded in.
	selected Key
	// laidOut says the list has been laid out once: rows that come
	// after it grow in.
	laidOut  bool
	sel      *anim.Rect
	selShown *anim.Float
	// picked holds the rows picked with Multi, and anchor the row Shift
	// picks from.
	picked map[Key]bool
	anchor Key
	// land carries the outline of the place a lifted row lands in, and
	// lone shows the group's ring while the list has no cursor row.
	land *anim.Rect
	lone *anim.Float
	// landNew says a row was just picked up, so the outline starts at its place.
	landNew bool
	// empty stands in the list while it has no rows, faded in by emptyIn.
	empty   gunim.Node
	emptyIn *anim.Float
	// selecting says the list is selecting, with TouchSelect, and checksIn
	// carries the check boxes in and out. run is the drag after a long press,
	// hook takes Back while selecting, and said is the count a screen reader
	// heard last.
	selecting bool
	// pickedWas is how many rows still in the list were picked at the last layout.
	pickedWas int
	checksIn  *anim.Float
	run       listRun
	hook      *backHook
	said      int
	// gripKey is the row whose grip the press being handled fell on, set by the grip as the press passes it.
	gripKey Key
}

// listRun is a finger's drag after a long press, which picks the rows from
// the one pressed, from, to the one under it, as well as base, the rows
// picked as it started.
type listRun struct {
	active bool
	from   Key
	base   map[Key]bool
}

// RowState is what a [List] shows of one of its rows: picked, under the
// pointer, and under the keys' cursor while the list shows it.
type RowState struct {
	Selected, Hot, Cursor bool
	// Focused says the view holds the keyboard, on itself or on a node inside it, as a picked row's fill is
	// brighter while it does.
	Focused bool
}

// holdsKeys reports whether the keyboard is on n or inside it, false with no UI, as a view painted alone.
func holdsKeys(u *gunim.UI, n gunim.Node) bool { return u != nil && u.HasFocus(n) }

// A RowStater is a row that shows its state itself, as a title and an
// icon lit while their row is picked. A [List] calls RowState from its
// layout, before the row's own, as the row's state changes, and once
// with the state it has as the row first shows. A [TileGrid] does the
// same for its tiles, and a [VirtualList] for its rows, from the pointer
// over each and its Picked and Cursor. A row that glides from one look to the next
// starts the glide in its own Layout, from what it was told. A row that
// is [gunim.Steady] puts the state in its SteadyKey, or the engine
// carries the look it had before.
type RowStater interface {
	RowState(s RowState)
}

// NewList returns an empty list.
func NewList() *List {
	l := &List{rows: map[Key]*row{}, slots: map[Key][2]float32{}, lift: anim.NewFloat(0), ring: anim.NewFloat(0),
		walk: anim.NewFloat(0), mark: anim.NewRect(geom.Rect{}), sel: anim.NewRect(geom.Rect{}), selShown: anim.NewFloat(0),
		picked: map[Key]bool{}, land: anim.NewRect(geom.Rect{}), lone: anim.NewFloat(0), emptyIn: anim.NewFloat(0), keyed: anim.NewFloat(0),
		checksIn: anim.NewFloat(0)}
	l.Add(l.lift, l.ring, l.walk, l.mark, l.sel, l.selShown, l.land, l.lone, l.emptyIn, l.keyed, l.checksIn)
	return l
}

// Len returns how many rows are on screen, counting those animating
// out.
func (l *List) Len() int { return len(l.order) }

// Height returns the content height from the last layout, including
// rows part way through collapsing. A scroll container reads it, and it
// moves smoothly while the list changes because the rows it measures
// are themselves springing.
func (l *List) Height() float32 { return l.height }

// Keys returns the rows in display order, including any animating out.
func (l *List) Keys() []Key { return slices.Clone(l.order) }

// Row returns the node rendering key.
func (l *List) Row(key Key) (gunim.Node, bool) {
	r, ok := l.rows[key]
	if !ok {
		return nil, false
	}
	return itemOf(r.child), true
}

// itemOf is a row's item, without the grip a [List] with Grips puts round it.
func itemOf(n gunim.Node) gunim.Node {
	if g, ok := n.(*gripped); ok {
		return g.item
	}
	return n
}

// RowOf returns the node rendering key, typed. Use it from a patch
// handler to reach one row and retarget a value on it.
//
//	if b, ok := widget.RowOf[*widget.Button](l, key); ok { ... }
func RowOf[N gunim.Node](l *List, key Key) (N, bool) {
	var zero N
	n, ok := l.Row(key)
	if !ok {
		return zero, false
	}
	typed, ok := n.(N)
	return typed, ok
}

// Sync reconciles the list against items.
//
// key gives each item its identity, build makes a node for an item
// arriving for the first time, and update refreshes one that is already
// on screen. update gets the UI, so it can animate with the theme's
// motion. It may be nil for rows that render from the node they were
// built with.
//
//	widget.Sync(l, u, s.Jobs,
//	    func(j Job) widget.Key { return widget.Key(j.ID) },
//	    newJobRow,
//	    (*jobRow).Set)
//
// An item that comes back while its row is still animating out revives
// that row, so a list that flickers between two states stays smooth
// instead of restarting.
//
// u may be nil before the list is mounted, as when a view builds a list
// and fills it before showing it. The rows are then kept, and join the
// tree with the list, there at once.
func Sync[T any, N gunim.Node](l *List, u *gunim.UI, items []T,
	key func(T) Key, build func(T) N, update func(N, T, *gunim.UI),
) {
	staying := make(map[Key]bool, len(items))
	next := make([]Key, 0, len(items))

	for _, item := range items {
		k := key(item)
		if staying[k] {
			continue // a duplicate key: the first one wins
		}
		staying[k] = true
		next = append(next, k)

		if r, ok := l.rows[k]; ok {
			// Inserting a row that is on its way out reverses it, and
			// the springs keep the velocity they had.
			if u != nil {
				u.Insert(l, r)
			}
			if r.presence == gunim.Exiting {
				r.presence = gunim.Entering
			}
			if update != nil {
				if typed, ok := itemOf(r.child).(N); ok {
					update(typed, item, u)
				}
			}
			continue
		}

		var n gunim.Node = build(item)
		if l.Grips && l.OnReorder != nil {
			n = &gripped{item: n, grip: &listGrip{l: l, key: k}}
		}
		r := newRow(k, n)
		// What the list holds as it is first shown is there at once, as
		// a widget's first layout jumps; what comes after grows in.
		r.instant = !l.laidOut
		l.rows[k] = r
		if u != nil {
			u.Insert(l, r)
		}
	}

	leaving := make(map[Key]bool)
	for _, k := range l.order {
		if staying[k] {
			continue
		}
		if u == nil {
			// Not mounted yet: nobody saw it, so it goes at once.
			delete(l.rows, k)
			continue
		}
		leaving[k] = true
		if r, ok := l.rows[k]; ok {
			// A row that came at once still goes as any row does.
			r.instant = false
			r.presence = gunim.Exiting
			u.Remove(r)
		}
	}

	if u == nil {
		l.order = next
		return
	}
	if leaving[l.drag.key] && l.drag.pressed {
		// The row held by the pointer went: the hold ends, with no drop.
		l.letGo(u)
	}
	l.order = mergeOrder(l.order, next, leaving)
	l.arrange(u)
}

// Children implements [gunim.Composite]: the rows [Sync] kept before the
// list was mounted, which join the tree with it. The engine reads it only
// as the list joins the tree; later rows come and go through the UI. A
// row on its way out is left out, so a list mounted again does not bring
// it back.
func (l *List) Children() []gunim.Node {
	out := make([]gunim.Node, 0, len(l.order)+1)
	for _, k := range l.order {
		if r, ok := l.rows[k]; ok && r.presence != gunim.Exiting {
			out = append(out, r)
		}
	}
	if l.empty != nil {
		out = append(out, l.empty)
	}
	return out
}

// SetEmpty has n stand in the list while it has no rows, centred in the
// room the list has, or nil for none. It fades in as the last row goes,
// and out as the first comes. u may be nil.
func (l *List) SetEmpty(n gunim.Node, u *gunim.UI) {
	if n == l.empty {
		return
	}
	if l.empty != nil && u != nil {
		u.Remove(l.empty)
	}
	l.empty = n
	if n != nil && u != nil {
		u.Insert(l, n)
	}
	u.Invalidate()
}

// arrange puts the rows that are not leaving in the tree in the order
// shown, so Tab and the arrow keys reach what they hold in that order
// whatever order they came in.
func (l *List) arrange(u *gunim.UI) {
	for _, k := range l.order {
		if r, ok := l.rows[k]; ok && r.presence != gunim.Exiting && u.Presence(r) != gunim.Exiting {
			u.InsertAt(l, math.MaxInt32, r)
		}
	}
}

// mergeOrder returns next with the keys that are leaving kept in the
// places they held, so a row collapses where it sat rather than jumping
// to the end first.
func mergeOrder(prev, next []Key, leaving map[Key]bool) []Key {
	out := make([]Key, 0, len(prev)+len(next))
	added := make(map[Key]bool, len(prev)+len(next))
	add := func(k Key) {
		if !added[k] {
			out = append(out, k)
			added[k] = true
		}
	}

	i := 0
	for _, k := range prev {
		if leaving[k] {
			add(k)
			continue
		}
		// k stays, so emit every new key up to and including it.
		for i < len(next) {
			n := next[i]
			i++
			add(n)
			if n == k {
				break
			}
		}
	}
	for ; i < len(next); i++ {
		add(next[i])
	}
	return out
}

// Layout implements [gunim.Node].
func (l *List) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	keys := holdsKeys(f.UI(), l)
	spacing := ListSpacing.Get(f.Theme)
	l.spacing = spacing
	move := Quick.Get(f.Theme)
	// The engine owns what exists, so reap anything it has already
	// taken out of the tree.
	live := make(map[Key]gunim.Child, kids.Len())
	var empty *gunim.Child
	for kid := range kids.All {
		if r, ok := kid.Node().(*row); ok {
			live[r.key] = kid
		} else if kid.Node() == l.empty {
			found := kid
			empty = &found
		}
	}
	l.order = slices.DeleteFunc(l.order, func(k Key) bool {
		if _, ok := live[k]; ok {
			return false
		}
		delete(l.rows, k)
		delete(l.picked, k)
		return true
	})
	l.leaveGone()
	lights := l.OnActivate != nil || l.OnReorder != nil || l.Multi
	showsCursor := (l.ring.Target() > 0 || l.walk.Target() > 0) && !l.drag.active
	rows := 0

	width := c.Max.W
	// While selecting, the rows move aside for their check boxes.
	l.layChecks(kids, f)
	gutter := l.gutter(f.Theme)
	y := float32(0)
	order := l.order
	if l.drag.active {
		order = l.dropOrder()
	}
	clear(l.slots)
	// shift is how far the rows above have grown or shrunk since the
	// frame before. A row moves by it at once, as part of its glide, so
	// it stays flush under a row growing in or shrinking out above it,
	// and only a change of order glides.
	shift := float32(0)
	// selShift and markShift are the shift at the selected row and at the
	// cursor's, which their fill and mark move by with it.
	selShift, markShift := float32(0), float32(0)
	for _, k := range order {
		kid, ok := live[k]
		if !ok {
			continue
		}
		r := l.rows[k]

		// Presence comes from the engine, so a row learns it is leaving
		// without having to track it.
		r.presence = kid.Presence()
		if r.presence != gunim.Exiting {
			rows++
		}
		l.light(r, RowState{
			Selected: l.isPicked(k),
			Hot:      lights && r.over && !l.drag.active && r.presence != gunim.Exiting,
			Cursor:   showsCursor && k == l.cursor,
			Focused:  keys,
		}, f)

		size := kid.Layout(gunim.Constraints{
			Min: geom.Sz(width-gutter, 0),
			Max: geom.Sz(width-gutter, c.Max.H),
		})

		// The target is where the row belongs; the spring says where it
		// is right now. That gap is the movement animation. A row being
		// dragged goes where the pointer has it.
		switch {
		case l.drag.active && k == l.drag.key:
			r.y.Jump(l.drag.y)
		case !r.placed:
			// A row just come opens where it belongs: its arrival is
			// its height opening and its contents fading in, not a
			// glide from the top of the list.
			r.y.Jump(y)
		default:
			anim.Shift(r.y, shift)
			r.y.Animate(y, move)
		}
		if k == l.selected {
			selShift = shift
		}
		if k == l.cursor {
			markShift = shift
		}
		r.placed = true
		kid.Place(geom.Pt(gutter, r.y.Value()))
		l.slots[k] = [2]float32{y, size.H}

		adv := size.H + closing(spacing, size.H, r)
		shift += adv - r.adv
		r.adv = adv
		y += adv
	}
	if y > 0 {
		y -= spacing
	}
	y = l.layEmpty(empty, rows == 0, c, width, y, f)
	l.height = y
	if s, ok := l.slots[l.selected]; ok && l.selected != "" {
		// The first time, and coming back after none, it is there at
		// once and fades in; after that it glides.
		to := geom.Rc(0, s[0], width, s[1])
		if l.selShown.Value() < 0.01 {
			l.sel.Jump(to)
		} else {
			// The fill moves with its row as rows above it grow or
			// shrink, and glides only as the selection moves.
			anim.Shift(l.sel, geom.Rect{Min: geom.Pt(0, selShift), Max: geom.Pt(0, selShift)})
			l.sel.Animate(to, move)
		}
		l.selShown.Animate(1, move)
	} else {
		l.selShown.Animate(0, Settle.Get(f.Theme))
	}
	if s, ok := l.slots[l.drag.key]; ok && (l.drag.active || l.lift.Value() > 0.001) {
		to := geom.Rc(0, s[0], width, s[1])
		if l.landNew {
			l.land.Jump(to)
			l.landNew = false
		} else {
			l.land.Animate(to, move)
		}
	}
	if _, ok := l.slots[l.cursor]; ok && !l.drag.active {
		l.lone.Animate(0, move)
	} else {
		l.lone.Animate(1, move)
	}
	if !l.laidOut || l.shownWas < 0.01 {
		// While no ring shows, the mark to come is chosen at once, so the keyboard arriving shows one mark.
		l.lone.Jump(l.lone.Target())
	}
	l.laidOut = true
	if s, ok := l.slots[l.cursor]; ok {
		to := geom.Rc(0, s[0], width, s[1])
		if l.shownWas < 0.01 {
			l.mark.Jump(to)
		} else {
			anim.Shift(l.mark, geom.Rect{Min: geom.Pt(0, markShift), Max: geom.Pt(0, markShift)})
			l.mark.Animate(to, move)
		}
	}
	l.shownWas = l.cursorShown()
	return c.Constrain(geom.Sz(width, y))
}

// light tells r's item its state when it changes, and carries the fills the list draws for it: its hover, and with
// Multi its selection.
func (l *List) light(r *row, s RowState, f gunim.Frame) {
	th := f.Theme
	if s != r.state || !r.told {
		r.state, r.told = s, true
		if st, ok := itemOf(r.child).(RowStater); ok {
			st.RowState(s)
		}
	}
	if r.hot == nil {
		// Built for a row of a List only, so a VirtualList's rows, built as it scrolls, go without.
		r.hot, r.on = anim.NewFloat(0), anim.NewFloat(0)
		r.Add(r.hot, r.on)
	}
	if s.Hot && !l.NoHover {
		r.hot.Animate(1, Quick.Get(th))
	} else {
		r.hot.Animate(0, Settle.Get(th))
	}
	r.on.Animate(oneIf(l.Multi && s.Selected), Quick.Get(th))
	if !r.placed {
		r.hot.Jump(r.hot.Target())
		r.on.Jump(r.on.Target())
	}
}

// layEmpty lays out the node that stands in an empty list, centred in the room the list has, fades it in while the
// list has no rows, and returns the list's height for it, from the rows' height y.
func (l *List) layEmpty(kid *gunim.Child, none bool, c gunim.Constraints, width, y float32, f gunim.Frame) float32 {
	switch {
	case none:
		l.emptyIn.Animate(1, Quick.Get(f.Theme))
	default:
		l.emptyIn.Animate(0, Settle.Get(f.Theme))
	}
	if !l.laidOut {
		l.emptyIn.Jump(l.emptyIn.Target())
	}
	if kid == nil {
		return y
	}
	size := kid.Layout(gunim.Constraints{Min: geom.Sz(width, 0), Max: geom.Sz(width, c.Max.H)})
	room := max(c.Min.H, size.H)
	kid.Place(geom.Pt(0, (room-size.H)/2))
	return max(y, size.H*min(max(l.emptyIn.Value(), 0), 1))
}

// selectInk is the fill of the rows picked: [ListSelected] where the theme sets it, and else [RowSelect]. With
// Multi the list owns its selection, as a table does, and it glides to [RowSelectIdle] while the list is without
// the keyboard.
func (l *List) selectInk(th *theme.Live) color.NRGBA {
	if !l.Multi {
		return ListSelected.GetOr(th, rowSelectInk(th))
	}
	return ListSelected.GetOr(th, anim.Mix(anim.ColorCodec, rowIdleInk(th), rowSelectInk(th), min(max(l.keyed.Value(), 0), 1)))
}

// isPicked reports whether row k shows as picked.
func (l *List) isPicked(k Key) bool {
	if l.Multi {
		return l.picked[k]
	}
	return k != "" && k == l.selected
}

// Paint implements [gunim.Node]. The fills go under the rows: the outline of where a lifted row lands, the hover and
// the selection. A row that is lifted, being dragged or settling from a drop, is drawn last, over the rest, on a body
// of its own. The cursor's ring goes over its row.
func (l *List) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	if l.lift.Value() > 0.001 {
		l.paintSlot(p, th)
	}
	l.paintHover(p, box, th)
	if l.Multi {
		l.paintRuns(p, box, th)
		l.paintChecks(p, box, th)
	} else if t := l.selShown.Value(); t > 0.001 {
		c := paint.Faded(l.selectInk(th), t)
		still := func() {}
		if !l.sel.Active() {
			// Fading in or out where it stands, the fill stays on whole pixels.
			still = p.Still()
		}
		p.RRect(l.sel.Value(), RowRadius.Get(th), paint.Solid(c))
		paintSelectEdge(p, l.sel.Value(), RowRadius.Get(th), t, th)
		paintRowMark(p, l.sel.Value(), t, th)
		still()
	}
	var lifted gunim.Child
	up := false
	for kid := range kids.All {
		if r, ok := kid.Node().(*row); ok && r.key == l.drag.key && l.lift.Value() > 0.001 {
			lifted, up = kid, true
			continue
		}
		if kid.Node() == l.empty {
			l.paintEmpty(p, box, kid)
			continue
		}
		kid.Paint(p)
	}
	if up {
		l.paintLifted(p, f, box, lifted)
	}
	if _, ok := l.slots[l.cursor]; ok && !l.drag.active {
		still := func() {}
		if !l.mark.Active() {
			still = p.Still()
		}
		paintRowCursor(p, l.mark.Value(), RowRadius.Get(th), l.cursorShown(), th)
		still()
	}
	if l.whole {
		GroupRing(p, geom.Rect{Max: box.Point()}, RowRadius.Get(th), l.ring.Value()*l.lone.Value(), th)
	}
}

// paintEmpty draws the node that stands in an empty list, faded as it comes and goes, inside the list.
func (l *List) paintEmpty(p *paint.Painter, box geom.Size, kid gunim.Child) {
	t := min(max(l.emptyIn.Value(), 0), 1)
	switch {
	case t <= 0.001:
	case t >= 0.999:
		kid.Paint(p)
	default:
		defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: t, Clip: true})()
		kid.Paint(p)
	}
}

// listRowRect returns where row r is drawn now, and whether it is still: neither moving nor changing height.
func listRowRect(r *row, width float32) (geom.Rect, bool) {
	return geom.Rc(0, r.y.Value(), width, r.height.Value()), !r.y.Active() && !r.height.Active()
}

// paintHover lights the rows under the pointer, and those it has just left as they fade, less where they are
// picked.
func (l *List) paintHover(p *paint.Painter, box geom.Size, th *theme.Live) {
	var ink color.NRGBA
	for _, k := range l.order {
		r, ok := l.rows[k]
		if !ok || r.hotValue() <= 0.001 || (k == l.drag.key && l.lift.Value() > 0.001) {
			continue
		}
		if _, laid := l.slots[k]; !laid {
			continue
		}
		t := r.hotValue()
		switch {
		case l.Multi:
			t *= 1 - r.onValue()
		case k == l.selected:
			t *= 1 - l.selShown.Value()
		}
		if ink.A == 0 {
			ink = rowHoverInk(th)
		}
		c := paint.Faded(ink, t)
		if c.A == 0 {
			continue
		}
		rect, still := listRowRect(r, box.W)
		end := func() {}
		if still {
			end = p.Still()
		}
		p.RRect(rect, RowRadius.Get(th), paint.Solid(c))
		end()
	}
}

// paintRuns draws the rows picked with Multi: each run of rows picked next to each other as one band over them and
// the gaps between them. A row fading in or out is drawn on its own, at its own strength, reaching up over the gap to
// the row above where that is picked too.
func (l *List) paintRuns(p *paint.Painter, box geom.Size, th *theme.Live) {
	var ink color.NRGBA
	radius := RowRadius.Get(th)
	above, bottom := false, float32(0)
	for i := 0; i < len(l.order); {
		r, ok := l.picks(l.order[i])
		if !ok {
			above = false
			i++
			continue
		}
		if ink.A == 0 {
			ink = l.selectInk(th)
		}
		t := min(r.onValue(), 1)
		rect, still := listRowRect(r, box.W)
		if above && bottom < rect.Min.Y {
			rect.Min.Y = bottom
		}
		i++
		for t >= 0.999 && i < len(l.order) {
			next, ok := l.picks(l.order[i])
			if !ok || next.onValue() < 0.999 {
				break
			}
			b, s := listRowRect(next, box.W)
			rect.Max.Y = max(rect.Max.Y, b.Max.Y)
			still = still && s
			i++
		}
		end := func() {}
		if still {
			end = p.Still()
		}
		p.RRect(rect, radius, paint.Solid(paint.Faded(ink, t)))
		end()
		above, bottom = true, rect.Max.Y
	}
	// Each row picked carries the row mark, so a run shows how many rows it holds.
	for _, k := range l.order {
		r, ok := l.picks(k)
		if !ok {
			continue
		}
		rect, still := listRowRect(r, box.W)
		end := func() {}
		if still {
			end = p.Still()
		}
		paintSelectEdge(p, rect, radius, r.onValue(), th)
		paintRowMark(p, rect, r.onValue(), th)
		end()
	}
}

// picks returns row k when it shows as picked with Multi, at any strength, laid out and in its place.
func (l *List) picks(k Key) (*row, bool) {
	r, ok := l.rows[k]
	if !ok || r.onValue() <= 0.001 || (k == l.drag.key && l.lift.Value() > 0.001) {
		return nil, false
	}
	if _, laid := l.slots[k]; !laid {
		return nil, false
	}
	return r, true
}

// Selected returns the row shown as picked, or the empty key for none.
func (l *List) Selected() Key { return l.selected }

// SetSelected shows row k as picked, as a sidebar's page is, and sends
// no intent. Once the list is laid out, a fill under the row glides from
// the row picked before, stretching from one to the other, and fades in
// as a row is picked after none and out as the empty key picks none.
// Before, it is there at once. u may be nil.
func (l *List) SetSelected(k Key, u *gunim.UI) {
	if l.selected == k {
		return
	}
	l.selected = k
	u.Invalidate()
}

// SetCursor puts the cursor on row k, as the keys would, and brings the
// row into view, and sends no intent. Once laid out, its mark glides
// there while it shows; before, it is there at once. A key not in the
// list, or a row leaving, leaves the cursor where it is. u may be nil.
func (l *List) SetCursor(k Key, u *gunim.UI) {
	r, ok := l.rows[k]
	if !ok || r.presence == gunim.Exiting || l.cursor == k {
		return
	}
	l.cursor = k
	if u != nil && l.laidOut {
		u.Reveal(r)
	}
	u.Invalidate()
}

// SelectedKeys returns the rows picked, in the order shown: with Multi
// the rows the user or SetSelectedKeys picked, and else the row from
// SetSelected.
func (l *List) SelectedKeys() []Key {
	var out []Key
	for _, k := range l.live() {
		if l.isPicked(k) {
			out = append(out, k)
		}
	}
	return out
}

// SetSelectedKeys picks the rows with keys, for a list with Multi, and
// sends no intent. Keys not in the list are left out. Letting every row
// go ends selecting, without OnSelecting. Once laid out, the
// rows' fills fade in and out; before, they are there at once. u may be
// nil.
func (l *List) SetSelectedKeys(keys []Key, u *gunim.UI) {
	clear(l.picked)
	for _, k := range keys {
		if _, ok := l.rows[k]; ok {
			l.picked[k] = true
		}
	}
	if l.selecting && len(l.picked) == 0 && l.pickedWas > 0 {
		// Every row let go: selecting ends now, without OnSelecting, so a SetSelecting(true) after it holds.
		l.selecting, l.run, l.said = false, listRun{}, 0
	}
	l.notePicked()
	u.Invalidate()
}

// TakesEscape implements [gunim.EscapeTaker]: with Multi, while Escape
// lets go of rows picked.
func (l *List) TakesEscape(*gunim.UI) bool {
	return l.Multi && (l.selecting || len(l.SelectedKeys()) > 0)
}

// pick changes the rows picked with Multi for a click on row k with
// mods, or for keys that moved the cursor to k with Shift, and tells
// OnSelect.
func (l *List) pick(k Key, mods input.Mods, u *gunim.UI) {
	was := l.SelectedKeys()
	switch {
	case mods.Has(input.ModShift):
		keys := l.live()
		a, b := slices.Index(keys, l.anchor), slices.Index(keys, k)
		if a < 0 {
			a, l.anchor = b, k
		}
		if !mods.Has(input.ModControl) {
			clear(l.picked)
		}
		for _, o := range keys[min(a, b) : max(a, b)+1] {
			l.picked[o] = true
		}
	case mods.Has(input.ModControl):
		l.anchor = k
		if l.picked[k] {
			delete(l.picked, k)
		} else {
			l.picked[k] = true
		}
	default:
		l.anchor = k
		clear(l.picked)
		l.picked[k] = true
	}
	l.tellPicked(was, u)
}

// tellPicked tells OnSelect of the rows picked, when they differ from was.
func (l *List) tellPicked(was []Key, u *gunim.UI) {
	now := l.SelectedKeys()
	if slices.Equal(was, now) {
		return
	}
	if l.selecting && len(now) > 0 {
		sayCount(u, len(now), &l.said)
	}
	u.Invalidate()
	if l.OnSelect != nil {
		act(u, l, gunim.CueSelect, l.OnSelect, now)
	}
	if l.selecting && len(was) > 0 && len(now) == 0 {
		// The last one let go, however: selecting ends.
		l.stopSelecting(u)
	}
}

// multiKey works the keys that pick rows with Multi.
func (l *List) multiKey(e input.KeyPress, u *gunim.UI) bool {
	keys := l.live()
	ctrl, shift := e.Mods.Has(input.ModControl), e.Mods.Has(input.ModShift)
	switch {
	case ctrl && !shift && e.Key == input.KeyA:
		was := l.SelectedKeys()
		for _, k := range keys {
			l.picked[k] = true
		}
		l.tellPicked(was, u)
	case ctrl && !shift && e.Key == input.KeySpace:
		if !slices.Contains(keys, l.cursor) {
			return false
		}
		// Held down, the key flips the row once.
		if !e.Repeat {
			l.pick(l.cursor, input.ModControl, u)
		}
	case e.Mods == 0 && e.Key == input.KeyEscape:
		if !l.back(u) {
			return false
		}
	case shift && !ctrl && (e.Key == input.KeyUp || e.Key == input.KeyDown || e.Key == input.KeyHome || e.Key == input.KeyEnd):
		if len(keys) == 0 {
			return false
		}
		at := slices.Index(keys, l.cursor)
		if !l.picked[l.cursor] || at < 0 {
			l.anchor = l.cursor
		}
		switch e.Key {
		case input.KeyUp:
			at = max(at-1, 0)
		case input.KeyDown:
			at = min(at+1, len(keys)-1)
		case input.KeyHome:
			at = 0
		default:
			at = len(keys) - 1
		}
		l.moveCursor(keys, at, u)
		l.pick(l.cursor, input.ModShift, u)
	default:
		return false
	}
	return true
}

// Focusable implements [gunim.Focusable]: a list with OnActivate or Multi set takes focus.
func (l *List) Focusable() bool { return l.takesKeys() }

// takesKeys reports whether the list takes the keyboard: with OnActivate or Multi set, and SkipFocus unset.
func (l *List) takesKeys() bool { return (l.OnActivate != nil || l.Multi) && !l.SkipFocus }

// Cursor returns the row the keys work on, if it is still in the list.
func (l *List) Cursor() (Key, bool) {
	r, ok := l.rows[l.cursor]
	if !ok || r.presence == gunim.Exiting {
		return "", false
	}
	return l.cursor, true
}

// live returns the rows in display order that are not animating out.
func (l *List) live() []Key {
	out := make([]Key, 0, len(l.order))
	for _, k := range l.order {
		if r, ok := l.rows[k]; ok && r.presence != gunim.Exiting {
			out = append(out, k)
		}
	}
	return out
}

// cursorShown is how far the cursor shows: with the focus ring, or while the arrow keys move it.
func (l *List) cursorShown() float32 { return max(l.ring.Value(), l.walk.Value()) }

// moveCursor puts the cursor on keys[i], within the list, shows it, and brings its row into view.
func (l *List) moveCursor(keys []Key, i int, u *gunim.UI) {
	if len(keys) == 0 {
		return
	}
	l.walk.Animate(1, Quick.Get(u.Theme()))
	l.cursor = keys[min(max(i, 0), len(keys)-1)]
	if r, ok := l.rows[l.cursor]; ok {
		u.Reveal(r)
	}
	u.Invalidate()
}

// key works the cursor: Up, Down, Home and End move it, and Enter or Space clicks its row.
func (l *List) key(e input.KeyPress, u *gunim.UI) bool {
	if e.Mods == input.ModAlt && (e.Key == input.KeyUp || e.Key == input.KeyDown) && l.OnReorder != nil {
		return l.moveRow(e.Key == input.KeyDown, u)
	}
	if !l.takesKeys() {
		return false
	}
	if l.Multi && l.multiKey(e, u) {
		return true
	}
	if e.Mods.Has(input.ModControl) || e.Mods.Has(input.ModAlt) || e.Mods.Has(input.ModShift) {
		return false
	}
	keys := l.live()
	at := slices.Index(keys, l.cursor)
	switch e.Key {
	case input.KeyUp:
		// At the first row the key goes on, for a group round the list to move on
		if at == 0 {
			return false
		}
		if at < 0 {
			at = len(keys)
		}
		l.moveCursor(keys, at-1, u)
	case input.KeyDown:
		if at >= len(keys)-1 {
			return false
		}
		l.moveCursor(keys, at+1, u)
	case input.KeyHome:
		l.moveCursor(keys, 0, u)
	case input.KeyEnd:
		l.moveCursor(keys, len(keys)-1, u)
	case input.KeyEnter, input.KeyKPEnter, input.KeySpace:
		if at < 0 || l.OnActivate == nil {
			return false
		}
		// Held down, the key opens the row once.
		if !e.Repeat {
			act(u, l, gunim.CuePress, l.OnActivate, l.cursor)
		}
	default:
		return false
	}
	return true
}

// enter puts the cursor on a row as the list takes the keyboard: the first row, or the last one when the arrow keys
// walked up into the list, and otherwise the row it was on. A key that moved the keyboard here shows the cursor.
func (l *List) enter(e input.FocusGained, u *gunim.UI) {
	keys := l.live()
	switch {
	case len(keys) == 0:
		return
	case e.Step > 0:
		l.cursor = keys[0]
	case e.Step < 0:
		l.cursor = keys[len(keys)-1]
	case !slices.Contains(keys, l.cursor):
		l.cursor = keys[0]
	}
	if e.Keyed {
		l.walk.Animate(1, Quick.Get(u.Theme()))
	}
	u.Invalidate()
}

// row wraps one item so the list can animate its arrival, its departure
// and the space it takes up.
//
// It exists because a departing row has to hold its place while it
// collapses. The engine keeps a node until its [gunim.Transitioner]
// reports settled, and row is what reports that, whatever the item
// inside it happens to be.
type row struct {
	anim.Group

	key   Key
	child gunim.Node

	// y is the row's top edge, springing toward the position the list
	// works out for it.
	y *anim.Float
	// height carries the row open on arrival and closed on departure,
	// which is what makes neighbours slide up to fill the gap.
	height *anim.Float
	// fade and slide carry the contents.
	fade  *anim.Float
	slide *anim.Float

	presence gunim.Presence
	// inner is the item's own height at the last layout, gap the room
	// after a row in a list, and grew how far the last step took height.
	inner, gap, grew float32
	// instant is set for a row a virtual list builds or drops as it
	// scrolls, which appears and goes at once: the change is in what
	// is in view, where nothing arrived or left.
	instant bool
	// laid is set by the row's first layout, and placed once the list
	// has put it somewhere.
	laid, placed bool
	// x and w are where a [VirtualList] in columns put the row across, and how wide its cell is; w is 0 for the whole
	// width.
	x, w float32
	// adv is how far the row and the room after it took in a [List]'s
	// last layout.
	adv float32
	// run is what the item drew in the row's last paint.
	run paint.Run
	// over says the pointer is over the row; hot carries the hover a
	// [List] draws under it, and on the fill of a row picked with Multi,
	// both built at the row's first layout in a List.
	// state is what the item was last told, and told says it was.
	over    bool
	hot, on *anim.Float
	state   RowState
	told    bool
	// bare says the row is no list item for a screen reader: the view round its list reads the rows.
	bare bool
	// inLine says the row stands in a line of a [VirtualList] in columns, which measures it at its item's height.
	inLine bool
	// at is the row's index in a [VirtualList]'s order, from its last layout or change of the order.
	at int
}

func newRow(key Key, child gunim.Node) *row {
	r := &row{
		key:    key,
		child:  child,
		y:      anim.NewFloat(0),
		height: anim.NewFloat(0),
		fade:   anim.NewFloat(0),
		slide:  anim.NewFloat(0),
	}
	r.Add(r.y, r.height, r.fade, r.slide)
	return r
}

// hotValue is how far the hover under the row has faded in, and onValue how far its fill as a row picked with
// Multi: 0 for a row of a [VirtualList], which has neither.
func (r *row) hotValue() float32 {
	if r.hot == nil {
		return 0
	}
	return r.hot.Value()
}

func (r *row) onValue() float32 {
	if r.on == nil {
		return 0
	}
	return r.on.Value()
}

// Handle implements [gunim.Handler]: it follows the pointer coming over the row and leaving it, for the list to
// light it, and passes everything on.
func (r *row) Handle(e input.Event, u *gunim.UI) bool {
	switch e.(type) {
	case input.PointerEnter:
		r.over = true
		u.Invalidate()
	case input.PointerLeave:
		r.over = false
		u.Invalidate()
	}
	return false
}

// Step implements [gunim.Animator].
func (r *row) Step(dt time.Duration) bool {
	was := r.height.Value()
	moving := r.Group.Step(dt)
	r.grew = r.height.Value() - was
	return moving
}

// SizeMoved implements [gunim.SizeMover]. The room after the row opens and
// closes with it: see closing.
func (r *row) SizeMoved() geom.Size {
	if r.inner <= 0 {
		return geom.Sz(0, r.grew)
	}
	return geom.Sz(0, r.grew*(1+r.gap/r.inner))
}

// Children implements [gunim.Composite], so inserting a row brings the
// item with it.
func (r *row) Children() []gunim.Node { return []gunim.Node{r.child} }

// Transition implements [gunim.Transitioner].
//
// The row reports settled once its contents and its height have both
// come to rest, which is what holds its place in the tree long enough
// for the gap to close.
func (r *row) Transition(p gunim.Presence, f gunim.Frame) bool {
	if r.instant {
		switch p {
		case gunim.Entering:
			r.fade.Jump(1)
			r.slide.Jump(1)
		case gunim.Exiting, gunim.Present:
		}
		return true
	}
	switch p {
	case gunim.Entering:
		r.fade.Animate(1, Quick.Get(f.Theme))
		r.slide.Animate(1, Quick.Get(f.Theme))
	case gunim.Exiting:
		r.fade.Animate(0, Settle.Get(f.Theme))
		r.slide.Animate(0, Settle.Get(f.Theme))
	case gunim.Present:
		// Settled, with the arrival already behind it.
	}
	return !r.fade.Active() && !r.height.Active()
}

// LeavesAlone implements [gunim.LoneLeaver]: a row shrinks and fades out
// only as it leaves its list. With what holds the list leaving, as a page
// or a tab, it stands still, and holds nothing up.
func (r *row) LeavesAlone() bool { return true }

// Layout implements [gunim.Node].
func (r *row) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	kid := kids.At(0)
	// The item takes the least height asked, as a row of a line of a [VirtualList] in columns does.
	inner := kid.Layout(gunim.Constraints{
		Min: geom.Sz(c.Max.W, c.Min.H),
		Max: geom.Sz(c.Max.W, c.Max.H),
	})
	kid.Place(geom.Point{})

	// Open toward the item's own height, and closed while leaving. The
	// list reads the result as this row's height, so the rows below it
	// move as it goes.
	//
	// What the item's own motion moved its height by in this frame, as a
	// fold opening in it, moves the row's height with it at once: sprung
	// after it, the row would trail it, and clip its foot as it grows and
	// leave a gap under it as it shrinks. A change that came at once, as a
	// line of text more, the row springs to as ever.
	var by float32
	if r.laid && r.presence != gunim.Exiting {
		grew, shrank := kid.SizeMoved()
		by = min(max(inner.H-r.inner, shrank.H), grew.H)
	}
	if f.Measuring() {
		// Only measured, with the row's springs left as they are. A row in a line of a [VirtualList] in columns gives
		// its item's own height, from which the list finds the line's height. Any other row gives the height it
		// stands at, as a container that measures its children first gets it, so what follows the list moves with
		// it: a row that comes or goes counts as far as it has opened.
		h := r.height.Value() + by
		switch {
		case r.inLine:
			h = inner.H
		case !r.laid && r.instant && r.presence != gunim.Exiting:
			// A row that comes at once stands at its whole height from its first frame.
			h = inner.H
		case !r.laid && r.instant:
			h = 0
		}
		return geom.Sz(c.Max.W, h)
	}
	if by != 0 {
		anim.Shift(r.height, by)
	}
	r.inner, r.gap = inner.H, ListSpacing.Get(f.Theme)
	target := inner.H
	spring := Quick.Get(f.Theme)
	if r.presence == gunim.Exiting {
		target, spring = 0, Settle.Get(f.Theme)
	}
	if r.instant && !r.laid {
		r.height.Jump(target)
	}
	r.laid = true
	r.height.Animate(target, spring)

	return geom.Sz(c.Max.W, r.height.Value())
}

// Paint implements [gunim.Node].
func (r *row) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	t := r.fade.Value()
	if t <= 0 || box.H <= 0 {
		return
	}
	// At rest, the row draws its item as it is. The layer is for the
	// fade and the clip while it opens and closes, and each one ends a
	// batch of drawing.
	if t >= 1 && r.slide.Value() >= 1 && box.H >= r.inner {
		r.paintItem(p, kids)
		return
	}
	// Clipping to the animated height keeps the item its own size while
	// the row closes over it, so the contents slide out of view instead
	// of squashing.
	defer p.Layer(paint.LayerOpts{
		Bounds:  geom.Rect{Max: box.Point()},
		Opacity: t,
		Clip:    true,
		Radius:  RowRadius.Get(f.Theme),
	})()
	defer p.Push(paint.Translate(geom.Pt(-16*(1-r.slide.Value()), 0)))()
	r.paintItem(p, kids)
}

// paintItem paints the item and keeps its run, which a virtual list draws again where the row was moved from.
func (r *row) paintItem(p *paint.Painter, kids gunim.Children) {
	mark := p.Mark()
	kids.At(0).Paint(p)
	r.run = p.RunFrom(mark)
}
