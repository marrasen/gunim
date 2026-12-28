package widget

import (
	"fmt"
	"image"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

type pagedTo struct{ I int }

type pagerClosed struct{}

// photoLab hands a pager pictures 8000 by 6000, of 48 megapixels, decoded at the size asked for once ready says so,
// and notes each ask.
type photoLab struct {
	ready bool
	asks  []photoAsk
	// one, when set, is handed out for every picture, for a benchmark that times the pager and not the decoding.
	one *paint.Image
}

type photoAsk struct {
	i    int
	want image.Point
}

func (l *photoLab) photo(i int, want image.Point) Photo {
	l.asks = append(l.asks, photoAsk{i, want})
	ph := Photo{Size: image.Pt(8000, 6000), Alt: fmt.Sprintf("Picture %d", i)}
	switch {
	case l.one != nil:
		ph.Image = l.one
	case l.ready:
		ph.Image = paint.NewImage(image.NewRGBA(image.Rect(0, 0, want.X, want.Y)))
	}
	return ph
}

// pagerStage puts a pager of n pictures in a frame 400 by 560, its pictures fitted 400 by 300 in its middle.
func pagerStage(t *testing.T, n int) (p *PhotoPager, lab *photoLab, w *gunim.Window, run func(int)) {
	t.Helper()
	lab = &photoLab{ready: true}
	p = NewPhotoPager(n, lab.photo)
	p.OnPage = func(i int, _ *gunim.UI) gunim.Intent { return pagedTo{i} }
	p.OnDismiss = func(*gunim.UI) gunim.Intent { return pagerClosed{} }
	w, run = stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	do(t, w, func(u *gunim.UI) { u.Focus(p) })
	run(1)
	return p, lab, w, run
}

// pagerDrag presses at from, moves in steps toward to with a frame after each, and lets go, as a finger or the mouse.
func pagerDrag(w *gunim.Window, run func(int), from, to geom.Point, steps int, touch bool) {
	t0 := time.Now()
	w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: touch, Time: t0})
	run(1)
	for i := 1; i <= steps; i++ {
		f := float32(i) / float32(steps)
		w.Input(input.PointerMove{Pos: geom.Pt(from.X+(to.X-from.X)*f, from.Y+(to.Y-from.Y)*f), Touch: touch,
			Time: t0.Add(time.Duration(i) * 16 * time.Millisecond)})
		run(1)
	}
	w.Input(input.PointerUp{Pos: to, Button: input.ButtonPrimary, Touch: touch,
		Time: t0.Add(time.Duration(steps)*16*time.Millisecond + 200*time.Millisecond)})
	run(1)
}

// A swipe goes on to the next picture and slides there on every frame without a jump; a short one springs back,
// and the first picture stays first. The pager keeps only the picture shown and those either side, asked for at
// no larger than the view.
func TestAPhotoPagerSwipesAndKeepsThreePictures(t *testing.T) {
	p, lab, w, run := pagerStage(t, 100)
	pagerDrag(w, run, geom.Pt(300, 280), geom.Pt(60, 280), 8, true)
	if p.Page() != 1 || !slices.Contains(sent(w), gunim.Intent(pagedTo{1})) {
		t.Fatalf("a swipe left showed picture %d", p.Page())
	}
	last := p.shown().Min.X
	for f := range 60 {
		run(1)
		x := p.shown().Min.X
		if x > last+0.01 && last < 0 || x-last > 60 {
			t.Fatalf("frame %d: the picture moved from %.1f to %.1f", f, last, x)
		}
		last = x
	}
	if r := p.shown(); abs32(r.Min.X) > 0.5 || abs32(r.Min.Y-130) > 0.5 || abs32(r.Size().W-400) > 0.5 {
		t.Fatalf("the picture stands at %v, want 400 by 300 in the middle", r)
	}
	pagerDrag(w, run, geom.Pt(200, 280), geom.Pt(160, 280), 4, true)
	run(60)
	if p.Page() != 1 {
		t.Fatalf("a short swipe went to %d", p.Page())
	}
	for range 30 {
		pagerDrag(w, run, geom.Pt(380, 280), geom.Pt(20, 280), 6, false)
		if len(p.kept) > 3 {
			t.Fatalf("the pager keeps %d pictures", len(p.kept))
		}
	}
	run(60)
	if p.Page() != 31 {
		t.Fatalf("thirty swipes more reached %d, want 31", p.Page())
	}
	for _, a := range lab.asks {
		if a.want.X > 400 || a.want.Y > 560 {
			t.Fatalf("picture %d was asked for at %v, more than the view", a.i, a.want)
		}
	}
	p.SetPage(0, nil)
	run(60)
	pagerDrag(w, run, geom.Pt(60, 280), geom.Pt(380, 280), 8, true)
	run(60)
	if p.Page() != 0 {
		t.Fatalf("a swipe right from the first picture went to %d", p.Page())
	}
}

