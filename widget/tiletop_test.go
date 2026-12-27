package widget

import (
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// topBlock stands above a grid's tiles as a page's sort line and rows would: h tall, noting the widths it is laid
// out at, how often, and where presses reach it, in its own space.
type topBlock struct {
	h       float32
	widths  []float32
	layouts int
	presses []geom.Point
	paints  int
	// name is what a screen reader reads of it.
	name string
	// moving keeps it moving, as a spinner in it would, and steps counts the frames it was stepped.
	moving bool
	steps  int
}

func (b *topBlock) Step(time.Duration) bool {
	b.steps++
	return b.moving
}

func (b *topBlock) Access() access.Info { return access.Info{Role: access.RoleGroup, Name: b.name} }

func (b *topBlock) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	b.widths = append(b.widths, c.Max.W)
	b.layouts++
	return geom.Sz(c.Min.W, b.h)
}

func (b *topBlock) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) { b.paints++ }

func (b *topBlock) Handle(e input.Event, _ *gunim.UI) bool {
	if d, ok := e.(input.PointerDown); ok {
		b.presses = append(b.presses, d.Pos)
		return true
	}
	return false
}

// topPage stages a folder's page: a grid of n photos four to a line under a block h tall, in a view 360 by 640.
func topPage(t *testing.T, n int, h float32) (g *TileGrid, top *topBlock, w *gunim.Window, run func(int)) {
	t.Helper()
	g = photoGrid(n, theme.Fixed[float32](2), theme.Fixed[float32](0))
	g.Tile = func(int) gunim.Node { return &blank{} }
	top = &topBlock{h: h}
	w, run = stage(t, &frame{child: g, size: geom.Sz(360, 640)})
	do(t, w, func(u *gunim.UI) { g.SetTop(top, u) })
	run(2)
	return g, top, w, run
}

// builtMost is the most tiles the page's view may build: the rows it holds, of tiles about 88 tall, and a few past
// them.
const builtMost = 4 * (640/88 + 4)

// A block above twenty thousand photos stands across the grid's width, the tiles under it, and scrolls with them as
// one page: the grid builds only the tiles in view, at the top and far down, and a press reaches the block where it
// shows, and a tile where the block has scrolled away.
func TestATopBlockScrollsWithTwentyThousandTiles(t *testing.T) {
	g, top, w, run := topPage(t, 20000, 200)
	if len(top.widths) == 0 || top.widths[len(top.widths)-1] != 360 {
		t.Fatalf("the block was laid out %v wide, want 360", top.widths)
	}
	if r := g.TileRect(0); r.Min.Y != 200 || r.Min.X != 0 {
		t.Fatalf("the first tile is at %v, want it under the block, at 200", r)
	}
	if top.paints == 0 {
		t.Fatal("the block above the tiles was not painted")
	}
	if n := g.Built(); n == 0 || n > builtMost {
		t.Fatalf("%d tiles built at the top, want only those in view and near it", n)
	}
	rows := (20000 + 3) / 4
	want := 200 + float32(rows)*g.lay.step.H - g.lay.gap
	if got := g.content; math.Abs(float64(got-want)) > 0.01 {
		t.Fatalf("the page is %v tall, want the block and the rows, %v", got, want)
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(100) })
	run(1)
	press(w, geom.Pt(30, 50), 1, 0)
	run(1)
	if len(top.presses) != 1 || top.presses[0] != geom.Pt(30, 150) {
		t.Fatalf("a press at (30, 50), scrolled 100 down, reached the block at %v, want (30, 150)", top.presses)
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(300) })
	run(1)
	press(w, geom.Pt(30, 50), 1, 0)
	run(1)
	if len(top.presses) != 1 {
		t.Fatalf("a press below the block scrolled away reached it, at %v", top.presses[1:])
	}
	if _, cur := g.Selected(); cur != g.TileAt(geom.Pt(30, 50)) || cur < 0 {
		t.Fatalf("a press on a tile under where the block was picked %d, want the tile there, %d", cur,
			g.TileAt(geom.Pt(30, 50)))
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(1e9) })
	run(2)
	if n := g.Built(); n == 0 || n > builtMost {
		t.Fatalf("%d tiles built at the end, want only those in view and near it", n)
	}
	if r := g.TileRect(19999); r.Max.Y > 640.01 || r.Max.Y < 600 {
		t.Fatalf("at the end the last tile is at %v, want it at the bottom of the view", r)
	}
}

