package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/input"
)

// The selection never holds a tile the grid doesn't: SetLen, Reorder and Rebuild under a finger dragging a selection
// end the drag, and the finger moving on afterwards selects nothing more. SetLen keeps what is still inside, Reorder
// lets the selection go and stops selecting, and Rebuild keeps it.
func TestATileGridsItemsChangingUnderADragEndIt(t *testing.T) {
	for _, c := range []struct {
		name   string
		change func(g *TileGrid, u *gunim.UI)
		n      int
		want   [][2]int
		still  bool
	}{
		{"SetLen", func(g *TileGrid, u *gunim.UI) { g.SetLen(5, u) }, 5, nil, false},
		{"SetLen keeping some", func(g *TileGrid, u *gunim.UI) { g.SetLen(12, u) }, 12, [][2]int{{10, 12}}, true},
		{"Reorder", func(g *TileGrid, u *gunim.UI) { g.Reorder([]int{3, 2, 1, 0, -1}, u) }, 5, nil, false},
		{"Rebuild", func(g *TileGrid, u *gunim.UI) { g.Rebuild(u) }, 40, [][2]int{{10, 14}}, true},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, w, run := touchTiles(t, 40)
			holdFinger(w, run, tileAt(10))
			moveFinger(w, run, tileAt(13))
			do(t, w, func(u *gunim.UI) { c.change(g, u) })
			run(1)
			moveFinger(w, run, tileAt(2))
			moveFinger(w, run, tileAt(1))
			sel, _ := g.Selected()
			if g.Len() != c.n || !slices.Equal(sel, c.want) {
				t.Fatalf("after %s and the finger moving on, the grid holds %d and selected %v, want %d and %v", c.name,
					g.Len(), sel, c.n, c.want)
			}
			for _, r := range sel {
				if r[1] > g.Len() {
					t.Fatalf("the grid selected %v of %d tiles", sel, g.Len())
				}
			}
			if g.DragHeld() || g.Selecting() != c.still {
				t.Fatalf("after %s the drag holds %v and the grid is selecting %v, want no drag and %v", c.name,
					g.DragHeld(), g.Selecting(), c.still)
			}
			liftFinger(w, run, tileAt(1))
			if sel2, _ := g.Selected(); !slices.Equal(sel2, sel) {
				t.Fatalf("the finger lifting changed the selection from %v to %v", sel, sel2)
			}
		})
	}
}

