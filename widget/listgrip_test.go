package widget

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// gripStage is a list of n rows, 40 high and 46 apart, with grips, in a Scroll 300 by 400.
type gripStage struct {
	w      *gunim.Window
	l      *List
	scroll *Scroll
	run    func(int)
}

func newGripStage(t *testing.T, n int) *gripStage {
	t.Helper()
	st := &gripStage{l: NewList()}
	st.l.OnReorder = func(keys []Key, u *gunim.UI) gunim.Intent { return reordered{keys} }
	st.l.Grips = true
	st.l.GripName = func(k Key) string { return "Move " + string(k) }
	st.scroll = NewScroll(st.l)
	st.w = gunimtest.New(t, geom.Sz(300, 400), nil)
	gunim.RegisterView(st.w, "l", func(shownItems) gunim.Node { return st.scroll },
		func(_ gunim.Node, s shownItems, u *gunim.UI) {
			Sync(st.l, u, s.Items, func(k Key) Key { return k },
				func(k Key) *block { return &block{key: k, h: 40} }, nil)
		})
	if err := st.w.Client().Mount(gunim.Root, "l", "l", shownItems{keys(n)}); err != nil {
		t.Fatal(err)
	}
	st.run = func(n int) {
		for range n {
			st.w.Frame(time.Second / 60)
		}
	}
	st.run(60)
	return st
}

// grip is the middle of row i's grip, and body a point of the row away from it, at the list's rest.
func (st *gripStage) grip(i int) geom.Point { return geom.Pt(300-22, float32(i)*46+20) }
func (st *gripStage) body(i int) geom.Point { return geom.Pt(100, float32(i)*46+20) }

// reorders returns the orders the list sent.
func reorders(w *gunim.Window) [][]Key {
	var out [][]Key
	for _, in := range sent(w) {
		if r, ok := in.(reordered); ok {
			out = append(out, r.Keys)
		}
	}
	return out
}

// A finger on a row's grip lifts the row at once and carries it: let go past two rows, the row lands there, the list
// sends the new order once, and the page scrolls none of it.
func TestAFingerOnTheGripMovesTheRow(t *testing.T) {
	st := newGripStage(t, 5)
	t0 := time.Now()
	from := st.grip(0)
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	if !st.l.drag.active {
		t.Fatal("a finger on the grip didn't lift the row")
	}
	for i := 1; i <= 9; i++ {
		st.w.Input(input.PointerMove{Pos: geom.Pt(from.X, from.Y+float32(i)*10), Touch: true, Time: t0.Add(time.Duration(i) * 30 * time.Millisecond)})
		st.run(1)
	}
	if y := st.l.rows["0"].y.Value(); y < 80 {
		t.Fatalf("the carried row stands at %v, want it under the finger, 90 down", y)
	}
	st.w.Input(input.PointerUp{Pos: geom.Pt(from.X, from.Y+90), Button: input.ButtonPrimary, Touch: true, Time: t0.Add(time.Second)})
	st.run(60)
	want := []Key{"1", "2", "0", "3", "4"}
	if !slices.Equal(st.l.Keys(), want) {
		t.Fatalf("order %v, want %v", st.l.Keys(), want)
	}
	if got := reorders(st.w); len(got) != 1 || !slices.Equal(got[0], want) {
		t.Fatalf("the list sent %v, want the new order once", got)
	}
	if off := st.scroll.offset.Value(); off != 0 {
		t.Fatalf("the page scrolled %v while the grip moved the row", off)
	}
}

// A finger on the rest of the row scrolls the page, as on any list: the order stays.
func TestAFingerOffTheGripScrollsThePage(t *testing.T) {
	st := newGripStage(t, 30)
	fingerDrag(st.w, st.run, st.body(6), st.body(1), 8, 160*time.Millisecond, 200*time.Millisecond)
	st.run(60)
	if off := st.scroll.offset.Value(); off < 100 {
		t.Fatalf("a finger's drag up on the rows scrolled the page %v", off)
	}
	if got := reorders(st.w); len(got) != 0 {
		t.Fatalf("a finger off the grip reordered the list: %v", got)
	}
	if !slices.Equal(st.l.Keys(), keys(30)) {
		t.Fatalf("order %v", st.l.Keys())
	}
}

// A drag by the grip that the system calls off, or that a second finger cuts short, puts the row back and sends
// nothing.
func TestAGripDragCalledOffPutsTheRowBack(t *testing.T) {
	st := newGripStage(t, 5)
	t0 := time.Now()
	from := st.grip(0)
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	for i := 1; i <= 9; i++ {
		st.w.Input(input.PointerMove{Pos: geom.Pt(from.X, from.Y+float32(i)*10), Touch: true, Time: t0.Add(time.Duration(i) * 30 * time.Millisecond)})
		st.run(1)
	}
	st.w.Input(input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: t0.Add(time.Second)})
	st.run(60)
	if !slices.Equal(st.l.Keys(), keys(5)) {
		t.Fatalf("order %v after the drag was called off", st.l.Keys())
	}
	if got := reorders(st.w); len(got) != 0 {
		t.Fatalf("a drag called off sent %v", got)
	}
	if y := st.l.rows["0"].y.Value(); y > 0.5 {
		t.Fatalf("the row stands at %v, want back at its place", y)
	}
}

