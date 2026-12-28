package widget

import (
	"image"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// The drawer open over the page goes out a little as a back gesture goes, and back where it is called off. A gesture
// that ends in the Back shuts it from where it stands, never moving it back in first.
func TestADrawerFollowsABackGesture(t *testing.T) {
	d, w, g, run := navStage(t, geom.Sz(400, 800))
	d.SetOpen(true, g.ui)
	run(60)
	open, ok := navPanelEdge(d, g.ui)
	if !ok {
		t.Fatal("the drawer didn't open")
	}
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.5)
	run(1)
	at, _ := navPanelEdge(d, g.ui)
	if want := open - 0.5*0.2*d.panelW; abs32(at-want) > 1 {
		t.Fatalf("half way through the gesture, the drawer's edge stands at %.1f, want %.1f", at, want)
	}
	gesture(w, input.BackCancelled, 0)
	run(60)
	if at, _ := navPanelEdge(d, g.ui); abs32(at-open) > 0.5 || !d.Open() {
		t.Fatalf("called off, the drawer's edge stands at %.1f, open %v; want %.1f, open", at, d.Open(), open)
	}
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.8)
	run(1)
	was, _ := navPanelEdge(d, g.ui)
	back(w)
	for f := range 60 {
		run(1)
		at, in := navPanelEdge(d, g.ui)
		if !in {
			break
		}
		if at > was+0.5 {
			t.Fatalf("frame %d: shutting, the drawer went back in from %.1f to %.1f", f, was, at)
		}
		was = at
	}
	if d.Open() {
		t.Fatal("the Back left the drawer open")
	}
}

// The picture shown shrinks a little as a back gesture goes, and grows back where it is called off. The Back closes
// the pager from where the picture stands, and where the program keeps the pager, the picture grows back. Zoomed in,
// where the Back zooms out, the picture follows nothing.
func TestAPhotoPagerFollowsABackGesture(t *testing.T) {
	pic := paint.NewImage(image.NewRGBA(image.Rect(0, 0, 400, 300)))
	p := NewPhotoPager(3, func(int, image.Point) Photo { return Photo{Image: pic, Size: image.Pt(400, 300)} })
	dismissed := 0
	p.OnDismiss = func(*gunim.UI) gunim.Intent { dismissed++; return nil }
	w, _, run := phoneStage(t, geom.Sz(400, 800), p)
	run(30)
	whole := p.shown().Size().W
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.5)
	run(1)
	if got, want := p.shown().Size().W, whole*(1-0.5*0.1); abs32(got-want) > 0.5 {
		t.Fatalf("half way through the gesture, the picture is %.1f wide, want %.1f", got, want)
	}
	gesture(w, input.BackCancelled, 0)
	run(60)
	if got := p.shown().Size().W; abs32(got-whole) > 0.5 || dismissed != 0 {
		t.Fatalf("called off, the picture is %.1f wide and the pager closed %d times; want %.1f, none", got, dismissed, whole)
	}
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 1)
	run(1)
	shrunk := p.shown().Size().W
	back(w)
	run(1)
	if dismissed != 1 {
		t.Fatalf("the Back closed the pager %d times", dismissed)
	}
	if got := p.shown().Size().W; abs32(got-shrunk) > 0.5 {
		t.Fatalf("waiting to leave, the picture grew from %.1f to %.1f", shrunk, got)
	}
	// The program keeps the pager: after photoBackWait the picture grows back.
	run(120)
	if got := p.shown().Size().W; abs32(got-whole) > 0.5 {
		t.Fatalf("kept open, the picture is %.1f wide, want %.1f", got, whole)
	}

	doubleTap(w, geom.Pt(200, 400))
	run(60)
	gesture(w, input.BackStarted, 0)
	gesture(w, input.BackMoved, 0.5)
	run(1)
	if p.backAt.Value() != 0 {
		t.Fatal("zoomed in, the picture followed the gesture, where the Back zooms out")
	}
	gesture(w, input.BackCancelled, 0)
}
