package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// pressedPage is a page that counts the presses it gets.
type pressedPage struct{ n int }

func (p *pressedPage) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Max
}

func (p *pressedPage) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

func (p *pressedPage) Handle(e input.Event, _ *gunim.UI) bool {
	if _, ok := e.(input.PointerDown); ok {
		p.n++
		return true
	}
	return false
}

// overPage is a page with toasts over it, as a window has them.
type overPage struct {
	page *pressedPage
	t    *Toasts
}

func (o *overPage) Children() []gunim.Node { return []gunim.Node{o.page, o.t} }

func (o *overPage) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	for k := range kids.All {
		k.Layout(gunim.Constraints{Max: c.Max})
		k.Place(geom.Point{})
	}
	return c.Max
}

func (o *overPage) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// clicksUnderToasts stages a page with toasts, and returns a way to run code on
// its UI, and to press at a point and hear whether the page got it.
func clicksUnderToasts(t *testing.T, ts *Toasts) (on func(func(*gunim.UI)), through func(geom.Point) bool, run func(int)) {
	t.Helper()
	o := &overPage{page: &pressedPage{}, t: ts}
	w, run := stage(t, o)
	type do struct{ fn func(u *gunim.UI) }
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, d do, u *gunim.UI) { d.fn(u) })
	on = func(fn func(u *gunim.UI)) {
		t.Helper()
		if err := w.Client().Patch("stage", do{fn}); err != nil {
			t.Fatal(err)
		}
		run(1)
	}
	through = func(at geom.Point) bool {
		was := o.page.n
		// The pointer moves there first, as a hand's does, so a toast standing there is the pointer's.
		w.Input(input.PointerMove{Pos: at, Time: time.Now()})
		// Released outside, so a toast under the press isn't dismissed by it
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		w.Input(input.PointerUp{Pos: geom.Pt(790, 590), Button: input.ButtonPrimary, Time: time.Now()})
		return o.page.n > was
	}
	return on, through, run
}

// A toast on its way out takes no click: one meant for what is under it gets
// there on every frame from the one it is closed on.
func TestAToastLeavingLetsClicksThrough(t *testing.T) {
	ts := &Toasts{}
	on, through, run := clicksUnderToasts(t, ts)
	on(func(u *gunim.UI) { ts.Show(Toast{Title: "Gone soon", Key: "a"}, u) })
	run(60)
	at := geom.Pt(20, 20)
	if through(at) {
		t.Fatal("a toast that stands lets a click through")
	}
	on(func(u *gunim.UI) { ts.Close("a", u) })
	for f := range 60 {
		if !through(at) {
			t.Fatalf("%d frames after the toast was closed, a click there goes nowhere", f)
		}
		run(1)
	}
}

// With others in the stack, a click goes through wherever none of them is drawn:
// where one has left, until the next glides there, and in the room between two.
// The stack stands on its foot, so the older toast glides down over the place
// of the newer as the newer goes. The pointer moves to each click, so a toast
// standing there is the pointer's.
func TestClicksGoBetweenToasts(t *testing.T) {
	s := newAimStage(t)
	s.ts.Life = 0
	s.on(func(u *gunim.UI) {
		s.ts.Show(Toast{Title: "Older", Key: "older"}, u)
		s.ts.Show(Toast{Title: "Newer", Key: "newer"}, u)
	})
	s.run(60)
	older, newer := s.ts.cards[0], s.ts.cards[1]
	through := func(at geom.Point) bool {
		was := s.page()
		s.move(at)
		// Released outside, so a toast under the press isn't dismissed by it
		s.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		s.w.Input(input.PointerUp{Pos: geom.Pt(790, 300), Button: input.ButtonPrimary, Time: time.Now()})
		return s.page() > was
	}
	foot := s.rect(older).Max.Y
	if gap := s.rect(newer).Min.Y - foot; gap < 2 {
		t.Fatalf("%v px between the toasts: the test needs some", gap)
	}
	if !through(geom.Pt(20, (foot+s.rect(newer).Min.Y)/2)) {
		t.Error("a click between two toasts goes nowhere")
	}
	at := geom.Pt(20, s.rect(newer).Max.Y-4)
	s.on(func(u *gunim.UI) { s.ts.Close("newer", u) })
	covered, open := 0, 0
	for f := range 60 {
		over := s.rect(older).Contains(at)
		if got := through(at); got == over {
			t.Fatalf("%d frames after the newer was closed, the older over the point %v, a click went through %v", f, over, got)
		}
		if over {
			covered++
		} else {
			open++
		}
		s.run(1)
	}
	if covered == 0 || open == 0 {
		t.Fatalf("the point was open for %d frames, and covered for %d: the test needs both", open, covered)
	}
}

// The card that counts the toasts with no room takes its clicks.
func TestTheCardOverTheStackTakesItsClicks(t *testing.T) {
	ts := &Toasts{}
	on, through, run := clicksUnderToasts(t, ts)
	for i := range 20 {
		on(func(u *gunim.UI) { ts.Show(asking(i), u) })
	}
	run(60)
	if ts.more.count == 0 {
		t.Fatal("every toast has room: the test needs some without")
	}
	if through(geom.Pt(20, ToastMoreHeight.Default()/2)) {
		t.Error("a click on the card over the stack goes under it")
	}
}
