package widget

import (
	"slices"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// columnList mounts a virtual list of the given keys in a view of size, its rows built by build, in columns at least
// 140 wide with 10 between them, and a row "top" that takes a whole line.
func columnList(t *testing.T, size geom.Size, ks []Key, build func(Key) gunim.Node) (*gunim.Window, *VirtualList, *gunim.UI, func(int)) {
	t.Helper()
	l := NewVirtualList(build)
	l.ColumnWidth, l.ColumnGap = 140, 10
	l.Wide = func(k Key) bool { return k == "top" }
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, LeaveOnBack: true})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "v", func(shownKeys) gunim.Node { return l },
		func(_ gunim.Node, s shownKeys, u *gunim.UI) { l.SetKeys(s.Keys, u) })
	if err := w.Client().Mount(gunim.Root, "v", "v", shownKeys{ks}); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	return w, l, gunimtest.UI(t, w, "v"), run
}

// blocks40 builds rows 40 high.
func blocks40(k Key) gunim.Node { return &block{key: k, h: 40} }

// rowBox is where key's row is drawn in the window.
func cellBox(t *testing.T, l *VirtualList, u *gunim.UI, key Key) geom.Rect {
	t.Helper()
	n, ok := l.Row(key)
	if !ok {
		t.Fatalf("row %s is not built", key)
	}
	r, ok := u.Bounds(n)
	if !ok {
		t.Fatalf("row %s is not drawn", key)
	}
	return r
}

// The rows stand side by side in as many columns as fit, left to right, then down. A wide row takes a line of its
// own, and a line stands as tall as its tallest row.
func TestAVirtualListLaysItsRowsOutInColumns(t *testing.T) {
	ks := append([]Key{"top"}, keys(9)...)
	_, l, u, _ := columnList(t, geom.Sz(300, 400), ks, func(k Key) gunim.Node {
		h := float32(40)
		if k == "1" {
			h = 60
		}
		return &block{key: k, h: h}
	})
	top := cellBox(t, l, u, "top")
	if top.Min.X != 0 || top.Size().W != 300 {
		t.Fatalf("the wide row stands at %v", top)
	}
	r0, r1, r2 := cellBox(t, l, u, "0"), cellBox(t, l, u, "1"), cellBox(t, l, u, "2")
	if r0.Min.X != 0 || r0.Size().W != 145 || r1.Min.X != 155 || r1.Size().W != 145 {
		t.Fatalf("the first line's rows stand at %v and %v, want two columns 145 wide, 10 apart", r0, r1)
	}
	if r0.Min.Y != r1.Min.Y || r0.Min.Y < top.Max.Y {
		t.Fatalf("rows 0 and 1 stand at %v and %v, under the wide row at %v", r0.Min.Y, r1.Min.Y, top.Max.Y)
	}
	if h := r0.Size().H; h != 60 {
		t.Fatalf("row 0 stands %v tall beside the taller row 1, want 60, the line's height", h)
	}
	if r2.Min.X != 0 || r2.Min.Y < r0.Min.Y+60 {
		t.Fatalf("row 2 stands at %v, want the start of the next line, under the taller row 1", r2.Min)
	}
}

// A row taken away in columns goes at once, and the rows after it move up a place, also across lines.
func TestARowGoesAtOnceInColumns(t *testing.T) {
	w, l, u, run := columnList(t, geom.Sz(300, 400), keys(10), blocks40)
	at2 := cellBox(t, l, u, "2")
	if err := w.Client().Update("v", shownKeys{slices.Delete(keys(10), 1, 2)}); err != nil {
		t.Fatal(err)
	}
	run(1)
	if _, ok := l.Row("1"); ok {
		t.Fatal("the row taken away is still built")
	}
	if r := cellBox(t, l, u, "2"); r.Min.X != 155 || r.Min.Y != cellBox(t, l, u, "0").Min.Y {
		t.Fatalf("row 2 stands at %v, want beside row 0", r.Min)
	}
	if r := cellBox(t, l, u, "3"); r.Min != at2.Min {
		t.Fatalf("row 3 stands at %v, want where row 2 stood, %v", r.Min, at2.Min)
	}
}

// As the width changes, as when a phone turns, the columns change, and the first row in view stays at the top. Row 500
// starts a line in one, two and four columns.
func TestTurningKeepsTheFirstRowInView(t *testing.T) {
	w, l, u, run := columnList(t, geom.Sz(300, 400), keys(10_000), blocks40)
	l.ScrollToKey("500", u)
	run(60)
	if r := cellBox(t, l, u, "500"); r.Min.Y != 0 {
		t.Fatalf("scrolled to row 500, it stands at %v", r.Min)
	}
	for _, size := range []geom.Size{geom.Sz(600, 300), geom.Sz(300, 400), geom.Sz(160, 400)} {
		w.Offscreen().Resize(size)
		run(3)
		r := cellBox(t, l, u, "500")
		if r.Min.Y < -0.5 || r.Min.Y > 0.5 {
			t.Fatalf("at %v the first row in view, 500, stands at %v", size, r.Min)
		}
	}
}

