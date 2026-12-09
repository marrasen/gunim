package gallery

import (
	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
	"github.com/marrasen/gunim/widget"
)

// rowHeight is how tall each of the gallery's own rows is.
var rowHeight = theme.TextRow("gallery.row.height", 36)

// ownRows is a short list of rows the gallery draws itself, each a row of widgets: an icon, a name and a button that
// takes its own clicks. They look as gunim's lists do: widget.PaintRow lights the row under the pointer, and a
// widget.RowGlide glides the selection band, with its bar and the cursor's ring, to the row picked. A click picks a
// row, and Up and Down move the pick.
type ownRows struct {
	anim.Group
	rows   []gunim.Node
	hot    []*anim.Float
	pill   *widget.RowGlide
	focus  *anim.Float
	ring   *anim.Float
	under  int
	picked int
	h      float32
	// focused is whether the list has the keyboard, and keyed whether it shows a ring for it.
	focused, keyed, laid bool
}

// ownRowsCard lays out a card holding the gallery's own rows.
func ownRowsCard() *widget.Card { return widget.NewCard(newOwnRows()) }

// newOwnRows returns the gallery's own rows, the first picked.
func newOwnRows() *ownRows {
	o := &ownRows{pill: widget.NewRowGlide(), focus: anim.NewFloat(0), ring: anim.NewFloat(0), under: -1}
	o.Add(o.pill, o.focus, o.ring)
	for _, r := range []struct {
		ic   *icon.Icon
		name string
	}{{icon.SquareTerminal, "build: go test ./..."}, {icon.Server, "relay.example.com"}, {icon.Laptop, "This laptop"},
		{icon.HardDrive, "Backups"}} {
		label := widget.NewLabel(r.name)
		pin := widget.NewIconButton(icon.Pin, "Pin "+r.name)
		row := widget.Row(widget.NewIcon(r.ic, ""), label, pin).Grow(label, 1)
		row.Cross = widget.CrossCenter
		o.rows = append(o.rows, &ownRow{list: o, at: len(o.rows), name: r.name, child: row})
		hot := anim.NewFloat(0)
		o.hot = append(o.hot, hot)
		o.Add(hot)
	}
	return o
}

// Children implements [gunim.Composite].
func (o *ownRows) Children() []gunim.Node { return o.rows }

// Focusable implements [gunim.Focusable].
func (o *ownRows) Focusable() bool { return true }

// Access implements [gunim.Accessible]: a list, its rows reading through their own widgets.
func (o *ownRows) Access() access.Info { return access.Info{Role: access.RoleList, Name: "Own rows"} }

// Layout implements [gunim.Node]: the rows one under the other, each laid out RowInset in from the band's sides.
func (o *ownRows) Layout(c gunim.Constraints, f gunim.Frame, kids gunim.Children) geom.Size {
	th := f.Theme
	o.h = rowHeight.Get(th)
	pad := 2 * widget.RowInset.Get(th)
	w := c.Max.W
	for i := range o.rows {
		k := kids.At(i)
		s := k.Layout(gunim.Constraints{Min: geom.Sz(max(w-2*pad, 0), 0), Max: geom.Sz(max(w-2*pad, 0), o.h)})
		k.Place(geom.Pt(pad, float32(i)*o.h+(o.h-s.H)/2))
	}
	o.pill.Pick(o.picked, float32(o.picked)*o.h, o.h, th)
	quick := widget.Quick.Get(th)
	aim := func(s *anim.Float, on bool) {
		to := float32(0)
		if on {
			to = 1
		}
		if !o.laid {
			s.Jump(to)
		} else if s.Target() != to {
			s.Animate(to, quick)
		}
	}
	for i, s := range o.hot {
		aim(s, i == o.under)
	}
	aim(o.focus, o.focused)
	aim(o.ring, o.focused && o.keyed)
	o.laid = true
	return c.Constrain(geom.Sz(w, float32(len(o.rows))*o.h))
}

// Paint implements [gunim.Node]: the hover under each row the pointer is on or has just left, the band on the row
// picked, then the rows' widgets.
func (o *ownRows) Paint(p *paint.Painter, f gunim.Frame, box geom.Size, kids gunim.Children) {
	th := f.Theme
	func() {
		// The hover only fades, so it stays on whole pixels.
		defer p.Still()()
		for i, s := range o.hot {
			if v := s.Value(); v > 0.01 {
				widget.PaintRow(p, widget.RowBand(box.W, float32(i)*o.h, o.h, th), widget.RowLook{Hover: v}, th)
			}
		}
	}()
	o.pill.Paint(p, box.W, 0, widget.RowLook{Select: 1, Focus: o.focus.Value(), Cursor: o.ring.Value(), Bar: 1}, th)
	for k := range kids.All {
		k.Paint(p)
	}
}

// Handle implements [gunim.Handler].
func (o *ownRows) Handle(e input.Event, u *gunim.UI) bool {
	switch e := e.(type) {
	case input.PointerEnter:
		o.point(e.Pos, u)
	case input.PointerMove:
		o.point(e.Pos, u)
	case input.PointerLeave:
		o.under = -1
		u.Invalidate()
	case input.PointerDown:
		if i := o.rowAt(e.Pos); i >= 0 {
			o.pick(i, u)
		}
		u.Focus(o)
	case input.KeyPress:
		switch e.Key {
		case input.KeyUp:
			o.pick(o.picked-1, u)
		case input.KeyDown:
			o.pick(o.picked+1, u)
		default:
			return false
		}
	case input.FocusGained:
		o.focused = true
		u.Invalidate()
	case input.FocusLost:
		o.focused, o.keyed = false, false
		u.Invalidate()
	case input.FocusRing:
		o.keyed = e.On
		u.Invalidate()
	default:
		return false
	}
	return true
}

// point lights the row under the pointer at pos.
func (o *ownRows) point(pos geom.Point, u *gunim.UI) {
	if i := o.rowAt(pos); i != o.under {
		o.under = i
		u.Invalidate()
	}
}

// rowAt is the row at pos, or -1 for none.
func (o *ownRows) rowAt(pos geom.Point) int {
	if o.h <= 0 || pos.Y < 0 {
		return -1
	}
	if i := int(pos.Y / o.h); i < len(o.rows) {
		return i
	}
	return -1
}

// pick moves the pick to row i, kept among the rows.
func (o *ownRows) pick(i int, u *gunim.UI) {
	if i = min(max(i, 0), len(o.rows)-1); i != o.picked {
		o.picked = i
		// The glide starts with the key or the click, on the next frame's step.
		o.pill.Pick(i, float32(i)*o.h, o.h, u.Theme())
		u.Invalidate()
	}
}

// ownRow is one of the gallery's own rows: its widgets, read to a screen reader as an item of the list, selected
// while picked.
type ownRow struct {
	list  *ownRows
	at    int
	name  string
	child gunim.Node
}

// Children implements [gunim.Composite].
func (r *ownRow) Children() []gunim.Node { return []gunim.Node{r.child} }

// Layout implements [gunim.Node]: the row's widgets, in the room it is given.
func (r *ownRow) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	s := k.Layout(c)
	k.Place(geom.Point{})
	return s
}

// Paint implements [gunim.Node].
func (r *ownRow) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// Access implements [gunim.Accessible]: an item of the list, selected while picked.
func (r *ownRow) Access() access.Info {
	info := access.Info{Role: access.RoleListItem, Name: r.name}
	if r.list.picked == r.at {
		info.State |= access.StateSelected
	}
	return info
}
