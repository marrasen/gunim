package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// waysIn are the two ways in of kakel's Sharing page, each with an icon, the first with the longer detail.
func waysIn() []RadioItem {
	return []RadioItem{
		{Label: "Through a relay", Detail: "From anywhere. The relay passes bytes along and can't read them.",
			Icon: icon.RadioTower},
		{Label: "A port on this network", Detail: "Same network.", Icon: icon.Wifi},
	}
}

// In a row the cards share the width equally and each is as tall as the tallest. A click on a card chooses it, a
// click between two chooses nothing, and the focus ring glides across to the chosen card on every frame.
func TestARadioGroupInARowSharesTheWidthAndTheTallestHeight(t *testing.T) {
	g := NewRadioGroup(waysIn()...)
	g.Axis = Horizontal
	g.OnChange = func(i int, _ *gunim.UI) gunim.Intent { return choiceMade{i} }
	w, run := stage(t, &frame{child: Column(NewSized(g, 600, 0)), size: geom.Sz(700, 400)})
	run(1)
	gap := RadioGap.Default()
	cw := (600 - gap) / 2
	h := g.size.H
	if a, b := g.card(0), g.card(1); a != geom.Rc(0, 0, cw, h) || b != geom.Rc(cw+gap, 0, cw, h) {
		t.Fatalf("the cards are %v and %v, want %v wide each, side by side, %v apart", a, b, cw, gap)
	}
	if short := g.heights[1] - gap; h != g.heights[0]-gap || short >= h {
		t.Fatalf("the row is %v high, the cards measure %v and %v; want the taller's height for both", h,
			g.heights[0]-gap, short)
	}
	if a := g.Access(); len(a.Parts) != 2 || a.Parts[1].Bounds != g.card(1) {
		t.Fatalf("a screen reader finds %d choices, the second at %v; want two, the second at %v", len(a.Parts),
			a.Parts[1].Bounds, g.card(1))
	}

	click(w, cw+gap/2, h/2)
	run(1)
	if got := sent(w); g.Selected() != 0 || len(got) != 0 {
		t.Fatalf("a click between the cards chose %d and sent %v", g.Selected(), got)
	}
	click(w, cw+gap+cw/2, h-4)
	if got := sent(w); g.Selected() != 1 || len(got) != 1 || got[0] != (choiceMade{1}) {
		t.Fatalf("a click low on the second card chose %d and sent %v", g.Selected(), got)
	}
	// The ring glides: no frame moves it more than half the way, and it never strays far past the card.
	to := cw + gap
	last := g.ringX.Value()
	for f := range 60 {
		run(1)
		x := g.ringX.Value()
		if x-last > to/2 || x < -0.5 || x > to*1.05 || g.ringW.Value() != cw || g.ringTop.Value() != 0 ||
			g.ringH.Value() != h {
			t.Fatalf("frame %d: the ring is at %v, %v by %v, after %v; want it gliding right to %v, %v by %v", f,
				geom.Pt(x, g.ringTop.Value()), g.ringW.Value(), g.ringH.Value(), last, to, cw, h)
		}
		last = x
	}
	if d := last - to; d*d > 0.0001 {
		t.Fatalf("the ring came to rest at %v, want the second card's %v", last, to)
	}
}

// radioParts returns the circle and the icon's tile a group paints into box.
func radioParts(t *testing.T, g *RadioGroup, box geom.Size, th *theme.Live) (circle, tile geom.Rect) {
	t.Helper()
	found := 0
	for _, op := range paintedIn(g, box, th) {
		r, ok := op.(*paint.RRectOp)
		if !ok {
			continue
		}
		switch {
		case r.Stroke.Width == 2 && r.Rect.Size().W == RadioSize.Default()-2:
			circle = r.Rect
			found |= 1
		case r.Radius == RadioTileRadius.Default() && r.Rect.Size().W == RadioTile.Default():
			tile = r.Rect
			found |= 2
		}
	}
	if found != 3 {
		t.Fatalf("the group painted parts %b, want its circle and its tile", found)
	}
	return circle, tile
}

