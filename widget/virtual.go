package widget

import (
	"fmt"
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

// VirtualList shows a long list of items and scrolls through it,
// building only the rows in view and a little beyond. A list of a
// hundred thousand items costs about what the few dozen on screen do.
//
// Rows that scroll into view appear at once, and rows that scroll out
// are dropped. Changes to the items animate: a new item in view grows
// into place, and a removed one collapses while its neighbours close
// the gap. An item moved in view fades out as its old place closes, and
// grows and fades in at its new one, when a few move. A change that moves
// more rows in view, such as a sort, lays out at once, with the first row
// in view kept in its place, and the rows in view cross-fade from the old
// order to the new. The rows always stack, so no row is laid over another.
//
// A row's height is known once it has been laid out. Until then the
// list assumes Estimate. When a row above the view turns out taller or
// shorter than assumed, the list moves its offset by the difference,
// so what is on screen stays still.
//
// The list scrolls itself, as a [Scroll] does: the wheel and the keys
// glide it with a spring, and a thin bar shows while it moves.
//
// Under a [Steady] parent that carries it at rest, rows move and reorder without the fades.
//
// With ColumnWidth set, the rows stand side by side in as many columns as fit, in the order of the keys: left to right,
// then down. A screen reader and Tab go through them in that order, and the first row in view stays where it is as
// the width changes and the columns with it, as when a phone turns. Rows in columns come, go and move at once.
type VirtualList struct {
	scrolling

	// Estimate is the height assumed for a row not yet laid out. Zero
	// means 40.
	Estimate float32
	// still says the rows built at the next layout come at once, for a
	// view put back as it was.
	still bool
	// ColumnWidth, when above zero, lays the rows out in as many columns as fit, each at least this wide, with
	// ColumnGap between them. Each row of a line is laid out as tall as the tallest in it, so what the rows draw at
	// their feet lines up. Wide, when set, says which rows take a
	// whole line of their own, as a page's top or a heading.
	ColumnWidth, ColumnGap float32
	Wide                   func(key Key) bool
	// cols is how many columns the last layout laid the rows out in. With more than one, lead holds for each place in
	// order the place of the first row of its line, which carries the line's height in entry while the others carry
	// none, and col holds its column: colGone for a row leaving, colWide for a row that takes the whole line.
	cols int
	lead []int32
	col  []int16
	// Spacing is the room between rows. It defaults to the theme's
	// [ListSpacing]; a table's rows sit against each other.
	Spacing theme.Token[float32]
	// StickToEnd starts the view at the end of the list and keeps it there while rows arrive and grow, as a chat's
	// timeline does. A view scrolled away from the end stays where it is.
	StickToEnd bool
	// HoldOnPrepend keeps what is in view still when items arrive before the first one, even with the view at the
	// top of the list, as older messages loaded above a timeline should. Such items come at once, without growing in.
	HoldOnPrepend bool
	// Hold is the key of a row held where it is on screen while rows above it come, go and grow, as a table holds its
	// cursor's row while records arrive: the view moves with them, also at the top of the list. Only a row in view is
	// held; "" holds the first row in view, as ever.
	Hold Key
	// OnReachStart, when set, runs from the list's layout, with the window's UI, as the view comes within a screen
	// of the start of the list; a non-nil result is sent as the list's intent. It is for loading the items before
	// the first. It runs once, and again after items arrive before the first or the view has gone well away from
	// the start.
	OnReachStart func(u *gunim.UI) gunim.Intent
	// reached says OnReachStart was sent and waits for older items.
	reached bool
	// openAt is the row the view opens at, in place of the end; see OpenAt.
	openAt Key
	// voice is what the list and its rows say to a screen reader, for a view that reads its rows its own way.
	voice listVoice
	// stuck says the view is held at the end, and laidOut that the list has been laid out once. again asks for
	// another frame, to build the rows a move to the end brought into view.
	stuck, laidOut, again bool

	build func(Key) gunim.Node

	// order is the keys in display order, including rows leaving;
	// gone marks those leaving, and left marks them by their place in order.
	order []Key
	gone  map[Key]bool
	left  []bool
	// later holds the rows SetKeys took out of the tree, false, or put back, true, with no UI to hand, which the next
	// layout takes out or puts back.
	later map[*row]bool
	// member holds every key in order, so SetKeys finds a key it was given before without a walk of the order.
	member map[Key]struct{}
	// heights holds each row's height from the last time it was laid
	// out, spacing left out.
	heights map[Key]float32
	// live holds the rows in the tree.
	live map[Key]*row
	// animate marks the keys that arrived through SetKeys, whose rows
	// grow in when built.
	animate map[Key]bool
	// spacers hold the places moved rows left, by their keys in order, as they close.
	spacers map[Key]*spacer
	// moves counts the spacers made, so each has a key of its own.
	moves int
	// revealKey is the row RevealKey keeps in view while rows move, "" for none.
	revealKey Key
	// swap fades the order before a large reorder out, from 1 to 0.
	swap *anim.Float
	// swapRun is what the rows drew before a large reorder, until the next paint keeps it.
	swapRun paint.Run
	// swapRec holds what swapRun drew, while swap fades it out.
	swapRec paint.Recording
	// shown is what the rows drew in the last paint.
	shown paint.Run
	// indexed counts the counts of the whole list, which cost time in its length.
	indexed int

	// Picked, when set, says whether key's row is selected, and Cursor is the row under the keys' cursor, "" for
	// none. A row whose node is a [RowStater] learns from them, and from the pointer over it, its [RowState], on the
	// frame it changes and once as the row is built. Set them from a view's update function, which brings a layout.
	Picked func(key Key) bool
	Cursor Key
	// TouchSelect works the list as a phone's list does. A long press starts selecting and picks its row, and a drag
	// on from the long press picks the run of rows from there to the finger, scrolling the list near its ends. While
	// selecting, the rows move aside for a round check box at their left, [SelectCheckSize] across, and a tap adds a
	// row or takes it away: the list takes every press on its rows then, over what the rows take themselves. Taking
	// the last one away, Escape and Back stop selecting. A screen reader hears how many rows are picked as that
	// changes. The rows picked are kept by key, so they stay picked as the list scrolls, rows are built again and keys
	// come; a key SetKeys takes away leaves them. Unset, a long press goes on to what holds the list.
	TouchSelect bool
	// Pickable, when set, says which rows TouchSelect may pick: a row it refuses, as a page's top or a heading,
	// takes no long press and keeps its own presses while selecting, and neither a run nor SelectAll picks it.
	Pickable func(key Key) bool
	// OnSelect, with TouchSelect, runs as the user changes the rows picked, with them in the order shown.
	OnSelect func(keys []Key, u *gunim.UI) gunim.Intent
	// OnSelecting, with TouchSelect, reports that the user started selecting or stopped, as to show a bar of what to
	// do with the rows picked.
	OnSelecting func(on bool, u *gunim.UI) gunim.Intent
	// pickedKeys holds the rows picked with TouchSelect, selecting says the list is selecting, and checksIn carries the
	// check boxes in and out. vrun is the drag after a long press, vtap a press on a row while selecting, hook takes
	// Back while selecting, and said is the count a screen reader heard last.
	pickedKeys map[Key]bool
	selecting  bool
	checksIn   *anim.Float
	vrun       vlistRun
	vtap       vlistTap
	hook       *backHook
	said       int
	// keys says the keyboard is on the list or inside it, at this layout, for its rows' [RowState].
	keys bool

	// Sticky, when set, says which rows head the rows after them, as a day's heading over its messages. The header
	// of the rows at the top of the view stays there while they scroll under it, on [StickyFill], and the next header
	// pushes it up and out. It is asked once for each key as the keys come; set it before SetKeys, or call
	// Restick after it changes its answers.
	Sticky func(key Key) bool
	// Index, when set, says what a row is in a word or two, as its letter or its day, for the tag beside the handle
	// of a list with FastScroll while a finger holds it, or the mouse drags the bar. It is asked for the row at the
	// top of the view, as the view moves while the thumb is held.
	Index func(key Key) string
	// stick says, in order, which rows are headers, and heads holds their places, ascending. pinned is the header
	// held at the top at the last layout, nil for none, and pinY its top in the view.
	stick  []bool
	heads  []int
	pinned *row
	pinY   float32
	// builtRows says this layout built rows, which stand after the children it began with.
	builtRows bool

	// entry holds each row's height and the spacing after it, in
	// order, and tops sums them, so finding the row at an offset and
	// the offset of a row are quick however long the list. dirty says
	// the order changed and both need building again.
	entry []float32
	tops  fenwick
	dirty bool
	gap   float32
	// whole says every entry needs counting at the next layout. Otherwise only entry[from:to] does: SetKeys counts
	// only the part of the order that changed, so a branch opened in a long tree costs what the branch does.
	whole    bool
	from, to int
}

// spacer is the room a moved row left, closing from full as the row grows in at its new place, and drawing the row
// as it was, fading out.
type spacer struct {
	h    *anim.Float
	full float32
	// key is the moved row's key.
	key Key
	// row is the moved row while it grows in at its new place; the spacer takes the height it has yet to grow.
	row *row
	// run is what the row drew before it moved, until the next paint keeps it.
	run paint.Run
	// rec holds what run drew.
	rec paint.Recording
	// top is the place's top in the view at the last layout.
	top float32
	// laid says the last layout reached the place.
	laid bool
	// at is the place's index in the order, from the last layout or change of the order.
	at int
}

// spacerHeight is how tall sp is now.
func (l *VirtualList) spacerHeight(sp *spacer) float32 {
	if l.partnered(sp) {
		return max(0, min(sp.full, sp.full-sp.row.height.Value()))
	}
	return max(sp.h.Value(), 0)
}

// partnered says sp's row is still built and growing in at its new place.
func (l *VirtualList) partnered(sp *spacer) bool {
	return sp.row != nil && l.live[sp.key] == sp.row && !l.gone[sp.key]
}

// letGo has sp close on its own spring from the height it has now.
func (l *VirtualList) letGo(sp *spacer) {
	if sp.row == nil {
		return
	}
	h := l.spacerHeight(sp)
	sp.row = nil
	sp.h.Jump(h)
	sp.h.Animate(0, Quick.Get(l.th))
}

// moving reports whether key's row has just taken a new place in the order, alone or as the rows cross-fade to it.
func (l *VirtualList) moving(key Key) bool {
	if l.swap.Active() {
		return true
	}
	for _, sp := range l.spacers {
		if sp.key == key {
			return true
		}
	}
	return false
}

// anchor returns the first row at or below the top of the view, and
// where it sits in the content, when the list is scrolled from its top.
func (l *VirtualList) anchor() (Key, float32, bool) {
	offset := l.offset.Value()
	if y, ok := l.holding(offset); ok {
		return l.Hold, y, true
	}
	if offset <= 0 && !l.HoldOnPrepend {
		return "", 0, false
	}
	var best Key
	at, found := float32(0), false
	for k, r := range l.live {
		if l.gone[k] {
			continue
		}
		// In columns, of the rows in the first line in view, the first in order.
		if y := r.y.Target(); y >= offset && (!found || y < at || y == at && r.at < l.live[best].at) {
			best, at, found = k, y, true
		}
	}
	return best, at, found
}

// holding reports whether the row Hold names is built and in view, with the view at offset, and where it is in the
// list's space.
func (l *VirtualList) holding(offset float32) (float32, bool) {
	r, ok := l.live[l.Hold]
	if l.Hold == "" || !ok || l.gone[l.Hold] || r.presence == gunim.Exiting {
		return 0, false
	}
	y := r.y.Target()
	return y, y+r.inner > offset && y < offset+l.viewport
}

// entryOf is the room a row of height h takes: its height and the
// spacing after it. The spacing closes with a row closing, r, so the
// row takes no room once it is shut.
func (l *VirtualList) entryOf(h float32, r *row) float32 {
	return h + closing(l.gap, h, r)
}

// closing returns the spacing after a row of height h: all of it,
// shrinking with a row that is opening or closing, r, in proportion to
// how open it is. r may be nil.
func closing(spacing, h float32, r *row) float32 {
	if h <= 0 {
		return 0
	}
	if r != nil && r.inner > 0 && h < r.inner {
		return spacing * h / r.inner
	}
	return spacing
}

// index builds entry and tops from the order and the known heights: the entries SetKeys left to count, or all of
// them when whole.
func (l *VirtualList) index() {
	l.indexHeads()
	switch {
	case l.cols > 1:
		l.indexLines()
	case l.whole || len(l.entry) != len(l.order):
		l.indexed++
		l.entry = l.entry[:0]
		for _, k := range l.order {
			l.entry = append(l.entry, l.entryFor(k, l.gap))
		}
	default:
		for i := l.from; i < l.to; i++ {
			l.entry[i] = l.entryFor(l.order[i], l.gap)
		}
	}
	l.whole, l.from, l.to = false, 0, 0
	l.tops.reset(l.entry)
	l.dirty = false
}

// The columns of a row in a list laid out in columns, where it is none of them.
const (
	colGone int16 = -1
	colWide int16 = -2
)

// indexLines builds entry, lead and col for rows in columns: each line's height, the tallest row in it and the
// spacing after it, on its first row. It walks the whole order, which takes a fraction of a millisecond for ten
// thousand rows.
func (l *VirtualList) indexLines() {
	l.indexed++
	n := len(l.order)
	l.entry = slices.Grow(l.entry[:0], n)[:n]
	l.lead = slices.Grow(l.lead[:0], n)[:n]
	l.col = slices.Grow(l.col[:0], n)[:n]
	lead, c := -1, 0
	var lineH float32
	end := func() {
		if lead >= 0 && lineH > 0 {
			l.entry[lead] = lineH + l.gap
		}
	}
	for i, k := range l.order {
		l.entry[i] = 0
		if _, moved := l.spacers[k]; moved || l.gone[k] {
			// A row leaving or a place closing takes no room: rows in columns go at once. It counts with the line it
			// stands in, so the line goes on past it.
			l.lead[i], l.col[i] = int32(i), colGone
			if lead >= 0 && c < l.cols {
				l.lead[i] = int32(lead)
			}
			continue
		}
		wide := l.Wide != nil && l.Wide(k)
		if lead < 0 || c >= l.cols || wide {
			end()
			lead, c, lineH = i, 0, 0
		}
		l.lead[i], l.col[i] = int32(lead), int16(c)
		if wide {
			l.col[i], c = colWide, l.cols
		} else {
			c++
		}
		lineH = max(lineH, l.entryFor(k, 0))
	}
	end()
	l.whole, l.from, l.to = false, 0, 0
}

// topAt is where the row at place i in the order stands in the list, from the counts of the last index: the top of
// its line, in columns.
func (l *VirtualList) topAt(i int) float32 {
	if l.cols > 1 && i < len(l.lead) {
		i = int(l.lead[i])
	}
	return float32(l.tops.sum(i))
}

// columnsFor is how many columns of rows fit in width.
func (l *VirtualList) columnsFor(width float32) int {
	if l.ColumnWidth <= 0 {
		return 1
	}
	return max(1, int((width+l.ColumnGap)/(l.ColumnWidth+l.ColumnGap)))
}

// splice puts mid in place of order[lo:hi], with left saying which of mid are leaving. The entries of mid are
// counted at the next layout, and the places of the rows and of the spacers after them move with them.
func (l *VirtualList) splice(lo, hi int, mid []Key, left []bool) {
	d := len(mid) - (hi - lo)
	for _, k := range l.order[lo:hi] {
		delete(l.member, k)
	}
	for _, k := range mid {
		l.member[k] = struct{}{}
	}
	aligned := len(l.entry) == len(l.order) && len(l.order) > 0
	l.order = reroom(l.order, lo, hi, len(mid))
	copy(l.order[lo:], mid)
	l.left = reroom(l.left, lo, hi, len(mid))
	copy(l.left[lo:], left)
	if len(l.stick) == len(l.order)-d && aligned {
		l.stick = reroom(l.stick, lo, hi, len(mid))
	} else {
		l.stick = nil
	}
	if aligned {
		l.entry = reroom(l.entry, lo, hi, len(mid))
		switch {
		case l.whole:
		case l.from < l.to:
			// The part left to count grows to take in mid, and what was after hi moves with it.
			from, to := l.from, l.to
			if from >= hi {
				from += d
			} else if from > lo {
				from = lo
			}
			if to >= hi {
				to += d
			} else if to > lo {
				to = lo + len(mid)
			}
			l.from, l.to = min(from, lo), max(to, lo+len(mid))
		default:
			l.from, l.to = lo, lo+len(mid)
		}
	} else {
		l.whole = true
	}
	for _, r := range l.live {
		if r.at >= hi {
			r.at += d
		}
	}
	for _, sp := range l.spacers {
		if sp.at >= hi {
			sp.at += d
		}
	}
	l.dirty = true
}

// recount has the next layout count entry[i] again.
func (l *VirtualList) recount(i int) {
	if !l.whole {
		if l.from < l.to {
			l.from, l.to = min(l.from, i), max(l.to, i+1)
		} else {
			l.from, l.to = i, i+1
		}
	}
	l.dirty = true
}

// cut takes order[i] out.
func (l *VirtualList) cut(i int) { l.splice(i, i+1, nil, nil) }

// reroom makes s[lo:hi] n long, moving what follows it, and returns s. The n places at lo hold what they held or
// zero.
func reroom[T any](s []T, lo, hi, n int) []T {
	switch d := n - (hi - lo); {
	case d > 0:
		end := len(s)
		s = slices.Grow(s, d)[:end+d]
		copy(s[hi+d:], s[hi:end])
	case d < 0:
		copy(s[hi+d:], s[hi:])
		clear(s[len(s)+d:])
		s = s[:len(s)+d]
	}
	return s
}

// indexOf returns the index in the order of k, or -1: at once for a built row or a key the list does not hold.
func (l *VirtualList) indexOf(k Key) int {
	hint := 0
	if r, ok := l.live[k]; ok {
		hint = r.at
	}
	return l.find(k, hint)
}

// find returns the index in the order of k, looking out from hint, where it was last seen, or -1.
func (l *VirtualList) find(k Key, hint int) int {
	if _, ok := l.member[k]; !ok {
		return -1
	}
	n := len(l.order)
	hint = min(max(hint, 0), n-1)
	for d := 0; hint-d >= 0 || hint+d < n; d++ {
		if i := hint + d; i < n && l.order[i] == k {
			return i
		}
		if i := hint - d; d > 0 && i >= 0 && l.order[i] == k {
			return i
		}
	}
	return -1
}

// entryFor is the room row k takes with spacing after it, from its
// known height, or as much as is left of it while it leaves.
// A row in view counts at the height it has now, as it grows in or leaves.
func (l *VirtualList) entryFor(k Key, spacing float32) float32 {
	if sp, ok := l.spacers[k]; ok {
		if sp.full <= 0 {
			return 0
		}
		h := l.spacerHeight(sp)
		return h + spacing*h/sp.full
	}
	h := l.height(k)
	r, ok := l.live[k]
	if ok && (l.gone[k] || r.laid) {
		h = r.height.Value()
	}
	return h + closing(spacing, h, r)
}

// fenwick sums a list of numbers by prefix, and finds where a running
// sum passes a value, each in time logarithmic in the list's length.
type fenwick struct{ t []float64 }

func (f *fenwick) reset(vals []float32) {
	f.t = f.t[:0]
	for _, v := range vals {
		f.t = append(f.t, float64(v))
	}
	for i := range f.t {
		if j := i | (i + 1); j < len(f.t) {
			f.t[j] += f.t[i]
		}
	}
}

// add adds d to value i.
func (f *fenwick) add(i int, d float64) {
	for ; i < len(f.t); i |= i + 1 {
		f.t[i] += d
	}
}

// sum returns the sum of the first n values, or of all of them for n past the end.
func (f *fenwick) sum(n int) float64 {
	s := 0.0
	for i := min(n, len(f.t)) - 1; i >= 0; i = (i & (i + 1)) - 1 {
		s += f.t[i]
	}
	return s
}

// find returns the first i whose running sum through i passes y: the
// row that holds offset y. Past the end it returns the length.
func (f *fenwick) find(y float64) int {
	pos := -1
	step := 1
	for step*2 <= len(f.t) {
		step *= 2
	}
	for ; step > 0; step /= 2 {
		if next := pos + step; next < len(f.t) && f.t[next] <= y {
			pos = next
			y -= f.t[next]
		}
	}
	return pos + 1
}

// overscan is how far past the view, above and below, the list keeps
// rows built, so a short scroll finds them ready.
const overscan = 300

// NewVirtualList returns an empty list that builds a row's node with
// build when the row comes into view.
func NewVirtualList(build func(Key) gunim.Node) *VirtualList {
	l := &VirtualList{
		scrolling:  newScrolling(),
		Spacing:    ListSpacing,
		build:      build,
		swap:       anim.NewFloat(0),
		gone:       map[Key]bool{},
		member:     map[Key]struct{}{},
		heights:    map[Key]float32{},
		live:       map[Key]*row{},
		animate:    map[Key]bool{},
		spacers:    map[Key]*spacer{},
		pickedKeys: map[Key]bool{},
		checksIn:   anim.NewFloat(0),
	}
	l.tagOf = l.indexAt
	return l
}

// indexAt is what Index says of the row at offset at, or "".
func (l *VirtualList) indexAt(at float32) string {
	if l.Index == nil || len(l.order) == 0 {
		return ""
	}
	i := min(l.tops.find(float64(max(at, 0))), len(l.order)-1)
	for i < len(l.order)-1 && l.gone[l.order[i]] {
		i++
	}
	return l.Index(l.order[i])
}

// Len returns how many items the list holds, leaving rows left out.
func (l *VirtualList) Len() int { return len(l.order) - len(l.gone) }

// Built returns how many rows are built right now.
func (l *VirtualList) Built() int { return len(l.live) }

// Row returns the node built for key's row, while the row is built.
func (l *VirtualList) Row(key Key) (gunim.Node, bool) {
	r, ok := l.live[key]
	if !ok || l.gone[key] {
		return nil, false
	}
	return r.child, true
}

// SetKeys makes keys the list's items, in order. Call it from a view's
// update function. Rows already built stay built and spring to their
// new places; a new item in view grows in, and a removed one in view
// collapses. Changes out of view take effect at once.
//
// It costs time in the length of the part of the keys that changed, and
// only a walk of the rest, so opening a branch of a long tree costs what
// the branch does.
//
// u may be nil, on a list in a window too: a row in view that goes then
// collapses from the list's next layout.
func (l *VirtualList) SetKeys(keys []Key, u *gunim.UI) {
	lo, hi, khi := l.changed(keys)
	l.takeKeys(keys, lo, hi, khi, u)
	l.leavePicked()
}

// takeKeys is SetKeys told the part of the order that keys change, order[lo:hi], and the keys that take its place,
// keys[lo:khi], for a view that found them as it took the keys. Before lo and after hi, the order must hold keys as
// they are, with no row leaving.
func (l *VirtualList) takeKeys(keys []Key, lo, hi, khi int, u *gunim.UI) {
	first := len(l.order) == 0
	known, staying, next, ok := takeSpan(l.order[lo:hi], keys[lo:khi], l.has)
	if !ok {
		// A key from the part that stays comes again in the part that changes: all of it changes.
		lo, hi = 0, len(l.order)
		known, staying, next, _ = takeSpan(l.order, keys, l.has)
	}
	leaving := map[Key]bool{}
	for _, k := range l.order[lo:hi] {
		if _, ok := l.spacers[k]; ok {
			// A place a moved row left goes on closing.
			leaving[k] = true
			continue
		}
		if staying[k] {
			if r, ok := l.live[k]; ok && l.gone[k] {
				// Back while collapsing: it opens again.
				l.mount(r, true, u)
				delete(l.gone, k)
			}
			continue
		}
		if r, ok := l.live[k]; ok && l.cols > 1 {
			// A row in columns goes at once.
			r.instant = true
			l.mount(r, false, u)
			delete(l.live, k)
			delete(l.heights, k)
			continue
		}
		if r, ok := l.live[k]; ok {
			leaving[k] = true
			l.gone[k] = true
			// A removed item collapses, even in a row that appeared at
			// once.
			r.instant = false
			l.mount(r, false, u)
			continue
		}
		delete(l.heights, k)
	}
	var prev []Key
	if l.cols > 1 {
		// Rows in columns take their new places at once.
		prev = slices.Clone(l.order[lo:hi])
	} else {
		prev = l.moveRows(next, staying, leaving, lo, hi, u)
	}
	// An item removed with no row built goes at once.
	prev = slices.DeleteFunc(prev, func(k Key) bool { return !staying[k] && !leaving[k] })
	// Items before what was the first re-arm OnReachStart, and with HoldOnPrepend come at once.
	head := 0
	if lo == 0 {
		for head < len(next) && !known[next[head]] {
			head++
		}
		if head == len(next) && hi == len(l.order) {
			head = 0
		}
	}
	if head > 0 {
		l.reached = false
	}
	if !l.HoldOnPrepend {
		head = 0
	}
	for i, k := range next {
		if !known[k] && !first && i >= head {
			l.animate[k] = true
		}
	}
	mid := mergeOrder(prev, next, leaving)
	left := make([]bool, len(mid))
	for j, k := range mid {
		left[j] = l.gone[k]
	}
	l.splice(lo, hi, mid, left)
	for j, k := range mid {
		if r, ok := l.live[k]; ok {
			r.at = lo + j
		}
		if sp, ok := l.spacers[k]; ok {
			sp.at = lo + j
		}
	}
	u.Invalidate()
}

// mount puts r back under the list, where in is set, or takes it out, through u. With a nil UI, as a view's update
// that sets the keys with none to hand, the list's next layout does it, so a row taken out collapses from then.
func (l *VirtualList) mount(r *row, in bool, u *gunim.UI) {
	if u == nil {
		if l.later == nil {
			l.later = map[*row]bool{}
		}
		l.later[r] = in
		return
	}
	delete(l.later, r)
	if in {
		u.Insert(l, r)
	} else {
		u.Remove(r)
	}
}

// takeSpan returns was, the keys of the part of an order that changes, as known, and the keys that take its place
// as next and as staying, a duplicate key left out: the first one wins. False says has holds a key of keys outside
// was.
func takeSpan(was, keys []Key, has func(Key) bool) (known, staying map[Key]bool, next []Key, ok bool) {
	known = make(map[Key]bool, len(was))
	for _, k := range was {
		known[k] = true
	}
	staying = make(map[Key]bool, len(keys))
	next = make([]Key, 0, len(keys))
	for _, k := range keys {
		if staying[k] {
			continue
		}
		if !known[k] && has(k) {
			return nil, nil, nil, false
		}
		staying[k] = true
		next = append(next, k)
	}
	return known, staying, next, true
}

// has says k is in the order, leaving or not.
func (l *VirtualList) has(k Key) bool {
	_, in := l.member[k]
	return in
}

// holds says k is one of the keys set last: in the order and staying.
func (l *VirtualList) holds(k Key) bool { return l.has(k) && !l.gone[k] }

// changed returns the part of the order that keys change, order[lo:hi], and the keys that take its place,
// keys[lo:khi]. Before lo and after hi, the order holds keys as they are, with no row leaving. Each key is compared
// once at most, with no map, so a long list that changes in one place costs only a walk.
func (l *VirtualList) changed(keys []Key) (lo, hi, khi int) {
	n := min(len(l.order), len(keys))
	for lo < n && !l.left[lo] && l.order[lo] == keys[lo] {
		lo++
	}
	s := 0
	for s < n-lo && !l.left[len(l.order)-1-s] && l.order[len(l.order)-1-s] == keys[len(keys)-1-s] {
		s++
	}
	return lo, len(l.order) - s, len(keys) - s
}

// RevealKey scrolls just far enough to show key's row whole, and keeps it shown where it stands until rows stop moving.
func (l *VirtualList) RevealKey(key Key, u *gunim.UI) {
	l.revealKey = key
	u.Invalidate()
}

// keepRevealed shows the row RevealKey asked for, where it stands now, and lets it go once no row moves.
func (l *VirtualList) keepRevealed(u *gunim.UI) {
	if l.revealKey == "" {
		return
	}
	i := l.indexOf(l.revealKey)
	if i < 0 || l.gone[l.revealKey] {
		l.revealKey = ""
		return
	}
	top := l.topAt(i)
	h := l.height(l.revealKey)
	if r, ok := l.live[l.revealKey]; ok {
		top, h = r.y.Value(), r.inner
	}
	room := l.pinRoom(i)
	l.revealContent(geom.Rc(0, top-room, 1, h+room), u)
	if l.settled() {
		l.revealKey = ""
	}
}

// settled says no row grows, closes or moves.
func (l *VirtualList) settled() bool {
	if len(l.spacers) > 0 {
		return false
	}
	for k, r := range l.live {
		if l.gone[k] || r.height.Active() {
			return false
		}
	}
	return true
}

// moveLimit is the most rows in view a change may move and still animate each row. A change that moves more, such as
// a sort, lays out at once and cross-fades.
const moveLimit = 3

// moveRows finds the rows in view that next moves out of order, and returns order[lo:hi], the part of the order
// that next takes the place of, with a closing spacer in place of each, marked as leaving. The row itself grows in
// at its new place. The rows in view kept in order are the most there can be. When more than moveLimit rows in view
// move, it returns that part as it is and starts a cross-fade. What it returns is a copy.
func (l *VirtualList) moveRows(next []Key, staying, leaving map[Key]bool, lo, hi int, u *gunim.UI) []Key {
	// Only rows in view move with motion, so only they count, and the work stays small however long the list. Rows
	// before lo and after hi keep their order, so only the rows between can move.
	at := make(map[Key]int, len(l.live))
	for k, r := range l.live {
		if !staying[k] || l.gone[k] {
			continue
		}
		if i := l.find(k, r.at); i >= lo && i < hi {
			r.at = i
			at[k] = i - lo
		}
	}
	prev := slices.Clone(l.order[lo:hi])
	var seq []int
	var seqKeys []Key
	for _, k := range next {
		if len(seq) == len(at) {
			break
		}
		if i, ok := at[k]; ok {
			seq, seqKeys = append(seq, i), append(seqKeys, k)
		}
	}
	kept := inOrder(seq)
	moved := 0
	for j := range seqKeys {
		if !kept[j] {
			moved++
		}
	}
	if moved > moveLimit {
		if len(seqKeys) > 0 {
			l.crossFade(u)
		}
		return prev
	}
	for j, k := range seqKeys {
		if kept[j] {
			continue
		}
		r := l.live[k]
		l.moves++
		gap := Key(fmt.Sprintf("%s\x00moved%d", k, l.moves))
		for _, sp := range l.spacers {
			if sp.row == r {
				l.letGo(sp)
			}
		}
		sp := &spacer{h: anim.NewFloat(r.height.Value()), full: r.height.Value(), key: k, row: r, run: r.run}
		l.spacers[gap] = sp
		l.gone[gap], leaving[gap] = true, true
		prev[at[k]] = gap
		quick := Quick.Get(u.Theme())
		r.height.Jump(0)
		r.height.Animate(r.inner, quick)
		r.fade.Jump(0)
		r.fade.Animate(1, quick)
	}
	return prev
}

// crossFade fades what the rows drew before a large reorder out over the rows in their new order. An order fading
// out stays while it shows more than half.
func (l *VirtualList) crossFade(u *gunim.UI) {
	if l.swap.Value() >= 0.5 {
		return
	}
	l.swapRun = l.shown
	l.swap.Jump(1)
	l.swap.Animate(0, Quick.Get(u.Theme()))
}

// inOrder marks the longest run of seq that rises, in time n log n.
func inOrder(seq []int) []bool {
	kept := make([]bool, len(seq))
	tails := make([]int, 0, len(seq)) // index in seq of the last of each run length
	back := make([]int, len(seq))
	for i, v := range seq {
		n, _ := slices.BinarySearchFunc(tails, v, func(t, v int) int { return seq[t] - v })
		back[i] = -1
		if n > 0 {
			back[i] = tails[n-1]
		}
		if n == len(tails) {
			tails = append(tails, i)
		} else {
			tails[n] = i
		}
	}
	if len(tails) > 0 {
		for i := tails[len(tails)-1]; i >= 0; i = back[i] {
			kept[i] = true
		}
	}
	return kept
}

// OpenAt opens the view with key's row at its top, rather than at the start or, for a list that sticks to its end,
// at the end: for a timeline that opens at the first message not yet read. Call it before the list is first laid
// out. The view sticks to the end once the user brings it there.
func (l *VirtualList) OpenAt(key Key) { l.openAt = key }

// AtEnd reports whether the view is at the end of the list, or heading there.
func (l *VirtualList) AtEnd() bool { return l.target >= l.end()-0.5 }

// ScrollToEnd glides the view to the end of the list, where a list that sticks to its end stays.
func (l *VirtualList) ScrollToEnd(motion anim.Motion) {
	l.ScrollTo(l.end(), motion)
	l.stuck = l.StickToEnd
}

// stickTo holds a stuck view at the end of content rows tall, in a view viewport tall. The first time it jumps
// there, and after that it moves by as much as the end did, so a glide toward the end carries on.
func (l *VirtualList) stickTo(content, viewport float32) float32 {
	end := max(0, content-viewport)
	switch {
	case !l.laidOut:
		l.jumpToY(end)
	case end != l.target:
		l.shift(end - l.target)
	}
	return l.offset.Value()
}

// ScrollToKey glides the list so key's row is at the top of the view,
// or as near as the list's end allows. Rows leaving above it count for
// the room they still take.
func (l *VirtualList) ScrollToKey(key Key, u *gunim.UI) {
	i := l.indexOf(key)
	if i < 0 || l.gone[key] {
		return
	}
	var y float32
	if l.dirty && l.cols > 1 && l.laidOut {
		// Rows in columns count the whole order at once.
		l.index()
	}
	if !l.dirty && i < len(l.entry) {
		y = l.topAt(i)
	} else {
		// The keys changed since the last layout: sum the room afresh.
		spacing := l.Spacing.Get(u.Theme())
		for _, k := range l.order[:i] {
			y += l.entryFor(k, spacing)
		}
	}
	// A header held at the top would cover the row: it goes under the header.
	l.ScrollTo(max(0, y-l.pinRoom(i)), Quick.Get(u.Theme()))
}

// drawnAt returns the row drawn at y in the view, leaving rows aside. A row springing to a new place is found where
// it is drawn now, and where two cross, the lower one.
func (l *VirtualList) drawnAt(y float32) (key Key, ok bool) { return l.drawnAtPoint(geom.Pt(-1, y)) }

// drawnAtPoint is drawnAt for a point: in columns, the row drawn at p.X too. An X below zero takes any column.
func (l *VirtualList) drawnAtPoint(p geom.Point) (key Key, ok bool) {
	y := p.Y
	if k, on := l.pinnedAt(y); on {
		return k, true
	}
	off := l.offset.Value()
	var top float32
	for k, r := range l.live {
		if l.gone[k] || p.X >= 0 && r.w > 0 && (p.X < r.x || p.X >= r.x+r.w) {
			continue
		}
		if at := r.y.Value() - off; y >= at && y < at+r.height.Value() && (!ok || at > top) {
			key, top, ok = k, at, true
		}
	}
	return key, ok
}

// RowRect returns where key's row is drawn in the list's space, moving as
// the row moves and the list scrolls, for something drawn with the row
// such as a selection gliding between rows. False says the list cannot
// tell yet, as before the layout after a change of keys.
func (l *VirtualList) RowRect(key Key) (top, height float32, ok bool) { return l.drawn(key) }

// drawn returns where key's row is drawn, its top in the view and its height. A row not built is where the list
// would put it, and false says the list cannot tell yet, as before the layout after a change of keys.
func (l *VirtualList) drawn(key Key) (top, h float32, ok bool) { return l.drawnNear(key, 0) }

// drawnNear is drawn, with the place of a key whose row is not built looked for out from hint, where the caller
// last knew it: a search as long as the distance from hint.
func (l *VirtualList) drawnNear(key Key, hint int) (top, h float32, ok bool) {
	off := l.offset.Value()
	if r, ok := l.live[key]; ok {
		return r.y.Value() - off, r.height.Value(), true
	}
	if l.dirty {
		return 0, 0, false
	}
	i := l.find(key, hint)
	if i < 0 || i >= len(l.entry) {
		return 0, 0, false
	}
	return l.topAt(i) - off, l.height(key), true
}

func (l *VirtualList) height(k Key) float32 {
	if h, ok := l.heights[k]; ok {
		return h
	}
	if l.Estimate > 0 {
		return l.Estimate
	}
	return 40
}

// Step implements [gunim.Animator].
func (l *VirtualList) Step(dt time.Duration) bool {
	moving := l.scrolling.Step(dt)
	if l.checksIn.Step(dt) {
		moving = true
	}
	again := l.again
	l.again = false
	if l.swap.Step(dt) {
		moving = true
	} else if !l.swapRec.Empty() {
		l.swapRec = paint.Recording{}
	}
	for k, sp := range l.spacers {
		if sp.row != nil {
			if l.partnered(sp) && sp.row.height.Active() {
				moving = true
				continue
			}
			l.letGo(sp)
		}
		if sp.h.Step(dt) {
			moving = true
			continue
		}
		delete(l.spacers, k)
		delete(l.gone, k)
		if i := l.find(k, sp.at); i >= 0 {
			l.cut(i)
		}
	}
	return moving || again
}

// Handle implements [gunim.Handler].
func (l *VirtualList) Handle(e input.Event, u *gunim.UI) bool {
	if l.selectEvent(e, u) {
		return true
	}
	return l.handle(e, u)
}

// Reveal implements [gunim.Revealer]: it scrolls just far enough to
// bring r, in the list's own space, into view.
func (l *VirtualList) Reveal(r geom.Rect, u *gunim.UI) { l.reveal(l.underHeld(r, u), u) }

// EdgeScroll implements [gunim.EdgeScroller]: a drag held near the top
// or the bottom scrolls the list.
func (l *VirtualList) EdgeScroll(p geom.Point, dt time.Duration, u *gunim.UI) geom.Point {
	return l.edgeScroll(p, dt, u)
}

// Layout implements [gunim.Node].
//
// It walks the keys once, adding up heights, and builds a row for each
// key in view that has none, drops the rows that have scrolled away,
// and lays out and places the rest.
func (l *VirtualList) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	l.keys = holdsKeys(f.UI(), l)
	own := c.Max
	width := own.W
	spacing := l.Spacing.Get(f.Theme)
	if l.StickToEnd {
		// A view the pointer holds, or that coasts, goes where it is taken.
		l.stuck = !l.held && !l.ybar.gripped && !l.flinging && (!l.laidOut && l.openAt == "" || l.laidOut && l.AtEnd())
	}
	l.th, l.viewport = f.Theme, own.H
	l.builtRows = false
	l.layChecks(kids, f)
	// While selecting, the rows that may be picked stand aside for their check boxes.
	gutter := l.gutter(f.Theme)
	aside := func(k Key) float32 {
		if gutter == 0 || !l.pickable(k) {
			return 0
		}
		return gutter
	}

	// Rows the engine has taken out are gone for good.
	children := make(map[*row]gunim.Child, kids.Len())
	for kid := range kids.All {
		if r, ok := kid.Node().(*row); ok {
			children[r] = kid
		}
	}
	// Rows SetKeys took out or put back with no UI to hand go out or come back now, while the engine still holds them.
	for r, in := range l.later {
		if _, held := children[r]; !held {
			continue
		}
		if u := f.UI(); in && u != nil {
			u.Insert(l, r)
		} else if !in {
			kids.Drop(r)
		}
	}
	clear(l.later)
	for k, r := range l.live {
		if _, ok := children[r]; !ok {
			delete(l.live, k)
			if l.gone[k] {
				delete(l.gone, k)
				delete(l.heights, k)
				if i := l.find(k, r.at); i >= 0 {
					l.cut(i)
				}
			}
		}
	}
	if cols := l.columnsFor(width); cols != l.cols {
		// The rows go into more columns or fewer, as a phone turns: the first row in view stays where it is.
		l.cols, l.whole, l.dirty = cols, true, true
	}
	if l.dirty || spacing != l.gap {
		// Items that come or go above the view shift what is in it.
		// Hold the first row in view where it is, unless the list is at
		// its top, where a new item should push in where it shows.
		anchor, at, ok := l.anchor()
		l.whole = l.whole || spacing != l.gap
		l.gap = spacing
		l.index()
		// A view just put somewhere stays there: the rows are new, and
		// holding the old first row would move it off.
		if ok && !l.jumped {
			if i := l.find(anchor, l.live[anchor].at); i >= 0 {
				if d := l.topAt(i) - at; d != 0 {
					l.shift(d)
					// The rows move by as much, so none moves on screen.
					for _, r := range l.live {
						anim.Shift(r.y, d)
					}
				}
			}
		}
	}

	if !l.laidOut && l.openAt != "" {
		if i := l.indexOf(l.openAt); i >= 0 {
			l.jumpToY(l.topAt(i))
		}
	}
	if l.stuck {
		l.stickTo(float32(l.tops.sum(len(l.order)))-spacing, own.H)
	}
	offset := l.offset.Value()
	// The row held, in view, stays still on screen: a row above it that changes height moves the view with it.
	held := -1
	if _, ok := l.holding(offset); ok {
		held = l.indexOf(l.Hold)
	}
	top, bottom := offset-overscan, offset+own.H+overscan
	for _, sp := range l.spacers {
		sp.laid = false
	}
	keep := make(map[Key]bool, len(l.live))
	if l.cols > 1 {
		offset = l.layLines(lineSpan{top: top, bottom: bottom, offset: offset, held: held, width: width}, keep, children, kids, f, aside)
	}
	i := l.tops.find(float64(max(top, 0)))
	if l.cols > 1 {
		// The lines are laid out.
		i = len(l.order)
	}
	// A row closed to nothing just above takes no room, and may be one
	// growing in: lay it out too.
	for l.cols <= 1 && i > 0 && l.entry[i-1] == 0 {
		i--
	}
	y := float32(l.tops.sum(i))
	// carry is how far the rows after one above the view that changed
	// height have moved, along with the offset, this frame.
	var carry float32
	for ; i < len(l.order) && y <= bottom; i++ {
		k := l.order[i]
		r, built := l.live[k]
		if built {
			r.x, r.w = 0, 0
		}
		if built && carry != 0 {
			anim.Shift(r.y, carry)
		}
		if !built {
			if l.gone[k] {
				// A closing place shrinks here, as a row does below, with no count of the whole list.
				if e := l.entryFor(k, spacing); e != l.entry[i] {
					d := e - l.entry[i]
					above := y < offset && y+l.entry[i] <= offset || i < held
					l.entry[i] = e
					l.tops.add(i, float64(d))
					if above {
						offset += d
						l.shift(d)
						carry += d
					}
				}
				if sp, ok := l.spacers[k]; ok {
					sp.top, sp.laid, sp.at = y-onPixels(offset, f.Scale), true, i
				}
				y += l.entry[i]
				continue
			}
			r = newRow(k, l.build(k))
			r.bare = l.voice != listSpeaks
			// A row above a view just put somewhere comes at once:
			// growing in, it would push the view down from where it
			// was put.
			r.instant = !l.animate[k] || l.still || (l.jumped && y < offset)
			if r.instant {
				r.fade.Jump(1)
				r.slide.Jump(1)
			}
			delete(l.animate, k)
			r.y.Jump(y)
			l.live[k] = r
			children[r] = kids.Build(r)
			l.builtRows = true
		}
		keep[k] = true
		r.at = i
		kid := children[r]
		r.presence = kid.Presence()
		r.inLine = false
		l.tell(r)
		rowW := width - aside(k)
		size := kid.Layout(gunim.Constraints{Min: geom.Sz(rowW, 0), Max: geom.Sz(rowW, 0)})
		if !l.gone[k] {
			l.heights[k] = r.inner
		}
		if e := l.entryOf(size.H, r); e != l.entry[i] {
			d := e - l.entry[i]
			// Above the view means starting above it: a row at its top
			// edge that grows is one growing into view.
			above := y < offset && y+l.entry[i] <= offset || i < held
			l.entry[i] = e
			l.tops.add(i, float64(d))
			if above {
				// A row above the view changed height: move the offset
				// with it, so what is on screen stays still.
				offset += d
				l.shift(d)
				carry += d
			}
		}
		// Each row stacks under the rows above it, so none is drawn over another.
		r.y.Jump(y)
		kid.Place(geom.Pt(aside(k), r.y.Value()-onPixels(offset, f.Scale)))
		y += l.entry[i]
	}
	offset = l.pin(offset, width, keep, children, kids, f)
	// Rows that have scrolled away go at once. One dropped as it grew or shrank takes the room of its whole height
	// from the next layout, which holds what is in view still.
	for k, r := range l.live {
		if !keep[k] && !l.gone[k] {
			r.instant = true
			kids.Drop(r)
			delete(l.live, k)
			// A line in columns counts its rows as it is laid out.
			if i := r.at; l.cols <= 1 && i >= 0 && i < len(l.entry) && l.order[i] == k && l.entryFor(k, spacing) != l.entry[i] {
				l.recount(i)
				l.again = true
			}
		}
	}
	content := max(0, float32(l.tops.sum(len(l.order)))-spacing)
	// Near the start, ask for what comes before it; well away, be ready to ask again.
	if l.OnReachStart != nil && l.laidOut && len(l.order) > 0 {
		switch at := l.offset.Value(); {
		case !l.reached && at < own.H:
			l.reached = true
			if v := l.OnReachStart(f.UI()); v != nil {
				f.Send(l, v)
			}
		case l.reached && at > 3*own.H:
			l.reached = false
		}
	}
	if l.stuck {
		// Rows measured in view moved the end: follow it, and the rows with it.
		if at := l.stickTo(content, own.H); at != offset {
			for k := range keep {
				r := l.live[k]
				children[r].Place(geom.Pt(r.x+aside(r.key), r.y.Value()-onPixels(at, f.Scale)))
			}
			l.again = true
		}
	}
	l.fit(content, own, f)
	l.keepRevealed(f.UI())
	l.still = false
	l.laidOut = true
	return own
}

