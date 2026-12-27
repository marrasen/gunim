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
// With flings set it takes a fling's scrolls too, until it has slid as far
// as limit, where one is set, as a list in a list reaches its end.
type slidingCard struct {
	dx            float32
	scrolls, ends int
	flings        bool
	limit         float32
	flung         int
}

func (c *slidingCard) Handle(e input.Event, u *UI) bool {
	switch e := e.(type) {
	case input.Scroll:
		if e.Fling {
			if !c.flings || c.limit > 0 && c.dx >= c.limit {
				return false
			}
			c.dx += e.Delta.X
			c.flung++
			u.Invalidate()
			return true
		}
		if math.Abs(float64(e.Delta.X)) <= math.Abs(float64(e.Delta.Y)) {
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

// flingDeck holds a page behind a card, and the card over it at 50 in from its left, slid by the card's dx. With
// takes set it takes the scrolls the card leaves, a fling's among them, as a list round a list.
type flingDeck struct {
	behind          *cardPage
	card            *slidingCard
	takes           bool
	scrolls, flings int
}

func (d *flingDeck) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	for k := range kids.All {
		k.Layout(Loose(c.Max))
		if k.Node() == d.card {
			k.Place(geom.Pt(50+d.card.dx, 50))
		}
	}
	return c.Max
}

func (d *flingDeck) Paint(pt *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	for k := range kids.All {
		k.Paint(pt)
	}
}

func (d *flingDeck) Handle(e input.Event, _ *UI) bool {
	s, ok := e.(input.Scroll)
	if !ok || !d.takes {
		return false
	}
	if s.Fling {
		d.flings++
	} else {
		d.scrolls++
	}
	return true
}

// flingStage shows a page with a card over it, its own, lands a finger 10 in from the card's left edge, moves it by
// each of moves 8 ms apart, lifts it at once, and draws frames for the second after.
func flingStage(t *testing.T, card *slidingCard, takes bool, moves []geom.Point, after func(w *Window)) (*Window, *flingDeck) {
	t.Helper()
	d := &flingDeck{behind: &cardPage{card: &slidingCard{}}, card: card, takes: takes}
	w, finger := touchStage(t, d)
	w.ui.Insert(d, d.behind)
	w.ui.Insert(d, d.card)
	w.Frame(framePeriod)
	at, pos := w.clock, geom.Pt(60, 75)
	finger(input.PointerDown{Pos: pos, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: at})
	for _, m := range moves {
		at, pos = at.Add(8*time.Millisecond), pos.Add(m)
		finger(input.PointerMove{Pos: pos, Touch: true, Time: at})
		w.Frame(framePeriod)
	}
	finger(input.PointerUp{Pos: pos, Button: input.ButtonPrimary, Touch: true, Time: at.Add(time.Millisecond)})
	if w.ui.fling == nil {
		t.Fatal("the flick made no fling")
	}
	if after != nil {
		after(w)
	}
	for range 120 {
		w.Frame(framePeriod)
	}
	return w, d
}

// sideways is a quick swipe to the right.
var sideways = []geom.Point{{X: 16}, {X: 16}, {X: 16}, {X: 16}, {X: 16}, {X: 16}}

// A fling goes to what took the finger's drag, wherever it has slid, never to the page behind where the finger
// landed.
func TestAFlingGoesToWhatTookTheDrag(t *testing.T) {
	card := &slidingCard{flings: true}
	_, d := flingStage(t, card, false, sideways, nil)
	if card.flung == 0 || d.behind.scrolls != 0 {
		t.Fatalf("the card took %d of the fling's scrolls, the page behind %d", card.flung, d.behind.scrolls)
	}
}

// A fling that what took the drag doesn't take ends there.
func TestAFlingNoneTakesEnds(t *testing.T) {
	card := &slidingCard{}
	w, d := flingStage(t, card, false, sideways, nil)
	if w.ui.fling != nil || d.behind.scrolls != 0 {
		t.Fatalf("a fling the card left ran on: the page behind took %d scrolls", d.behind.scrolls)
	}
}

// A fling that what took the drag stops taking goes on to what is round it, as a list in a list that reaches its end
// hands the rest to the list round it.
func TestAFlingGoesRoundWhatReachesItsEnd(t *testing.T) {
	card := &slidingCard{flings: true, limit: 110}
	_, d := flingStage(t, card, true, sideways, nil)
	if card.flung == 0 || d.flings == 0 || d.behind.scrolls != 0 {
		t.Fatalf("the card took %d of the fling's scrolls, the deck round it %d, the page behind %d", card.flung,
			d.flings, d.behind.scrolls)
	}
}

// A fling whose node is taken out ends, and goes to nothing behind it.
func TestAFlingWhoseNodeIsTakenOutEnds(t *testing.T) {
	card := &slidingCard{flings: true}
	w, d := flingStage(t, card, false, sideways, func(w *Window) {
		w.Frame(framePeriod)
		w.ui.Remove(card)
		w.Frame(framePeriod)
	})
	if w.ui.fling != nil || d.behind.scrolls != 0 {
		t.Fatalf("a fling ran on past its card: the page behind took %d scrolls", d.behind.scrolls)
	}
}

// A fling goes to what took the finger's latest scroll: here the card, which took the swipe after the deck round it
// took the finger's first moves, up and down.
func TestAFlingGoesToWhatTookTheLatestScroll(t *testing.T) {
	card := &slidingCard{flings: true}
	_, d := flingStage(t, card, true, append([]geom.Point{{Y: 16}, {Y: 16}}, sideways...), nil)
	if d.scrolls == 0 || card.flung == 0 || d.flings != 0 {
		t.Fatalf("the deck took %d scrolls and %d of the fling's, the card %d of the fling's", d.scrolls, d.flings,
			card.flung)
	}
}

// A finger that has left the card it slid, by a move the card leaves to the deck round it, flings what the deck
// took: the deck took the latest scroll, and the card none of the fling.
func TestAFlingGoesToWhatTookTheLatestScrollOffItsCard(t *testing.T) {
	card := &slidingCard{flings: true}
	_, d := flingStage(t, card, true, append(sideways[:len(sideways):len(sideways)], geom.Point{Y: 40}), nil)
	if card.scrolls == 0 || d.scrolls != 1 || d.flings == 0 || card.flung != 0 {
		t.Fatalf("the card took %d scrolls and %d of the fling's, the deck %d scrolls and %d of the fling's",
			card.scrolls, card.flung, d.scrolls, d.flings)
	}
}

// offsetList is a list that scrolls by every scroll up or down, a fling's too, its offset held in its page's data, as a
// list built again with more rows keeps where it was.
type offsetList struct{ off *float32 }

func (l *offsetList) Handle(e input.Event, u *UI) bool {
	s, ok := e.(input.Scroll)
	if !ok || s.Delta.Y == 0 {
		return false
	}
	*l.off += s.Delta.Y
	u.Invalidate()
	return true
}

func (l *offsetList) Layout(c Constraints, _ Frame, _ Children) geom.Size { return c.Max }
func (l *offsetList) Paint(*paint.Painter, Frame, geom.Size, Children)    {}

// listPage holds a list over the whole window, and while hide is set lays out and paints nothing.
type listPage struct{ hide bool }

func (p *listPage) Layout(c Constraints, _ Frame, kids Children) geom.Size {
	if !p.hide {
		for k := range kids.All {
			k.Layout(Tight(c.Max))
		}
	}
	return c.Max
}

func (p *listPage) Paint(pt *paint.Painter, _ Frame, _ geom.Size, kids Children) {
	if !p.hide {
		for k := range kids.All {
			k.Paint(pt)
		}
	}
}

// listFling flicks a list up and lets the fling run out. swap, where set, is called with the page and its list as
// the fling goes on, after the frames given, -1 between the lift and the fling's first step; it returns the list
// that shows from then. listFling returns how far the list scrolled, and whether the fling still ran at the end.
func listFling(t *testing.T, at int, swap func(w *Window, p *listPage, l *offsetList) *offsetList) (float32, bool) {
	t.Helper()
	var off float32
	page, list := &listPage{}, &offsetList{off: &off}
	w, finger := touchStage(t, page)
	w.ui.Insert(page, list)
	w.Frame(framePeriod)
	when, pos := w.clock, geom.Pt(200, 300)
	finger(input.PointerDown{Pos: pos, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: when})
	for range 6 {
		when, pos = when.Add(8*time.Millisecond), pos.Add(geom.Pt(0, -16))
		finger(input.PointerMove{Pos: pos, Touch: true, Time: when})
		w.Frame(framePeriod)
	}
	finger(input.PointerUp{Pos: pos, Button: input.ButtonPrimary, Touch: true, Time: when.Add(time.Millisecond)})
	if w.ui.fling == nil {
		t.Fatal("the flick made no fling")
	}
	for i := -1; i < 600; i++ {
		if swap != nil && i == at {
			list = swap(w, page, list)
		}
		if i >= 0 {
			w.Frame(framePeriod)
		}
	}
	return off, w.ui.fling != nil
}

// rebuild swaps the page's list for a new one at the same offset, as a page built again when more rows arrive.
func rebuild(w *Window, p *listPage, l *offsetList) *offsetList {
	w.ui.Remove(l)
	n := &offsetList{off: l.off}
	w.ui.Insert(p, n)
	return n
}

// A list built again while it flings, a new one in the old one's place at the same offset, flings on to where it
// would have stopped, whether it is built again mid-fling or between the finger's lift and the fling's first step.
func TestAFlingGoesOnInWhatReplacesItsList(t *testing.T) {
	want, _ := listFling(t, 0, nil)
	if want > -300 {
		t.Fatalf("the flick scrolled the list only %.0f", want)
	}
	for _, at := range []int{-1, 0, 10, 40} {
		got, on := listFling(t, at, rebuild)
		if on || math.Abs(float64(got-want)) > 0.01 {
			t.Fatalf("the list built again after %d frames scrolled %.2f, fling on %v; want %.2f, as never built again",
				at, got, on, want)
		}
	}
}

// A fling whose list is hidden ends: it goes on to nothing.
func TestAFlingWhoseListIsHiddenEnds(t *testing.T) {
	var at float32
	got, on := listFling(t, 10, func(w *Window, p *listPage, l *offsetList) *offsetList {
		p.hide = true
		w.ui.Invalidate()
		w.Frame(framePeriod)
		at = *l.off
		return l
	})
	if on || got != at {
		t.Fatalf("the hidden list scrolled from %.0f to %.0f, fling on %v", at, got, on)
	}
}
