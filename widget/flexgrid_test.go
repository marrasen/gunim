package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// open gives its one child the width w and no bound down, as a scroll
// view that scrolls up and down gives its content.
type open struct {
	child gunim.Node
	w     float32
}

func (o *open) Children() []gunim.Node { return []gunim.Node{o.child} }

func (o *open) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	kids.At(0).Layout(gunim.Constraints{Max: geom.Sz(o.w, 0)})
	kids.At(0).Place(geom.Point{})
	return c.Max
}

func (o *open) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

func closeTo(t *testing.T, what string, got, want float32) {
	t.Helper()
	if abs32(got-want) > 0.01 {
		t.Fatalf("%s is %v, want %v", what, got, want)
	}
}

// A column of sections taller than its window squeezes them by default.
// With Shrink off each keeps its height, and those that do not fit run
// past the column's end, as CSS's flex-shrink: 0 has them.
func TestAColumnWithShrinkOffKeepsEveryChildWhole(t *testing.T) {
	a, b, c := newSpot(20, 60), newSpot(20, 60), newSpot(20, 60)
	col := Column(a, b, c)
	col.Gap = theme.Fixed[float32](10)
	fr := &frame{child: col, size: geom.Sz(50, 100)}
	_, run := stage(t, fr)
	if b.box.H >= 60 {
		t.Fatalf("shrinking, the second section is %v tall, want squeezed under 60", b.box.H)
	}

	col.Shrink = false
	fr.size.W = 51 // a new size, so the column lays out again
	run(1)
	for i, s := range []*spot{a, b, c} {
		closeTo(t, "a section's height", s.box.H, 60)
		closeTo(t, "a section's top", s.at.Y, float32(i)*70)
	}
	if col.Layout(gunim.Tight(geom.Sz(51, 100)), gunim.Frame{}, gunim.Children{}) != geom.Sz(51, 100) {
		t.Fatal("the column outgrew the room it was given")
	}
}

// The same column in a scroll view is never short of room: every section
// keeps its height, Shrink on or off.
func TestAColumnInAScrollKeepsEveryChildWhole(t *testing.T) {
	a, b, c := newSpot(20, 60), newSpot(20, 60), newSpot(20, 60)
	stage(t, &frame{child: NewScroll(Column(a, b, c)), size: geom.Sz(50, 100)})
	for _, s := range []*spot{a, b, c} {
		closeTo(t, "a section's height", s.box.H, 60)
	}
	closeTo(t, "the last section's top", c.at.Y, 2*(60+Gap.Default()))
}

// Align places one child across the row in place of the row's Cross:
// start, centre, end, and stretched to the row's height.
func TestAlignPlacesOneChildAcrossARow(t *testing.T) {
	tall, start, mid, end, full := newSpot(10, 80), newSpot(10, 20), newSpot(10, 20), newSpot(10, 20), newSpot(10, 20)
	row := Row(tall, start, mid, end, full).Align(start, CrossStart).Align(end, CrossEnd).Align(full, CrossStretch)
	stage(t, &frame{child: row, size: geom.Sz(400, 100)})
	// The frame holds the row to 100 px; mid follows the row's centring.
	closeTo(t, "the started child's top", start.at.Y, 0)
	closeTo(t, "the centred child's top", mid.at.Y, 40)
	closeTo(t, "the ended child's top", end.at.Y, 80)
	closeTo(t, "the stretched child's top", full.at.Y, 0)
	closeTo(t, "the stretched child's height", full.box.H, 100)
}

// In a column, Align places one child across its width.
func TestAlignPlacesOneChildAcrossAColumn(t *testing.T) {
	a, b, c, d := newSpot(40, 10), newSpot(40, 10), newSpot(40, 10), newSpot(40, 10)
	col := Column(a, b, c, d).Align(b, CrossCenter).Align(c, CrossEnd).Align(d, CrossStretch)
	stage(t, &frame{child: col, size: geom.Sz(200, 300)})
	closeTo(t, "the first child's left", a.at.X, 0)
	closeTo(t, "the centred child's left", b.at.X, 80)
	closeTo(t, "the ended child's left", c.at.X, 160)
	closeTo(t, "the stretched child's width", d.box.W, 200)
}