// A block that grows or shrinks moves the tiles under it with it at once, as a column would, with no glide; where
// it has scrolled away above, the view moves with it, so the tiles in view stand still.
func TestATopBlockThatGrowsMovesTheTilesAtOnce(t *testing.T) {
	g, top, w, run := topPage(t, 20000, 200)
	do(t, w, func(u *gunim.UI) {
		top.h = 260
		u.Invalidate()
	})
	run(1)
	if r := g.TileRect(0); r.Min.Y != 260 {
		t.Fatalf("the block grown 60, the first tile is at %v, want 260 at once", r)
	}
	if g.Offset() != 0 {
		t.Fatalf("at the top, the view moved to %v as the block grew", g.Offset())
	}
	do(t, w, func(u *gunim.UI) { g.JumpToTile(8000, u) })
	run(30)
	was, at := g.TileRect(8000), g.Offset()
	for _, h := range []float32{320, 140} {
		do(t, w, func(u *gunim.UI) {
			top.h = h
			u.Invalidate()
		})
		run(1)
		if r := g.TileRect(8000); r != was {
			t.Fatalf("the block grown to %v out of view, tile 8000 moved from %v to %v", h, was, r)
		}
		if got := g.Offset(); math.Abs(float64(got-(at+h-260))) > 0.01 {
			t.Fatalf("the block grown to %v out of view, the view is at %v, want %v", h, got, at+h-260)
		}
		run(20)
		if r := g.TileRect(8000); r != was {
			t.Fatalf("after the block grew to %v, tile 8000 moved on to %v from %v", h, r, was)
		}
	}
}

