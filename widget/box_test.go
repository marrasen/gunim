package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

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

	// Sides draw in the same rounded rectangle, as inset shadows moved off the sides they light, and no ring.
	b.Shadows, b.EdgeWidth = nil, theme.Token[float32]{}
	for _, c := range []struct {
		sides Sides
		want  [2]geom.Point
	}{
		{EdgeRight, [2]geom.Point{geom.Pt(-1, 0)}},
		{EdgeTop, [2]geom.Point{geom.Pt(0, 1)}},
		{EdgeRight | EdgeBottom, [2]geom.Point{geom.Pt(-1, -1)}},
		{EdgeTop | EdgeBottom, [2]geom.Point{geom.Pt(0, 1), geom.Pt(0, -1)}},
		{EdgeTop | EdgeRight | EdgeBottom, [2]geom.Point{geom.Pt(-1, 1), geom.Pt(0, -1)}},
		{EdgeLeft | EdgeTop | EdgeRight, [2]geom.Point{geom.Pt(1, 1), geom.Pt(-1, 0)}},
	} {
		b.Sides = c.sides
		rr = rrects(painted(b, size))
		if len(rr) != 1 {
			t.Fatalf("a box with lines on sides %04b drew %d rounded rectangles, want 1", c.sides, len(rr))
		}
		in := rr[0].Inset
		for i := range in {
			if c.want[i] == (geom.Point{}) {
				if in[i].Color.A != 0 {
					t.Errorf("sides %04b drew an inset shadow too many: %+v", c.sides, in[i])
				}
				continue
			}
			if in[i].Offset != c.want[i] || in[i].Spread != 0 || in[i].Color != line {
				t.Errorf("sides %04b drew inset %d as %+v, want it moved %v in the edge's colour", c.sides, i, in[i], c.want[i])
			}
		}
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
	// Through a glide of its colours it draws its two gradients in turn, each frame's apart from the frame before's.
	seen := map[*paint.Gradient]bool{}
	var last *paint.Gradient
	for i := range 20 {
		g.Fill = theme.Fixed(color.NRGBA{R: uint8(i), A: 0xff})
		gr := rrects(painted(g, size))[0].Fill.Gradient
		if gr == last || gr.Start.R != uint8(i) {
			t.Fatalf("frame %d of a glide drew %+v, over the frame before's", i, gr)
		}
		seen[gr], last = true, gr
	}
	if len(seen) != 2 {
		t.Errorf("a gliding gradient box made %d gradients, want its own 2", len(seen))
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
	if _, ok := NewOverlay(steady).Add(newSpot(1, 1), AtCenter, geom.Point{}).SteadyKey(f); ok {
		t.Error("an overlay with a child that has no key says it draws the same")
	}
	o := NewOverlay(steady).Add(NewBox(nil), AtCenter, geom.Point{})
	k1, ok = o.SteadyKey(f)
	n++
	if k2, _ := o.SteadyKey(f); !ok || k1 == k2 {
		t.Errorf("an overlay of steady parts gives keys %v and %v as its base's changes, want them apart", k1, k2)
	}
}

// A box laid out on a half pixel stands on whole pixels at rest, through every frame of a theme switch that glides
// its colours, and its 1 px edge covers one row of device pixels, as Chrome draws it: at a scale of 1, and at the
// fractional scales of 1.25 and 1.5 too. A line down one side of a rounded box follows its corners.
func TestABoxsEdgeIsCrispOnAHalfPixel(t *testing.T) {
	fill := color.NRGBA{R: 0x20, G: 0x24, B: 0x2d, A: 0xff}
	line := color.NRGBA{R: 0xd0, G: 0xd4, B: 0xdd, A: 0xff}
	for _, zoom := range []float32{1, 1.25, 1.5} {
		b := NewBox(nil)
		b.Fill, b.Edge, b.Width, b.Height = theme.Fixed(fill), theme.Fixed(line), 81.5, 30.5
		bottom := NewBox(nil)
		bottom.Fill, bottom.Edge, bottom.Sides, bottom.Width, bottom.Height = theme.Fixed(fill), theme.Fixed(line), EdgeBottom, 60, 20
		round := NewBox(nil)
		round.Fill, round.Edge, round.Sides, round.Radius = theme.Fixed(fill), theme.Fixed(line), EdgeRight, theme.Fixed[float32](10)
		round.Width, round.Height = 80, 40
		ground := NewBox(nil)
		ground.Width, ground.Height = 300, 200
		o := NewOverlay(ground).Add(b, AtTopLeft, geom.Pt(10.5, 10.5)).Add(bottom, AtTopLeft, geom.Pt(20.5, 60.5)).
			Add(round, AtTopLeft, geom.Pt(150.5, 100.5))
		w, run := stage(t, &frame{child: o, size: geom.Sz(300, 200)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		run(2)
		sc := w.Offscreen().Scale()
		device := func(n gunim.Node) geom.Rect {
			r, ok := u.Bounds(n)
			if !ok {
				t.Fatalf("at zoom %v a box was not drawn", zoom)
			}
			return geom.Rect{Min: r.Min.Mul(sc), Max: r.Max.Mul(sc)}
		}
		whole := func(r geom.Rect) bool {
			for _, v := range []float32{r.Min.X, r.Min.Y, r.Max.X, r.Max.Y} {
				if d := v - paint.Round(v); d > 1e-3 || d < -1e-3 {
					return false
				}
			}
			return true
		}
		got := device(b)
		if !whole(got) {
			t.Fatalf("at zoom %v and rest a box laid out at 10.5, 10.5 is drawn over %v device pixels, want whole ones", zoom, got)
		}

		img := gunimtest.Pixels(t, w)
		near := func(x, y int, want color.NRGBA, what string) {
			t.Helper()
			if c := img.At(x, y); !colourNear(c, want, 12) {
				t.Errorf("at zoom %v %s, pixel %d,%d, is %v, want %v", zoom, what, x, y, c, want)
			}
		}
		top, mid := int(got.Min.Y), int(got.Min.X+got.Max.X)/2
		near(mid, top, line, "the edge's top row")
		near(mid, top+1, fill, "the row under the edge")
		left, midY := int(got.Min.X), int(got.Min.Y+got.Max.Y)/2
		near(left, midY, line, "the edge's left column")
		near(left+1, midY, fill, "the column in from the edge")

		r := device(bottom)
		row, x := int(r.Max.Y)-1, int(r.Min.X+r.Max.X)/2
		near(x, row, line, "the bottom line's row")
		near(x, row-1, fill, "the row over the bottom line")

		r = device(round)
		col, y := int(r.Max.X)-1, int(r.Min.Y+r.Max.Y)/2
		near(col, y, line, "the right line's column")
		near(col-1, y, fill, "the column in from the right line")
		near(col, int(r.Min.Y), Background.Default(), "the box's rounded top right corner")
		if zoom == 1 {
			// Every frame of a theme switch keeps it there.
			do(t, w, func(u *gunim.UI) { u.UseTheme(Light()) })
			for i := range 40 {
				run(1)
				if r := device(b); r != got {
					t.Fatalf("frame %d of a theme switch drew the box over %v, then %v", i, got, r)
				}
			}
		}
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

// A child moved with Place springs there from where it shows, on every frame, and lands. Placed again mid-glide, at
// the same place or another, it carries on at the pace it had. A base that changes size takes its children along at
// once.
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

	length := func(p geom.Point) float32 { return float32(math.Hypot(float64(p.X), float64(p.Y))) }
	// glide runs n frames and returns each frame's step. It fails on a step longer than a fifth of the way, about 62
	// px, and on one 30 px longer or shorter than the step before: a jump, or a stop.
	var prev float32
	glide := func(n int) []float32 {
		t.Helper()
		steps := make([]float32, 0, n)
		for i := range n {
			last := kid.at
			run(1)
			step := length(kid.at.Sub(last))
			if step > 62 || step-prev > 30 || prev-step > 30 {
				t.Fatalf("frame %d: the child stepped %v px after %v, from %v to %v", i, step, prev, last, kid.at)
			}
			steps, prev = append(steps, step), step
		}
		return steps
	}
	want := geom.Pt(300-20-10, 200-10-10)
	do(t, w, func(u *gunim.UI) { o.Place(kid, AtBottomRight, geom.Pt(-10, -10), u) })
	steps := glide(6)
	if steps[5] < 3 {
		t.Fatalf("six frames into a glide of %v px the child steps %v px", length(want.Sub(geom.Pt(10, 10))), steps[5])
	}
	// The same place again changes nothing.
	do(t, w, func(u *gunim.UI) { o.Place(kid, AtBottomRight, geom.Pt(-10, -10), u) })
	again := glide(1)
	if again[0] < steps[5]*0.7 {
		t.Fatalf("placed again where it was heading, the child's step fell from %v to %v px", steps[5], again[0])
	}
	// Another place mid-glide carries the pace on toward it.
	do(t, w, func(u *gunim.UI) { o.Place(kid, AtBottomRight, geom.Pt(-40, -10), u) })
	turned := glide(1)
	if turned[0] < again[0]*0.5 {
		t.Fatalf("placed elsewhere mid-glide, the child's step fell from %v to %v px", again[0], turned[0])
	}
	glide(120)
	want = geom.Pt(300-20-40, 200-10-10)
	at(t, kid, want)

	// The base grows: the child keeps to its corner on the next frame.
	base.size = geom.Sz(350, 250)
	u.Invalidate()
	run(1)
	at(t, kid, geom.Pt(350-20-40, 250-10-10))

	// A child inserted once the overlay shows stands at its place on its first frame, and one placed before it is
	// inserted is left alone.
	late := newSpot(30, 30)
	o.Place(late, AtCenter, geom.Point{}, nil)
	if _, ok := o.items[late]; ok {
		t.Fatal("placing a node that is no child of the overlay kept it")
	}
	do(t, w, func(u *gunim.UI) { o.Insert(late, AtBottomRight, geom.Pt(-5, -5), u) })
	run(1)
	at(t, late, geom.Pt(350-30-5, 250-30-5))
	if o.Step(time.Second / 60) {
		t.Fatal("a child inserted once the overlay showed springs")
	}

	// A child removed leaves no trace.
	do(t, w, func(u *gunim.UI) { u.Remove(late) })
	run(60)
	if _, ok := o.items[late]; ok || len(o.nodes) != 2 {
		t.Fatalf("a removed child is kept: %d nodes", len(o.nodes))
	}
	// Nor does a child added and never inserted.
	never := newSpot(5, 5)
	o.Add(never, AtCenter, geom.Point{})
	u.Invalidate()
	run(1)
	if _, ok := o.items[never]; ok || len(o.nodes) != 2 {
		t.Fatalf("a child added once the overlay showed, and never inserted, is kept: %d nodes", len(o.nodes))
	}
}

// A Box round a still Steady child, and an Overlay of them, are carried from the frame before while something beside
// them moves, in a Grid's cell and in a stretched Row as in a Column: neither the box's child nor the overlay's base
// and children are laid out or painted again. The frame a key changes lays a boxed child out as often as a bare one.
func TestBoxesAndOverlaysInAGridOrARowAreCarried(t *testing.T) {
	cases := map[string]func(kids ...gunim.Node) gunim.Node{
		"column":     func(kids ...gunim.Node) gunim.Node { return Column(append(kids, mover{})...) },
		"grid of Fr": func(kids ...gunim.Node) gunim.Node { return NewGrid([]Track{Fr(1), Fr(1)}, append(kids, mover{})...) },
		"grid of Auto": func(kids ...gunim.Node) gunim.Node {
			return NewGrid([]Track{Auto(), Auto()}, append(kids, mover{})...)
		},
		"stretched row": func(kids ...gunim.Node) gunim.Node {
			r := Row(append(kids, mover{})...)
			r.Cross = CrossStretch
			return &open{child: r, w: 400}
		},
		"row aligned": func(kids ...gunim.Node) gunim.Node {
			r := Row(append(kids, mover{})...)
			for _, k := range kids {
				r.Align(k, CrossStretch)
			}
			return r
		},
	}
	key := 1
	keyed := func(n gunim.Node) gunim.Node { return NewSteady(n, func(gunim.Frame) (any, bool) { return key, true }) }
	for name, build := range cases {
		key = 1
		boxed, base, over, bare := &counted{size: geom.Sz(50, 20)}, &counted{size: geom.Sz(60, 40)},
			&counted{size: geom.Sz(10, 10)}, &counted{size: geom.Sz(50, 20)}
		b := NewBox(keyed(boxed))
		b.Fill, b.Edge, b.Padding = theme.Fixed(color.NRGBA{R: 9, A: 0xff}), theme.Fixed(color.NRGBA{G: 9, A: 0xff}),
			theme.Fixed(geom.Uniform(4))
		b.Align = AtCenter
		o := NewOverlay(keyed(base)).Add(keyed(over), AtTopRight, geom.Pt(-2, 2))
		bareKeyed := keyed(bare)
		_, run := stage(t, &frame{child: build(b, bareKeyed, o), size: geom.Sz(400, 300)})
		run(5)
		all := func() [6]int {
			return [6]int{boxed.laid, boxed.painted, base.laid, base.painted, over.laid, over.painted}
		}
		was := all()
		run(30)
		if now := all(); now != was {
			t.Errorf("%s: in 30 frames the still parts were laid out and painted %v times, then %v; want none", name, was, now)
		}
		key = 2
		laid, bareLaid := boxed.laid, bare.laid
		run(1)
		if boxed.laid-laid != bare.laid-bareLaid || boxed.laid == laid {
			t.Errorf("%s: the frame its key changed laid the boxed child out %d times, and a bare one %d",
				name, boxed.laid-laid, bare.laid-bareLaid)
		}
	}
}

// A see-through edge is as strong along every side it draws, whatever the sides: no two of its inset shadows cover
// one side twice, so no side comes out darker or lighter than another.
func TestASeeThroughEdgeIsEvenOnEverySide(t *testing.T) {
	fill := color.NRGBA{R: 0x20, G: 0x24, B: 0x2d, A: 0xff}
	edge := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x80}
	half := color.NRGBA{
		R: uint8((int(fill.R)*0x7f + 0xff*0x80) / 0xff), G: uint8((int(fill.G)*0x7f + 0xff*0x80) / 0xff),
		B: uint8((int(fill.B)*0x7f + 0xff*0x80) / 0xff), A: 0xff,
	}
	ground := NewBox(nil)
	ground.Width, ground.Height = 400, 300
	o := NewOverlay(ground)
	boxes := map[Sides]*Box{}
	for s := Sides(1); s < 16; s++ {
		b := NewBox(nil)
		b.Fill, b.Edge, b.Sides, b.Width, b.Height = theme.Fixed(fill), theme.Fixed(edge), s, 60, 40
		o.Add(b, AtTopLeft, geom.Pt(float32(10+int(s-1)%5*75), float32(10+int(s-1)/5*60)))
		boxes[s] = b
	}
	w, run := stage(t, &frame{child: o, size: geom.Sz(400, 300)})
	u := stageUI(t, w, run)
	run(2)
	img := gunimtest.Pixels(t, w)
	for s, b := range boxes {
		r, _ := u.Bounds(b)
		x0, y0, x1, y1 := int(r.Min.X), int(r.Min.Y), int(r.Max.X)-1, int(r.Max.Y)-1
		mx, my := (x0+x1)/2, (y0+y1)/2
		for _, side := range []struct {
			s    Sides
			x, y int
		}{{EdgeTop, mx, y0}, {EdgeRight, x1, my}, {EdgeBottom, mx, y1}, {EdgeLeft, x0, my}} {
			want, what := fill, "the fill"
			if s&side.s != 0 {
				want, what = half, "the edge at half strength"
			}
			if c := img.At(side.x, side.y); !colourNear(c, want, 6) {
				t.Errorf("sides %04b: side %04b at %d,%d is %v, want %s, %v", s, side.s, side.x, side.y, c, what, want)
			}
		}
	}
}

// A handler that mounts an overlay and inserts a child into it in the same patch shows the child on the next frame,
// at its place.
func TestAChildInsertedIntoAnOverlayJustMountedShows(t *testing.T) {
	holder := Column()
	w, run := stage(t, &frame{child: holder, size: geom.Sz(300, 200)})
	base, badge := newSpot(100, 80), newSpot(10, 10)
	o := NewOverlay(base)
	do(t, w, func(u *gunim.UI) {
		u.Insert(holder, o)
		o.Insert(badge, AtTopRight, geom.Pt(-2, 2), u)
	})
	run(3)
	at(t, badge, geom.Pt(100-10-2, 2))
	if len(o.nodes) != 2 {
		t.Fatalf("the overlay holds %d nodes, want its base and the badge", len(o.nodes))
	}
}

// shifted draws its child moved by a fraction of a pixel, and leaning a
// hair so nothing snaps it back onto whole ones, as a box gliding is
// drawn between device pixels.
type shifted struct {
	child gunim.Node
	by    geom.Point
}

func (s *shifted) Children() []gunim.Node { return []gunim.Node{s.child} }

func (s *shifted) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	size := k.Layout(c)
	k.Place(geom.Point{})
	return size
}

func (s *shifted) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	defer p.Push(paint.Transform{A: 1, B: 1e-6, C: s.by.X, E: 1, F: s.by.Y})()
	kids.At(0).Paint(p)
}

// A square box with an edge along its bottom alone, drawn between device
// pixels as it glides, draws no line down the sides that have no edge.
func TestAnEdgeOnOneSideLeavesNoLineDownTheOthers(t *testing.T) {
	fill := color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0xff}
	ground := NewBox(nil)
	ground.Width, ground.Height, ground.Fill = 300, 200, theme.Fixed(fill)
	b := NewBox(nil)
	b.Edge, b.Sides, b.Width, b.Height = theme.Fixed(color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x40}), EdgeBottom, 200, 120
	o := NewOverlay(ground).Add(&shifted{child: b, by: geom.Pt(0.4, 0)}, AtTopLeft, geom.Pt(40, 40))
	w, run := stage(t, &frame{child: o, size: geom.Sz(300, 200)})
	w.Offscreen().SetZoom(1)
	run(2)
	img := gunimtest.Pixels(t, w)
	for _, x := range []int{39, 40, 41, 239, 240, 241} {
		if c := img.At(x, 100); !colourNear(c, fill, 2) {
			t.Errorf("down the side at %d,100 the colour is %v, want the ground %v", x, c, fill)
		}
	}
}