// A double tap and a pinch zoom within limits, a drag moves a picture zoomed in no further than its edges, and past
// its edge a swipe goes on to the next picture. Zoomed in, the picture is asked for again, larger.
func TestAPhotoPagerZoomsWithinItsLimits(t *testing.T) {
	p, lab, w, run := pagerStage(t, 10)
	mid := geom.Pt(200, 280)
	w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 2, Touch: true, Time: time.Now()})
	w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	run(60)
	if z := p.Zoom(); abs32(z-2.5) > 0.01 {
		t.Fatalf("a double tap zoomed to %.2f, want 2.5", z)
	}
	if a := lab.asks[len(lab.asks)-1]; a.i != 0 || a.want.X < 900 {
		t.Fatalf("zoomed in, the picture was last asked for at %v, want 1000 wide", a.want)
	}
	// Dragged far right, it stops with its left edge at the view's, and the drag on past it, from the first picture,
	// gives way and springs back.
	pagerDrag(w, run, geom.Pt(20, 280), geom.Pt(390, 280), 10, true)
	run(90)
	if r := p.shown(); abs32(r.Min.X) > 0.5 || p.Page() != 0 {
		t.Fatalf("dragged right, the picture stands at %v on page %d, want its left edge at 0", r, p.Page())
	}
	// Dragged left it moves: 50, then 380 more, to 130 short of its right edge.
	pagerDrag(w, run, geom.Pt(300, 280), geom.Pt(250, 280), 4, true)
	pagerDrag(w, run, geom.Pt(390, 280), geom.Pt(10, 280), 10, true)
	run(30)
	if p.Page() != 0 || abs32(p.panX.Value()+130) > 0.5 {
		t.Fatalf("dragged left, the picture is moved %.1f on page %d, want -130 on page 0", p.panX.Value(), p.Page())
	}
	// A drag of 200 reaches the edge and goes 30 past it: too little to go on, it springs back to the edge.
	pagerDrag(w, run, geom.Pt(300, 280), geom.Pt(100, 280), 10, true)
	run(90)
	if r := p.shown(); abs32(r.Max.X-400) > 0.5 || p.Page() != 0 {
		t.Fatalf("dragged 30 past its edge, the picture stands at %v on page %d, want its right edge at 400", r, p.Page())
	}
	// From the edge, a swipe goes on.
	pagerDrag(w, run, geom.Pt(390, 280), geom.Pt(10, 280), 10, true)
	run(60)
	if p.Page() != 1 || p.Zoom() != 1 {
		t.Fatalf("past the edge a swipe left page %d at zoom %.2f, want page 1 fitted", p.Page(), p.Zoom())
	}
	// Back on picture 0 and zoomed in, one long drag left moves it to its edge and goes on, in the same drag.
	pagerDrag(w, run, geom.Pt(10, 280), geom.Pt(390, 280), 10, true)
	run(60)
	do(t, w, func(u *gunim.UI) { p.zoomTo(1.5, mid, false, u) })
	run(30)
	if p.Page() != 0 || p.panX.Value() != 0 {
		t.Fatalf("zoomed in again, page %d is moved %.1f", p.Page(), p.panX.Value())
	}
	// Its edge 100 away, a drag of 390 moves it there and swipes 290 on.
	pagerDrag(w, run, geom.Pt(395, 280), geom.Pt(5, 280), 12, true)
	run(60)
	if p.Page() != 1 {
		t.Fatalf("one long drag from the middle of picture 0 zoomed in went to %d, want 1", p.Page())
	}
	pinch := func(scale float32) {
		w.Input(input.Pinch{Pos: mid, Scale: 1, Phase: input.PinchStart, Time: time.Now()})
		for range 10 {
			w.Input(input.Pinch{Pos: mid, Scale: scale, Phase: input.PinchMove, Time: time.Now()})
			run(1)
		}
		w.Input(input.Pinch{Pos: mid, Scale: 1, Phase: input.PinchEnd, Time: time.Now()})
		run(60)
	}
	pinch(1.5)
	if z := p.Zoom(); abs32(z-5) > 0.01 {
		t.Fatalf("a pinch far apart zoomed to %.2f, want the most, 5", z)
	}
	pinch(0.5)
	if z := p.Zoom(); z != 1 {
		t.Fatalf("a pinch together left the zoom at %.2f, want 1", z)
	}
}