// tell tells r's item its state, where it is a [RowStater], as the state changes and once as the row is built.
func (l *VirtualList) tell(r *row) {
	st, ok := r.child.(RowStater)
	if !ok {
		return
	}
	var s RowState
	if k := r.key; !l.gone[k] {
		s = RowState{Hot: r.over, Cursor: k == l.Cursor && k != "", Selected: l.pickedKeys[k] || l.Picked != nil && l.Picked(k),
			Focused: l.keys}
	}
	if s != r.state || !r.told {
		r.state, r.told = s, true
		st.RowState(s)
	}
}

// AccessOrder implements [gunim.AccessOrderer]: a screen reader walks the rows in the order of the keys, as they
// stand on screen, whatever order they were built in.
func (l *VirtualList) AccessOrder(child gunim.Node) int {
	if r, ok := child.(*row); ok {
		return r.at
	}
	return math.MaxInt
}

// Paint implements [gunim.Node].
func (l *VirtualList) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	func() {
		defer l.layerUnder(p, geom.Rect{Max: box.Point()}, f.Theme, l.pinned != nil)()
		offset := l.offset.Value()
		if l.swapRun != (paint.Run{}) {
			if !l.swapRun.Keep(&l.swapRec) {
				l.swap.Jump(0)
			}
			l.swapRun = paint.Run{}
		}
		if s := l.swap.Value(); s > 0 && !l.swapRec.Empty() {
			// The order before a large reorder fades out, and the rows in the new one fade in over it.
			func() {
				defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: s})()
				p.Replay(&l.swapRec)
			}()
			defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}, Opacity: 1 - s})()
		}
		// What the rows draw is kept apart from the order fading out, so a recording never holds an older one.
		mark := p.Mark()
		defer func() { l.shown = p.RunFrom(mark) }()
		for _, sp := range l.spacers {
			l.paintPlace(p, sp, box, f)
		}
		l.paintPicked(p, box, offset, f.Theme)
		for kid := range kids.All {
			// A row dropped as out of view stands where it was, which the order no longer holds.
			r, ok := kid.Node().(*row)
			if !ok && l.hook != nil && kid.Node() == l.hook {
				// The node that takes Back while selecting is drawn, as the engine gives Back only to what it drew.
				kid.Paint(p)
				continue
			}
			if !ok || l.live[r.key] != r || r == l.pinned || l.cols > 1 && l.gone[r.key] {
				continue
			}
			// Only what reaches the view is drawn; the rows built
			// beyond it wait there for a scroll.
			top := r.y.Value() - offset
			if top > box.H || top+kid.Size().H < 0 {
				continue
			}
			kid.Paint(p)
		}
		l.paintPinned(p, f, box, kids)
	}()
	l.paintBar(p, f)
}

// paintPlace draws the row a spacer's place held, as it was drawn there, fading out as the place closes.
func (l *VirtualList) paintPlace(p *paint.Painter, sp *spacer, box geom.Size, f gunim.Frame) {
	if sp.run != (paint.Run{}) {
		sp.run.Keep(&sp.rec)
		sp.run = paint.Run{}
	}
	h := l.spacerHeight(sp)
	if !sp.laid || h <= 0 || sp.full <= 0 || sp.rec.Empty() || sp.top > box.H || sp.top+h < 0 {
		return
	}
	// The row fades out ahead of its place closing, so a highlight it was drawn with goes before the place is shut.
	t := h / sp.full
	t *= t
	defer p.Push(paint.Translate(geom.Pt(0, sp.top)))()
	defer p.Layer(paint.LayerOpts{
		Bounds:  geom.Rc(0, 0, box.W, h),
		Opacity: t,
		Clip:    true,
		Radius:  RowRadius.Get(f.Theme),
	})()
	defer p.Push(paint.Translate(geom.Pt(-16*(1-t), 0)))()
	p.Replay(&sp.rec)
}
