package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// partsBlock is a block h tall, as wide as it is given, that reads as a group of two parts, its top and bottom halves.
type partsBlock struct{ h float32 }

func (b *partsBlock) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return geom.Sz(c.Max.W, b.h)
}

func (b *partsBlock) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

func (b *partsBlock) Access() access.Info {
	return access.Info{Role: access.RoleGroup, Name: "Halves", Parts: []access.Info{
		{Role: access.RoleButton, Name: "Top half", Bounds: geom.Rc(0, 0, 100, b.h/2), Actions: []string{access.ActionPress}},
		{Role: access.RoleButton, Name: "Bottom half", Bounds: geom.Rc(0, b.h/2, 100, b.h/2),
			Actions: []string{access.ActionPress}},
	}}
}

// A node's Bounds are cut to what shows, and Whole keeps its whole box, in the window's space: for a button half past
// a view's foot, for a part half past it, and for a button hidden whole; where nothing is cut, the two are one.
func TestANodesWholeBoxStandsBesideWhatShows(t *testing.T) {
	// A button 36 tall that ends past the views' foot at 320, and two
	// parts 40 tall, the second ending past it.
	buttons := NewScroll(Column(
		NewButton("Shown"),
		&wideRow{pressRow{block: block{h: 254}, presses: new(int)}},
		NewButton("Half out"),
		&wideRow{pressRow{block: block{h: 400}, presses: new(int)}},
		NewButton("Hidden"),
	))
	parts := NewScroll(Column(
		&wideRow{pressRow{block: block{h: 260}, presses: new(int)}},
		&partsBlock{h: 80},
		&wideRow{pressRow{block: block{h: 400}, presses: new(int)}},
	))
	for _, c := range []struct {
		view gunim.Node
		role access.Role
		name string
		// cut says the clips hide part of it, not all, and whole how tall it is.
		cut   bool
		whole float32
	}{
		{buttons, access.RoleButton, "Shown", false, 36},
		{buttons, access.RoleButton, "Half out", true, 36},
		{buttons, access.RoleButton, "Hidden", false, 36},
		{parts, access.RoleGroup, "Halves", true, 80},
		{parts, access.RoleButton, "Top half", false, 40},
		{parts, access.RoleButton, "Bottom half", true, 40},
	} {
		w, run := stage(t, &frame{child: c.view, size: geom.Sz(300, 320)})
		run(2)
		n := find(w.Access().Root, c.role, c.name)
		if n == nil {
			t.Fatalf("no %q in the tree", c.name)
		}
		switch {
		case n.Whole.Size().H != c.whole:
			t.Fatalf("%q is %v whole, want %v tall", c.name, n.Whole, c.whole)
		case c.cut && (n.Bounds.Max.Y != 320 || n.Whole.Max.Y <= 320 || n.Whole.Min != n.Bounds.Min):
			t.Fatalf("%q half past the view's foot shows at %v and is whole at %v; want it cut at 320 and whole "+
				"past it", c.name, n.Bounds, n.Whole)
		case !c.cut && n.Bounds != n.Whole:
			t.Fatalf("%q is not cut, yet shows at %v and is whole at %v", c.name, n.Bounds, n.Whole)
		case c.name == "Hidden" && n.Whole.Min.Y < 320:
			t.Fatalf("setup: the hidden button stands at %v, in view", n.Whole)
		}
	}
}