// A press on the block above the tiles is the block's: the grid neither takes the selection away nor starts a band,
// and the wheel over the block scrolls the page.
func TestPressesOnTheTopBlockAreItsOwn(t *testing.T) {
	g, top, w, run := topPage(t, 200, 200)
	top.presses = nil
	// The block takes none of these: a press it lets go of reaches the grid.
	none := &blank{}
	do(t, w, func(u *gunim.UI) { g.SetTop(NewSized(none, 0, 200), u) })
	run(2)
	press(w, geom.Pt(30, 230), 1, 0)
	run(1)
	_, cur := g.Selected()
	if cur != 0 {
		t.Fatalf("a press on tile 0 picked %d", cur)
	}
	w.Input(input.PointerDown{Pos: geom.Pt(30, 100), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	run(1)
	if g.banding {
		t.Fatal("a press on the block above the tiles started a band")
	}
	w.Input(input.PointerUp{Pos: geom.Pt(30, 100), Button: input.ButtonPrimary, Time: time.Now()})
	run(1)
	if sel, cur := g.Selected(); cur != 0 || len(sel) != 1 {
		t.Fatalf("a press on the block left the selection %v, the cursor on %d, want tile 0 as it was", sel, cur)
	}
	w.Input(input.Scroll{Pos: geom.Pt(30, 100), Delta: geom.Pt(0, -40)})
	run(60)
	if got := g.Offset(); got < 39 || got > 41 {
		t.Fatalf("the wheel over the block scrolled the page to %v, want 40", got)
	}
}

// A page built again, with a new grid and a new block, stays where it was: the grid put at the offset read from
// the one before shows the same tiles in the same places at its first frame, with nothing fading in, the header
// held at the top too, and the block before no longer laid out.
func TestAPageBuiltAgainStaysWhereItWas(t *testing.T) {
	newPage := func() *TileGrid {
		g := photoGrid(20000, theme.Fixed[float32](2), theme.Fixed[float32](0))
		g.Tile = func(int) gunim.Node { return &blank{} }
		g.Header, g.HeaderHeight, g.StickyHeaders = func(int) gunim.Node { return &blank{} }, 32, true
		return g
	}
	groups := []int{0, 300, 5000, 12000}
	topA := &topBlock{h: 200}
	a := newPage()
	w, run := stage(t, &frame{child: a, size: geom.Sz(360, 640)})
	do(t, w, func(u *gunim.UI) {
		a.SetTop(topA, u)
		a.SetGroups(groups, u)
	})
	run(2)
	do(t, w, func(u *gunim.UI) { a.JumpToTile(9001, u) })
	run(30)
	at, was := a.Offset(), a.TileRect(9001)
	if at <= 0 || a.stuck == nil {
		t.Fatalf("setup: at %v, a header held %v", at, a.stuck != nil)
	}

	// The page built again: a new grid, in a tree of its own, put where the one before was before its first layout.
	topB := &topBlock{h: 200, name: "Sort by date", moving: true}
	b := newPage()
	b.SetTop(topB, nil)
	b.SetGroups(groups, nil)
	b.JumpTo(at)
	w, run = stage(t, &frame{child: b, size: geom.Sz(360, 640)})
	if b.Offset() != at {
		t.Fatalf("the page built again is at %v, want %v", b.Offset(), at)
	}
	if r := b.TileRect(9001); r != was {
		t.Fatalf("built again, tile 9001 is at %v, want %v as before", r, was)
	}
	for i, tc := range b.live {
		if tc.fade.Value() < 1 || tc.rect() != b.target(i) {
			t.Fatalf("built again, tile %d is at %v, faded to %v, want it at %v at once", i, tc.rect(), tc.fade.Value(),
				b.target(i))
		}
	}
	if b.stuck == nil || b.stuck.fade.Value() < 1 || b.stuckY != 0 {
		t.Fatalf("built again, the header held at the top is %v", b.stuck)
	}
	if n := b.Built(); n == 0 || n > builtMost {
		t.Fatalf("built again, %d tiles built", n)
	}
	// The page built again on a change of its state brings a new block: it takes the old one's place at once. A
	// screen reader reads what the frame drew, so the view goes to the top, where the block shows.
	do(t, w, func(*gunim.UI) { b.JumpTo(0) })
	run(2)
	if !hasAccessName(w.Access().Root, "Sort by date") {
		t.Fatal("setup: the block is not read")
	}
	topC := &topBlock{h: 200, name: "Sort by name"}
	do(t, w, func(u *gunim.UI) { b.SetTop(topC, u) })
	run(1)
	before, stepped := topB.layouts, topB.steps
	run(3)
	do(t, w, func(u *gunim.UI) { u.Invalidate() })
	run(30)
	if topC.layouts == 0 || topB.layouts != before || b.Top() != topC {
		t.Fatalf("the new block was laid out %d times, and the one before %d more", topC.layouts, topB.layouts-before)
	}
	if topB.steps > stepped+1 {
		t.Fatalf("the block before was stepped %d frames after the new one took its place: it is still in the tree",
			topB.steps-stepped)
	}
	tree := w.Access().Root
	if !hasAccessName(tree, "Sort by name") || hasAccessName(tree, "Sort by date") {
		t.Fatalf("after the new block, a screen reader reads the new %v and the old %v", hasAccessName(tree, "Sort by name"),
			hasAccessName(tree, "Sort by date"))
	}
}

// Sticky headers under a block above the tiles: none is held while the block shows, the first header stands under
// it, and once the block has scrolled away a header is held at the top of the view.
func TestStickyHeadersUnderATopBlock(t *testing.T) {
	g, _, w, run := topPage(t, 2000, 200)
	g.Header, g.HeaderHeight, g.StickyHeaders = func(int) gunim.Node { return &blank{} }, 32, true
	do(t, w, func(u *gunim.UI) { g.SetGroups([]int{0, 40, 900}, u) })
	run(30)
	if g.stuck != nil || g.lay.headerY(0) != 200 || g.target(0).Min.Y != 232 {
		t.Fatalf("at the top, a header held %v, the first at %v and tile 0 at %v; want none held, the header at "+
			"200 and the tile at 232", g.stuck != nil, g.lay.headerY(0), g.target(0))
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(150) })
	run(2)
	if g.stuck != nil {
		t.Fatal("a header is held with the block still in view")
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(1200) })
	run(2)
	if g.stuck == nil || g.stuckY != 0 {
		t.Fatalf("with the block scrolled away, the header held is %v at %v, want one at the top", g.stuck != nil, g.stuckY)
	}
}

