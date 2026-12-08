package widget

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// statedRow is a row that shows its state itself, and counts what it is told and how often it paints. Its state is
// its SteadyKey, which holds all the pointer moving changes, so a row whose state stays is carried through moves.
type statedRow struct {
	key           Key
	state         RowState
	told, painted int
}

func (r *statedRow) RowState(s RowState) { r.state, r.told = s, r.told+1 }

func (r *statedRow) SteadyKey(gunim.Frame) (any, bool) { return r.state, true }

func (r *statedRow) SteadyThroughMoves() bool { return true }

func (r *statedRow) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(c.Min.W, 30))
}

func (r *statedRow) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	r.painted++
	ink := Ink.Default()
	if r.state.Hot {
		ink = Accent.Default()
	}
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(ink))
}

// newStatedList mounts a virtual list of n rows that show their state, 300 by 400, and returns its rows by key.
func newStatedList(tb testing.TB, n int) (*gunim.Window, *VirtualList, map[Key]*statedRow) {
	rows := map[Key]*statedRow{}
	l := NewVirtualList(func(k Key) gunim.Node {
		r := &statedRow{key: k}
		rows[k] = r
		return r
	})
	l.Spacing = treeNoGap
	l.SetKeys(keys(n), nil)
	w, _ := stage(tb, &frame{child: l, size: geom.Sz(300, 400)})
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
	return w, l, rows
}

// A virtual list tells a row that is a RowStater its state, once as the row is built and then on the frame it
// changes: the pointer coming over it and leaving, the row picked and the cursor on it. A hover moving from row to
// row tells only the two rows it moves between, and only they paint again.
func TestAVirtualListTellsItsRowsTheirState(t *testing.T) {
	w, l, rows := newStatedList(t, 100_000)
	w.Frame(time.Second / 60)
	for k, r := range rows {
		if _, built := l.live[k]; built && (r.told != 1 || r.state != (RowState{})) {
			t.Fatalf("row %s was told %d times, last %+v, as it was built; want once, at rest", k, r.told, r.state)
		}
	}
	counts := func() (told, painted map[Key]int) {
		told, painted = map[Key]int{}, map[Key]int{}
		for k, r := range rows {
			told[k], painted[k] = r.told, r.painted
		}
		return told, painted
	}
	at := func(i int) geom.Point { return geom.Pt(100, float32(i)*30+15) }
	w.Input(input.PointerMove{Pos: at(0)})
	w.Frame(time.Second / 60)
	if s := rows["0"].state; !s.Hot {
		t.Fatalf("row 0 under the pointer reads %+v, want hot", s)
	}
	for i := 1; i < 12; i++ {
		told, painted := counts()
		w.Input(input.PointerMove{Pos: at(i)})
		w.Frame(time.Second / 60)
		was, now := Key(strconv.Itoa(i-1)), Key(strconv.Itoa(i))
		if rows[was].state.Hot || !rows[now].state.Hot {
			t.Fatalf("move %d: row %s reads %+v and row %s %+v", i, was, rows[was].state, now, rows[now].state)
		}
		for k, r := range rows {
			want := 0
			if k == was || k == now {
				want = 1
			}
			if got := r.told - told[k]; got != want {
				t.Fatalf("move %d: row %s was told %d times, want %d", i, k, got, want)
			}
			if got := r.painted - painted[k]; got > want {
				t.Fatalf("move %d: row %s painted %d times, want %d at most", i, k, got, want)
			}
		}
	}
	// Picking a row and putting the cursor on another tells each.
	do(t, w, func(u *gunim.UI) {
		l.Picked = func(k Key) bool { return k == "3" }
		l.Cursor = "4"
		u.Invalidate()
	})
	w.Frame(time.Second / 60)
	if s := rows["3"].state; !s.Selected || s.Cursor {
		t.Fatalf("the picked row reads %+v", s)
	}
	if s := rows["4"].state; s.Selected || !s.Cursor {
		t.Fatalf("the cursor's row reads %+v", s)
	}
	if s := rows["5"].state; s.Selected || s.Cursor {
		t.Fatalf("row 5 reads %+v", s)
	}
}