// Selecting ends however the user lets the last tile go: a tap, a Ctrl click or Ctrl+Space.
func TestTheLastTileLetGoAnyWayEndsSelecting(t *testing.T) {
	for _, c := range []struct {
		name string
		drop func(g *TileGrid, w *gunim.Window, run func(int))
	}{
		{"tap", func(_ *TileGrid, w *gunim.Window, run func(int)) {
			w.Input(input.PointerDown{Pos: tileAt(3), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
			run(2)
			liftFinger(w, run, tileAt(3))
		}},
		{"Ctrl click", func(_ *TileGrid, w *gunim.Window, run func(int)) {
			press(w, tileAt(3), 1, input.ModControl)
			run(1)
		}},
		{"Ctrl+Space", func(g *TileGrid, w *gunim.Window, run func(int)) {
			do(t, w, func(u *gunim.UI) { u.Focus(g) })
			run(1)
			w.Input(input.KeyPress{Key: input.KeySpace, Mods: input.ModControl, Time: time.Now()})
			run(1)
		}},
	} {
		t.Run(c.name, func(t *testing.T) {
			g, w, run := touchTiles(t, 40)
			holdFinger(w, run, tileAt(3))
			liftFinger(w, run, tileAt(3))
			sent(w)
			c.drop(g, w, run)
			if sel, _ := g.Selected(); len(sel) != 0 || g.Selecting() || !slices.Contains(sent(w), gunim.Intent(selectingNow{false})) {
				t.Fatalf("with the last tile let go by a %s, the grid selects %v and is selecting %v", c.name, sel, g.Selecting())
			}
		})
	}
	// Started by the program with none selected, selecting goes on until the user lets go of one they selected.
	g, w, run := touchTiles(t, 40)
	do(t, w, func(u *gunim.UI) { g.SetSelecting(true, u) })
	run(1)
	if !g.Selecting() {
		t.Fatal("SetSelecting(true) with none selected did not start selecting")
	}
	press(w, tileAt(4), 1, input.ModControl)
	press(w, tileAt(4), 1, input.ModControl)
	run(1)
	if g.Selecting() {
		t.Fatal("selecting went on after the user let go of the one they selected")
	}
}

// Without TouchSelect, SetSelecting(true) does nothing, in a grid and in a list.
func TestSetSelectingWithoutTouchSelectDoesNothing(t *testing.T) {
	g, w, run := tileStage(t, 40)
	do(t, w, func(u *gunim.UI) { g.SetSelecting(true, u) })
	run(5)
	if g.Selecting() || g.TakesEscape(nil) || g.hook != nil {
		t.Fatal("SetSelecting(true) without TouchSelect started selecting a grid")
	}
	l := NewList()
	l.Multi = true
	l.SetSelecting(true, nil)
	if l.Selecting() {
		t.Fatal("SetSelecting(true) without TouchSelect started selecting a list")
	}
}

// A list's rows taken away under a finger dragging a selection leave it: a row gone is never picked again, the drag
// ends where the row it started on goes, and selecting ends where no row picked is left. The last row let go by the
// keys ends selecting too.
func TestAListsRowsGoingUnderADragLeaveTheSelection(t *testing.T) {
	l, _, w, run := touchList(t, 100)
	k := keys(100)
	build := func(k Key) *llRow { return &llRow{key: k} }
	holdFinger(w, run, rowAtY(2))
	moveFinger(w, run, rowAtY(5))
	// Rows 3 and 4 go; the drag goes on from row 2.
	left := slices.Concat(k[:3], k[5:])
	do(t, w, func(u *gunim.UI) { Sync(l, u, left, func(k Key) Key { return k }, build, nil) })
	run(20)
	moveFinger(w, run, rowAtY(1))
	moveFinger(w, run, rowAtY(3))
	if got := l.SelectedKeys(); !slices.Equal(got, []Key{k[2], k[5]}) || l.picked[k[3]] || l.picked[k[4]] {
		t.Fatalf("with rows 3 and 4 gone, the drag picked %v", got)
	}
	// Row 2, where the drag started, goes: the drag ends.
	left = slices.Concat(k[:2], k[5:])
	do(t, w, func(u *gunim.UI) { Sync(l, u, left, func(k Key) Key { return k }, build, nil) })
	run(20)
	if l.DragHeld() {
		t.Fatalf("the row the drag started on went, and the drag holds on: run %+v drag %+v", l.run, l.drag)
	}
	moveFinger(w, run, rowAtY(8))
	liftFinger(w, run, rowAtY(8))
	if got := l.SelectedKeys(); !slices.Equal(got, []Key{k[5]}) {
		t.Fatalf("after the drag's row went, the list picked %v, want only %v", got, k[5])
	}
	// The last one goes with the program: selecting ends.
	left = slices.Concat(k[:2], k[6:])
	do(t, w, func(u *gunim.UI) { Sync(l, u, left, func(k Key) Key { return k }, build, nil) })
	run(20)
	if l.Selecting() {
		t.Fatal("every row picked went, and the list is still selecting")
	}

	// Picked again and let go with Ctrl+Space, the last row ends selecting.
	holdFinger(w, run, rowAtY(1))
	liftFinger(w, run, rowAtY(1))
	do(t, w, func(u *gunim.UI) { u.Focus(l) })
	run(1)
	sent(w)
	w.Input(input.KeyPress{Key: input.KeySpace, Mods: input.ModControl, Time: time.Now()})
	run(1)
	if len(l.SelectedKeys()) != 0 || l.Selecting() || !slices.Contains(sent(w), gunim.Intent(selectingNow{false})) {
		t.Fatalf("Ctrl+Space let go of the last row, and the list picks %v and is selecting %v", l.SelectedKeys(), l.Selecting())
	}
}

// A program that lets every item go and starts selecting afresh in one update, as a Select button does, is left
// selecting, in a list and in a grid, after clearing by the setter of the selection or by ClearSelection.
func TestSelectingStartedAfreshInOneUpdateHolds(t *testing.T) {
	for _, byClear := range []bool{false, true} {
		l, _, w, run := touchList(t, 20)
		k := keys(20)
		do(t, w, func(u *gunim.UI) { l.SetSelectedKeys([]Key{k[1], k[2]}, u); l.SetSelecting(true, u) })
		run(3)
		do(t, w, func(u *gunim.UI) {
			if byClear {
				l.ClearSelection(u)
			} else {
				l.SetSelectedKeys(nil, u)
			}
			l.SetSelecting(true, u)
		})
		run(3)
		if !l.Selecting() {
			t.Fatalf("clear %v: SetSelecting(true) after letting every row go was undone in a list", byClear)
		}

		g, gw, grun := touchTiles(t, 40)
		do(t, gw, func(u *gunim.UI) { g.SetSelected([][2]int{{1, 3}}, 1, u); g.SetSelecting(true, u) })
		grun(3)
		do(t, gw, func(u *gunim.UI) {
			if byClear {
				g.ClearSelection(u)
			} else {
				g.SetSelected(nil, -1, u)
			}
			g.SetSelecting(true, u)
		})
		grun(3)
		if !g.Selecting() {
			t.Fatalf("clear %v: SetSelecting(true) after letting every tile go was undone in a grid", byClear)
		}
	}
	// Without SetSelecting after it, letting every row go ends selecting at once.
	l, _, w, run := touchList(t, 20)
	do(t, w, func(u *gunim.UI) { l.SetSelectedKeys([]Key{keys(20)[1]}, u); l.SetSelecting(true, u) })
	run(3)
	do(t, w, func(u *gunim.UI) { l.SetSelectedKeys(nil, u) })
	run(3)
	if l.Selecting() {
		t.Fatal("every row let go by the program, the list is still selecting")
	}
}