// A screen reader reads the block above the tiles before them, with sticky headers or without.
func TestTheTopBlockReadsFirst(t *testing.T) {
	g, top, _, _ := topPage(t, 100, 200)
	var tile gunim.Node
	for _, tc := range g.live {
		tile = tc
		break
	}
	for _, sticky := range []bool{false, true} {
		g.StickyHeaders = sticky
		if a, b := g.AccessOrder(top), g.AccessOrder(tile); a >= b {
			t.Fatalf("sticky %v: the block reads at %d and a tile at %d", sticky, a, b)
		}
	}
}

// Justified rows stand under the block above the tiles too, and a press finds the tile drawn there.
func TestJustifiedRowsUnderATopBlock(t *testing.T) {
	g := NewTileGrid(geom.Sz(100, 100))
	g.Aspect = func(i int) float32 { return []float32{1.5, 0.75, 1}[i%3] }
	g.Padding = theme.Fixed[float32](6)
	g.Tile = func(int) gunim.Node { return &blank{} }
	top := &topBlock{h: 120}
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 600)})
	do(t, w, func(u *gunim.UI) {
		g.SetLen(500, u)
		g.SetTop(top, u)
	})
	run(30)
	r := g.target(0)
	if r.Min.Y != 126 {
		t.Fatalf("the first justified row is at %v, want under the block and the padding, at 126", r.Min.Y)
	}
	if got := g.TileAt(r.Center()); got != 0 {
		t.Fatalf("a press in tile 0 finds %d", got)
	}
	if got := g.TileAt(geom.Pt(r.Center().X, 60)); got != -1 {
		t.Fatalf("a press on the block finds tile %d", got)
	}
	// Each height of the first rows finds its row, and a band over a row's tiles selects them, under the block.
	l := g.lay
	for row := range 6 {
		a, b := l.rowFirst(row), l.rowLast(row)
		rr := g.target(a)
		if got, in := l.rowAt(rr.Center().Y); got != row || !in {
			t.Fatalf("the middle of row %d, at %v, finds row %d, in it %v", row, rr.Center().Y, got, in)
		}
		band := geom.Rc(0, rr.Min.Y+1, 400, rr.Size().H-2)
		if got := g.inBand(band); len(got) != 1 || got[0] != [2]int{a, b + 1} {
			t.Fatalf("a band over row %d's tiles, %d to %d, selects %v", row, a, b, got)
		}
	}
	do(t, w, func(*gunim.UI) { g.JumpTo(1e9) })
	run(2)
	last := g.target(499).Add(geom.Pt(0, -g.Offset()))
	if last.Max.Y > 600.01-6 || last.Max.Y < 590-6 {
		t.Fatalf("at the end the last row is at %v, want it at the bottom past the padding", last)
	}
}

// Brought into view, the first row brings the block above the tiles with it, as a group's first row brings its
// header: from far down, by JumpToTile and by ShowTile.
func TestTheFirstRowBringsTheTopBlockIntoView(t *testing.T) {
	g, _, w, run := topPage(t, 20000, 200)
	for _, bring := range []func(u *gunim.UI){
		func(u *gunim.UI) { g.JumpToTile(2, u) },
		func(u *gunim.UI) { g.ShowTile(1, u) },
	} {
		do(t, w, func(u *gunim.UI) { g.JumpToTile(5000, u) })
		run(30)
		if g.Offset() == 0 {
			t.Fatal("setup: the view did not move")
		}
		do(t, w, bring)
		run(60)
		if g.Offset() != 0 {
			t.Fatalf("the first row brought into view leaves the view at %v, want the top", g.Offset())
		}
	}
	// A row further down comes to rest at the top of the view, the block out of it.
	do(t, w, func(u *gunim.UI) { g.JumpToTile(400, u) })
	run(2)
	if r := g.TileRect(400); r.Min.Y < -0.01 || r.Min.Y > 0.01+g.lay.gap {
		t.Fatalf("tile 400 brought into view is at %v, want it at the top", r)
	}
}

// An empty grid under a block stands its empty node under the block, in the room the view leaves under it.
func TestAnEmptyGridStandsUnderItsTopBlock(t *testing.T) {
	g, _, w, run := topPage(t, 0, 200)
	probe := &measured{}
	do(t, w, func(u *gunim.UI) { g.SetEmpty(probe, u) })
	run(30)
	if g.content != 200 || probe.box != geom.Sz(360, 440) {
		t.Fatalf("an empty page under a block 200 tall is %v tall, its empty node in %v; want 200, and 360 by 440",
			g.content, probe.box)
	}
}
