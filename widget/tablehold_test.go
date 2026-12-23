package widget

import (
	"strconv"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// holdStage is a table 400 high of rows named by number, n of them, with the cursor on row at.
func holdStage(t *testing.T, n, at int) (tbl *Table, w *gunim.Window, run func(int), keys []Key) {
	t.Helper()
	tbl = NewTable(TableColumn{Title: "Name"})
	tbl.HoldCursor = true
	tbl.Row = func(k Key) TableRow { return TableRow{Cells: []string{"row " + string(k)}} }
	for i := range n {
		keys = append(keys, Key(strconv.Itoa(i)))
	}
	w, run = stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	do(t, w, func(u *gunim.UI) { tbl.SetKeys(keys, u) })
	run(30)
	do(t, w, func(u *gunim.UI) { tbl.SetCursor(keys[at], u) })
	run(30)
	return tbl, w, run, keys
}

// arrivals are n new keys.
func arrivals(n int) []Key {
	out := make([]Key, 0, n)
	for i := range n {
		out = append(out, Key("new"+strconv.Itoa(i)))
	}
	return out
}

// Rows that arrive above the cursor's row, as records synced from elsewhere do, leave it where it is on screen on
// every frame while they grow in: the user still sees the row that Enter acts on. A row that arrives below it moves
// nothing above it.
func TestATableHoldsTheCursorsRowWhileRowsArriveAboveIt(t *testing.T) {
	tbl, w, run, keys := holdStage(t, 60, 30)
	where := func() float32 {
		r, ok := tbl.RowRect("30")
		if !ok {
			t.Fatal("the cursor's row is gone")
		}
		return r.Min.Y
	}
	was := where()
	if was <= 0 || was >= 400 {
		t.Fatalf("the cursor's row is at %v, out of view", was)
	}
	// Some arrive in view above it, some above the view.
	next := append(append(append(append([]Key{}, arrivals(6)...), keys[:28]...), arrivals(12)[6:]...), keys[28:]...)
	do(t, w, func(u *gunim.UI) { tbl.SetKeys(next, u) })
	for i := range 40 {
		run(1)
		if got := where(); got < was-0.5 || got > was+0.5 {
			t.Fatalf("frame %d: the cursor's row moved from y=%v to %v as rows arrived above it", i, was, got)
		}
	}
	if k, _ := tbl.Cursor(); k != "30" {
		t.Fatalf("the cursor is on %q", k)
	}
	do(t, w, func(u *gunim.UI) { tbl.SetKeys(append(next[:len(next)-1:len(next)-1], "below", next[len(next)-1]), u) })
	for i := range 20 {
		run(1)
		if got := where(); got < was-0.5 || got > was+0.5 {
			t.Fatalf("frame %d: the cursor's row moved from y=%v to %v as a row arrived below it", i, was, got)
		}
	}
}

// At the top of a table that is short, the view can't move up past its start: the cursor's row near the bottom of
// the view moves down as rows arrive above it, but stays in view on every frame.
func TestATableKeepsTheCursorsRowInViewAtItsTop(t *testing.T) {
	tbl, w, run, keys := holdStage(t, 10, 8)
	do(t, w, func(u *gunim.UI) { tbl.SetKeys(append(arrivals(12), keys...), u) })
	h := TableRowHeight.Default()
	for i := range 40 {
		run(1)
		r, ok := tbl.RowRect("8")
		if !ok || r.Min.Y < tbl.Header()-0.5 || r.Min.Y+h > 400.5 {
			t.Fatalf("frame %d: the cursor's row is at %v, out of the view", i, r)
		}
	}
}

// Left alone, a table at its top shows the rows that arrive first, as a list with its newest first should.
func TestATableThatHoldsNoRowShowsWhatArrivesAtItsTop(t *testing.T) {
	tbl, w, run, keys := holdStage(t, 60, 0)
	tbl.HoldCursor = false
	do(t, w, func(u *gunim.UI) { tbl.SetKeys(append([]Key{"newest"}, keys...), u) })
	run(40)
	if r, ok := tbl.RowRect("newest"); !ok || r.Min.Y < tbl.Header()-0.5 {
		t.Fatalf("the newest row is at %v, %v, out of view", r, ok)
	}
}
