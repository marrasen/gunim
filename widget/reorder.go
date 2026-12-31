package widget

import (
	"image/color"
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The tokens of a row lifted to be dragged in a [List].
var (
	// ReorderLift fills the lifted row, so the rows it passes stay hidden under it. Unset, it is a surface raised
	// from [Background]: with 8% of [Ink] mixed in on a dark ground, and with 70% of white on a light one.
	// ReorderLiftEdge is the 1 px line inside its edge; unset, it is [Background] with 16% of [Ink].
	ReorderLift     = theme.Color("reorder.lift", color.NRGBA{R: 0x27, G: 0x29, B: 0x2f, A: 0xff})
	ReorderLiftEdge = theme.Color("reorder.lift.edge", color.NRGBA{R: 0x38, G: 0x3a, B: 0x40, A: 0xff})
	// ReorderShadow is the shadow under the lifted row, ReorderShadowBlur wide and ReorderShadowDrop below it.
	ReorderShadow     = theme.Color("reorder.shadow", color.NRGBA{A: 0x66})
	ReorderShadowBlur = theme.Length("reorder.shadow.blur", 20)
	ReorderShadowDrop = theme.Length("reorder.shadow.drop", 6)
	// ReorderSlot outlines the place the lifted row lands in, 1 px wide. Unset, it is [Background] with 12% of
	// [Ink].
	ReorderSlot = theme.Color("reorder.slot", color.NRGBA{R: 0x30, G: 0x32, B: 0x38, A: 0xff})
)

// raisedFill is [ReorderLift] where th sets it, and else a surface raised from [Background]: lighter than it on a
// dark ground and on a light one alike.
func raisedFill(th *theme.Live) color.NRGBA {
	return fieldColor(ReorderLift, th, func(th *theme.Live) color.NRGBA {
		bg := Background.Get(th)
		if luma(bg) > 0.5 {
			return anim.Mix(anim.ColorCodec, bg, color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: bg.A}, 0.7)
		}
		return anim.Mix(anim.ColorCodec, bg, Ink.Get(th), 0.08)
	})
}

// luma is how light c is, from 0 for black to 1 for white, by the eye's weights.
func luma(c color.NRGBA) float32 {
	return (0.299*float32(c.R) + 0.587*float32(c.G) + 0.114*float32(c.B)) / 255
}

// groundMix returns t where th sets it, and else [Background] with share of [Ink] mixed in: a surface or a line made
// from the theme's own ground and ink.
func groundMix(t theme.Token[color.NRGBA], th *theme.Live, share float32) color.NRGBA {
	return fieldColor(t, th, func(th *theme.Live) color.NRGBA {
		return anim.Mix(anim.ColorCodec, Background.Get(th), Ink.Get(th), share)
	})
}

// reorder is a row the pointer holds in a [List].
type reorder struct {
	// key is the row. pressed is set from the press, and active once
	// the pointer has moved far enough to pick the row up.
	key     Key
	pressed bool
	active  bool
	// from is where the press was, grab how far below the row's top,
	// and y where the row's top is now, all in the list's space.
	from, grab, y float32
	// again is set for a press that goes on a double or triple click,
	// and mods holds the keys held with the press.
	again bool
	mods  input.Mods
	// touch says a finger pressed, and grip that the press fell on the row's grip, which lifted it at once.
	touch, grip bool
	// moved says the pointer has gone pickUp from the press, and at is where it is now, in the list's space: a row
	// lifted by its grip scrolls the views round it only once it moved, toward where it went.
	moved bool
	at    float32
}

// pickUp is how far the pointer moves before it picks a row up, so a
// click stays a click.
const pickUp = 4

