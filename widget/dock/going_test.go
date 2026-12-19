package dock

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/widget"
)

// inkPane is a view that fills its place with a colour of its own, and
// counts the presses it gets.
type inkPane struct {
	fill    color.NRGBA
	presses int
}

func (p *inkPane) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Max
}
func (p *inkPane) Paint(pt *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	pt.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(p.fill))
}
func (p *inkPane) Handle(e input.Event, _ *gunim.UI) bool {
	if _, ok := e.(input.PointerDown); ok {
		p.presses++
	}
	return true
}

// turning shows a, b and c in one group, and returns the views, and a
// function that says how solid each is drawn, 0 where it is not.
func turning(t *testing.T) (d *Dock, w *gunim.Window, run func(int), panes map[string]*inkPane, ink func(id string) float32) {
	panes = map[string]*inkPane{}
	for i, id := range []string{"a", "b", "c"} {
		panes[id] = &inkPane{fill: color.NRGBA{R: uint8(10 + i), G: 200, B: 100, A: 255}}
	}
	d = NewDock(0)
	d.Content = func(item string) gunim.Node { return panes[item] }
	w, run, _ = stage(t, d, NewLayout(true, "a", "b", "c"))
	ink = func(id string) float32 {
		n, on := panes[id], float32(0)
		for _, op := range w.Offscreen().Ops() {
			if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == n.fill {
				on = 1
				if g := d.going[n]; g != nil {
					on = g.ink()
				} else if f := d.showing[id]; f != nil {
					on = f.on.Value()
				}
			}
		}
		return on
	}
	return d, w, run, panes, ink
}

// TestTheViewGoingFadesOutBeforeTheNextComesIn: never at full strength
// and then gone, and never both readable.
func TestTheViewGoingFadesOutBeforeTheNextComesIn(t *testing.T) {
	d, w, run, panes, ink := turning(t)
	run(30)
	click(w, run, tabAt(t, d, "b"), input.ButtonPrimary)
	if g := d.going[panes["a"]]; g == nil || g.to != -1 {
		t.Fatalf("a goes as %+v, want to the left, as b comes from the right", g)
	}
	last, partly, frames := float32(1), 0, 0
	for ink("a") > 0 {
		a, b := ink("a"), ink("b")
		if a > last {
			t.Errorf("a rose from %v to %v", last, a)
		}
		if a > 0.02 && a < 0.95 {
			partly++
		}
		if a > 0.2 && b > 0.2 {
			t.Errorf("a shows at %v and b at %v", a, b)
		}
		last = a
		frames++
		if frames > 30 {
			t.Fatal("a is still there half a second on")
		}
		run(1)
	}
	if partly < 2 {
		t.Errorf("a was faded on %d frames, so it went at once", partly)
	}
	run(30)
	if b := ink("b"); b < 0.99 {
		t.Errorf("b came to %v", b)
	}
	if len(d.going) != 0 {
		t.Errorf("%d views are still going", len(d.going))
	}
	onUIDock(t, w, run, func(u *gunim.UI) {
		if u.Holds(panes["a"]) {
			t.Error("a is still in the tree")
		}
	})
}

// TestAViewGoingTakesNoPress: the one coming does.
func TestAViewGoingTakesNoPress(t *testing.T) {
	d, w, run, panes, _ := turning(t)
	run(30)
	at := d.items["a"].Center()
	click(w, run, tabAt(t, d, "b"), input.ButtonPrimary)
	run(1)
	if d.going[panes["a"]] == nil {
		t.Fatal("a has gone already")
	}
	click(w, run, at, input.ButtonPrimary)
	if panes["a"].presses != 0 || panes["b"].presses != 1 {
		t.Errorf("a got %d presses and b %d, want 0 and 1", panes["a"].presses, panes["b"].presses)
	}
}

// TestAViewAskedForAgainTurnsWhereItIs: and quick picks leave only the
// last one standing.
func TestAViewAskedForAgainTurnsWhereItIs(t *testing.T) {
	d, w, run, panes, ink := turning(t)
	run(30)
	click(w, run, tabAt(t, d, "b"), input.ButtonPrimary)
	run(1)
	was := d.going[panes["a"]].on.Value()
	if was <= 0 || was >= 1 {
		t.Fatalf("a is at %v, want part way", was)
	}
	click(w, func(int) {}, tabAt(t, d, "a"), input.ButtonPrimary)
	run(1)
	if v := d.showing["a"].on.Value(); v < was-0.5 {
		t.Errorf("a jumped from %v to %v as it turned", was, v)
	}
	run(40)
	if a, b := ink("a"), ink("b"); a < 0.99 || b != 0 {
		t.Errorf("at rest a shows at %v and b at %v", a, b)
	}
	for _, id := range []string{"b", "c", "a", "c", "b"} {
		click(w, run, tabAt(t, d, id), input.ButtonPrimary)
	}
	run(40)
	if a, b, c := ink("a"), ink("b"), ink("c"); a != 0 || b < 0.99 || c != 0 {
		t.Errorf("after quick picks a shows at %v, b at %v and c at %v", a, b, c)
	}
}

// TestAClosedTabsViewFadesOut: its item gone from the layout too.
func TestAClosedTabsViewFadesOut(t *testing.T) {
	d, w, run, panes, ink := turning(t)
	run(30)
	onUIDock(t, w, run, func(u *gunim.UI) { d.SetLayout(NewLayout(true, "b", "c"), u) })
	run(2)
	if a := ink("a"); a <= 0 || a >= 1 {
		t.Errorf("closed, a shows at %v, want part way", a)
	}
	run(40)
	if a, b := ink("a"), ink("b"); a != 0 || b < 0.99 || d.going[panes["a"]] != nil {
		t.Errorf("at rest a shows at %v and b at %v", a, b)
	}
}

// slowPane holds a list whose own leaving takes longer than the fade.
type slowPane struct {
	inkPane
	out *anim.Float
}

func (p *slowPane) Transition(pr gunim.Presence, _ gunim.Frame) bool {
	if pr == gunim.Exiting {
		p.out.Animate(0, anim.Spring{Response: 2, Damping: 1})
	}
	return !p.out.Active()
}

// TestAViewSlowToLeaveIsNotDrawnOnceFaded: what moves inside it keeps it
// in the tree, unseen.
func TestAViewSlowToLeaveIsNotDrawnOnceFaded(t *testing.T) {
	a := &slowPane{inkPane: inkPane{fill: color.NRGBA{R: 1, G: 2, B: 3, A: 255}}, out: anim.NewFloat(1)}
	b := widget.NewLabel("b")
	d := NewDock(0)
	d.Content = func(item string) gunim.Node {
		if item == "a" {
			return a
		}
		return b
	}
	w, run, _ := stage(t, d, NewLayout(true, "a", "b"))
	run(30)
	click(w, run, tabAt(t, d, "b"), input.ButtonPrimary)
	run(30)
	for _, op := range w.Offscreen().Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == a.fill {
			t.Fatal("a is drawn half a second after it went")
		}
	}
	if v := d.showing["b"].on.Value(); v < 0.99 {
		t.Errorf("b waits at %v", v)
	}
}