// A row that stretches with no bound down, as in a page that scrolls, has
// every child as tall as the tallest: two cards side by side match.
func TestAStretchedRowWithNoBoundMatchesItsTallestChild(t *testing.T) {
	short, tall := newSpot(100, 30), newSpot(100, 70)
	row := Row(short, tall)
	row.Cross = CrossStretch
	stage(t, &frame{child: &open{child: row, w: 400}, size: geom.Sz(400, 300)})
	closeTo(t, "the short card's height", short.box.H, 70)
	closeTo(t, "the tall card's height", tall.box.H, 70)

	// Stretched alone, one child takes the row's height, set by the others.
	a, b := newSpot(100, 30), newSpot(100, 70)
	row2 := Row(a, b).Align(a, CrossStretch)
	stage(t, &frame{child: &open{child: row2, w: 400}, size: geom.Sz(400, 300)})
	closeTo(t, "the stretched child's height", a.box.H, 70)
	closeTo(t, "its top", a.at.Y, 0)
}

// A row centres its children across by default, and a column puts them
// at its left.
func TestARowCentresAndAColumnStartsByDefault(t *testing.T) {
	if Row().Cross != CrossCenter || Column().Cross != CrossStart {
		t.Fatalf("a row's Cross is %v and a column's %v, want centre and start", Row().Cross, Column().Cross)
	}
	if !Row().Shrink || !Column().Shrink {
		t.Fatal("a row or a column from its constructor does not shrink")
	}
}

// A gap in pixels from theme.Fixed sits between children as given.
func TestAFixedGapSitsBetweenChildren(t *testing.T) {
	a, b := newSpot(50, 20), newSpot(30, 20)
	row := topRow(a, b)
	row.Gap = theme.Fixed[float32](13)
	stage(t, &frame{child: row, size: geom.Sz(400, 100)})
	closeTo(t, "the second child's left", b.at.X, 63)
}

// A grid of a fixed, an auto, and two shared columns: the fixed one keeps
// its width, the auto one fits its widest child, and the shared ones split
// what is left 1:2. The second row is fixed, and the third fits its
// tallest child.
func TestAGridSizesMixedTracks(t *testing.T) {
	cells, nodes := make([]*spot, 0, 12), make([]gunim.Node, 0, 12)
	for i := range 12 {
		s := newSpot(float32(20+i), float32(10+i))
		cells, nodes = append(cells, s), append(nodes, s)
	}
	g := NewGrid([]Track{Px(100), Auto(), Fr(1), Fr(2)}, nodes...)
	g.Rows = []Track{Auto(), Px(40)}
	g.ColumnGap, g.RowGap = theme.Fixed[float32](10), theme.Fixed[float32](5)
	stage(t, &frame{child: g, size: geom.Sz(600, 400)})

	// Auto: the widest of 21, 25 and 29. Shared: 600 - 100 - 29 - 30 = 441.
	wantW := []float32{100, 29, 147, 294}
	wantX := []float32{0, 110, 149, 306}
	// Rows: the tallest of the first row's 10 to 13, then 40, then 18 to 21.
	wantH := []float32{13, 40, 21}
	wantY := []float32{0, 18, 63}
	for i, s := range cells {
		r, c := i/4, i%4
		closeTo(t, "a cell's width", s.box.W, wantW[c])
		closeTo(t, "a cell's left", s.at.X, wantX[c])
		closeTo(t, "a cell's height", s.box.H, wantH[r])
		closeTo(t, "a cell's top", s.at.Y, wantY[r])
	}
}

