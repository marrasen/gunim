package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// listedBody is a dialog's body that lists its own fields for Tab, as a form does, in the order given.
type listedBody struct {
	child  gunim.Node
	fields []gunim.Node
}

func (b *listedBody) Children() []gunim.Node   { return []gunim.Node{b.child} }
func (b *listedBody) Focusables() []gunim.Node { return b.fields }

func (b *listedBody) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.Of(b.child)
	s := k.Layout(c)
	k.Place(geom.Point{})
	return s
}

func (b *listedBody) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.Of(b.child).Paint(p)
}

// Tab in a dialog passes by a field that takes no keyboard, as one in a fold that is shut, for the one after it:
// forward and back, on every press, the keyboard goes on along the fields and buttons. Before the fix, Tab tried
// the field in the fold on every press, and the keyboard stuck on the field before it.
func TestTabInADialogPassesAFieldThatTakesNoKeyboardBy(t *testing.T) {
	first, hidden, last := NewTextField(), NewTextField(), NewTextField()
	d := NewDialog("Rename")
	d.Body = &listedBody{child: Column(first, NewFold(hidden, false), last), fields: []gunim.Node{first, hidden, last}}
	w, run := stage(t, d)
	run(120)
	u := stageUI(t, w, run)
	if !u.Focus(first) {
		t.Fatal("the first field takes no keyboard")
	}
	run(1)
	order := append([]gunim.Node{first, last}, d.row()...)
	for _, forward := range []bool{true, false} {
		mods := input.Mods(0)
		if !forward {
			mods = input.ModShift
		}
		at := 0
		if !forward {
			at = len(order)
		}
		u.Focus(order[at%len(order)])
		run(1)
		for i := range 2 * len(order) {
			w.Input(input.KeyPress{Key: input.KeyTab, Mods: mods})
			w.Input(input.KeyRelease{Key: input.KeyTab, Mods: mods})
			run(1)
			if forward {
				at++
			} else {
				at--
			}
			want := order[(at%len(order)+len(order))%len(order)]
			if f := u.Focused(); f != want {
				t.Fatalf("forward %v, Tab %d: the keyboard is on %T %p, want %T %p", forward, i, f, f, want, want)
			}
			if u.HasFocus(hidden) {
				t.Fatalf("forward %v, Tab %d: the keyboard is in the shut fold", forward, i)
			}
		}
	}
}