// BenchmarkVirtualList100000Hover times frames of the pointer moving over a list of 100 000 rows that show their
// state, a row at a time: each frame tells and paints only the two rows the hover moves between.
func BenchmarkVirtualList100000Hover(b *testing.B) {
	w, _, rows := newStatedList(b, 100_000)
	w.Frame(time.Second / 60)
	told := 0
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		w.Input(input.PointerMove{Pos: geom.Pt(100, float32(i%12)*30+15)})
		w.Frame(time.Second / 120)
	}
	b.StopTimer()
	for _, r := range rows {
		told += r.told
	}
	b.ReportMetric(float64(told)/float64(b.N), "told/frame")
}

// toggleKeys is a tree of 1000 branches of 99 rows each, all open, and the same with the first branch shut.
func toggleKeys() (open, shut []Key) {
	open, shut = make([]Key, 0, 100_000), make([]Key, 0, 100_000)
	for f := range 1000 {
		branch := Key(fmt.Sprintf("f%03d", f))
		open = append(open, branch)
		shut = append(shut, branch)
		for i := range 99 {
			k := Key(fmt.Sprintf("f%03d/%02d", f, i))
			open = append(open, k)
			if f > 0 {
				shut = append(shut, k)
			}
		}
	}
	return open, shut
}

// BenchmarkVirtualListSetKeys100000 times SetKeys alone on a list of 100 000 rows, as a tree opens or shuts its
// first branch of 99 rows: the frames between are left out.
func BenchmarkVirtualListSetKeys100000(b *testing.B) {
	open, shut := toggleKeys()
	l := NewVirtualList(func(k Key) gunim.Node { return &block{key: k, h: 26} })
	l.SetKeys(open, nil)
	w, _ := stage(b, &frame{child: l, size: geom.Sz(600, 500)})
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
	w.Frame(time.Second / 120)
	b.ReportAllocs()
	b.ResetTimer()
	b.StopTimer()
	for i := range b.N {
		keys := open
		if i%2 == 0 {
			keys = shut
		}
		if err := w.Client().Patch("stage", doPatch{func(u *gunim.UI) {
			b.StartTimer()
			l.SetKeys(keys, u)
			b.StopTimer()
		}}); err != nil {
			b.Fatal(err)
		}
		w.Frame(time.Second / 120)
	}
}

// A branch opened above rows already built reads to a screen reader in the order the rows stand on screen, on
// every frame as it opens and as it shuts, and each row reads its place among its branch's rows.
func TestATreeBranchOpenedAboveBuiltRowsReadsInScreenOrder(t *testing.T) {
	w, _, run, apply := newTreeStage(t)
	w.Offscreen().ListenForAccess()
	run(1)
	screen := []string{"a", "a/1", "a/2", "b", "c"}
	check := func(frame int) {
		t.Helper()
		tree := findAll(w.Offscreen().AccessTree().Root, access.RoleTree)[0]
		names := make([]string, 0, len(tree.Children))
		for _, item := range tree.Children {
			names = append(names, item.Name)
			want := treePlaceOf(item.Name)
			if item.Level != want.level || item.PosInSet != want.pos || item.SetSize != want.size {
				t.Fatalf("frame %d: row %q reads level %d, %d of %d, want level %d, %d of %d:\n%s", frame, item.Name,
					item.Level, item.PosInSet, item.SetSize, want.level, want.pos, want.size, treeText(tree))
			}
		}
		at := -1
		for _, n := range names {
			i := slices.Index(screen, n)
			if i <= at {
				t.Fatalf("frame %d: the rows read %s, out of their order on screen, %s", frame,
					strings.Join(names, ", "), strings.Join(screen, ", "))
			}
			at = i
		}
	}
	for round := range 2 {
		row := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "a")
		action := access.ActionOpen
		if round == 1 {
			action = access.ActionClose
		}
		w.Input(access.Request{ID: row.ID, Action: action})
		run(1)
		apply()
		for i := range 40 {
			run(1)
			check(round*40 + i)
		}
		if got := len(findAll(w.Offscreen().AccessTree().Root, access.RoleTreeItem)); got != 5-2*round {
			t.Fatalf("round %d: %d rows read, want %d", round, got, 5-2*round)
		}
	}
}

