package widget

import (
	"maps"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// Selecting reports whether the list is selecting, as a long press with TouchSelect starts.
func (l *List) Selecting() bool { return l.selecting }

// SetSelecting starts selecting, with the rows picked as they are, as a program's own Select asks, or stops, letting
// every row go. It sends no intent. Once laid out the rows glide aside for their check boxes and back; before, they
// are there at once. Without TouchSelect and Multi it does nothing: a list that shows no check boxes doesn't select
// by them. Selecting started with none picked goes on until the user lets the last one they picked go. u may be nil.
func (l *List) SetSelecting(on bool, u *gunim.UI) {
	if on == l.selecting || on && !l.touchSelects() {
		return
	}
	l.selecting = on
	if !on {
		clear(l.picked)
		l.run, l.said = listRun{}, 0
	}
	l.notePicked()
	u.Invalidate()
}

// SelectAll picks every row, for a list with Multi, and with TouchSelect starts selecting. It sends no intent. u may
// be nil.
func (l *List) SelectAll(u *gunim.UI) {
	if !l.Multi {
		return
	}
	for _, k := range l.live() {
		l.picked[k] = true
	}
	if l.TouchSelect {
		l.selecting = true
	}
	l.notePicked()
	u.Invalidate()
}

// ClearSelection lets every row go, and stops selecting. It sends no intent. u may be nil.
func (l *List) ClearSelection(u *gunim.UI) {
	clear(l.picked)
	l.selecting, l.run, l.said = false, listRun{}, 0
	l.notePicked()
	u.Invalidate()
}

// touchSelects reports whether a finger selects the rows: with TouchSelect and Multi.
func (l *List) touchSelects() bool { return l.TouchSelect && l.Multi }

// tapRow acts for a press let go on row k where selecting by touch changes what it does, and reports whether it did:
// while selecting it adds the row or takes it away, and a finger's tap otherwise opens the row and picks nothing.
func (l *List) tapRow(k Key, u *gunim.UI) bool {
	if !l.touchSelects() {
		return false
	}
	switch {
	case l.selecting:
		mods := input.ModControl
		if l.drag.mods.Has(input.ModShift) {
			mods |= input.ModShift
		}
		// Taking the last one away ends selecting, in tellPicked.
		l.pick(k, mods, u)
	case l.drag.touch:
		if l.OnActivate != nil && !l.drag.again {
			act(u, l, gunim.CuePress, l.OnActivate, k)
		}
	default:
		return false
	}
	return true
}

// holdToSelect starts selecting for a long press on row k, picks it, and starts a run from it for the finger to drag.
func (l *List) holdToSelect(k Key, u *gunim.UI) {
	was := l.SelectedKeys()
	l.startSelecting(u)
	l.picked[k] = true
	l.anchor, l.cursor = k, k
	l.run = listRun{active: true, from: k, base: maps.Clone(l.picked)}
	l.tellPicked(was, u)
}

// runTo picks the rows from the one the long press was on to the one at y, in the list's space, with the rows picked
// as it started. Over no row the run stays as it was.
func (l *List) runTo(y float32, u *gunim.UI) {
	k, _, ok := l.rowAt(y)
	if !ok {
		return
	}
	keys := l.live()
	a, b := slices.Index(keys, l.run.from), slices.Index(keys, k)
	if a < 0 || b < 0 {
		return
	}
	was := l.SelectedKeys()
	clear(l.picked)
	maps.Copy(l.picked, l.run.base)
	for _, o := range keys[min(a, b) : max(a, b)+1] {
		l.picked[o] = true
	}
	l.cursor = k
	l.tellPicked(was, u)
}

// notePicked counts the rows picked as the program sets them, so that only rows that leave between layouts end
// selecting in leaveGone, and not what the program picked or cleared itself.
func (l *List) notePicked() { l.pickedWas = len(l.picked) }

// leaveGone lets the selection go of the rows the program took away, as a layout finds them leaving: a finger
// dragging a selection picks them no more, and stops where it started on one; and where no row picked is left,
// selecting ends, without OnSelecting, as the program took them.
func (l *List) leaveGone() {
	gone := func(k Key) bool { r, ok := l.rows[k]; return !ok || r.presence == gunim.Exiting }
	if l.run.active {
		maps.DeleteFunc(l.run.base, func(k Key, _ bool) bool { return gone(k) })
		if gone(l.run.from) {
			l.run = listRun{}
		}
	}
	n := 0
	for k := range l.picked {
		if !gone(k) {
			n++
		}
	}
	if l.selecting && l.pickedWas > 0 && n == 0 {
		l.selecting, l.run, l.said = false, listRun{}, 0
	}
	l.pickedWas = n
}

// startSelecting starts selecting, for the user, and tells OnSelecting.
func (l *List) startSelecting(u *gunim.UI) {
	if l.selecting {
		return
	}
	l.selecting, l.said = true, 0
	act(u, l, gunim.CueOpen, l.OnSelecting, true)
	u.Invalidate()
}

// stopSelecting stops selecting, for the user, and tells OnSelecting.
func (l *List) stopSelecting(u *gunim.UI) {
	if !l.selecting {
		return
	}
	l.selecting, l.run, l.said = false, listRun{}, 0
	act(u, l, gunim.CueClose, l.OnSelecting, false)
	u.Invalidate()
}

// back lets every row go and stops selecting, for Escape or a phone's Back, and reports whether there was anything to
// stop.
func (l *List) back(u *gunim.UI) bool {
	was := l.SelectedKeys()
	if len(was) == 0 && !l.selecting {
		return false
	}
	clear(l.picked)
	l.tellPicked(was, u)
	l.stopSelecting(u)
	return true
}

// gutter is how far the rows stand aside for their check boxes now: all the way while selecting, as the check boxes
// come and go on their spring.
func (l *List) gutter(th *theme.Live) float32 {
	if !l.TouchSelect {
		return 0
	}
	return (SelectCheckSize.Get(th) + 2*SelectCheckGap.Get(th)) * min(max(l.checksIn.Value(), 0), 1)
}

// layChecks carries the check boxes to whether the list is selecting, and holds the node that takes Back meanwhile.
func (l *List) layChecks(kids gunim.Children, f gunim.Frame) {
	if !l.TouchSelect && l.hook == nil {
		return
	}
	on := l.selecting && l.touchSelects()
	l.checksIn.Animate(oneIf(on), Quick.Get(f.Theme))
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

// paintChecks draws each row's check box in the room the rows stand aside for, while selecting: ticked for a row
// picked. Rows out of sight draw none.
func (l *List) paintChecks(p *paint.Painter, box geom.Size, th *theme.Live) {
	shown := min(max(l.checksIn.Value(), 0), 1)
	if !l.TouchSelect || shown <= 0.01 {
		return
	}
	look := rowCheckLook(th)
	s, gutter := SelectCheckSize.Get(th), l.gutter(th)
	seen, clipped := p.Visible()
	for _, k := range l.order {
		r, ok := l.rows[k]
		if _, laid := l.slots[k]; !ok || !laid || (k == l.drag.key && l.lift.Value() > 0.001) {
			continue
		}
		rect, _ := listRowRect(r, box.W)
		if clipped && (rect.Max.Y < seen.Min.Y || rect.Min.Y > seen.Max.Y) {
			continue
		}
		mid := geom.Pt(gutter/2, rect.Min.Y+rect.Size().H/2)
		at := geom.Rc(mid.X-s/2, mid.Y-s/2, s, s)
		paintSelectCheck(p, at, shown*min(max(r.fade.Value(), 0), 1), r.onValue(), look, th)
	}
}