// Handle implements [gunim.Handler]. With OnReorder set, a press on a row
// that nothing inside the row takes, and a move of a few pixels, picks
// the row up: it lifts, follows the pointer, and the other rows spring
// aside to open a gap where it would land. Letting go drops it into the
// gap and runs OnReorder with the new order. With OnActivate set, a press let go
// on the row it began on without picking it up is a click, unless
// ClickOnce is set and the press goes on a double click. A press puts
// the keys' cursor on its row.
func (l *List) Handle(e input.Event, u *gunim.UI) bool {
	if l.OnReorder == nil && l.OnActivate == nil && !l.Multi {
		return false
	}
	th := u.Theme()
	switch e := e.(type) {
	case input.KeyPress:
		return l.key(e, u)
	case input.FocusGained:
		l.keyed.Animate(1, Quick.Get(th))
		l.enter(e, u)
		return true
	case input.FocusLost:
		l.keyed.Animate(0, Quick.Get(th))
		l.walk.Animate(0, Settle.Get(th))
		return true
	case input.FocusRing:
		l.whole = e.On && !e.Grouped
		l.ring.Animate(ringTo(e), RingFade.Get(th))
		u.Invalidate()
		return true
	case input.PointerDown:
		if e.Button == input.ButtonSecondary && e.Touch && l.touchSelects() {
			k, _, ok := l.rowAt(e.Pos.Y)
			if !ok {
				return false
			}
			l.holdToSelect(k, u)
			break
		}
		if e.Button != input.ButtonPrimary {
			return false
		}
		grip := l.gripKey
		l.gripKey = ""
		k, top, ok := l.rowAt(e.Pos.Y)
		if !ok {
			return false
		}
		l.drag = reorder{key: k, pressed: true, from: e.Pos.Y, grab: e.Pos.Y - top, y: top, again: e.Clicks > 1, mods: e.Mods,
			touch: e.Touch, at: e.Pos.Y}
		l.cursor = k
		l.walk.Animate(0, Settle.Get(th))
		if grip == k && l.OnReorder != nil && l.movable(k) {
			l.liftAtOnce(u)
		}
	case input.PointerMove:
		if l.run.active {
			l.runTo(e.Pos.Y, u)
			break
		}
		if !l.drag.pressed {
			return false
		}
		l.drag.at = e.Pos.Y
		if abs32(e.Pos.Y-l.drag.from) >= pickUp {
			l.drag.moved = true
		}
		if l.OnReorder != nil && !l.drag.active && abs32(e.Pos.Y-l.drag.from) >= pickUp && l.movable(l.drag.key) {
			l.drag.active, l.landNew = true, true
			l.lift.Animate(1, Quick.Get(th))
		}
		if l.drag.active {
			l.drag.y = e.Pos.Y - l.drag.grab
		}
	case input.PointerUp:
		if l.run.active && e.Button == input.ButtonSecondary {
			l.run = listRun{}
			break
		}
		if !l.drag.pressed {
			return false
		}
		if l.drag.active && e.Pos == input.Away {
			// Called off, not let go: the row goes back where it was.
			l.letGo(u)
			break
		}
		once := l.ClickOnce && l.drag.again
		if k, _, ok := l.rowAt(e.Pos.Y); ok && !l.drag.active && k == l.drag.key && !l.tapRow(k, u) {
			picking := l.drag.mods.Has(input.ModControl) || l.drag.mods.Has(input.ModShift)
			if l.Multi {
				l.pick(k, l.drag.mods, u)
			}
			if picking && l.touchSelects() && len(l.picked) > 0 {
				l.startSelecting(u)
			}
			if l.OnActivate != nil && !once && (!l.Multi || !picking) {
				act(u, l, gunim.CuePress, l.OnActivate, k)
			}
		}
		l.drop(u)
	default:
		return false
	}
	u.Invalidate()
	return true
}

// DragHeld implements [gunim.DragHolder]: a row held up by the pointer
// scrolls the views around the list when it nears their edges, once
// the pointer moved it. A row its grip lifted at once, under a pointer
// that rests, scrolls nothing.
func (l *List) DragHeld() bool { return l.drag.active && l.drag.moved || l.run.active }

// DragAim implements [gunim.DragAimer]: a carried row scrolls the views
// round it only toward where the pointer took it from the press.
func (l *List) DragAim() geom.Point {
	if !l.drag.active {
		return geom.Point{}
	}
	return geom.Pt(0, l.drag.at-l.drag.from)
}

// drop ends a drag, into the gap, and tells the application of the new
// order. The row springs into its place from where it was let go.
func (l *List) drop(u *gunim.UI) {
	if l.drag.active {
		next := l.dropOrder()
		if !slices.Equal(next, l.order) {
			l.order = next
			l.arrange(u)
			send(u, l, l.OnReorder(slices.Clone(next), u))
		}
		l.lift.Animate(0, Settle.Get(u.Theme()))
	}
	l.drag.pressed, l.drag.active = false, false
}

// letGo ends the pointer's hold on a row that left the list, with no drop: the order stays as Sync left it, and
// the row, if lifted, settles as it goes.
func (l *List) letGo(u *gunim.UI) {
	if l.drag.active {
		l.lift.Animate(0, Settle.Get(u.Theme()))
	}
	l.drag.pressed, l.drag.active = false, false
}

// rowAt returns the row drawn at y in the list's space, and its top there. A row springing to a new place is found
// where it is drawn now, and where two cross, the one drawn over the other.
func (l *List) rowAt(y float32) (Key, float32, bool) {
	var key Key
	var top float32
	found := false
	for _, k := range l.order {
		r, ok := l.rows[k]
		s, laid := l.slots[k]
		if !ok || !laid || r.presence == gunim.Exiting {
			continue
		}
		if at := r.y.Value(); y >= at && y < at+s[1] {
			key, top, found = k, at, true
		}
	}
	return key, top, found
}