// Two option cards in a grid of two equal columns, with no bound down,
// take the height of the taller, and share the width.
func TestTwoCardsInAGridMatchTheTaller(t *testing.T) {
	a, b := newSpot(50, 40), newSpot(80, 78)
	g := NewGrid([]Track{Fr(1), Fr(1)}, a, b)
	g.ColumnGap = theme.Fixed[float32](12)
	stage(t, &frame{child: &open{child: g, w: 412}, size: geom.Sz(412, 300)})
	closeTo(t, "the first card's height", a.box.H, 78)
	closeTo(t, "the second card's height", b.box.H, 78)
	closeTo(t, "the first card's width", a.box.W, 200)
	closeTo(t, "the second card's left", b.at.X, 212)

	// With no bound across either, shared columns are as wide as the
	// widest needs, so they stay equal.
	c, d := newSpot(50, 40), newSpot(80, 40)
	g2 := NewGrid([]Track{Fr(1), Fr(1)}, c, d)
	stage(t, &frame{child: &loose{child: g2}, size: geom.Sz(400, 300)})
	closeTo(t, "the first column's width", c.box.W, 80)
	closeTo(t, "the second column's left", d.at.X, 80+Gap.Default())
}

// loose gives its child no bound either way.
type loose struct{ child gunim.Node }

func (l *loose) Children() []gunim.Node { return []gunim.Node{l.child} }

func (l *loose) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	kids.At(0).Layout(gunim.Constraints{})
	kids.At(0).Place(geom.Point{})
	return c.Max
}

func (l *loose) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// When a cell leaves, the cells after it glide back on every frame, never
// jumping, and come to rest in their new cells.
func TestGridCellsGlideWhenOneLeaves(t *testing.T) {
	spots, nodes := spotColumn(5)
	g := NewGrid([]Track{Px(100), Px(100)}, nodes...)
	g.ColumnGap, g.RowGap = theme.Fixed[float32](0), theme.Fixed[float32](0)
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	last := spots[4]
	closeTo(t, "the last cell's top", last.at.Y, 100)
	do(t, w, func(u *gunim.UI) { u.Remove(spots[0]) })
	prev := last.at
	moved := false
	for i := range 120 {
		run(1)
		// From (0, 100) to (100, 50), with the spring's slight overshoot,
		// and never a leap.
		d := last.at.Sub(prev)
		if last.at.X < -0.01 || last.at.X > 102 || last.at.Y < 49 || last.at.Y > 100.01 || d.X*d.X+d.Y*d.Y > 40*40 {
			t.Fatalf("frame %d: the last cell is at %v, from %v", i, last.at, prev)
		}
		if i == 2 && last.at != geom.Pt(0, 100) && last.at != geom.Pt(100, 50) {
			moved = true
		}
		prev = last.at
	}
	if !moved {
		t.Fatal("three frames after a cell left, the last cell was at an end, want on its way")
	}
	at(t, last, geom.Pt(100, 50))
}

// Children laid out at fractions of a pixel, by a fixed gap of 7.5 px and
// by three shared columns, are drawn at rest with their edges on whole
// pixels.
func TestChildrenAtFractionsAreDrawnOnWholePixels(t *testing.T) {
	nodes := make([]gunim.Node, 0, 3)
	for range 3 {
		nodes = append(nodes, &block{h: 30.25})
	}
	g := NewGrid([]Track{Fr(1), Fr(1), Fr(1)}, nodes...)
	g.ColumnGap = theme.Fixed[float32](7.5)
	row := topRow(newSpot(13.3, 10), g).Grow(g, 1)
	row.Gap = theme.Fixed[float32](7.5)
	w, run := stage(t, &frame{child: row, size: geom.Sz(401, 100)})
	run(60)
	rects := 0
	for _, op := range w.Offscreen().Ops() {
		o, ok := op.(*paint.RRectOp)
		if !ok {
			continue
		}
		rects++
		lo, hi := o.Transform.Apply(o.Rect.Min), o.Transform.Apply(o.Rect.Max)
		for _, v := range []float32{lo.X, lo.Y, hi.X, hi.Y} {
			if v != paint.Round(v) {
				t.Fatalf("a cell is drawn over %v to %v, want every edge on a whole pixel", lo, hi)
			}
		}
	}
	if rects != 3 {
		t.Fatalf("the frame drew %d cells, want 3", rects)
	}
	// The layout put them between pixels, so the test tells something.
	if x := float32(13.3 + 7.5); x == paint.Round(x) {
		t.Fatal("the grid starts on a whole pixel")
	}
}

