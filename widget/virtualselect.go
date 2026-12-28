package widget

import (
	"maps"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// vlistRun is the drag after a long press on a [VirtualList] with TouchSelect: active while the finger is down, from
// the row the long press was on, with the rows picked as it started.
type vlistRun struct {
	active bool
	from   Key
	base   map[Key]bool
}

// vlistTap is a press on a row while selecting, which adds the row or takes it away as it is let go on the same row.
type vlistTap struct {
	armed bool
	key   Key
	at    geom.Point
}

// Selecting reports whether the list is selecting, as a long press with TouchSelect starts.
func (l *VirtualList) Selecting() bool { return l.selecting }

// IsPicked reports whether the row of key is picked, with TouchSelect.
func (l *VirtualList) IsPicked(key Key) bool { return l.pickedKeys[key] }

// PickedCount returns how many rows are picked, with TouchSelect.
func (l *VirtualList) PickedCount() int { return len(l.pickedKeys) }

// SelectedKeys returns the keys of the rows picked, in the order shown.
func (l *VirtualList) SelectedKeys() []Key {
	if len(l.pickedKeys) == 0 {
		return nil
	}
	out := make([]Key, 0, len(l.pickedKeys))
	for _, k := range l.order {
		if l.pickedKeys[k] && !l.gone[k] {
			out = append(out, k)
		}
	}
	return out
}

// SetSelectedKeys picks the rows of keys, and lets the rest go, as a view put back as it was does. Keys the list
// doesn't hold are left out. It sends no intent, and starts or stops nothing: SetSelecting does. u may be nil.
func (l *VirtualList) SetSelectedKeys(keys []Key, u *gunim.UI) {
	clear(l.pickedKeys)
	for _, k := range keys {
		if l.holds(k) && l.pickable(k) {
			l.pickedKeys[k] = true
		}
	}
	u.Invalidate()
}

// SetSelecting starts selecting, with the rows picked as they are, as a program's own Select asks, or stops, letting
// every row go. It sends no intent. Without TouchSelect it does nothing. u may be nil.
func (l *VirtualList) SetSelecting(on bool, u *gunim.UI) {
	if on == l.selecting || on && !l.TouchSelect {
		return
	}
	l.selecting = on
	if !on {
		clear(l.pickedKeys)
		l.vrun, l.vtap, l.said = vlistRun{}, vlistTap{}, 0
	}
	u.Invalidate()
}

// SelectAll picks every row, and with TouchSelect starts selecting. It sends no intent. u may be nil.
func (l *VirtualList) SelectAll(u *gunim.UI) {
	if !l.TouchSelect {
		return
	}
	for _, k := range l.order {
		if l.pickable(k) {
			l.pickedKeys[k] = true
		}
	}
	l.selecting = true
	u.Invalidate()
}

// ClearSelection lets every row go, and stops selecting. It sends no intent. u may be nil.
func (l *VirtualList) ClearSelection(u *gunim.UI) {
	clear(l.pickedKeys)
	l.selecting, l.vrun, l.vtap, l.said = false, vlistRun{}, vlistTap{}, 0
	u.Invalidate()
}

// leavePicked lets the rows go that the list no longer holds, as keys taken away by SetKeys: a run picks them no more,
// and stops where it started on one. Where none picked is left, selecting ends, without OnSelecting, as the program
// took them.
func (l *VirtualList) leavePicked() {
	if len(l.pickedKeys) == 0 && !l.vrun.active {
		return
	}
	had := len(l.pickedKeys) > 0
	maps.DeleteFunc(l.pickedKeys, func(k Key, _ bool) bool { return !l.holds(k) })
	if l.vrun.active {
		maps.DeleteFunc(l.vrun.base, func(k Key, _ bool) bool { return !l.holds(k) })
		if !l.holds(l.vrun.from) {
			l.vrun = vlistRun{}
		}
	}
	if l.vtap.armed && !l.holds(l.vtap.key) {
		l.vtap = vlistTap{}
	}
	if had && len(l.pickedKeys) == 0 && l.selecting {
		l.selecting, l.vrun, l.said = false, vlistRun{}, 0
	}
}

// pickedNow tells OnSelect the rows picked, and a screen reader how many, after the user changed them; and stops
// selecting, telling OnSelecting, as the last one goes.
func (l *VirtualList) pickedNow(u *gunim.UI) {
	if l.OnSelect != nil {
		act(u, l, gunim.CueSelect, l.OnSelect, l.SelectedKeys())
	}
	sayCount(u, len(l.pickedKeys), &l.said)
	if len(l.pickedKeys) == 0 {
		l.stopSelecting(u)
	}
}

// startSelecting starts selecting, for the user, and tells OnSelecting.
func (l *VirtualList) startSelecting(u *gunim.UI) {
	if l.selecting {
		return
	}
	l.selecting, l.said = true, 0
	act(u, l, gunim.CueOpen, l.OnSelecting, true)
}

// stopSelecting stops selecting, for the user, and tells OnSelecting.
func (l *VirtualList) stopSelecting(u *gunim.UI) {
	if !l.selecting {
		return
	}
	l.selecting, l.vrun, l.vtap, l.said = false, vlistRun{}, vlistTap{}, 0
	act(u, l, gunim.CueClose, l.OnSelecting, false)
}

// back lets every row go and stops selecting, for Escape or a phone's Back, and reports whether there was anything to
// stop.
func (l *VirtualList) back(u *gunim.UI) bool {
	if !l.selecting && len(l.pickedKeys) == 0 {
		return false
	}
	had := len(l.pickedKeys) > 0
	clear(l.pickedKeys)
	if had && l.OnSelect != nil {
		act(u, l, gunim.CueSelect, l.OnSelect, []Key(nil))
	}
	l.stopSelecting(u)
	u.Invalidate()
	return true
}

// TakesEscape implements [gunim.EscapeTaker]: Escape stops selecting.
func (l *VirtualList) TakesEscape(*gunim.UI) bool { return l.selecting }

// rowKeyAt returns the key of the row drawn at p in the view that may be picked, leaving out a row leaving.
func (l *VirtualList) rowKeyAt(p geom.Point) (Key, bool) {
	k, ok := l.drawnAtPoint(p)
	if !ok || !l.pickable(k) {
		return "", false
	}
	return k, true
}

// pickable reports whether row k may be picked: a row the list holds, which Pickable, where set, allows.
func (l *VirtualList) pickable(k Key) bool {
	return !l.gone[k] && (l.Pickable == nil || l.Pickable(k))
}

// selectEvent takes what selecting by touch does with e, and reports whether it took it: a long press picks its row
// and starts selecting, a drag on from it picks the run, and while selecting a tap adds a row or takes it away, and
// Escape stops.
func (l *VirtualList) selectEvent(e input.Event, u *gunim.UI) bool {
	if !l.TouchSelect {
		return false
	}
	switch e := e.(type) {
	case input.PointerDown:
		if l.onStrip(e.Pos, e.Touch) || l.pinnedHit(e.Pos) {
			return false
		}
		k, ok := l.rowKeyAt(e.Pos)
		if !ok {
			return false
		}
		switch {
		case e.Button == input.ButtonSecondary && e.Touch:
			l.holdToSelect(k, u)
			return true
		case e.Button == input.ButtonPrimary && l.selecting:
			l.vtap = vlistTap{armed: true, key: k, at: e.Pos}
			return true
		}
	case input.PointerMove:
		if l.vrun.active {
			l.runTo(e.Pos, u)
			return true
		}
		if l.vtap.armed {
			if d := e.Pos.Sub(l.vtap.at); d.X*d.X+d.Y*d.Y > pickUp*pickUp*4 {
				// A finger that moves scrolls: the press adds nothing.
				l.vtap = vlistTap{}
			}
			return true
		}
	case input.PointerUp:
		if l.vrun.active {
			l.vrun = vlistRun{}
			u.Invalidate()
			return true
		}
		if l.vtap.armed {
			t := l.vtap
			l.vtap = vlistTap{}
			if k, ok := l.rowKeyAt(e.Pos); ok && k == t.key {
				l.toggle(k, u)
			}
			return true
		}
	case input.KeyPress:
		if e.Key == input.KeyEscape && l.selecting {
			return l.back(u)
		}
	}
	return false
}

// pinnedHit reports whether p is on the header held at the top, whose presses are its own.
func (l *VirtualList) pinnedHit(p geom.Point) bool {
	_, on := l.pinnedAt(p.Y)
	return on
}

// holdToSelect starts selecting for a long press on row k, picks it, and starts a run from it for the finger to drag.
func (l *VirtualList) holdToSelect(k Key, u *gunim.UI) {
	l.startSelecting(u)
	l.pickedKeys[k] = true
	l.vrun = vlistRun{active: true, from: k, base: maps.Clone(l.pickedKeys)}
	l.pickedNow(u)
	u.Invalidate()
}

// toggle adds row k to the rows picked, or takes it away.
func (l *VirtualList) toggle(k Key, u *gunim.UI) {
	if l.pickedKeys[k] {
		delete(l.pickedKeys, k)
	} else {
		l.pickedKeys[k] = true
	}
	l.pickedNow(u)
	u.Invalidate()
}

// runTo picks the rows from the one the long press was on to the one at p, in the view, with the rows picked as the
// run started. Over no row the run stays as it was.
func (l *VirtualList) runTo(p geom.Point, u *gunim.UI) {
	k, ok := l.rowKeyAt(p)
	if !ok {
		return
	}
	a, b := l.indexOf(l.vrun.from), l.indexOf(k)
	if a < 0 || b < 0 {
		return
	}
	clear(l.pickedKeys)
	maps.Copy(l.pickedKeys, l.vrun.base)
	for _, o := range l.order[min(a, b) : max(a, b)+1] {
		if l.pickable(o) {
			l.pickedKeys[o] = true
		}
	}
	l.pickedNow(u)
	u.Invalidate()
}

// ClaimsPointer implements [gunim.PointerClaimer]: the bar where it takes the pointer, and while selecting every row,
// over what the rows take themselves, so a tap adds a row rather than opening it.
func (l *VirtualList) ClaimsPointer(p geom.Point) bool {
	if l.scrolling.ClaimsPointer(p) {
		return true
	}
	if !l.selecting || l.pinnedHit(p) {
		return false
	}
	_, ok := l.rowKeyAt(p)
	return ok
}

// DragHeld implements [gunim.DragHolder]: the run of a long press held near the top or the bottom scrolls the list,
// and picks the rows that come.
func (l *VirtualList) DragHeld() bool { return l.vrun.active }

// gutter is how far the rows stand aside for their check boxes now: all the way while selecting, as the check boxes
// come and go on their spring.
func (l *VirtualList) gutter(th *theme.Live) float32 {
	if !l.TouchSelect {
		return 0
	}
	return (SelectCheckSize.Get(th) + 2*SelectCheckGap.Get(th)) * min(max(l.checksIn.Value(), 0), 1)
}

// layChecks carries the check boxes to whether the list is selecting, and holds the node that takes Back meanwhile.
func (l *VirtualList) layChecks(kids gunim.Children, f gunim.Frame) {
	if !l.TouchSelect && l.hook == nil {
		return
	}
	on := l.selecting && l.TouchSelect
	if l.checksIn.Target() != oneIf(on) {
		l.checksIn.Animate(oneIf(on), Quick.Get(f.Theme))
	}
	if !l.laidOut {
		l.checksIn.Jump(l.checksIn.Target())
	}
	if l.hook == nil && on {
		l.hook = &backHook{back: func(u *gunim.UI) bool { return l.selecting && l.back(u) }}
	}
	if l.hook != nil {
		holdHook(l.hook, on, kids)
	}
}

// paintPicked draws, for each row built in view, its check box in the room the rows stand aside for while selecting,
// ticked for a row picked, and the fill under a row picked.
func (l *VirtualList) paintPicked(p *paint.Painter, box geom.Size, offset float32, th *theme.Live) {
	shown := min(max(l.checksIn.Value(), 0), 1)
	if !l.TouchSelect || (shown <= 0.01 && len(l.pickedKeys) == 0) {
		return
	}
	look := rowCheckLook(th)
	ink := ListSelected.GetOr(th, rowSelectInk(th))
	s, gutter := SelectCheckSize.Get(th), l.gutter(th)
	radius := RowRadius.Get(th)
	for k, r := range l.live {
		if !l.pickable(k) {
			continue
		}
		top := r.y.Value() - offset
		h := r.height.Value()
		if h <= 0 {
			h = r.inner
		}
		if top > box.H || top+h < 0 {
			continue
		}
		on := float32(0)
		x, w := r.x, r.w
		if w <= 0 {
			x, w = 0, box.W
		}
		if l.pickedKeys[k] {
			on = 1
			p.RRect(geom.Rc(x, top, w, r.inner), radius, paint.Solid(ink))
		}
		if shown > 0.01 {
			mid := geom.Pt(x+gutter/2, top+r.inner/2)
			paintSelectCheck(p, geom.Rc(mid.X-s/2, mid.Y-s/2, s, s), shown*min(max(r.fade.Value(), 0), 1), on, look, th)
		}
	}
}