// movable reports whether row k can be moved: with ReorderGroup set,
// only a row in a group.
func (l *List) movable(k Key) bool {
	return l.ReorderGroup == nil || l.ReorderGroup(k) != ""
}

// keepInGroup puts k, taken out of rest, back at at, or as near it as
// its group lets: within the run of the rows of its group.
func (l *List) keepInGroup(rest []Key, k Key, at int) []Key {
	if l.ReorderGroup != nil {
		g := l.ReorderGroup(k)
		lo, hi := -1, -1
		for i, o := range rest {
			if l.ReorderGroup(o) == g {
				if lo < 0 {
					lo = i
				}
				hi = i + 1
			}
		}
		if lo < 0 {
			// Alone in its group: it stays where it was.
			return slices.Clone(l.order)
		}
		at = min(max(at, lo), hi)
	}
	return slices.Insert(slices.Clone(rest), at, k)
}

// moveRow moves the cursor's row a place down, or up, within its group,
// and tells the application, as Alt and an arrow key do.
func (l *List) moveRow(down bool, u *gunim.UI) bool { return l.moveKey(l.cursor, down, u) }

// moveKey moves row k a place down, or up, within its group, and tells the application.
func (l *List) moveKey(k Key, down bool, u *gunim.UI) bool {
	at := slices.Index(l.order, k)
	if at < 0 || !l.movable(k) {
		return false
	}
	rest := slices.Delete(slices.Clone(l.order), at, at+1)
	to := at - 1
	if down {
		to = at + 1
	}
	if to < 0 || to > len(rest) {
		return true
	}
	next := l.keepInGroup(rest, k, to)
	if slices.Equal(next, l.order) {
		return true
	}
	l.order = next
	l.arrange(u)
	act(u, l, gunim.CueTick, l.OnReorder, slices.Clone(next))
	u.Invalidate()
	return true
}

// dropOrder returns the order a drop now would leave: the dragged row
// taken out and put back where its middle falls among the others, kept
// among the rows of its group.
func (l *List) dropOrder() []Key {
	k := l.drag.key
	h := l.slots[k][1]
	middle := l.drag.y + h/2
	out := make([]Key, 0, len(l.order))
	placed := false
	y := float32(0)
	for _, o := range l.order {
		if o == k {
			continue
		}
		oh := l.slots[o][1]
		// The row lands in the nearest slot: before o while its middle is nearer where it would be there than
		// after o.
		if !placed && middle <= y+h/2+(oh+l.spacing)/2 {
			out = append(out, k)
			placed = true
		}
		out = append(out, o)
		y += oh + l.spacing
	}
	if !placed {
		out = append(out, k)
	}
	if l.ReorderGroup == nil {
		return out
	}
	at := slices.Index(out, k)
	return l.keepInGroup(slices.Delete(out, at, at+1), k, at)
}

// paintLifted draws a lifted row on a body of its own, with an edge and a shadow, all faded in as it rises and out
// as it lands.
func (l *List) paintLifted(p *paint.Painter, f gunim.Frame, _ geom.Size, kid gunim.Child) {
	th := f.Theme
	t := min(max(l.lift.Value(), 0), 1)
	r := l.rows[l.drag.key]
	box := geom.Rc(0, r.y.Value(), kid.Size().W, kid.Size().H)
	radius := RowRadius.Get(th)
	op := paint.RRectOp{Rect: box, Radius: radius, Fill: paint.Solid(paint.Faded(raisedFill(th), t)),
		Shadow: paint.Shadow{Offset: geom.Pt(0, ReorderShadowDrop.Get(th)*t), Blur: ReorderShadowBlur.Get(th) * t,
			Color: paint.Faded(ReorderShadow.Get(th), t), Outside: true}}
	if edge := paint.Faded(groundMix(ReorderLiftEdge, th, 0.16), t); edge.A > 0 {
		op.Inset[0] = paint.Shadow{Spread: 1, Color: edge}
	}
	p.DrawRRect(op)
	if on := r.onValue(); on > 0.001 {
		p.RRect(box, radius, paint.Solid(paint.Faded(l.selectInk(th), on)))
		paintSelectEdge(p, box, radius, on, th)
		paintRowMark(p, box, on, th)
	}
	kid.Paint(p)
}

// paintSlot outlines the place a lifted row lands in, as it lifts and while it settles there.
func (l *List) paintSlot(p *paint.Painter, th *theme.Live) {
	t := min(max(l.lift.Value(), 0), 1)
	c := paint.Faded(groundMix(ReorderSlot, th, 0.12), t)
	if c.A == 0 {
		return
	}
	p.RRectStroke(l.land.Value().Inset(geom.Uniform(0.5)), max(RowRadius.Get(th)-0.5, 0), paint.Fill{},
		paint.Stroke{Width: 1, Color: c})
}