// allocs measures what laying out its child again allocates, after the
// child has been laid out once at the same size.
type allocs struct {
	child gunim.Node
	n     float64
	run   bool
}

func (a *allocs) Children() []gunim.Node { return []gunim.Node{a.child} }

func (a *allocs) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	kid := kids.At(0)
	kid.Layout(c)
	if a.run {
		a.n = testing.AllocsPerRun(20, func() { kid.Layout(c) })
	}
	kid.Place(geom.Point{})
	return c.Max
}

func (a *allocs) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// Laying out a Flex or a Grid allocates nothing once it has laid out its
// children, overfull, growing, stretched and aligned alike.
func TestFlexAndGridLayOutWithoutAllocating(t *testing.T) {
	build := map[string]func() gunim.Node{
		"overfull column": func() gunim.Node {
			_, nodes := spotColumn(40)
			c := Column(nodes...)
			c.Grow(nodes[3], 1).Align(nodes[5], CrossStretch).Align(nodes[6], CrossEnd)
			return c
		},
		"row": func() gunim.Node {
			_, nodes := spotColumn(4)
			return Row(nodes...).Grow(nodes[1], 1).Align(nodes[2], CrossStretch)
		},
		"grid": func() gunim.Node {
			_, nodes := spotColumn(40)
			return NewGrid([]Track{Px(50), Auto(), Fr(1)}, nodes...)
		},
	}
	for name, make := range build {
		a := &allocs{child: make()}
		_, run := stage(t, &frame{child: a, size: geom.Sz(400, 300)})
		a.run = true
		run(1)
		if a.n > 0 {
			t.Errorf("laying out the %s allocated %v times", name, a.n)
		}
	}
}

// A fixed token holds its value in every theme, and two fixed values have
// keys apart.
func TestAFixedTokenHoldsItsValue(t *testing.T) {
	seven := theme.Fixed[float32](7)
	live := theme.NewLive(theme.Make("any", theme.Set(seven, 99)))
	if seven.Get(live) != 7 || seven.Get(nil) != 7 || seven.In(live.Active()) != 7 {
		t.Fatalf("a fixed 7 reads %v, %v and %v", seven.Get(live), seven.Get(nil), seven.In(live.Active()))
	}
	if eight := theme.Fixed[float32](8); eight.Key() == seven.Key() || seven.Key() == "" {
		t.Fatalf("fixed 7 and 8 have keys %q and %q, want two apart and set", seven.Key(), eight.Key())
	}
}

// counted is a node that counts its layouts and paints.
type counted struct {
	size          geom.Size
	laid, painted int
}

func (l *counted) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	l.laid++
	return c.Constrain(l.size)
}

func (l *counted) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) { l.painted++ }

// mover asks for a frame every frame, as a meter beside a still view does.
type mover struct{}

func (mover) Step(time.Duration) bool { return true }

func (mover) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(10, 10))
}

func (mover) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

