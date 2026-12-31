package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
)

// sideGone is what a row swiped away sends: its key.
type sideGone struct{ key Key }

// sideStage is a List of rows 40 high that a swipe to either side sends away, with Grips, in a Scroll 400 high and
// 300 wide.
type sideStage struct {
	l      *List
	scroll *Scroll
	rows   map[Key]*SwipeAway
	w      *gunim.Window
	run    func(int)
}

func newSideStage(t *testing.T, n int) *sideStage {
	t.Helper()
	st := &sideStage{l: NewList(), rows: map[Key]*SwipeAway{}}
	st.l.OnReorder = func(keys []Key, u *gunim.UI) gunim.Intent { return reordered{keys} }
	st.l.Grips = true
	st.l.GripName = func(k Key) string { return "Move " + string(k) }
	st.scroll = NewScroll(st.l)
	st.w = gunimtest.New(t, geom.Sz(300, 400), nil)
	gunim.RegisterView(st.w, "l", func(shownItems) gunim.Node { return st.scroll },
		func(_ gunim.Node, s shownItems, u *gunim.UI) {
			Sync(st.l, u, s.Items, func(k Key) Key { return k },
				func(k Key) *SwipeAway {
					s := NewSwipeAway(&block{key: k, h: 40})
					s.Sideways = true
					s.OnDismiss = Sends(sideGone{k})
					st.rows[k] = s
					return s
				}, nil)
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

// body is a point of row i away from its grip, and grip the middle of its grip, at the list's rest.
func (st *sideStage) body(i int) geom.Point { return geom.Pt(100, float32(i)*46+20) }
func (st *sideStage) grip(i int) geom.Point { return geom.Pt(300-22, float32(i)*46+20) }

// sentNow reads what the window sent once: the keys of the rows swiped away, and the orders the list sent.
func (st *sideStage) sentNow() (gone []Key, orders [][]Key) {
	for _, in := range sent(st.w) {
		switch in := in.(type) {
		case sideGone:
			gone = append(gone, in.key)
		case reordered:
			orders = append(orders, in.Keys)
		}
	}
	return gone, orders
}

// A finger's swipe to the left, or to the right, sends the row out that side, and its room closes up; the page
// stays, and the order with it.
func TestASwipeToEitherSideSendsTheRowAway(t *testing.T) {
	for _, dx := range []float32{-180, 180} {
		st := newSideStage(t, 10)
		from := st.body(2)
		fingerDrag(st.w, st.run, from, from.Add(geom.Pt(dx, 6)), 8, 120*time.Millisecond, 150*time.Millisecond)
		st.run(60)
		got, orders := st.sentNow()
		if !slices.Equal(got, []Key{"2"}) {
			t.Fatalf("a swipe %v sent %v away, want row 2", dx, got)
		}
		r := st.rows["2"]
		if (r.dy.Value() < 0) != (dx < 0) || abs32(r.dy.Value()) < r.w-1 {
			t.Fatalf("a swipe %v: the row stands %v across, want out that side", dx, r.dy.Value())
		}
		if r.box.H != 0 {
			t.Fatalf("a swipe %v: the row's room is %v high, want closed", dx, r.box.H)
		}
		if off := st.scroll.offset.Value(); off != 0 {
			t.Fatalf("a swipe %v scrolled the page %v", dx, off)
		}
		if len(orders) != 0 {
			t.Fatalf("a swipe %v reordered the list: %v", dx, orders)
		}
	}
}

// A short swipe springs back, and sends nothing.
func TestAShortSwipeToTheSideSpringsBack(t *testing.T) {
	st := newSideStage(t, 10)
	from := st.body(1)
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(-60, 2)), 6, 120*time.Millisecond, 300*time.Millisecond)
	st.run(60)
	if got, _ := st.sentNow(); len(got) != 0 {
		t.Fatalf("a short swipe sent %v away", got)
	}
	if v := st.rows["1"].dy.Value(); abs32(v) > 0.5 {
		t.Fatalf("the row stands %v across after a short swipe", v)
	}
}

// A finger that goes up or down scrolls the page: no row goes.
func TestAFingerUpOrDownScrollsPastTheRows(t *testing.T) {
	st := newSideStage(t, 30)
	from := st.body(6)
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(20, -200)), 8, 160*time.Millisecond, 200*time.Millisecond)
	st.run(60)
	if off := st.scroll.offset.Value(); off < 100 {
		t.Fatalf("a finger up the rows scrolled the page %v", off)
	}
	if got, _ := st.sentNow(); len(got) != 0 {
		t.Fatalf("a finger up the rows sent %v away", got)
	}
}

// A finger on a row's grip moves the row, also when it starts a little to the side: the grip wins, and no row goes.
func TestTheGripWinsOverTheSwipe(t *testing.T) {
	st := newSideStage(t, 6)
	from := st.grip(0)
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(-30, 95)), 10, 300*time.Millisecond, 200*time.Millisecond)
	st.run(60)
	got, orders := st.sentNow()
	if len(got) != 0 {
		t.Fatalf("a drag by the grip sent %v away", got)
	}
	if len(orders) != 1 || orders[0][0] == "0" {
		t.Fatalf("a drag by the grip sent %v, want row 0 moved down", orders)
	}
}

// The mouse swipes a row away as a finger does.
func TestTheMouseSwipesARowAway(t *testing.T) {
	st := newSideStage(t, 6)
	from := st.body(3)
	st.w.Input(input.PointerMove{Pos: from})
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1})
	st.run(1)
	for x := from.X; x <= from.X+180; x += 15 {
		st.w.Input(input.PointerMove{Pos: geom.Pt(x, from.Y+3)})
		st.run(1)
	}
	st.w.Input(input.PointerUp{Pos: geom.Pt(from.X+180, from.Y+3), Button: input.ButtonPrimary})
	st.run(60)
	if got, _ := st.sentNow(); !slices.Equal(got, []Key{"3"}) {
		t.Fatalf("the mouse sent %v away, want row 3", got)
	}
}

// A row the finger holds partway to the side still shows, moved with the finger, and the room it left stays empty.
func TestARowHalfwayToTheSideStillShows(t *testing.T) {
	st := newSideStage(t, 10)
	from := st.body(2)
	at := time.Now()
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	st.run(1)
	for x := float32(10); x <= 80; x += 10 {
		at = at.Add(16 * time.Millisecond)
		st.w.Input(input.PointerMove{Pos: from.Add(geom.Pt(-x, 0)), Touch: true, Time: at})
		st.run(1)
	}
	if dy := st.rows["2"].dy.Value(); dy > -40 {
		t.Fatalf("the row stands %v across, want moved left with the finger", dy)
	}
	img := gunimtest.Pixels(t, st.w)
	rest := img.At(100, int(st.body(3).Y))
	if got := img.At(100, int(from.Y)); !colourNear(got, rest, 2) {
		t.Fatalf("the moved row draws %v where a row at rest draws %v", got, rest)
	}
	if got := img.At(int(st.grip(2).X)-60, int(from.Y)); colourNear(got, rest, 2) {
		t.Fatalf("the room the row left draws %v, the row's own colour", got)
	}
}
