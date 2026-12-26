package widget

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// stickyKeys returns a count of groups, each of n rows, each under a header: "h<g>", then "r<g>-<i>".
func stickyKeys(groups, n int) []Key {
	out := make([]Key, 0, groups*(n+1))
	for g := range groups {
		out = append(out, Key(fmt.Sprintf("h%d", g)))
		for i := range n {
			out = append(out, Key(fmt.Sprintf("r%d-%d", g, i)))
		}
	}
	return out
}

func isHead(k Key) bool { return strings.HasPrefix(string(k), "h") }

// stickyList is a list of headers 30 tall over 20 rows 40 tall, with no room between, in a view 300 by 400: each
// group 830 tall.
func stickyList(t testing.TB, groups int) (l *VirtualList, w *gunim.Window, run func(int)) {
	l = NewVirtualList(func(k Key) gunim.Node {
		if isHead(k) {
			return &block{key: k, h: 30}
		}
		return &block{key: k, h: 40}
	})
	l.Spacing = theme.Fixed[float32](0)
	l.Sticky = isHead
	l.SetKeys(stickyKeys(groups, 20), nil)
	w, run = stage(t, &frame{child: l, size: geom.Sz(300, 400)})
	run(2)
	return l, w, run
}

// The header of the rows at the top stays there as they scroll under it, on every frame, and the next header pushes
// it up and out.
func TestAVirtualListHoldsItsHeaderAtTheTop(t *testing.T) {
	l, w, run := stickyList(t, 50)
	for f := range 400 {
		w.Input(input.Scroll{Pos: geom.Pt(150, 200), Delta: geom.Pt(0, -7)})
		run(1)
		o := l.offset.Value()
		g := int(o / 830)
		into := o - float32(g)*830
		if into < 0.001 {
			if l.pinned != nil {
				t.Fatalf("frame %d: at %.1f, the head of a group, %q is held", f, o, l.pinned.key)
			}
			continue
		}
		want := Key(fmt.Sprintf("h%d", g))
		if l.pinned == nil || l.pinned.key != want {
			t.Fatalf("frame %d: at %.1f the header held is %v, want %q", f, o, l.pinned, want)
		}
		wantY := min(0, float32(g+1)*830-onPixels(o, 1)-30)
		if d := l.pinY - wantY; d > 0.01 || d < -0.01 {
			t.Fatalf("frame %d: at %.1f the header stands at %.2f, want %.2f", f, o, l.pinY, wantY)
		}
		if k, ok := l.drawnAt(1); wantY > -29 && (!ok || k != want) {
			t.Fatalf("frame %d: the row at the top is %q, want the header", f, k)
		}
	}
}

// A row far down revealed shows whole under the header held over it, which is built though it is far out of view.
func TestARowRevealedFarDownShowsUnderItsHeader(t *testing.T) {
	l, _, run := stickyList(t, 2000)
	l.RevealKey("r1500-7", nil)
	run(90)
	top, _, ok := l.RowRect("r1500-7")
	if !ok || top < 29.5 || top > 400-40+0.5 {
		t.Fatalf("the row stands at %.1f in the view, want it whole under its header", top)
	}
	if l.pinned == nil || l.pinned.key != "h1500" || l.pinY != 0 {
		t.Fatalf("the header held is %v at %.1f, want h1500 at the top", l.pinned, l.pinY)
	}
	if n := l.Built(); n > 30 {
		t.Fatalf("the list built %d rows", n)
	}
}

// A screen reader reads the header held at the top before the rows under it.
func TestAScreenReaderReadsAHeldHeaderWithItsRows(t *testing.T) {
	l := NewVirtualList(func(k Key) gunim.Node { return NewLabel(string(k)) })
	l.Sticky = isHead
	l.SetKeys(stickyKeys(10, 30), nil)
	w, run := stage(t, &frame{child: l, size: geom.Sz(300, 400)})
	w.Offscreen().ListenForAccess()
	run(2)
	w.Input(input.Scroll{Pos: geom.Pt(150, 200), Delta: geom.Pt(0, -500)})
	run(30)
	if l.pinned == nil {
		t.Fatal("no header is held")
	}
	text := treeText(w.Offscreen().AccessTree().Root)
	head := strings.Index(text, string(l.pinned.key))
	row := strings.Index(text, string(l.pinned.key[1:])+"-")
	first := strings.Index(text, "r0-")
	if head < 0 || first < 0 || head > first || row < head {
		t.Fatalf("the held header %q does not read before its rows:\n%s", l.pinned.key, text)
	}
	if find(w.Offscreen().AccessTree().Root, access.RoleLabel, string(l.pinned.key)) == nil && head < 0 {
		t.Fatal("the held header is not read")
	}
}

// BenchmarkVirtualListSticky50000 times a frame of a list of 50,000 rows under 2,500 headers scrolling, with the
// header of the rows in view held at the top.
func BenchmarkVirtualListSticky50000(b *testing.B) {
	l, w, _ := stickyList(b, 2500)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.Input(input.Scroll{Pos: geom.Pt(150, 200), Delta: geom.Pt(0, -60)})
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(l.Built()), "rows/frame")
}

