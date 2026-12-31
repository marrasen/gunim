package widget

import (
	"slices"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The tokens of the grips of a [List] with Grips.
var (
	// ListGripWidth is the room a row's grip takes at its end, a finger's width, and its least height.
	ListGripWidth = theme.Length("list.grip.width", 44)
	// ListMoveUp and ListMoveDown name a screen reader's actions on a grip, which move its row a place.
	ListMoveUp   = theme.Choice("list.move.up", "Move up")
	ListMoveDown = theme.Choice("list.move.down", "Move down")
)

// gripped is a row's item with its grip at its end, in a [List] with Grips.
type gripped struct {
	item gunim.Node
	grip *listGrip
}

// Children implements [gunim.Composite].
func (g *gripped) Children() []gunim.Node { return []gunim.Node{g.item, g.grip} }

// Layout implements [gunim.Node]: the item takes the width the grip leaves, and the grip the row's whole height at
// its end.
func (g *gripped) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	w := ListGripWidth.Get(f.Theme)
	item, grip := kids.At(0), kids.At(1)
	in := item.Layout(gunim.Constraints{Min: geom.Sz(max(c.Min.W-w, 0), c.Min.H), Max: geom.Sz(max(c.Max.W-w, 0), c.Max.H)})
	h := max(in.H, min(w, c.Max.H))
	item.Place(geom.Pt(0, (h-in.H)/2))
	grip.Layout(gunim.Tight(geom.Sz(w, h)))
	grip.Place(geom.Pt(in.W, 0))
	return c.Constrain(geom.Sz(in.W+w, h))
}

// Paint implements [gunim.Node].
func (g *gripped) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
	kids.At(1).Paint(p)
}

// listGrip is a row's grip: a finger or the mouse that presses it lifts the row at once, and a screen reader moves the
// row a place with its actions.
type listGrip struct {
	l   *List
	key Key
	// live is the window's live theme, kept from Layout for Access, which has no frame.
	live *theme.Live
}

// Layout implements [gunim.Node].
func (g *listGrip) Layout(c gunim.Constraints, f gunim.Frame, _ gunim.Children) geom.Size {
	g.live = f.Theme
	return c.Max
}

// Paint implements [gunim.Node]: the grip's dots, centred.
func (g *listGrip) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, _ gunim.Children) {
	s := IconSize.Get(f.Theme)
	drawIcon(p, f.Theme, icon.GripVertical, geom.Rc((box.W-s)/2, (box.H-s)/2, s, s), ButtonIconInk.Get(f.Theme), 1)
}

// Handle implements [gunim.Handler]: a press notes that it fell on the grip, and goes on to the list, which lifts the
// row.
func (g *listGrip) Handle(e input.Event, _ *gunim.UI) bool {
	if d, ok := e.(input.PointerDown); ok && d.Button == input.ButtonPrimary {
		g.l.gripKey = g.key
	}
	return false
}

// Access implements [gunim.Accessible]: a button named as the list's GripName says, with Move up and Move down
// where the row can move so.
func (g *listGrip) Access() access.Info {
	name := ""
	if g.l.GripName != nil {
		name = g.l.GripName(g.key)
	}
	info := access.Info{Role: access.RoleButton, Name: name}
	if g.l.OnReorder == nil || !g.l.movable(g.key) {
		return info
	}
	if g.l.canMove(g.key, false) {
		info.Actions = append(info.Actions, ListMoveUp.Get(g.live))
	}
	if g.l.canMove(g.key, true) {
		info.Actions = append(info.Actions, ListMoveDown.Get(g.live))
	}
	return info
}

// AccessAct implements [gunim.AccessActor]: Move up and Move down move the row a place, as Alt and an arrow key do.
func (g *listGrip) AccessAct(r access.Request, u *gunim.UI) bool {
	if g.l.OnReorder == nil {
		return false
	}
	switch r.Action {
	case ListMoveUp.Get(u.Theme()):
		return g.l.moveKey(g.key, false, u)
	case ListMoveDown.Get(u.Theme()):
		return g.l.moveKey(g.key, true, u)
	}
	return false
}

// canMove says row k can move a place down, or up, within its group.
func (l *List) canMove(k Key, down bool) bool {
	at := slices.Index(l.order, k)
	if at < 0 {
		return false
	}
	if l.ReorderGroup == nil {
		// One group: any row but the first moves up, and any but the last down, with no copy of the order.
		if down {
			return at < len(l.order)-1
		}
		return at > 0
	}
	rest := slices.Delete(slices.Clone(l.order), at, at+1)
	to := at - 1
	if down {
		to = at + 1
	}
	if to < 0 || to > len(rest) {
		return false
	}
	return !slices.Equal(l.keepInGroup(rest, k, to), l.order)
}

// DragsTouch implements [gunim.TouchDragger]: a finger that pressed a row's grip drags the row, and scrolls nothing.
func (l *List) DragsTouch() bool { return l.drag.active && l.drag.touch && l.drag.grip }

// liftAtOnce lifts the row the press just went to, as a press on its grip does.
func (l *List) liftAtOnce(u *gunim.UI) {
	l.drag.active, l.drag.grip, l.landNew = true, true, true
	l.lift.Animate(1, Quick.Get(u.Theme()))
}