// A drag down closes the pager, a short one springs back, and Escape and Back zoom out first and then close.
func TestAPhotoPagerClosesByADragDownEscapeAndBack(t *testing.T) {
	p, _, w, run := pagerStage(t, 10)
	pagerDrag(w, run, geom.Pt(200, 280), geom.Pt(200, 330), 5, true)
	run(60)
	if slices.Contains(sent(w), gunim.Intent(pagerClosed{})) || p.drop.Value() != 0 {
		t.Fatal("a short drag down closed the pager")
	}
	pagerDrag(w, run, geom.Pt(200, 280), geom.Pt(200, 530), 8, true)
	if !slices.Contains(sent(w), gunim.Intent(pagerClosed{})) {
		t.Fatal("a long drag down did not close the pager")
	}
	w.Input(input.KeyPress{Key: input.KeyEqual, Time: time.Now()})
	run(60)
	if p.Zoom() <= 1 {
		t.Fatal("+ did not zoom")
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(60)
	if p.Zoom() != 1 || slices.Contains(sent(w), gunim.Intent(pagerClosed{})) {
		t.Fatalf("Back zoomed to %.2f, want it zoomed out and the pager open", p.Zoom())
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(2)
	if !slices.Contains(sent(w), gunim.Intent(pagerClosed{})) {
		t.Fatal("a second Back did not close the pager")
	}
	w.Input(input.KeyPress{Key: input.KeyRight, Time: time.Now()})
	w.Input(input.KeyPress{Key: input.KeyRight, Time: time.Now()})
	w.Input(input.KeyPress{Key: input.KeyLeft, Time: time.Now()})
	run(60)
	if p.Page() != 1 {
		t.Fatalf("Right, Right and Left showed %d", p.Page())
	}
}

// A screen reader hears each picture by its name and place, busy while it comes, and goes on with the actions.
func TestAScreenReaderNamesEachPicture(t *testing.T) {
	p, lab, w, run := pagerStage(t, 5)
	lab.ready = false
	p.SetPage(2, nil)
	run(60)
	info := p.Access()
	if info.Name != "Picture 2" || info.Description != "Photo 3 of 5" || info.Parts[0].State&access.StateBusy == 0 {
		t.Fatalf("the pager reads %q, %q, state %v", info.Name, info.Description, info.Parts[0].State)
	}
	lab.ready = true
	do(t, w, func(u *gunim.UI) { p.Refresh(2, u) })
	run(1)
	if p.Access().Parts[0].State&access.StateBusy != 0 {
		t.Fatal("the picture reads busy once it came")
	}
	do(t, w, func(u *gunim.UI) { p.AccessAct(access.Request{Action: access.ActionPress, Part: 2}, u) })
	run(60)
	if p.Page() != 3 {
		t.Fatalf("Next went to %d", p.Page())
	}
}

// BenchmarkPhotoPagerSwipe times a frame of a pager of 50,000 pictures of 48 megapixels sliding from one to the next.
func BenchmarkPhotoPagerSwipe(b *testing.B) {
	lab := &photoLab{one: paint.NewImage(image.NewRGBA(image.Rect(0, 0, 400, 300)))}
	p := NewPhotoPager(50_000, lab.photo)
	w, run := stage(b, &frame{child: p, size: geom.Sz(400, 560)})
	run(2)
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ doPatch, u *gunim.UI) { u.Focus(p) })
	if err := w.Client().Patch("stage", doPatch{}); err != nil {
		b.Fatal(err)
	}
	run(1)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%20 == 0 {
			w.Input(input.KeyPress{Key: input.KeyRight, Time: time.Now()})
		}
		w.Frame(time.Second / 60)
		lab.asks = lab.asks[:0]
	}
	if p.Page() == 0 || len(p.kept) != 3 {
		b.Fatalf("the pager went to %d and keeps %d pictures", p.Page(), len(p.kept))
	}
}