// A still Steady child of a Flex or a Grid is carried from the frame
// before while something beside it moves: neither laid out nor painted
// again. That holds in a Grid, whose rows and columns measure their
// children first, and for children stretched to the tallest.
func TestSteadyChildrenOfAFlexOrAGridAreCarried(t *testing.T) {
	cases := map[string]func(a, b gunim.Node) gunim.Node{
		"column":       func(a, b gunim.Node) gunim.Node { return Column(a, b, mover{}) },
		"grid of Fr":   func(a, b gunim.Node) gunim.Node { return NewGrid([]Track{Fr(1), Fr(1), Fr(1)}, a, b, mover{}) },
		"grid of Auto": func(a, b gunim.Node) gunim.Node { return NewGrid([]Track{Auto(), Auto(), Auto()}, a, b, mover{}) },
		"open grid": func(a, b gunim.Node) gunim.Node {
			return &open{child: NewGrid([]Track{Fr(1), Auto()}, a, b, mover{}), w: 400}
		},
		"open stretched row": func(a, b gunim.Node) gunim.Node {
			r := Row(a, b, mover{})
			r.Cross = CrossStretch
			return &open{child: r, w: 400}
		},
		"row aligned": func(a, b gunim.Node) gunim.Node { return Row(a, b, mover{}).Align(a, CrossStretch) },
		"grid in a grid": func(a, b gunim.Node) gunim.Node {
			inner := NewGrid([]Track{Auto(), Fr(1)}, a, b)
			return NewGrid([]Track{Auto(), Fr(1)}, inner, mover{})
		},
	}
	key := func(gunim.Frame) (any, bool) { return 1, true }
	for name, build := range cases {
		short, tall := &counted{size: geom.Sz(50, 20)}, &counted{size: geom.Sz(50, 60)}
		_, run := stage(t, &frame{child: build(NewSteady(short, key), NewSteady(tall, key)), size: geom.Sz(400, 300)})
		run(5)
		was := [4]int{short.laid, short.painted, tall.laid, tall.painted}
		run(30)
		now := [4]int{short.laid, short.painted, tall.laid, tall.painted}
		if now != was {
			t.Errorf("%s: in 30 frames the still cells were laid out and painted %v times, want none",
				name, [4]int{now[0] - was[0], now[1] - was[1], now[2] - was[2], now[3] - was[3]})
		}
	}
}

// A Column in a Grid's cell glides its children when one leaves, as it
// does alone: being measured first moves none of them.
func TestAColumnInAGridCellGlides(t *testing.T) {
	spots, nodes := spotColumn(3)
	g := NewGrid([]Track{Auto(), Fr(1)}, Column(nodes...), newSpot(10, 10))
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 400)})
	last := spots[2]
	closeTo(t, "the last spot's top", last.at.Y, 2*(50+Gap.Default()))
	do(t, w, func(u *gunim.UI) { u.Remove(spots[0]) })
	run(3)
	if y := last.at.Y; y >= 2*(50+Gap.Default())-0.1 || y <= 50+Gap.Default()+0.1 {
		t.Fatalf("three frames after a spot left, the last is at y %v, want on its way", y)
	}
	run(120)
	closeTo(t, "the last spot's top", last.at.Y, 50+Gap.Default())
}

// A shared column the fixed ones leave no room for is a sliver at the end
// of them, and Px(0) is a column of no width.
func TestAGridsSqueezedColumnsStayThin(t *testing.T) {
	a, b := newSpot(80, 20), newSpot(120, 20)
	g := NewGrid([]Track{Px(300), Fr(1)}, a, b)
	g.ColumnGap = theme.Fixed[float32](8)
	stage(t, &frame{child: g, size: geom.Sz(250, 300)})
	closeTo(t, "the shared cell's left", b.at.X, 308)
	if b.box.W > 1 {
		t.Fatalf("the shared cell is %v wide, want a sliver", b.box.W)
	}

	c, d := newSpot(80, 20), newSpot(120, 20)
	g2 := NewGrid([]Track{Px(0), Auto()}, c, d)
	g2.ColumnGap = theme.Fixed[float32](8)
	stage(t, &frame{child: g2, size: geom.Sz(400, 300)})
	closeTo(t, "the second cell's left", d.at.X, 8)
}

