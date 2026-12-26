package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

type selectingNow struct{ On bool }

// holdFinger lands a finger at p and holds it there for half a second, past a long press.
func holdFinger(w *gunim.Window, run func(int), p geom.Point) {
	w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	run(30)
}

// moveFinger moves a finger held down to p.
func moveFinger(w *gunim.Window, run func(int), p geom.Point) {
	w.Input(input.PointerMove{Pos: p, Touch: true, Time: time.Now()})
	run(1)
}

// liftFinger lifts a finger at p.
func liftFinger(w *gunim.Window, run func(int), p geom.Point) {
	w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	run(1)
}

func touchTiles(t *testing.T, n int) (g *TileGrid, w *gunim.Window, run func(int)) {
	t.Helper()
	g, w, run = tileStage(t, n)
	g.TouchSelect = true
	g.OnSelecting = func(on bool, u *gunim.UI) gunim.Intent { return selectingNow{on} }
	return g, w, run
}

func TestALongPressOnATileStartsSelectingAndATapOpensOne(t *testing.T) {
	g, w, run := touchTiles(t, 40)
	tapAt := func(p geom.Point) {
		w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
		run(2)
		liftFinger(w, run, p)
	}
	tapAt(tileAt(2))
	if got := sent(w); !slices.Contains(got, gunim.Intent(tileOpened{2})) || g.IsSelected(2) {
		t.Fatalf("a tap sent %v and selected %v, want tile 2 opened and none selected", got, g.IsSelected(2))
	}
	holdFinger(w, run, tileAt(5))
	got := sent(w)
	if !g.Selecting() || !g.IsSelected(5) || !slices.Contains(got, gunim.Intent(selectingNow{true})) {
		t.Fatalf("a long press left selecting %v, tile 5 selected %v, and sent %v", g.Selecting(), g.IsSelected(5), got)
	}
	liftFinger(w, run, tileAt(5))
	tapAt(tileAt(6))
	tapAt(tileAt(9))
	if sel, _ := g.Selected(); !slices.Equal(sel, [][2]int{{5, 7}, {9, 10}}) {
		t.Fatalf("taps while selecting selected %v, want 5, 6 and 9", sel)
	}
	if got := sent(w); slices.ContainsFunc(got, func(in gunim.Intent) bool { _, ok := in.(tileOpened); return ok }) {
		t.Fatalf("a tap while selecting opened a tile: %v", got)
	}
	for _, i := range []int{5, 6, 9} {
		tapAt(tileAt(i))
	}
	if g.Selecting() || !slices.Contains(sent(w), gunim.Intent(selectingNow{false})) {
		t.Fatal("taking the last tile away left the grid selecting")
	}
}