// noPhoto is a picture source that has nothing yet.
func noPhoto(int, image.Point) Photo { return Photo{} }

// A pager put up with Arrive grows its picture from the tile it was opened from to its place, a little on every frame,
// and a picture zoomed far in is asked for again no larger than MaxPixels.
func TestAPhotoPagerArrivesFromItsTileAndAsksNoMoreThanMaxPixels(t *testing.T) {
	lab := &photoLab{ready: true}
	p := NewPhotoPager(10, lab.photo)
	p.MaxPixels = 1000
	tile := geom.Rc(20, 40, 100, 100)
	p.Arrive(tile, nil)
	w, run := stage(t, &frame{child: p, size: geom.Sz(400, 560)})
	last := tile
	for f := range 90 {
		r := p.paintedAt()
		if r.Min.X > last.Min.X+0.01 || r.Size().W < last.Size().W-0.01 || r.Size().W-last.Size().W > 60 {
			t.Fatalf("frame %d: the picture went from %v to %v", f, last, r)
		}
		last = r
		run(1)
	}
	if r := p.paintedAt(); abs32(r.Min.Y-130) > 0.5 || abs32(r.Size().W-400) > 0.5 {
		t.Fatalf("arrived, the picture stands at %v", r)
	}
	do(t, w, func(u *gunim.UI) { p.zoomTo(5, geom.Pt(200, 280), true, u) })
	run(60)
	a := lab.asks[len(lab.asks)-1]
	if a.want.X != 1000 || a.want.Y != 750 {
		t.Fatalf("zoomed in five times, the picture was asked for at %v, want 1000 by 750", a.want)
	}
}

// On a phone the pager's ground runs on under the status bar and the gesture bar, so a picture over the whole screen
// has no band of the page's colour at either edge; a pager that stands inside a page keeps its ground to its box.
func TestAPhotoPagersGroundRunsUnderThePhonesBars(t *testing.T) {
	lab := &photoLab{ready: true}
	p := NewPhotoPager(3, lab.photo)
	w, _, run := phoneStage(t, geom.Sz(390, 800), p)
	w.Offscreen().SetSafeArea(geom.Insets{Top: 24, Bottom: 32})
	w.Input(driver.Redraw{})
	run(30)
	ground := PhotoGround.Get(p.th)
	top, bottom := float32(800), float32(0)
	for _, op := range w.Offscreen().Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == ground {
			top = min(top, r.Transform.Apply(r.Rect.Min).Y)
			bottom = max(bottom, r.Transform.Apply(r.Rect.Max).Y)
		}
	}
	if top > 1 || bottom < 799 {
		t.Fatalf("the ground runs from %v to %v, want from the window's top edge to its bottom one, under the bars", top, bottom)
	}
}