// A row that scrolls out of view as it grows in takes the room of its whole height, though later keys change only
// the far end of the list: on every frame after, the list's count of each row's room matches a count afresh.
func TestAVirtualListRowDroppedAsItGrowsKeepsItsWholeRoom(t *testing.T) {
	w, l, run := newVirtual(t, keys(1000), 40)
	ks := slices.Insert(keys(1000), 5, "new")
	if err := w.Client().Update("v", shownKeys{ks}); err != nil {
		t.Fatal(err)
	}
	run(3)
	if r, ok := l.live["new"]; !ok || r.height.Value() >= 40 {
		t.Fatal("the new row is not growing in")
	}
	l.jumpToY(20_000)
	run(2)
	if err := w.Client().Update("v", shownKeys{append(ks, "end")}); err != nil {
		t.Fatal(err)
	}
	for i := range 30 {
		run(1)
		for j, k := range l.order {
			if _, built := l.live[k]; built {
				continue
			}
			if want := l.entryFor(k, l.gap); l.entry[j] != want {
				t.Fatalf("frame %d: row %s takes %v, want %v", i, k, l.entry[j], want)
			}
		}
	}
}

// Keys changed at random, in one place or many, with duplicates, up to three times before a frame, while rows still
// move, keep the list whole: on every frame its order holds the keys, first of each duplicate, with the rows leaving
// among them, each built row knows its place, and each row not built takes the room a count afresh gives it, or
// waits to be counted again at the next layout.
func TestAVirtualListKeepsItsOrderThroughChangesAtRandom(t *testing.T) {
	w, l, run := newVirtual(t, keys(300), 40)
	gunim.RegisterPatch(w, "v", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
	rng := rand.New(rand.NewPCG(7, 9))
	cur := keys(300)
	fresh := 0
	for step := range 300 {
		for range 1 + rng.IntN(3) {
			cur = change(t, rng, w, l, cur, &fresh)
		}
		want := cur
		for f := range 1 + rng.IntN(8) {
			run(1)
			var got []Key
			for i, k := range l.order {
				if l.left[i] != l.gone[k] {
					t.Fatalf("step %d frame %d: %s at %d is leaving %v, marked %v", step, f, k, i, l.gone[k], l.left[i])
				}
				if _, ok := l.member[k]; !ok {
					t.Fatalf("step %d frame %d: %s is in the order and not a member", step, f, k)
				}
				if !l.gone[k] {
					got = append(got, k)
				}
			}
			if len(l.member) != len(l.order) || len(l.left) != len(l.order) {
				t.Fatalf("step %d frame %d: %d members and %d marks for %d keys", step, f, len(l.member),
					len(l.left), len(l.order))
			}
			if !slices.Equal(got, want) {
				t.Fatalf("step %d frame %d: the order holds %v, want %v", step, f, got, want)
			}
			for k, r := range l.live {
				if r.at < 0 || r.at >= len(l.order) || l.order[r.at] != k {
					t.Fatalf("step %d frame %d: row %s thinks it is at %d", step, f, k, r.at)
				}
			}
			// A row dropped from view in this frame's layout waits, counted again at the next, in from:to.
			for j, k := range l.order {
				_, built := l.live[k]
				_, place := l.spacers[k]
				waits := l.whole || l.dirty && j >= l.from && j < l.to
				if want := l.entryFor(k, l.gap); !built && !place && !waits && l.entry[j] != want {
					t.Fatalf("step %d frame %d: row %s, not built, takes %v, want %v", step, f, k, l.entry[j], want)
				}
			}
		}
	}
}

// A row indented or outdented in place, with the same keys in the same places, reads its new level and place among
// its branch's rows, and so do the rows round it, on every frame after.
func TestATreeRowOutdentedInPlaceReadsItsNewPlace(t *testing.T) {
	depth := map[Key]int{"A": 0, "x": 1, "B": 0}
	tr := NewTree()
	tr.Item = func(k Key) TreeItem {
		return TreeItem{Text: string(k), Depth: depth[k], Branch: k == "A", Open: k == "A"}
	}
	ks := []Key{"A", "x", "B"}
	tr.SetKeys(ks, nil)
	w, run := stage(t, &frame{child: tr, size: geom.Sz(300, 200)})
	w.Offscreen().ListenForAccess()
	run(2)
	type place struct{ level, pos, size int }
	check := func(when string, want map[string]place) {
		t.Helper()
		for i := range 10 {
			run(1)
			for _, item := range findAll(w.Offscreen().AccessTree().Root, access.RoleTreeItem) {
				got := place{item.Level, item.PosInSet, item.SetSize}
				if got != want[item.Name] {
					t.Fatalf("%s, frame %d: %s reads level %d, %d of %d, want %+v", when, i, item.Name, got.level,
						got.pos, got.size, want[item.Name])
				}
			}
		}
	}
	check("at first", map[string]place{"A": {1, 1, 2}, "x": {2, 1, 1}, "B": {1, 2, 2}})
	depth["x"] = 0
	do(t, w, func(u *gunim.UI) { tr.SetKeys(slices.Clone(ks), u) })
	check("outdented", map[string]place{"A": {1, 1, 3}, "x": {1, 2, 3}, "B": {1, 3, 3}})
	depth["x"] = 1
	do(t, w, func(u *gunim.UI) { tr.SetKeys(slices.Clone(ks), u) })
	check("indented again", map[string]place{"A": {1, 1, 2}, "x": {2, 1, 1}, "B": {1, 2, 2}})
}

// change hands the list keys changed at random from cur, and returns them as the list should hold them: the first
// of each duplicate.
func change(t *testing.T, rng *rand.Rand, w *gunim.Window, l *VirtualList, cur []Key, fresh *int) []Key {
	t.Helper()
	next := slices.Clone(cur)
	at := rng.IntN(len(next) + 1)
	switch rng.IntN(6) {
	case 0: // a branch opens
		n := 1 + rng.IntN(40)
		add := make([]Key, 0, n)
		for range n {
			*fresh++
			add = append(add, Key(fmt.Sprint("n", *fresh)))
		}
		next = slices.Insert(next, at, add...)
	case 1: // a branch shuts
		next = slices.Delete(next, at, min(len(next), at+1+rng.IntN(40)))
	case 2: // a few rows move
		for range 1 + rng.IntN(5) {
			i, j := rng.IntN(len(next)), rng.IntN(len(next))
			next[i], next[j] = next[j], next[i]
		}
	case 3: // a sort
		rng.Shuffle(len(next), func(i, j int) { next[i], next[j] = next[j], next[i] })
	case 4: // a key twice
		if len(next) > 0 {
			next = slices.Insert(next, at, next[rng.IntN(len(next))])
		}
	case 5: // the view moves
		l.jumpToY(float32(rng.IntN(len(next)*46 + 1)))
	}
	if len(next) == 0 {
		next = keys(10)
	}
	// A patch each, as updates to the view would be taken together, the last alone.
	if err := w.Client().Patch("v", doPatch{func(u *gunim.UI) { l.SetKeys(next, u) }}); err != nil {
		t.Fatal(err)
	}
	var want []Key
	seen := map[Key]bool{}
	for _, k := range next {
		if !seen[k] {
			seen[k] = true
			want = append(want, k)
		}
	}
	return want
}