// A screen reader and Tab go through the rows left to right, then down, also when rows above were built after the
// rows under them, as a list scrolled up builds them.
func TestRowsInColumnsGoInOrder(t *testing.T) {
	w, l, u, run := columnList(t, geom.Sz(300, 400), keys(200), func(k Key) gunim.Node { return NewButton("row " + string(k)) })
	l.ScrollToKey("40", u)
	run(60)
	l.ScrollToKey("8", u)
	run(60)
	var names []string
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Role == access.RoleButton {
			names = append(names, n.Name)
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(w.Access().Root)
	if len(names) < 6 {
		t.Fatalf("a screen reader hears %v", names)
	}
	first, _ := strconv.Atoi(names[0][len("row "):])
	for i, name := range names {
		if want := "row " + strconv.Itoa(first+i); name != want {
			t.Fatalf("a screen reader hears %v, want the rows in order", names)
		}
	}
	n, _ := l.Row("8")
	u.Focus(n)
	for i := 9; i < 14; i++ {
		u.FocusNext(true)
		if want, _ := l.Row(Key(strconv.Itoa(i))); u.Focused() != want {
			t.Fatalf("Tab from row %d went elsewhere, not to row %d", i-1, i)
		}
	}
}

// A long press in columns picks the row under the finger, not another in its line, in each column.
func TestALongPressInColumnsPicksItsRow(t *testing.T) {
	// Rows on a line share a top, so only the finger's X tells them apart: every row of three lines.
	for _, key := range keys(6) {
		w, l, u, run := columnList(t, geom.Sz(300, 400), keys(50), blocks40)
		l.TouchSelect = true
		at := cellBox(t, l, u, key).Center()
		holdFinger(w, run, at)
		liftFinger(w, run, at)
		if got := l.SelectedKeys(); !slices.Equal(got, []Key{key}) {
			t.Fatalf("a long press on row %s picked %v", key, got)
		}
	}
}

// A row in a line above the view that grows moves what is in view by nothing: the view moves with it.
func TestARowGrowingAboveTheViewMovesNothingInColumns(t *testing.T) {
	blocks := map[Key]*block{}
	_, l, u, run := columnList(t, geom.Sz(300, 400), keys(1000), func(k Key) gunim.Node {
		b := &block{key: k, h: 40}
		blocks[k] = b
		return b
	})
	l.ScrollToKey("500", u)
	run(60)
	if _, ok := l.Row("498"); !ok {
		t.Fatal("the line above the view is not built")
	}
	before := cellBox(t, l, u, "500").Min
	blocks["498"].h = 100
	u.Invalidate()
	// The row grows on its spring.
	run(60)
	// Without the view moving with it, row 500 would go 60 down.
	if after := cellBox(t, l, u, "500").Min; abs32(after.Y-before.Y) > 0.5 || after.X != before.X {
		t.Fatalf("row 498 above the view grew, and row 500 moved from %v to %v", before, after)
	}
}

// Of the first line in view, the first row in order holds the view as the columns change, wherever in it the view
// stands: here the view starts part way down a line, so the next line is the first in view.
func TestTheFirstRowOfTheFirstLineHoldsTheView(t *testing.T) {
	w, l, u, run := columnList(t, geom.Sz(600, 400), keys(10_000), blocks40)
	l.ScrollToKey("500", u)
	run(60)
	l.ScrollTo(l.Offset()+20, Quick.Default())
	run(60)
	at := cellBox(t, l, u, "504").Min.Y
	if at < 20 || at > 30 {
		t.Fatalf("row 504 stands at %v, want the first line in view, about 26 down", at)
	}
	// Rows on a line share a top, so a wrong pick of them would hold by luck now and then: the cycle goes three times.
	cycle := []geom.Size{geom.Sz(300, 400), geom.Sz(600, 400), geom.Sz(160, 400), geom.Sz(600, 400)}
	for _, size := range slices.Concat(cycle, cycle, cycle) {
		w.Offscreen().Resize(size)
		run(3)
		if r := cellBox(t, l, u, "504"); r.Min.Y < at-0.5 || r.Min.Y > at+0.5 {
			t.Fatalf("at %v row 504 stands at %v, want %v, where it stood", size, r.Min, at)
		}
	}
}

// The columns' edges stand on whole pixels, also where the width doesn't share out evenly: a row's place and its
// width, which the engine's own rounding of places leaves as they are.
func TestColumnsStandOnWholePixels(t *testing.T) {
	_, l, _, _ := columnList(t, geom.Sz(301, 400), keys(10), blocks40)
	for _, k := range []Key{"0", "1"} {
		r := l.live[k]
		if r.x != float32(int(r.x)) || r.w != float32(int(r.w)) {
			t.Fatalf("row %s's cell stands at %v, %v wide, between pixels", k, r.x, r.w)
		}
	}
}

// Ten thousand rows in columns cost what the rows in view do: a scroll builds only those, and counts the whole list
// only as its keys or its columns change.
func TestTenThousandRowsInColumnsStayCheap(t *testing.T) {
	w, l, _, run := columnList(t, geom.Sz(600, 800), keys(10_000), blocks40)
	counted := l.indexed
	for range 40 {
		w.Input(input.Scroll{Pos: geom.Pt(100, 100), Delta: geom.Pt(0, -4000)})
		run(2)
		// Four columns, and lines of 46 in 800 of view and 300 beyond it above and below: about 120 rows.
		if b := l.Built(); b > 140 {
			t.Fatalf("%d rows built for a view of about 70 and 50 beyond it", b)
		}
	}
	if l.indexed != counted {
		t.Fatalf("scrolling counted the whole list %d times", l.indexed-counted)
	}
	start := time.Now()
	for i := range 20 {
		if err := w.Client().Update("v", shownKeys{keys(10_000 - i)}); err != nil {
			t.Fatal(err)
		}
		run(1)
	}
	if l.indexed-counted > 21 {
		t.Fatalf("20 changes of the keys counted the whole list %d times", l.indexed-counted)
	}
	if d := time.Since(start) / 20; d > 50*time.Millisecond {
		t.Fatalf("a change of the keys of 10,000 rows took %v on average", d)
	}
}

// A row beside a taller one stays as tall as its line once it settles, so nothing clips what it draws at its foot.
// Laid out at its own height to measure it each frame, it sprang back toward that height, stood a little short, and
// never came to rest.
func TestARowStaysAsTallAsItsLine(t *testing.T) {
	ks := []Key{"0", "1"}
	blocks := map[Key]*block{}
	_, l, u, run := columnList(t, geom.Sz(300, 400), ks, func(k Key) gunim.Node {
		h := float32(40)
		if k == "1" {
			h = 96
		}
		blocks[k] = &block{key: k, h: h}
		return blocks[k]
	})
	for _, frames := range []int{1, 10, 30, 120} {
		run(frames)
		if h, r := cellBox(t, l, u, "0").Size().H, l.live["0"].height.Value(); h != 96 || r != 96 {
			t.Fatalf("after %d more frames row 0 stands %v tall, its item %v, beside the taller row 1, want 96", frames,
				r, h)
		}
	}
	for _, k := range ks {
		if r := l.live[k]; r.height.Active() {
			t.Fatalf("row %s still springs to %v, so the window keeps asking for frames", k, r.height.Value())
		}
	}
	// The taller row gets shorter, and the line with it: the row beside it, measured at its item's own height, holds
	// it no taller.
	blocks["1"].h = 50
	u.Invalidate()
	run(120)
	if h := l.live["0"].height.Value(); abs32(h-50) > 0.01 {
		t.Fatalf("row 1 went down to 50, and row 0 beside it stands %v tall", h)
	}
}

// A List in a cell of a Grid, which measures its children before it lays them out, grows and shrinks smoothly as rows
// come and go. A row of an ordinary List, measured, gives the height it has opened to, as before rows in columns came:
// measured at its item's whole height, a row that left counted in full until it was gone, and what followed the list
// jumped then.
func TestAListInAGridGrowsSmoothly(t *testing.T) {
	l := NewList()
	below := newSpot(50, 20)
	w, run := stage(t, &frame{child: Column(NewGrid([]Track{Fr(1)}, l), below), size: geom.Sz(400, 0)})
	set := func(keys ...string) {
		do(t, w, func(u *gunim.UI) {
			Sync(l, u, keys, func(k string) Key { return Key(k) }, func(string) *spot { return newSpot(50, 60) }, nil)
		})
	}
	gap := Gap.Default()
	set("a")
	run(60)
	for _, keys := range [][]string{{"a", "b"}, {"b"}, {"b", "c", "d"}, {}} {
		set(keys...)
		was, moved := below.at.Y, 0
		for i := range 60 {
			run(1)
			if d := abs32(below.at.Y - was); d > 30 {
				t.Fatalf("rows %v, frame %d: what follows the grid jumped %v, from %v to %v", keys, i, d, was, below.at.Y)
			} else if d > 0.01 {
				moved++
			}
			was = below.at.Y
		}
		if moved < 3 {
			t.Fatalf("rows %v: what follows the grid moved on only %d frames", keys, moved)
		}
		least := float32(len(keys)) * 60
		if top := below.at.Y - gap; top < least-0.5 || top > least+float32(len(keys))*gap+0.5 {
			t.Fatalf("rows %v: what follows the grid starts at %v, want the list at least %v tall", keys, below.at.Y, least)
		}
	}
}