// The zero token names nothing: it reads as T's zero value, in any theme,
// and two of different types live side by side.
func TestTheZeroTokenReadsAsZero(t *testing.T) {
	live := theme.NewLive(theme.Make("any"))
	var n theme.Token[float32]
	var s theme.Token[string]
	if n.Get(live) != 0 || s.Get(live) != "" || n.In(live.Active()) != 0 {
		t.Fatal("a zero token read as something")
	}
}

// A fixed pointer is keyed by its address, so a face that fills itself in
// later keeps its key.
func TestAFixedPointerIsKeyedByItsAddress(t *testing.T) {
	face := Font.Default()
	if k := theme.Fixed(face).Key(); k != fmt.Sprintf("=%T %p", face, face) {
		t.Fatalf("a fixed face has key %.80q", k)
	}
}

// A child that fills whatever height it is given, as a centred column or a
// scroll view, in a row as tall as its tallest child, takes its own
// height: the row is measured with no bound down.
func TestAFillingChildInAnAutoRowTakesItsOwnHeight(t *testing.T) {
	col := Column(newSpot(50, 20))
	col.Justify = JustifyCenter
	b := newSpot(50, 20)
	g := NewGrid([]Track{Fr(1)}, col, b)
	stage(t, &frame{child: g, size: geom.Sz(400, 400)})
	closeTo(t, "the second row's top", b.at.Y, 20+Gap.Default())

	c := newSpot(50, 20)
	g2 := NewGrid([]Track{Fr(1)}, NewScroll(Column(newSpot(50, 50))), c)
	stage(t, &frame{child: g2, size: geom.Sz(400, 400)})
	closeTo(t, "the row under a scroll view's top", c.at.Y, 50+Gap.Default())
}

// A Fold opening beside a Row or a centred Column in a grid's row grows the
// row, and the child centred in it stays in its middle on every frame.
func TestAChildCentredInAGrowingRowKeepsUpOnEveryFrame(t *testing.T) {
	cases := map[string]func(s *spot) (gunim.Node, bool){
		"row": func(s *spot) (gunim.Node, bool) { return Row(s), false },
		"column with no bound down": func(s *spot) (gunim.Node, bool) {
			c := Column(s)
			c.Justify = JustifyCenter
			return c, true
		},
	}
	for name, build := range cases {
		s := newSpot(40, 20)
		middle, unbounded := build(s)
		fold := NewFold(newSpot(50, 200), false)
		g := NewGrid([]Track{Fr(1), Fr(1)}, middle, fold)
		var root gunim.Node = g
		if unbounded {
			root = &open{child: g, w: 400}
		}
		w, run := stage(t, &frame{child: root, size: geom.Sz(400, 400)})
		do(t, w, func(u *gunim.UI) { fold.SetOpen(true, u) })
		grew := false
		for i := range 90 {
			run(1)
			h := g.heights[0]
			grew = grew || h > 30
			if lag := s.at.Y + 10 - h/2; lag > 1 || lag < -1 {
				t.Fatalf("%s, frame %d: the child's middle is %v from the row's, %v tall", name, i, lag, h)
			}
		}
		if !grew {
			t.Fatalf("%s: the row never grew", name)
		}
	}
}

// A button in a Column that a Row stretches, or that a Grid measures
// before it lays it out, takes a click: the Column and all in it are laid
// out, at their places.
func TestAButtonInAStretchedOrMeasuredColumnTakesAClick(t *testing.T) {
	for _, grid := range []bool{false, true} {
		b := NewButton("Go")
		clicks := 0
		b.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
		col := Column(b, newSpot(100, 120))
		tall := newSpot(100, 20)
		var root gunim.Node = Row(col, tall).Align(col, CrossStretch)
		if grid {
			root = NewGrid([]Track{Auto(), Auto()}, col, tall)
		}
		w, run := stage(t, &frame{child: &open{child: root, w: 400}, size: geom.Sz(400, 300)})
		run(3)
		clickAt(w, run, geom.Pt(15, 12))
		if clicks != 1 {
			t.Errorf("in a grid %v: a click on the button gave %d clicks", grid, clicks)
		}
	}
}