// A choice with an icon shows it on a tile before its words, and its words wrap in the room left. The circle
// stands where radio.side says: before the tile, or at the card's far edge.
func TestARadioCardShowsItsIconOnATileAndItsCircleOnTheThemesSide(t *testing.T) {
	g := NewRadioGroup(waysIn()[0])
	_, run := stage(t, &frame{child: Column(NewSized(g, 360, 0)), size: geom.Sz(500, 400)})
	run(1)
	pad, radio, gap, tileW := RadioPadding.Default(), RadioSize.Default(), ControlGap.Default(), RadioTile.Default()
	if want := 360 - pad.Left - pad.Right - radio - gap - tileW - gap; g.labels[0].width != want {
		t.Fatalf("the words wrap in %v, want the room the circle and the tile leave, %v", g.labels[0].width, want)
	}
	box := g.size

	circle, tile := radioParts(t, g, box, theme.NewLive(Dark()))
	if circle.Min.X != pad.Left+1 || tile.Min.X != pad.Left+radio+gap || tile.Min.Y != pad.Top {
		t.Fatalf("on the left the circle is at %v and the tile at %v; want the circle at %v and the tile after it",
			circle.Min, tile.Min, pad.Left+1)
	}

	right := theme.NewLive(Dark().With(theme.Set(RadioSide, SideRight)))
	circle, tile = radioParts(t, g, box, right)
	if circle.Max.X != 360-pad.Right-1 || tile.Min.X != pad.Left {
		t.Fatalf("on the right the circle ends at %v and the tile starts at %v; want %v and %v", circle.Max.X,
			tile.Min.X, 360-pad.Right-1, pad.Left)
	}
}

// A row's cards share its width however many there are, and a group in a row with one choice is a column of one.
func TestARadioGroupRowOfOneIsOneCard(t *testing.T) {
	g := NewRadioGroup(waysIn()[1])
	g.Axis = Horizontal
	_, run := stage(t, &frame{child: Column(NewSized(g, 300, 0)), size: geom.Sz(500, 400)})
	run(1)
	if c := g.card(0); c.Size().W != 300 || c.Size().H != g.size.H {
		t.Fatalf("a row of one card is %v, want the group's %v", c.Size(), g.size)
	}
}

// threeWays are three choices with icons.
func threeWays() []RadioItem {
	return append(waysIn(), RadioItem{Label: "Through a tunnel with ssh", Detail: "From a machine you reach.",
		Icon: icon.Network})
}

// A row too narrow to give each card radio.min.width stacks its cards in a column, where each card's words wrap
// inside it.
func TestANarrowRadioRowStacksItsCards(t *testing.T) {
	for _, w := range []float32{300, 400} {
		g := NewRadioGroup(threeWays()...)
		g.Axis = Horizontal
		_, run := stage(t, &frame{child: Column(NewSized(g, w, 0)), size: geom.Sz(700, 900)})
		run(1)
		if g.across {
			t.Fatalf("%v px: three cards stand in a row, %v each, under the least %v", w, g.look.w, RadioMinWidth.Default())
		}
		for i := range g.items {
			c := g.card(i)
			if c.Min.X != 0 || c.Size().W != w {
				t.Fatalf("%v px: card %d is %v, want the whole width in a column", w, i, c)
			}
			if lw := g.labels[i].p.Size.W; lw > g.look.room(true) || g.labels[i].width < 1 {
				t.Fatalf("%v px: card %d's label is %v wide in a room of %v", w, i, lw, g.look.room(true))
			}
		}
		if h := g.size.H; h > 3*120 {
			t.Fatalf("%v px: the stacked cards are %v high, want three cards of a few lines", w, h)
		}
	}
}

// A row with room for each card at radio.min.width stays a row.
func TestARadioRowWithRoomStaysARow(t *testing.T) {
	g := NewRadioGroup(threeWays()...)
	g.Axis = Horizontal
	w := 3*RadioMinWidth.Default() + 2*RadioGap.Default()
	_, run := stage(t, &frame{child: Column(NewSized(g, w, 0)), size: geom.Sz(900, 900)})
	run(1)
	if !g.across || g.look.w != RadioMinWidth.Default() {
		t.Fatalf("in %v px the cards stand in a row %v, %v wide each; want a row of %v", w, g.across, g.look.w,
			RadioMinWidth.Default())
	}
}

// Words in a card too narrow for any room still wrap, a letter or so to a line, inside the card.
func TestARadioCardWithNoRoomStillWraps(t *testing.T) {
	g := NewRadioGroup(waysIn()[0])
	_, run := stage(t, &frame{child: Column(NewSized(g, 60, 0)), size: geom.Sz(700, 2000)})
	run(1)
	if g.labels[0].width != 1 || len(g.labels[0].p.Lines) < 2 {
		t.Fatalf("with no room the label wraps at %v into %d lines; want a width of 1 and wrapped lines",
			g.labels[0].width, len(g.labels[0].p.Lines))
	}
}