// pressed is a row that counts the presses it takes.
type pressedRow struct {
	block
	presses *map[Key]int
}

func (r *pressedRow) Handle(e input.Event, _ *gunim.UI) bool {
	if _, ok := e.(input.PointerDown); ok {
		(*r.presses)[r.key]++
		return true
	}
	return false
}

// A press on the header held at the top goes to the header, not to the row scrolled under it.
func TestAPressOnAHeldHeaderGoesToIt(t *testing.T) {
	presses := map[Key]int{}
	l := NewVirtualList(func(k Key) gunim.Node {
		h := float32(40)
		if isHead(k) {
			h = 30
		}
		return &pressedRow{block: block{key: k, h: h}, presses: &presses}
	})
	l.Sticky = isHead
	l.SetKeys(stickyKeys(10, 20), nil)
	w, run := stage(t, &frame{child: l, size: geom.Sz(300, 400)})
	run(2)
	// Scrolled a little, the header is still built where it was, before the rows under it.
	for range 4 {
		w.Input(input.Scroll{Pos: geom.Pt(150, 200), Delta: geom.Pt(0, -15)})
		run(1)
	}
	run(30)
	if l.pinned == nil || l.pinY != 0 {
		t.Fatal("no header is held at the top")
	}
	w.Input(input.PointerDown{Pos: geom.Pt(150, 10), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: geom.Pt(150, 10), Button: input.ButtonPrimary, Time: time.Now()})
	run(1)
	if presses[l.pinned.key] != 1 || len(presses) != 1 {
		t.Fatalf("a press on the held header %q went to %v", l.pinned.key, presses)
	}
	run(30)
	if l.Step(time.Second / 60) {
		t.Fatal("the list goes on asking for frames at rest")
	}
}

// stickyTiles is a grid of n tiles in groups of 13 under headers 40 tall, holding its headers at the top.
func stickyTiles(t testing.TB, n int) (g *TileGrid, w *gunim.Window, run func(int)) {
	g = NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.Header = func(k int) gunim.Node { return NewLabel(fmt.Sprintf("Group %d", k)) }
	g.HeaderHeight = 40
	g.StickyHeaders = true
	g.SetLen(n, nil)
	var starts []int
	for i := 0; i < n; i += 13 {
		starts = append(starts, i)
	}
	g.SetGroups(starts, nil)
	w, run = stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	run(2)
	return g, w, run
}

// The header of the group at the top of a grid stays there as its tiles scroll under it, on every frame, and the
// next header pushes it up and out; a press on it selects no tile under it.
func TestATileGridHoldsItsHeaderAtTheTop(t *testing.T) {
	g, w, run := stickyTiles(t, 2000)
	seen := map[int]bool{}
	for f := range 300 {
		w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -9)})
		run(1)
		o := onPixels(g.offset.Value(), 1)
		l := g.lay
		k := 0
		for k+1 < len(l.starts) && l.headerY(k+1) <= o {
			k++
		}
		if l.headerY(k) >= o {
			if g.stuck != nil {
				t.Fatalf("frame %d: at %.1f a header is held, at the head of group %d", f, o, k)
			}
			continue
		}
		want := float32(0)
		if k+1 < len(l.starts) {
			want = min(0, l.headerY(k+1)-l.head-o)
		}
		if g.stuck == nil || g.stuckK != k || abs32(g.stuckY-want) > 0.01 {
			t.Fatalf("frame %d: at %.1f the header held is group %d at %.2f, want group %d at %.2f", f, o, g.stuckK, g.stuckY, k, want)
		}
		seen[k] = true
	}
	if len(seen) < 3 {
		t.Fatalf("the scroll passed %d groups, want 3 or more", len(seen))
	}
	// Brought to a group's middle, its header is held whole.
	do(t, w, func(u *gunim.UI) { g.JumpToTile(13*20+6, u) })
	run(30)
	if g.stuck == nil || g.stuckK != 20 || g.stuckY != 0 {
		t.Fatalf("at tile %d, the header held is %v, group %d at %.1f, want group 20 at 0", 13*20+6, g.stuck != nil,
			g.stuckK, g.stuckY)
	}
	sel, _ := g.Selected()
	press(w, geom.Pt(100, g.stuckY+20), 1, 0)
	run(1)
	if now, _ := g.Selected(); len(now) != len(sel) {
		t.Fatalf("a press on the held header selected %v", now)
	}
}

// A jump to a tile far down brings it to rest under the header held over it, and the keys bring a tile in under it
// too.
func TestAJumpToATileFarDownShowsItUnderItsHeader(t *testing.T) {
	g, w, run := stickyTiles(t, 100_000)
	g.JumpToTile(77_777, nil)
	run(5)
	r := g.TileRect(77_777)
	if g.stuck == nil || r.Min.Y < g.stuckY+40 || r.Max.Y > 300 {
		t.Fatalf("tile 77,777 stands at %v, with the header held %v at %.1f", r, g.stuck != nil, g.stuckY)
	}
	press(w, r.Center(), 1, 0)
	run(1)
	w.Input(input.KeyPress{Key: input.KeyUp, Time: time.Now()})
	run(60)
	_, c := g.Selected()
	if r := g.TileRect(c); r.Min.Y < g.stuckY+40-0.5 {
		t.Fatalf("Up brought tile %d to %v, under the header held at %.1f", c, r, g.stuckY)
	}
}

