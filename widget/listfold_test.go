package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// foldRow is a list row with a fold in it, as a row whose details open under its title.
type foldRow struct {
	key  Key
	fold *Fold
	item gunim.Node
}

// listOfFolds stages a list in a scroll, of rows with a fold in each of those named in folds, and plain rows
// between, and returns the rows with folds, the list and the window's UI.
func listOfFolds(t *testing.T, height float32) (rows map[Key]*foldRow, l *List, w *gunim.Window, run func(int), u *gunim.UI) {
	t.Helper()
	l = NewList()
	sc := NewScroll(l)
	w, run = stage(t, &frame{child: sc, size: geom.Sz(400, height)})
	rows = map[Key]*foldRow{}
	keys := []Key{"a", "b", "c", "d", "e", "f"}
	do(t, w, func(u *gunim.UI) {
		Sync(l, u, keys, func(k Key) Key { return k }, func(k Key) gunim.Node {
			if k == "a" || k == "c" {
				f := NewFold(newSpot(50, 120), false)
				item := Column(newSpot(50, 30), f)
				rows[k] = &foldRow{key: k, fold: f, item: item}
				return item
			}
			return newSpot(50, 40)
		}, func(gunim.Node, Key, *gunim.UI) {})
	})
	run(60)
	u = stageUI(t, w, run)
	return rows, l, w, run, u
}

// rowFollows fails unless the list's row for r is as tall as what is in it, and the row after it starts right
// under it, on this frame.
func rowFollows(t *testing.T, when string, l *List, r *foldRow, u *gunim.UI) {
	t.Helper()
	box := l.rows[r.key]
	item, ok := u.Bounds(r.item)
	if !ok {
		t.Fatalf("%s: row %s is not drawn", when, r.key)
	}
	room, _ := u.Bounds(box)
	if d := room.Size().H - item.Size().H; d > 0.5 || d < -0.5 {
		t.Fatalf("%s: row %s takes %v px of the list for %v px of content: %v px %s", when, r.key, room.Size().H,
			item.Size().H, abs32(d), map[bool]string{true: "of gap under it", false: "of it clipped"}[d > 0])
	}
	next := l.rows[l.order[indexOf(l.order, r.key)+1]]
	after, _ := u.Bounds(next)
	if d := after.Min.Y - (room.Max.Y + l.spacing); d > 0.5 || d < -0.5 {
		t.Fatalf("%s: the row after %s starts %v px off its foot", when, r.key, d)
	}
}

func indexOf(keys []Key, k Key) int {
	for i, x := range keys {
		if x == k {
			return i
		}
	}
	return -1
}

// A fold that opens and shuts inside a list's row takes the row's room with it on every frame, both ways and
// turned round on the way: the row is never shorter than what is in it, which would clip its foot, nor taller,
// which would leave a gap under it. The rows after it keep right under it.
func TestAListRowFollowsAFoldInItOnEveryFrame(t *testing.T) {
	rows, l, w, run, u := listOfFolds(t, 600)
	a := rows["a"]
	check := func(when string, frames int) {
		t.Helper()
		was := a.fold.box.H
		moved := false
		for i := range frames {
			run(1)
			rowFollows(t, fmt.Sprintf("%s, frame %d", when, i), l, a, u)
			moved = moved || a.fold.box.H != was
		}
		if !moved {
			t.Fatalf("%s: the fold stood still", when)
		}
	}
	do(t, w, func(u *gunim.UI) { a.fold.SetOpen(true, u) })
	check("opening", 5)
	do(t, w, func(u *gunim.UI) { a.fold.SetOpen(false, u) })
	check("turned round", 4)
	do(t, w, func(u *gunim.UI) { a.fold.SetOpen(true, u) })
	check("turned again", 90)
	do(t, w, func(u *gunim.UI) { a.fold.SetOpen(false, u) })
	check("shutting", 90)
}

// Two folds in two rows, one opening as the other shuts and then both together, each keep their row's room.
func TestTwoFoldsInAListKeepTheirRowsOnEveryFrame(t *testing.T) {
	rows, l, w, run, u := listOfFolds(t, 600)
	a, c := rows["a"], rows["c"]
	for turn, open := range [][2]bool{{true, false}, {false, true}, {true, true}, {false, false}} {
		do(t, w, func(u *gunim.UI) { a.fold.SetOpen(open[0], u); c.fold.SetOpen(open[1], u) })
		for i := range 60 {
			run(1)
			when := fmt.Sprintf("turn %d, frame %d", turn, i)
			rowFollows(t, when, l, a, u)
			rowFollows(t, when, l, c, u)
		}
	}
}

// A row scrolled half out of view keeps its room as its fold opens and shuts, on every frame.
func TestAListRowHalfScrolledOutFollowsItsFold(t *testing.T) {
	rows, l, w, run, u := listOfFolds(t, 120)
	c := rows["c"]
	top, _ := u.Bounds(l.rows["c"])
	// Scroll the list until row c's top half is out of view over the top.
	for range 40 {
		now, _ := u.Bounds(l.rows["c"])
		if now.Min.Y <= -15 {
			break
		}
		w.Input(input.Scroll{Pos: geom.Pt(100, 60), Delta: geom.Pt(0, -10), Time: time.Now()})
		run(10)
	}
	now, _ := u.Bounds(l.rows["c"])
	if now.Min.Y > -10 || now.Max.Y < 10 {
		t.Fatalf("row c stands at %v, from %v: the test needs it half out of view over the top", now, top)
	}
	for turn, open := range []bool{true, false} {
		do(t, w, func(u *gunim.UI) { c.fold.SetOpen(open, u) })
		for i := range 60 {
			run(1)
			rowFollows(t, fmt.Sprintf("turn %d, frame %d", turn, i), l, c, u)
		}
	}
}