// The mouse lifts a row by its grip at once too, with no slop to pass.
func TestTheMouseLiftsARowByItsGrip(t *testing.T) {
	st := newGripStage(t, 5)
	st.w.Input(input.PointerMove{Pos: st.grip(3)})
	st.w.Input(input.PointerDown{Pos: st.grip(3), Button: input.ButtonPrimary, Clicks: 1})
	st.run(1)
	if !st.l.drag.active {
		t.Fatal("a click on the grip didn't lift the row")
	}
	for y := st.grip(3).Y; y >= st.grip(0).Y; y -= 10 {
		st.w.Input(input.PointerMove{Pos: geom.Pt(st.grip(3).X, y)})
		st.run(1)
	}
	st.w.Input(input.PointerUp{Pos: st.grip(0), Button: input.ButtonPrimary})
	st.run(60)
	if want := []Key{"3", "0", "1", "2", "4"}; !slices.Equal(st.l.Keys(), want) {
		t.Fatalf("order %v, want %v", st.l.Keys(), want)
	}
}

// A row held by its grip near the foot of the page scrolls the page on, and lands among the rows it brought into
// view.
func TestARowHeldAtTheFootScrollsThePage(t *testing.T) {
	st := newGripStage(t, 30)
	t0 := time.Now()
	from := st.grip(1)
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	foot := geom.Pt(from.X, 395)
	for i := 1; i <= 10; i++ {
		y := from.Y + (foot.Y-from.Y)*float32(i)/10
		st.w.Input(input.PointerMove{Pos: geom.Pt(from.X, y), Touch: true, Time: t0.Add(time.Duration(i) * 20 * time.Millisecond)})
		st.run(1)
	}
	st.run(90)
	off := st.scroll.offset.Value()
	if off < 100 {
		t.Fatalf("held at the foot for a second and a half, the page scrolled %v", off)
	}
	st.w.Input(input.PointerUp{Pos: foot, Button: input.ButtonPrimary, Touch: true, Time: t0.Add(3 * time.Second)})
	st.run(60)
	at := slices.Index(st.l.Keys(), "1")
	if at < 8 {
		t.Fatalf("the row landed at %d, want among the rows the scroll brought, past 8 (order %v)", at, st.l.Keys())
	}
}

// A screen reader hears each grip as a button named by GripName, with Move up and Move down where the row can go so,
// and they move it a place.
func TestAScreenReaderMovesARowByItsGrip(t *testing.T) {
	st := newGripStage(t, 3)
	st.w.Offscreen().ListenForAccess()
	st.run(2)
	root := st.w.Offscreen().AccessTree().Root
	for i, want := range [][]string{{"Move down"}, {"Move up", "Move down"}, {"Move up"}} {
		g := find(root, access.RoleButton, fmt.Sprintf("Move %d", i))
		if g == nil {
			t.Fatalf("no grip named Move %d", i)
		}
		if !slices.Equal(g.Actions, want) {
			t.Fatalf("grip %d offers %v, want %v", i, g.Actions, want)
		}
	}
	g := find(root, access.RoleButton, "Move 0")
	st.w.Input(access.Request{ID: g.ID, Action: "Move down"})
	st.run(30)
	if want := []Key{"1", "0", "2"}; !slices.Equal(st.l.Keys(), want) {
		t.Fatalf("order %v, want %v", st.l.Keys(), want)
	}
	if got := reorders(st.w); len(got) != 1 {
		t.Fatalf("the list sent %v", got)
	}
}

// Row and RowOf give the item a row was built from, without its grip, and Sync's update reaches it.
func TestAGrippedRowIsStillItsItem(t *testing.T) {
	st := newGripStage(t, 3)
	if b, ok := RowOf[*block](st.l, "1"); !ok || b.key != "1" {
		t.Fatalf("RowOf gives %v, %v", b, ok)
	}
}

// A pointer that rests on the grip of a row in the zone at the foot of the page, a finger or the mouse, lifts the row
// and scrolls nothing: the page scrolls only once the row moved. Let go, the row stays where it was.
func TestAStillPointerOnAGripAtTheFootScrollsNothing(t *testing.T) {
	for _, touch := range []bool{true, false} {
		st := newGripStage(t, 30)
		at := st.grip(8)
		if !touch {
			st.w.Input(input.PointerMove{Pos: at})
		}
		st.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: touch, Time: time.Now()})
		st.run(60)
		if off := st.scroll.offset.Value(); off != 0 {
			t.Fatalf("touch %v: a pointer resting on the grip scrolled the page %v", touch, off)
		}
		st.w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: touch, Time: time.Now()})
		st.run(60)
		if !slices.Equal(st.l.Keys(), keys(30)) {
			t.Fatalf("touch %v: order %v after a pointer rested on the grip", touch, st.l.Keys())
		}
		if got := reorders(st.w); len(got) != 0 {
			t.Fatalf("touch %v: a resting pointer sent %v", touch, got)
		}
	}
}

// A row in the zone at the foot of the page, carried up by its grip but still in the zone, heads away from the foot:
// the page doesn't scroll down under it.
func TestARowCarriedUpInTheFootZoneScrollsNothing(t *testing.T) {
	st := newGripStage(t, 30)
	t0 := time.Now()
	from := st.grip(8)
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	up := geom.Pt(from.X, from.Y-12)
	st.w.Input(input.PointerMove{Pos: up, Touch: true, Time: t0.Add(50 * time.Millisecond)})
	st.run(60)
	if off := st.scroll.offset.Value(); off != 0 {
		t.Fatalf("a row carried up within the foot's zone scrolled the page down %v", off)
	}
	st.w.Input(input.PointerUp{Pos: up, Button: input.ButtonPrimary, Touch: true, Time: t0.Add(2 * time.Second)})
	st.run(60)
}