// A screen reader reads the header held at the top before the tiles of its group.
func TestAScreenReaderReadsAGridsHeaderBeforeItsTiles(t *testing.T) {
	g, w, run := stickyTiles(t, 200)
	w.Offscreen().ListenForAccess()
	w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -400)})
	run(40)
	if g.stuck == nil {
		t.Fatal("no header is held")
	}
	text := treeText(w.Offscreen().AccessTree().Root)
	head := strings.Index(text, fmt.Sprintf("Group %d", g.stuckK))
	before := 0
	for i := range g.live {
		if i < g.lay.starts[g.stuckK] {
			before++
		}
	}
	if head < 0 || strings.Count(text[:head], "list item") > before || !strings.Contains(text[head:], "list item") {
		t.Fatalf("group %d's header does not read just before its tiles, after the %d tiles before them:\n%s",
			g.stuckK, before, text)
	}
}

// BenchmarkTileGridSticky100000 times a frame of a grid of 100,000 tiles in groups scrolling, with the header of the
// group at the top held there.
func BenchmarkTileGridSticky100000(b *testing.B) {
	g, w, _ := stickyTiles(b, 100_000)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -60)})
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(g.Built()), "tiles/frame")
}

// Focus moving into a row above the view, as the keyboard or a screen reader moves it, brings the row to rest under
// the header held at the top, and a part of the header held stays where it is.
func TestARowRevealedByFocusShowsUnderTheHeldHeader(t *testing.T) {
	l, w, run := stickyList(t, 50)
	do(t, w, func(*gunim.UI) { l.JumpTo(2890) })
	run(10)
	// The rows above were never laid out, and stand where their estimated heights put them: the row is brought to
	// stand 50 above the top.
	top, _, _ := l.RowRect("r3-8")
	do(t, w, func(*gunim.UI) { l.JumpTo(l.offset.Value() + top + 50) })
	run(10)
	top, h, ok := l.RowRect("r3-8")
	if !ok || abs32(top+50) > 0.5 {
		t.Fatalf("row r3-8 stands at %.1f, want -50", top)
	}
	do(t, w, func(u *gunim.UI) { l.Reveal(geom.Rc(0, top, 300, h), u) })
	run(60)
	if top, _, _ = l.RowRect("r3-8"); l.pinned == nil || top < l.pinY+30-0.5 || top > 60 {
		t.Fatalf("revealed, row r3-8 stands at %.1f, with the header held at %.1f", top, l.pinY)
	}
	at := l.offset.Value()
	do(t, w, func(u *gunim.UI) { l.Reveal(geom.Rc(10, l.pinY+5, 100, 20), u) })
	run(60)
	if l.offset.Value() != at {
		t.Fatalf("a part of the held header revealed scrolled the list from %.1f to %.1f", at, l.offset.Value())
	}
}

// Focus moving into a tile under the header held at the top brings it to rest under the header.
func TestATileRevealedByFocusShowsUnderTheHeldHeader(t *testing.T) {
	g, w, run := stickyTiles(t, 2000)
	g.JumpToTile(500, nil)
	run(10)
	r := g.TileRect(492)
	if g.stuck == nil || r.Min.Y >= g.stuckY+40 {
		t.Fatalf("tile 492 stands at %v, with the header held %v at %.1f: not under it", r, g.stuck != nil, g.stuckY)
	}
	do(t, w, func(u *gunim.UI) { g.Reveal(r, u) })
	run(60)
	if r = g.TileRect(492); g.stuck == nil || r.Min.Y < g.stuckY+40-0.5 || r.Max.Y > 300 {
		t.Fatalf("revealed, tile 492 stands at %v, with the header held at %.1f", r, g.stuckY)
	}
	at := g.offset.Value()
	do(t, w, func(u *gunim.UI) { g.Reveal(geom.Rc(10, g.stuckY+5, 100, 20), u) })
	run(60)
	if g.offset.Value() != at {
		t.Fatalf("a part of the held header revealed scrolled the grid from %.1f to %.1f", at, g.offset.Value())
	}
}

// The grid lays its groups out again where only HeaderHeight changes between frames, in rows of one size and in
// justified rows.
func TestATileGridLaysOutAgainWhenOnlyItsHeaderHeightChanges(t *testing.T) {
	for _, justified := range []bool{false, true} {
		g, _, run := stickyTiles(t, 200)
		if justified {
			g.Aspect = func(int) float32 { return 1.5 }
			run(2)
		}
		before := g.lay.target(13).Min.Y
		g.HeaderHeight = 60
		run(1)
		if after := g.lay.target(13).Min.Y; g.lay.head != 60 || abs32(after-before-40) > 0.01 {
			t.Fatalf("justified %v: with headers 20 taller, tile 13 moved from %.1f to %.1f, want 40 down, and the layout's"+
				" header is %.0f", justified, before, after, g.lay.head)
		}
	}
}