// A drag on from a long press selects the run of tiles to the finger, on every move, back as well as on, and held
// near the grid's foot it scrolls the grid and selects on with it.
func TestADragFromALongPressSelectsARunAndScrollsAtTheEdge(t *testing.T) {
	g, w, run := touchTiles(t, 400)
	holdFinger(w, run, tileAt(1))
	for _, c := range []struct {
		to   int
		want [][2]int
	}{
		{2, [][2]int{{1, 3}}}, {6, [][2]int{{1, 7}}}, {9, [][2]int{{1, 10}}}, {4, [][2]int{{1, 5}}}, {0, [][2]int{{0, 2}}},
	} {
		moveFinger(w, run, tileAt(c.to))
		if sel, _ := g.Selected(); !slices.Equal(sel, c.want) {
			t.Fatalf("dragged to tile %d, the grid selected %v, want %v", c.to, sel, c.want)
		}
	}
	// Held in the zone at the foot, the grid scrolls on its own, and the run grows with it.
	foot := geom.Pt(tileAt(3).X, 290)
	moveFinger(w, run, foot)
	at := g.offset.Value()
	last := 0
	for range 60 {
		run(1)
		sel, _ := g.Selected()
		if len(sel) != 1 || sel[0][0] != 1 || sel[0][1] < last {
			t.Fatalf("while the grid scrolls the run is %v, after reaching %d", sel, last)
		}
		last = sel[0][1]
	}
	if g.offset.Value() <= at+100 || last < 30 {
		t.Fatalf("held at the foot the grid scrolled from %.0f to %.0f and selected up to %d", at, g.offset.Value(), last)
	}
	w.Input(input.PointerUp{Pos: foot, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	run(1)
	moved := g.offset.Value()
	run(10)
	if g.offset.Value() != moved || g.DragHeld() {
		t.Fatal("the grid went on scrolling after the finger lifted")
	}
}

// Back and Escape stop selecting with nothing selected, and a screen reader hears the count as it changes.
func TestBackStopsSelectingTilesAndTheCountIsSaid(t *testing.T) {
	g := NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.TouchSelect = true
	g.SetLen(40, nil)
	w, _, run := backStage(t, &frame{child: g, size: geom.Sz(400, 300)})
	off := w.Offscreen()
	if !off.BackLeaves() {
		t.Fatal("a grid not selecting keeps Back")
	}
	holdFinger(w, run, tileAt(0))
	moveFinger(w, run, tileAt(2))
	liftFinger(w, run, tileAt(2))
	if got := off.Announced(); !slices.Contains(got, "3 selected") {
		t.Fatalf("a screen reader heard %q, want 3 selected", got)
	}
	if off.BackLeaves() {
		t.Fatal("Back leaves the program while the grid is selecting")
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(2)
	if sel, _ := g.Selected(); g.Selecting() || len(sel) != 0 {
		t.Fatalf("after Back the grid is selecting %v with %v", g.Selecting(), sel)
	}
	run(30)
	if !off.BackLeaves() {
		t.Fatal("after selecting, Back is not the program's again")
	}
	if g.Built() == 0 || g.hook == nil {
		t.Fatal("the grid has no tiles")
	}
}

// With the mouse, the check box shows on the tile under the pointer, and a click on it starts selecting; a click
// elsewhere on the tile selects it alone, as without TouchSelect.
func TestTheMouseStartsSelectingFromATilesCheckBox(t *testing.T) {
	g, w, run := touchTiles(t, 40)
	mid := tileAt(1)
	w.Input(input.PointerMove{Pos: mid, Time: time.Now()})
	run(20)
	if c := g.live[1]; c == nil || c.checkShown() < 0.9 {
		t.Fatal("the check box does not show on the tile under the pointer")
	}
	press(w, mid, 1, 0)
	run(1)
	if g.Selecting() || !g.IsSelected(1) {
		t.Fatalf("a click on a tile left selecting %v, want the tile selected alone", g.Selecting())
	}
	r := g.checkRect(5, g.TileRect(5), g.th)
	w.Input(input.PointerMove{Pos: r.Center(), Time: time.Now()})
	run(2)
	press(w, r.Center(), 1, 0)
	run(1)
	if !g.Selecting() || !g.IsSelected(5) || !g.IsSelected(1) {
		t.Fatalf("a click on a check box left selecting %v, 1 %v and 5 %v", g.Selecting(), g.IsSelected(1), g.IsSelected(5))
	}
	press(w, tileAt(1), 1, 0)
	run(1)
	if g.IsSelected(1) || !g.IsSelected(5) {
		t.Fatal("a click while selecting did not take tile 1 away alone")
	}
	w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
	run(1)
	if g.Selecting() || g.IsSelected(5) {
		t.Fatal("Escape left the grid selecting")
	}
}

// Without TouchSelect a long press selects the tile and goes on to what holds the grid, as a right click does, and a
// tap selects, as before.
func TestATileGridWithoutTouchSelectWorksAsBefore(t *testing.T) {
	g, w, run := tileStage(t, 40)
	holdFinger(w, run, tileAt(3))
	liftFinger(w, run, tileAt(3))
	if g.Selecting() || !g.IsSelected(3) {
		t.Fatalf("a long press left selecting %v, tile 3 selected %v", g.Selecting(), g.IsSelected(3))
	}
	w.Input(input.PointerDown{Pos: tileAt(6), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	run(2)
	liftFinger(w, run, tileAt(6))
	if !g.IsSelected(6) || slices.Contains(sent(w), gunim.Intent(tileOpened{6})) {
		t.Fatal("a tap did not select its tile alone")
	}
}

type rowOpened struct{ K Key }

type rowsPicked struct{ Keys []Key }

// touchList puts a list of n rows 30 tall, 36 apart, with TouchSelect, in a scroll 300 by 400.
func touchList(t *testing.T, n int) (l *List, s *Scroll, w *gunim.Window, run func(int)) {
	t.Helper()
	l = NewList()
	l.Multi, l.TouchSelect = true, true
	l.OnActivate = func(k Key, _ *gunim.UI) gunim.Intent { return rowOpened{k} }
	l.OnSelect = func(keys []Key, _ *gunim.UI) gunim.Intent { return rowsPicked{keys} }
	l.OnSelecting = func(on bool, _ *gunim.UI) gunim.Intent { return selectingNow{on} }
	Sync(l, nil, keys(n), func(k Key) Key { return k }, func(k Key) *llRow { return &llRow{key: k} }, nil)
	s = NewScroll(l)
	w, run = stage(t, &frame{child: s, size: geom.Sz(300, 400)})
	run(2)
	return l, s, w, run
}

// rowAtY is the middle of row i on screen, with the list at its top.
func rowAtY(i int) geom.Point { return geom.Pt(150, float32(i)*36+15) }

func TestAListSelectsByTouch(t *testing.T) {
	l, s, w, run := touchList(t, 100)
	k := keys(100)
	tapAt := func(p geom.Point) {
		w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
		run(2)
		liftFinger(w, run, p)
	}
	tapAt(rowAtY(2))
	if got := sent(w); !slices.Contains(got, gunim.Intent(rowOpened{k[2]})) || len(l.SelectedKeys()) != 0 {
		t.Fatalf("a tap sent %v and picked %v, want row 2 opened and none picked", got, l.SelectedKeys())
	}
	holdFinger(w, run, rowAtY(1))
	if !l.Selecting() || !slices.Equal(l.SelectedKeys(), k[1:2]) {
		t.Fatalf("a long press left selecting %v with %v", l.Selecting(), l.SelectedKeys())
	}
	moveFinger(w, run, rowAtY(4))
	moveFinger(w, run, rowAtY(3))
	if !slices.Equal(l.SelectedKeys(), k[1:4]) {
		t.Fatalf("a drag from row 1 to row 3 picked %v", l.SelectedKeys())
	}
	// Held at the foot, the scroll round the list scrolls, and the run grows with it.
	moveFinger(w, run, geom.Pt(150, 395))
	run(60)
	if s.Offset() < 100 || len(l.SelectedKeys()) < 12 {
		t.Fatalf("held at the foot the scroll went to %.0f and the run holds %d rows", s.Offset(), len(l.SelectedKeys()))
	}
	w.Input(input.PointerUp{Pos: geom.Pt(150, 395), Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	run(30)
	// The rows stand aside for their check boxes, and each draws one.
	if r, ok := l.rows[k[1]]; !ok || l.gutter(theme.NewLive(Dark())) < 30 || r.adv == 0 {
		t.Fatal("the rows did not stand aside for their check boxes")
	}
	picked := len(l.SelectedKeys())
	s.ScrollTo(0, Quick.Default())
	run(60)
	tapAt(rowAtY(1))
	if l.Selecting() == false || len(l.SelectedKeys()) != picked-1 || slices.Contains(l.SelectedKeys(), k[1]) {
		t.Fatalf("a tap while selecting left %v", l.SelectedKeys())
	}
	if got := sent(w); slices.ContainsFunc(got, func(in gunim.Intent) bool { _, ok := in.(rowOpened); return ok }) {
		t.Fatalf("a tap while selecting opened a row: %v", got)
	}
	w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
	run(1)
	l.ClearSelection(nil)
	run(30)
	if l.Selecting() || len(l.SelectedKeys()) != 0 || l.gutter(theme.NewLive(Dark())) != 0 {
		t.Fatal("clearing the selection left the list selecting")
	}
}

// Back stops a list selecting, and the count is said as it changes.
func TestBackStopsAListSelecting(t *testing.T) {
	l := NewList()
	l.Multi, l.TouchSelect = true, true
	Sync(l, nil, keys(20), func(k Key) Key { return k }, func(k Key) *llRow { return &llRow{key: k} }, nil)
	w, _, run := backStage(t, &frame{child: l, size: geom.Sz(300, 500)})
	off := w.Offscreen()
	holdFinger(w, run, rowAtY(0))
	moveFinger(w, run, rowAtY(2))
	liftFinger(w, run, rowAtY(2))
	if got := off.Announced(); !slices.Contains(got, "3 selected") {
		t.Fatalf("a screen reader heard %q, want 3 selected", got)
	}
	if off.BackLeaves() {
		t.Fatal("Back leaves the program while the list is selecting")
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(30)
	if l.Selecting() || len(l.SelectedKeys()) != 0 || !off.BackLeaves() {
		t.Fatalf("after Back the list is selecting %v with %v", l.Selecting(), l.SelectedKeys())
	}
}

// Without TouchSelect a finger's tap on a list with Multi picks its row as a click does, and a long press picks
// nothing.
func TestAListWithoutTouchSelectWorksAsBefore(t *testing.T) {
	l, _, w, run := touchList(t, 20)
	l.TouchSelect = false
	k := keys(20)
	holdFinger(w, run, rowAtY(3))
	liftFinger(w, run, rowAtY(3))
	if l.Selecting() || len(l.SelectedKeys()) != 0 {
		t.Fatalf("a long press picked %v", l.SelectedKeys())
	}
	w.Input(input.PointerDown{Pos: rowAtY(5), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	run(2)
	liftFinger(w, run, rowAtY(5))
	if !slices.Equal(l.SelectedKeys(), k[5:6]) {
		t.Fatalf("a tap picked %v, want row 5", l.SelectedKeys())
	}
}
