package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// placed puts its one child at a fixed point, at the child's own size, as a test needs a box on a half pixel.
type placed struct {
	child gunim.Node
	at    geom.Point
}

func (p *placed) Children() []gunim.Node { return []gunim.Node{p.child} }

func (p *placed) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	kid := kids.At(0)
	kid.Layout(gunim.Loose(c.Max))
	kid.Place(p.at)
	return c.Max
}

func (p *placed) Paint(pt *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(pt)
}

// A box pads its child, keeps its fixed and least sizes inside what its parent allows, stretches the child over the
// room by default, and places it at its own size where Align says.
func TestABoxSizesAndPlacesItsChild(t *testing.T) {
	kid := newSpot(40, 20)
	b := NewBox(kid)
	b.Padding = theme.Fixed(geom.Insets{Top: 4, Right: 6, Bottom: 8, Left: 10})
	fr := &frame{child: &placed{child: b}, size: geom.Sz(400, 300)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	box := func() geom.Rect {
		t.Helper()
		r, ok := u.Bounds(b)
		if !ok {
			t.Fatal("the box was not drawn")
		}
		return r
	}
	if got := box(); got.Size() != geom.Sz(56, 32) || kid.at != geom.Pt(10, 4) || kid.box != geom.Sz(40, 20) {
		t.Fatalf("a padded box is %v with its child at %v, %v; want 56×32, the child at 10,4, 40×20", got, kid.at, kid.box)
	}

	b.Width, b.Height = 100, 60
	u.Invalidate()
	run(1)
	if got := box(); got.Size() != geom.Sz(100, 60) || kid.box != geom.Sz(84, 48) {
		t.Fatalf("a fixed box is %v and stretches its child to %v; want 100×60 and 84×48", got.Size(), kid.box)
	}

	for _, c := range []struct {
		a    Align
		want geom.Point
	}{
		{AtTopLeft, geom.Pt(10, 4)},
		{AtCenter, geom.Pt(10+22, 4+14)},
		{AtBottomRight, geom.Pt(10+44, 4+28)},
		{AtLeft, geom.Pt(10, 4+14)},
		{AlignAt(0.25, 1), geom.Pt(10+11, 4+28)},
	} {
		b.Align = c.a
		u.Invalidate()
		run(1)
		if kid.at != c.want || kid.box != geom.Sz(40, 20) {
			t.Errorf("aligned %+v the child is at %v, %v; want %v at its own 40×20", c.a, kid.at, kid.box, c.want)
		}
	}

	// The parent's limits come first, and a least size counts where the child is smaller.
	b.Width, b.Height, b.Align = 1000, 0, AtCenter
	b.MinHeight = 50
	u.Invalidate()
	run(1)
	if got := box(); got.Size() != geom.Sz(400, 50) {
		t.Fatalf("a box 1000 wide in 400 of room, at least 50 tall, is %v", got.Size())
	}

	// An empty box takes its fixed size, or its padding.
	e := NewBox(nil)
	e.Width, e.Height = 7, 9
	fr.child = &placed{child: e}
	w2, run2 := stage(t, fr)
	u2 := stageUI(t, w2, run2)
	if r, _ := u2.Bounds(e); r.Size() != geom.Sz(7, 9) {
		t.Fatalf("an empty 7×9 box is %v", r.Size())
	}
}

// A box draws its fill, its edge and its first shadow in one rounded rectangle, one more for each other shadow and
// one for each side in Sides; an unset box draws nothing.
func TestABoxDrawsInFewQuads(t *testing.T) {
	size := geom.Sz(120, 40)
	if ops := painted(NewBox(nil), size); len(ops) != 0 {
		t.Fatalf("an unset box drew %d ops", len(ops))
	}
	fill := color.NRGBA{R: 0x1a, G: 0x1d, B: 0x24, A: 0xff}
	line := color.NRGBA{R: 0x26, G: 0x2a, B: 0x33, A: 0xff}
	drop := paint.Shadow{Offset: geom.Pt(0, 6), Blur: 16, Color: color.NRGBA{A: 0x66}}
	ring := paint.Shadow{Spread: 1, Color: line}

	b := NewBox(nil)
	b.Fill, b.Radius, b.Edge = theme.Fixed(fill), theme.Fixed[float32](10), theme.Fixed(line)
	b.Shadows = []theme.Token[paint.Shadow]{theme.Fixed(ring), theme.Fixed(drop)}
	rr := rrects(painted(b, size))
	if len(rr) != 2 {
		t.Fatalf("a box with a fill, an edge and two shadows drew %d rounded rectangles, want 2", len(rr))
	}
	under, top := rr[0], rr[1]
	if under.Shadow != drop || under.Fill != (paint.Fill{}) {
		t.Errorf("the second shadow is drawn as %+v, want it first, alone", under)
	}
	if top.Fill.Solid != fill || top.Radius != 10 || top.Shadow != ring || top.Inset[0] != (paint.Shadow{Spread: 1, Color: line}) {
		t.Errorf("the box is drawn as %+v, want its fill, radius, first shadow and a 1 px edge inside", top)
	}

	b.EdgeWidth = theme.Fixed[float32](1.5)
	if rr := rrects(painted(b, size)); rr[1].Inset[0].Spread != 1.5 {
		t.Errorf("an edge 1.5 wide is drawn %v wide", rr[1].Inset[0].Spread)
	}

	// Sides draw straight lines along the edges they pick, and no ring.
	b.Shadows, b.EdgeWidth = nil, theme.Token[float32]{}
	b.Sides = EdgeRight | EdgeBottom
	rr = rrects(painted(b, size))
	if len(rr) != 3 || rr[0].Inset[0].Color.A != 0 {
		t.Fatalf("a box with lines on two sides drew %d rounded rectangles, the first %+v; want its fill and two lines", len(rr), rr[0])
	}
	if rr[1].Rect != geom.Rc(119, 0, 1, 40) || rr[2].Rect != geom.Rc(0, 39, 120, 1) || rr[1].Fill.Solid != line {
		t.Errorf("the lines are %v and %v, want the right and bottom edges", rr[1].Rect, rr[2].Rect)
	}

	// A fill with an end runs down the box.
	end := color.NRGBA{R: 0x2b, G: 0x55, B: 0xc0, A: 0xff}
	g := NewBox(nil)
	g.Fill, g.FillEnd = theme.Fixed(fill), theme.Fixed(end)
	rr = rrects(painted(g, size))
	if len(rr) != 1 || rr[0].Fill.Gradient == nil {
		t.Fatalf("a gradient box drew %d rounded rectangles, the first with no gradient", len(rr))
	}
	if gr := rr[0].Fill.Gradient; gr.Start != fill || gr.End != end || gr.From != (geom.Point{}) || gr.To != geom.Pt(0, 40) {
		t.Errorf("the gradient is %+v, want %v at the top to %v at the bottom", gr, fill, end)
	}
	again := rrects(painted(g, size))
	if again[0].Fill.Gradient != rr[0].Fill.Gradient {
		t.Error("a box made its gradient anew for a frame that draws it the same")
	}
	if spilt := spills(painted(b, size), size, 0); len(spilt) > 0 {
		t.Errorf("a box drew outside itself: %v", spilt)
	}
}

// A card is a box with the card's tokens: a theme that sets the card's edge rings every card.
func TestACardIsABoxWithTheCardsLook(t *testing.T) {
	edge := color.NRGBA{R: 0x50, G: 0x60, B: 0x70, A: 0xff}
	th := theme.NewLive(theme.Make("ringed", theme.Set(CardEdge, edge), theme.Set(CardRadius, 6)))
	c := NewCard(nil)
	rr := rrects(paintedIn(c, geom.Sz(100, 50), th))
	if len(rr) != 1 || rr[0].Fill.Solid != CardFill.Default() || rr[0].Radius != 6 || rr[0].Inset[0] != (paint.Shadow{Spread: 1, Color: edge}) {
		t.Fatalf("a card in a theme with an edge is drawn as %+v", rr)
	}
	if rr := rrects(paintedIn(c, geom.Sz(100, 50), theme.NewLive(Dark()))); len(rr) != 1 || rr[0].Inset[0].Color.A != 0 {
		t.Fatalf("a card in the dark theme is drawn as %+v, want its fill alone", rr)
	}
}

// A box is carried while its child is: it gives its child's key, and an empty box always draws the same.
func TestABoxIsSteadyWhileItsChildIs(t *testing.T) {
	var f gunim.Frame
	if _, ok := NewBox(newSpot(1, 1)).SteadyKey(f); ok {
		t.Error("a box round a child with no key says it draws the same")
	}
	n := 3
	steady := NewSteady(newSpot(1, 1), func(gunim.Frame) (any, bool) { return n, true })
	b := NewBox(steady)
	k1, ok := b.SteadyKey(f)
	n++
	k2, _ := b.SteadyKey(f)
	if !ok || k1 == k2 {
		t.Errorf("a box round a steady child gives keys %v and %v as the child's changes, want them apart", k1, k2)
	}
	if _, ok := NewBox(nil).SteadyKey(f); !ok {
		t.Error("an empty box says it may draw differently")
	}
}

// boxEdges returns where the window's last frame drew the box filled with fill, in window space.
func boxEdges(t *testing.T, w *gunim.Window, fill color.NRGBA) geom.Rect {
	t.Helper()
	for _, op := range w.Offscreen().Ops() {
		if o, ok := op.(*paint.RRectOp); ok && o.Fill.Solid == fill {
			return geom.Rect{Min: o.Transform.Apply(o.Rect.Min), Max: o.Transform.Apply(o.Rect.Max)}
		}
	}
	t.Fatal("the frame drew no box")
	return geom.Rect{}
}

// A box laid out on a half pixel stands on whole pixels at rest, through every frame of a theme switch that glides
// its colours, and its 1 px edge covers one row of pixels, as Chrome draws it.
func TestABoxsEdgeIsCrispOnAHalfPixel(t *testing.T) {
	fill := color.NRGBA{R: 0x20, G: 0x24, B: 0x2d, A: 0xff}
	line := color.NRGBA{R: 0xd0, G: 0xd4, B: 0xdd, A: 0xff}
	b := NewBox(nil)
	b.Fill, b.Edge, b.Width, b.Height = theme.Fixed(fill), theme.Fixed(line), 81.5, 30.5
	bottom := NewBox(nil)
	bottom.Fill, bottom.Edge, bottom.Sides, bottom.Width, bottom.Height = theme.Fixed(fill), theme.Fixed(line), EdgeBottom, 60, 20
	ground := NewBox(nil)
	ground.Width, ground.Height = 300, 200
	o := NewOverlay(ground).Add(b, AtTopLeft, geom.Pt(10.5, 10.5)).Add(bottom, AtTopLeft, geom.Pt(20.5, 60.5))
	w, run := stage(t, &frame{child: o, size: geom.Sz(300, 200)})
	u := stageUI(t, w, run)
	run(2)
	whole := func(r geom.Rect) bool {
		return r.Min.X == paint.Round(r.Min.X) && r.Min.Y == paint.Round(r.Min.Y) &&
			r.Max.X == paint.Round(r.Max.X) && r.Max.Y == paint.Round(r.Max.Y)
	}
	got := boxEdges(t, w, fill)
	if !whole(got) {
		t.Fatalf("at rest a box laid out at 10.5, 10.5 is drawn over %v, want whole pixels", got)
	}
	// Every frame of a theme switch keeps it there.
	do(t, w, func(u *gunim.UI) { u.UseTheme(Light()) })
	for i := range 40 {
		run(1)
		if r := boxEdges(t, w, fill); r != got {
			t.Fatalf("frame %d of a theme switch drew the box over %v, then %v", i, got, r)
		}
	}

	img := gunimtest.Pixels(t, w)
	top := int(got.Min.Y)
	mid := int(got.Min.X+got.Max.X) / 2
	if c := img.At(mid, top); !colourNear(c, line, 12) {
		t.Errorf("the edge's row %d is %v, want the edge's %v", top, c, line)
	}
	if c := img.At(mid, top+1); !colourNear(c, fill, 12) {
		t.Errorf("the row under the edge is %v, want the fill's %v: the edge spread over two rows", c, fill)
	}
	left := int(got.Min.X)
	if c := img.At(left, int(got.Min.Y+got.Max.Y)/2); !colourNear(c, line, 12) {
		t.Errorf("the edge's column %d is %v, want the edge's %v", left, c, line)
	}
	if c := img.At(left+1, int(got.Min.Y+got.Max.Y)/2); !colourNear(c, fill, 12) {
		t.Errorf("the column in from the edge is %v, want the fill's %v", c, fill)
	}
	// The bottom side is one crisp row too.
	r, _ := u.Bounds(bottom)
	row := int(paint.Round(r.Max.Y)) - 1
	x := int(r.Min.X+r.Max.X) / 2
	if c := img.At(x, row); !colourNear(c, line, 12) {
		t.Errorf("the bottom line's row %d is %v, want %v", row, c, line)
	}
	if c := img.At(x, row-1); !colourNear(c, fill, 12) {
		t.Errorf("the row over the bottom line is %v, want the fill's %v", c, fill)
	}
}

// Children over a base sit at their places, take the base's clicks where they cover it, and are read after it.
func TestAnOverlayPlacesItsChildrenOverItsBase(t *testing.T) {
	base := newSpot(300, 200)
	badge, scrim, menu := newSpot(20, 10), newSpot(5, 5), newSpot(60, 40)
	o := NewOverlay(base).
		Add(scrim, Align{}, geom.Point{}).
		Add(badge, AtTopRight, geom.Pt(-4, 4)).
		Add(menu, AtTopLeft, geom.Pt(100, 50))
	fr := &frame{child: &placed{child: o}, size: geom.Sz(400, 300)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	if r, _ := u.Bounds(o); r.Size() != geom.Sz(300, 200) {
		t.Fatalf("the overlay is %v, want its base's 300×200", r.Size())
	}
	at(t, badge, geom.Pt(300-20-4, 4))
	at(t, menu, geom.Pt(100, 50))
	if scrim.at != (geom.Point{}) || scrim.box != geom.Sz(300, 200) {
		t.Fatalf("the zero Align put the scrim at %v, %v, want it over the whole base", scrim.at, scrim.box)
	}

	// The topmost child under the pointer takes the press.
	click(w, 110, 60)
	run(1)
	if len(menu.events) == 0 || len(base.events) != 0 {
		t.Fatalf("a click on the menu reached the menu %d times and the base %d", len(menu.events), len(base.events))
	}
	o2 := NewOverlay(base).Add(menu, AtCenter, geom.Point{})
	fr.child = &placed{child: o2}
	w2, run2 := stage(t, fr)
	menu.events, base.events = nil, nil
	click(w2, 10, 10)
	run2(1)
	if len(base.events) == 0 || len(menu.events) != 0 {
		t.Fatalf("a click beside the menu reached the base %d times and the menu %d", len(base.events), len(menu.events))
	}
	click(w2, 150, 100)
	run2(1)
	if len(menu.events) == 0 {
		t.Fatal("a click on the centred menu missed it")
	}
}

// A screen reader reads an overlay's base first, then its children in the order they were added.
func TestAnOverlayReadsItsBaseFirst(t *testing.T) {
	o := NewOverlay(NewButton("Base")).
		Add(NewButton("One"), AtTopRight, geom.Point{}).
		Add(NewButton("Two"), AtTopLeft, geom.Point{})
	w, run := stage(t, &frame{child: o, size: geom.Sz(300, 200)})
	w.Offscreen().ListenForAccess()
	run(2)
	var got []string
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Role == access.RoleButton {
			got = append(got, n.Name)
		}
		for _, c := range n.Children {
			walk(c)
		}
	}
	walk(w.Offscreen().AccessTree().Root)
	if len(got) != 3 || got[0] != "Base" || got[1] != "One" || got[2] != "Two" {
		t.Fatalf("a screen reader reads %q, want Base, One, Two", got)
	}
}

// A child moved with Place springs there from where it shows, on every frame, and lands; a base that changes size
// takes its children along at once.
func TestAnOverlaysChildSpringsToANewPlace(t *testing.T) {
	base, kid := newSpot(300, 200), newSpot(20, 10)
	o := NewOverlay(base).Add(kid, AtTopLeft, geom.Pt(10, 10))
	fr := &frame{child: &placed{child: o}, size: geom.Sz(400, 300)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	at(t, kid, geom.Pt(10, 10))

	// Before the first layout a place jumps.
	o2 := NewOverlay(newSpot(100, 100))
	early := newSpot(10, 10)
	o2.Add(early, AtTopLeft, geom.Point{})
	o2.Place(early, AtBottomRight, geom.Point{}, nil)
	stage(t, &frame{child: o2, size: geom.Sz(100, 100)})
	at(t, early, geom.Pt(90, 90))

	do(t, w, func(u *gunim.UI) { o.Place(kid, AtBottomRight, geom.Pt(-10, -10), u) })
	want := geom.Pt(300-20-10, 200-10-10)
	last := kid.at
	moved := false
	for i := range 120 {
		run(1)
		d := kid.at.Sub(last)
		if kid.at.X < 10 || kid.at.Y < 10 || kid.at.X > want.X+4 || kid.at.Y > want.Y+4 {
			t.Fatalf("frame %d: the child is at %v, outside its way from 10,10 to %v", i, kid.at, want)
		}
		if d.X > 120 || d.Y > 90 {
			t.Fatalf("frame %d: the child jumped from %v to %v", i, last, kid.at)
		}
		if kid.at != want && kid.at != (geom.Pt(10, 10)) {
			moved = true
		}
		last = kid.at
	}
	if !moved {
		t.Fatal("the child never showed between its places")
	}
	at(t, kid, want)

	// The base grows: the child keeps to its corner on the next frame.
	base.size = geom.Sz(350, 250)
	u.Invalidate()
	run(1)
	at(t, kid, geom.Pt(350-20-10, 250-10-10))
}
