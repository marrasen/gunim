package gunim

import (
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// slidingCard is a card a finger's sideways scroll slides, as a snackbar swiped away: it takes the scrolls that go
// more sideways than up or down, and hears their end.
type slidingCard struct {
	dx            float32
	scrolls, ends int
}

func (c *slidingCard) Handle(e input.Event, u *UI) bool {
	switch e := e.(type) {
	case input.Scroll:
		if e.Fling || math.Abs(float64(e.Delta.X)) <= math.Abs(float64(e.Delta.Y)) {
			return false
		}
		c.dx += e.Delta.X
		c.scrolls++
		u.Invalidate()
		return true
	case input.ScrollEnd:
		c.ends++
	}
	return false
}

func (c *slidingCard) Layout(Constraints, Frame, Children) geom.Size    { return geom.Sz(100, 50) }
func (c *slidingCard) Paint(*paint.Painter, Frame, geom.Size, Children) {}

// cardPage holds a card at 50 in from its left, slid by the card's dx, takes the scrolls the card leaves, and hears
// their end. While claim is set it claims the finger from the card.
type cardPage struct {
	card          *slidingCard
	claim         bool
	scrolls, ends int
}

func (p *cardPage) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	for k := range kids.All {
		k.Layout(Loose(c.Max))
		k.Place(geom.Pt(50+p.card.dx, 50))
	}
	return c.Max
}

func (p *cardPage) Paint(pt *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(pt)
	}
}

func (p *cardPage) ClaimsPointer(geom.Point) bool { return p.claim }

func (p *cardPage) Handle(e input.Event, _ *UI) bool {
	switch e.(type) {
	case input.Scroll:
		p.scrolls++
		return true
	case input.ScrollEnd:
		p.ends++
	}
	return false
}

// cardStage shows a page with a card, and returns it with a finger landed 10 in from the card's left edge, and a
// function that moves the finger by d and draws a frame.
func cardStage(t *testing.T) (w *Window, p *cardPage, move func(d geom.Point), lift func()) {
	t.Helper()
	p = &cardPage{card: &slidingCard{}}
	w, finger := touchStage(t, p)
	w.ui.Insert(p, p.card)
	w.Frame(framePeriod)
	at, pos := w.clock, geom.Pt(60, 75)
	finger(input.PointerDown{Pos: pos, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	move = func(d geom.Point) {
		at, pos = at.Add(50*time.Millisecond), pos.Add(d)
		finger(input.PointerMove{Pos: pos, Touch: true, Time: at})
		w.Frame(framePeriod)
	}
	lift = func() {
		at = at.Add(100 * time.Millisecond)
		finger(input.PointerUp{Pos: pos, Button: input.ButtonPrimary, Touch: true, Time: at})
		w.Frame(framePeriod)
	}
	return w, p, move, lift
}

// What took a finger's scroll first keeps it as it slides from under the point the finger landed on, and hears the
// scroll end; so do the nodes round it.
func TestWhatTookAFingersScrollKeepsIt(t *testing.T) {
	_, p, move, lift := cardStage(t)
	for range 5 {
		move(geom.Pt(20, 0))
	}
	if p.card.scrolls != 5 || p.scrolls != 0 {
		t.Fatalf("the card took %d of 5 scrolls, the page %d", p.card.scrolls, p.scrolls)
	}
	if p.card.dx < 40 {
		t.Fatalf("the card slid %v, want it past where the finger landed", p.card.dx)
	}
	lift()
	if p.card.ends != 1 || p.ends != 1 {
		t.Fatalf("the scroll's end reached the card %d times and the page %d, want once each", p.card.ends, p.ends)
	}
}

// A scroll the card leaves goes on to what is round it, and a node round it that starts to claim the finger midway
// takes the scrolls from then on.
func TestAFingersScrollStillGoesRoundAndToAClaim(t *testing.T) {
	_, p, move, _ := cardStage(t)
	move(geom.Pt(30, 0))
	move(geom.Pt(30, 0))
	move(geom.Pt(0, 30))
	if p.card.scrolls != 2 || p.scrolls != 1 {
		t.Fatalf("the card took %d scrolls and the page %d, want 2 and the one up or down", p.card.scrolls, p.scrolls)
	}
	p.claim = true
	move(geom.Pt(30, 0))
	if p.card.scrolls != 2 || p.scrolls != 2 {
		t.Fatalf("with the page claiming, the card took %d scrolls and the page %d", p.card.scrolls, p.scrolls)
	}
}

// A card taken out midway keeps nothing: the scrolls and their end go to what is under where the finger landed.
func TestAFingersScrollLeavesANodeTakenOut(t *testing.T) {
	w, p, move, lift := cardStage(t)
	move(geom.Pt(40, 0))
	move(geom.Pt(40, 0))
	w.ui.Remove(p.card)
	w.Frame(framePeriod)
	move(geom.Pt(30, 0))
	lift()
	if p.card.scrolls != 2 || p.card.ends != 0 || p.scrolls != 1 || p.ends != 1 {
		t.Fatalf("after the card went: card %d scrolls %d ends, page %d scrolls %d ends", p.card.scrolls, p.card.ends,
			p.scrolls, p.ends)
	}
}
