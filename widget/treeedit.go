package widget

import (
	"strings"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// treeEdit is the field over the row of a [Tree] being renamed. It fades in over the row's text, which fades out
// under it, keeps to the row as that moves and scrolls, and fades out where it was as the rename ends.
type treeEdit struct {
	t     *Tree
	key   Key
	was   string
	field *TextField
	shown *anim.Float
	// top is where the field last stood with the rows. A row that moves in the order stands at its new place at once,
	// growing in: slip is how far the field has still to glide there, and moved says the rows changed since the last
	// layout.
	top   float32
	slip  *anim.Float
	moved bool
	// at is where the field stands in the tree, kept while its row is not built, and h its height with the words of a
	// problem.
	at geom.Rect
	// tried says Enter was pressed on a name with a problem, which shows from then on.
	tried, done bool
	// left says a layout has asked for the field, done with, to leave the window.
	left bool
}

// Rename opens a field over key's text to change it in place, with all of it selected, as a double click and F2 do.
// It reports whether it did: not for a row the tree has not, one whose item does not Rename, or a tree with no
// OnRename. The row is scrolled into view and takes the cursor.
func (t *Tree) Rename(key Key, u *gunim.UI) bool {
	i := seek(t.keys, key, t.at)
	if u == nil || i < 0 || t.OnRename == nil || !t.item(key).Renames {
		return false
	}
	if t.edit != nil {
		if t.edit.key == key {
			return true
		}
		t.edit.finish(true, u)
		if t.edit != nil {
			// Its callback started a rename, which stands.
			return t.edit.key == key
		}
		// Its callback may have changed the rows.
		if i = seek(t.keys, key, t.at); i < 0 {
			return false
		}
	}
	t.move(i, u)
	t.tip.Handle(input.PointerLeave{}, u, t, "")
	e := &treeEdit{t: t, key: key, was: t.item(key).Text, field: NewTextField(), shown: anim.NewFloat(0), slip: anim.NewFloat(0)}
	e.field.SetText(e.was, nil)
	e.field.Select(0, len([]rune(e.was)))
	e.field.Height = TreeRowHeight
	e.field.Face = t.item(key).Face
	e.field.Keys = e.keys
	e.field.OnChange = func(string, *gunim.UI) gunim.Intent {
		if e.tried {
			e.field.Problem = e.problem()
		}
		return nil
	}
	e.field.OnCommit = func(_ string, u *gunim.UI) gunim.Intent {
		e.commit(u)
		return nil
	}
	e.field.onLost = func(u *gunim.UI) { u.After(0, e.lost) }
	t.edit = e
	u.Insert(t, e)
	u.Focus(e.field)
	u.Invalidate()
	return true
}

// Renaming returns the row being renamed, or "".
func (t *Tree) Renaming() Key {
	if t.edit == nil {
		return ""
	}
	return t.edit.key
}

// settleRename ends a rename as a press elsewhere does, keeping a name with no problem.
func (t *Tree) settleRename(u *gunim.UI) {
	if t.edit != nil {
		t.edit.finish(true, u)
	}
}

// end takes the field away, the keyboard going back to the tree where the field had it.
func (e *treeEdit) end(u *gunim.UI) {
	if e.t.edit == e {
		e.t.edit = nil
	}
	e.done = true
	if u == nil {
		// The next layout has the field leave.
		return
	}
	e.leave(u)
}

// leave takes the field out of the window, and gives the keyboard back to the tree where the field has it.
func (e *treeEdit) leave(u *gunim.UI) {
	if u.HasFocus(e.field) {
		u.Focus(e.t)
	}
	u.Remove(e)
	u.Invalidate()
}

// problem says what is wrong with the name typed, or "".
func (e *treeEdit) problem() string {
	if e.t.CheckName == nil {
		return ""
	}
	return e.t.CheckName(e.key, e.name())
}

func (e *treeEdit) name() string { return strings.TrimSpace(e.field.Text()) }

// commit keeps the name typed, or shows what is wrong with it.
func (e *treeEdit) commit(u *gunim.UI) {
	if why := e.problem(); why != "" {
		e.tried, e.field.Problem = true, why
		e.field.Flash()
		// The row comes into view with the words under it.
		e.t.list.RevealKey(e.key, u)
		u.Announce(why)
		u.Invalidate()
		return
	}
	e.finish(true, u)
}

// finish ends the rename, with the name typed where keep says so and it has no problem, and else with the text as it
// was.
func (e *treeEdit) finish(keep bool, u *gunim.UI) {
	if e.done {
		return
	}
	t, name := e.t, e.name()
	keep = keep && name != "" && e.problem() == ""
	e.end(u)
	switch {
	case keep && t.OnRename != nil:
		send(u, t, t.OnRename(e.key, name, u))
	case !keep && t.OnRenameCancel != nil:
		send(u, t, t.OnRenameCancel(e.key, u))
	}
}

// keys takes the keys that end a rename from the field.
func (e *treeEdit) keys(k input.KeyPress, u *gunim.UI) bool {
	switch {
	case e.done:
		e.leave(u)
		return e.t.Handle(k, u)
	case k.Key == input.KeyEscape:
		e.finish(false, u)
		return true
	case k.Key == input.KeyTab:
		// The name is kept, and Tab moves on from the tree.
		e.finish(true, u)
		return false
	case k.Key == input.KeyF10 && k.Mods == input.ModShift, k.Key == input.KeyF2, k.Key == input.KeyUp, k.Key == input.KeyDown, k.Key == input.KeyPageUp, k.Key == input.KeyPageDown:
		// One line has no use for them: the tree's cursor stays on the row, and its menu stays shut.
		return true
	}
	return false
}

// TakesEscape implements [gunim.EscapeTaker]: Escape, and a phone's Back, give the rename up.
func (e *treeEdit) TakesEscape(*gunim.UI) bool { return !e.done }

// AccessName implements [gunim.AccessNamer]: the field is called by the row it renames.
func (e *treeEdit) AccessName(gunim.Node) string { return strings.TrimSpace("Rename " + e.was) }

// Handle implements [gunim.Handler]: the wheel over the field scrolls the rows, as it does beside it.
func (e *treeEdit) Handle(ev input.Event, u *gunim.UI) bool {
	switch ev.(type) {
	case input.Scroll, input.ScrollEnd:
		return e.t.list.Handle(ev, u)
	}
	return false
}

// Children implements [gunim.Composite].
func (e *treeEdit) Children() []gunim.Node { return []gunim.Node{e.field} }

// lost ends the rename as the keyboard leaves the field for another part of the window, keeping a name with no
// problem. Another window taking the keyboard leaves the field open.
func (e *treeEdit) lost(u *gunim.UI) {
	switch {
	case u.HasFocus(e.field):
	case e.done:
		u.Remove(e)
	default:
		e.finish(true, u)
	}
}

// Step implements [gunim.Animator].
func (e *treeEdit) Step(dt time.Duration) bool {
	shown := e.shown.Step(dt)
	return e.slip.Step(dt) || shown
}

// Transition implements [gunim.Transitioner]: the field fades in and out.
func (e *treeEdit) Transition(p gunim.Presence, f gunim.Frame) bool {
	to := float32(1)
	if p == gunim.Exiting || e.done {
		to = 0
	}
	if e.shown.Target() != to {
		e.shown.Animate(to, Quick.Get(f.Theme))
	}
	return !e.shown.Active()
}

// lay places the field over its row's text, in a tree of size own.
func (e *treeEdit) lay(kid gunim.Child, own geom.Size, f gunim.Frame) {
	th := f.Theme
	if e.done && !e.left {
		e.left = true
		if e.shown.Target() != 0 {
			e.shown.Animate(0, Quick.Get(th))
		}
		if u := f.UI(); u != nil {
			u.After(0, e.leave)
		}
	}
	top, laid := e.top, e.at != (geom.Rect{})
	if y, _, ok := e.t.list.drawnNear(e.key, e.t.at); ok && (!e.done || !laid) {
		if laid && e.moved && e.t.list.moving(e.key) {
			// From where it stood to the row's new place.
			e.slip.Jump(e.top - y)
			e.slip.Animate(0, Quick.Get(th))
		}
		e.moved = false
		top = y + e.slip.Value()
	}
	e.top = top
	band := RowBand(own.W, 0, TreeRowHeight.Get(th), th)
	it := e.t.item(e.key)
	least := band.Min.X
	x := band.Min.X + TreePadding.Get(th) + e.t.depthOf(e.key, it)*TreeIndent.Get(th) + TreeChevron.Get(th) + TreeIconGap.Get(th)/2
	if it.Icon != nil || it.Branch {
		x += IconSize.Get(th) + TreeIconGap.Get(th)
		least = x - TreeIconGap.Get(th)/2
	}
	// The field's text stands where the row's does, or as near as the field clears the row's icon.
	x = max(x-FieldPadding.Get(th), least)
	if e.done && laid {
		x = e.at.Min.X
	}
	w := max(band.Max.X-x, 0)
	s := kid.Layout(gunim.Constraints{Max: geom.Sz(w, own.H)})
	e.at = geom.Rect{Min: geom.Pt(x, top), Max: geom.Pt(x+s.W, top+s.H)}
	// The words of a problem under the last row in view push the field up.
	if over := min(e.at.Max.Y-own.H, e.field.trouble.below()); over > 0 {
		e.at.Min.Y -= over
		e.at.Max.Y -= over
	}
	kid.Place(e.at.Min)
}

// Layout implements [gunim.Node].
func (e *treeEdit) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	s := k.Layout(c)
	k.Place(geom.Point{})
	return s
}

// Paint implements [gunim.Node]: the field on a ground of its own, so the rows under it do not show through.
func (e *treeEdit) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	t := min(max(e.shown.Value(), 0), 1)
	if t <= 0.001 {
		return
	}
	defer p.Layer(paint.LayerOpts{Bounds: geom.Rect{Max: box.Point()}.Inset(geom.Uniform(-4)), Opacity: t})()
	p.RRect(geom.Rect{Max: box.Point()}, FieldRadius.Get(f.Theme), paint.Solid(Background.Get(f.Theme)))
	kids.At(0).Paint(p)
}
