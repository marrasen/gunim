package widget

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// footPage is a page with toasts standing on its foot, as a window has them in its corner: as one comes, the older
// glide up, and as one goes, those over it glide down.
type footPage struct {
	page *pressedPage
	t    *Toasts
}

func (o *footPage) Children() []gunim.Node { return []gunim.Node{o.page, o.t} }

func (o *footPage) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	for k := range kids.All {
		s := k.Layout(gunim.Constraints{Max: c.Max})
		if k.Node() == gunim.Node(o.t) {
			k.Place(geom.Pt(0, c.Max.H-s.H))
		} else {
			k.Place(geom.Point{})
		}
	}
	return c.Max
}

func (o *footPage) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(p)
	}
}

// aimStage stages toasts on the foot of a page that counts its presses.
type aimStage struct {
	t    *testing.T
	w    *gunim.Window
	ts   *Toasts
	o    *footPage
	run  func(int)
	page func() int
	u    *gunim.UI
}

// aimDo runs a function on the stage's UI.
type aimDo struct{ fn func(u *gunim.UI) }

func newAimStage(t *testing.T) *aimStage {
	t.Helper()
	s := &aimStage{t: t, ts: &Toasts{Life: time.Hour}}
	s.o = &footPage{page: &pressedPage{}, t: s.ts}
	s.w, s.run = stage(t, s.o)
	gunim.RegisterPatch(s.w, "stage", func(_ gunim.Node, d aimDo, u *gunim.UI) { s.u = u; d.fn(u) })
	s.page = func() int { return s.o.page.n }
	s.on(func(*gunim.UI) {})
	return s
}

func (s *aimStage) on(fn func(u *gunim.UI)) {
	s.t.Helper()
	if err := s.w.Client().Patch("stage", aimDo{fn}); err != nil {
		s.t.Fatal(err)
	}
	s.run(1)
}

func (s *aimStage) move(p geom.Point) {
	s.w.Input(input.PointerMove{Pos: p, Time: time.Now()})
}

// click presses and lets go at p, without moving there first.
func (s *aimStage) click(p geom.Point) {
	s.w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	s.w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary, Time: time.Now()})
}

// rect is where c stands in the window, as drawn.
func (s *aimStage) rect(c *toastCard) geom.Rect {
	b, ok := s.u.Bounds(s.ts)
	if !ok {
		s.t.Fatal("the stack is not drawn")
	}
	x := b.Min.X + s.ts.width - c.size.W
	y := b.Min.Y + c.at.Y
	return geom.Rc(x, y, c.size.W, c.size.H)
}

func (s *aimStage) showing(c *toastCard) bool { return slices.Contains(s.ts.cards, c) }

// A toast that glides under a pointer resting on the window, as a newer toast comes under it, takes no part of a
// click there: the click reaches the window, as the user meant, on every frame of the glide and for a moment after,
// and the toast stays to be read. Once it has stood a while, a click takes it.
func TestAToastGlidingUnderAStillPointerLetsTheClickThrough(t *testing.T) {
	s := newAimStage(t)
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Older", Key: "older"}, u) })
	s.run(90)
	older := s.ts.cards[0]
	// Over the older toast, on the window, where the older will glide as the newer comes
	at := geom.Pt(s.rect(older).Center().X, s.rect(older).Min.Y-12)
	s.move(at)
	s.run(2)
	before := s.page()
	s.click(at)
	if s.page() != before+1 {
		t.Fatal("a click on the window under no toast does not reach it")
	}
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Newer", Key: "newer"}, u) })
	newer := s.ts.cards[1]
	under := 0
	for f := range 36 {
		was := s.page()
		s.click(at)
		if !s.showing(newer) {
			t.Fatalf("frame %d of the newer toast's arrival: a click under the still pointer closed it", f)
		}
		if !s.showing(older) {
			t.Fatalf("frame %d of the newer toast's arrival: a click under the still pointer closed the older", f)
		}
		if s.rect(older).Contains(at) {
			under++
		}
		if s.page() != was+1 {
			t.Fatalf("frame %d of the newer toast's arrival: the click meant for the window went nowhere", f)
		}
		s.run(1)
	}
	if under == 0 {
		t.Fatal("the older toast never came under the pointer: the test needs it to")
	}
	// Long after it stands, a click on it from the still pointer is meant for it.
	s.run(120)
	s.click(at)
	s.run(1)
	if s.showing(older) {
		t.Fatal("a toast that has stood two seconds under a still pointer is not closed by a click")
	}
}

// A pointer that moves onto a toast just come aims at it: a click there closes the toast at once.
func TestAToastJustComeTakesAClickFromAPointerMovedOntoIt(t *testing.T) {
	s := newAimStage(t)
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Here", Key: "here"}, u) })
	s.run(3)
	c := s.ts.cards[0]
	at := s.rect(c).Center()
	s.move(at)
	s.run(1)
	was := s.page()
	s.click(at)
	s.run(1)
	if s.showing(c) {
		t.Fatal("a click on a toast the pointer moved onto did not close it")
	}
	if s.page() != was {
		t.Fatal("a click on a toast went through to the window")
	}
}

// A toast that glides under a still pointer as the toast the user clicked away goes takes nothing of the next
// click: the user aimed at the toast they closed, not at the window under the stack, so the click goes nowhere. The
// toast stays to be read, on every frame of its glide and for a moment after.
func TestAToastGlidingUnderTheClickThatClosedTheOneUnderItStays(t *testing.T) {
	s := newAimStage(t)
	s.on(func(u *gunim.UI) {
		s.ts.Show(Toast{Title: "Older", Key: "older"}, u)
		s.ts.Show(Toast{Title: "Newer", Key: "newer"}, u)
	})
	s.run(90)
	older, newer := s.ts.cards[0], s.ts.cards[1]
	at := s.rect(newer).Center()
	if s.rect(older).Contains(at) {
		t.Fatal("the older toast stands over the newer's middle: the test needs it apart")
	}
	s.move(at)
	s.run(1)
	s.click(at)
	if s.showing(newer) {
		t.Fatal("a click on the newer toast did not close it")
	}
	under := 0
	for f := range 50 {
		was := s.page()
		s.click(at)
		if !s.showing(older) {
			t.Fatalf("frame %d after the newer toast closed: a second click closed the older, which glided under it", f)
		}
		if s.rect(older).Contains(at) {
			under++
			if s.page() != was {
				t.Fatalf("frame %d after the newer toast closed: a click aimed at the stack went to the window under the older", f)
			}
		}
		s.run(1)
	}
	if under == 0 {
		t.Fatal("the older toast never came under the pointer: the test needs it to")
	}
	// The pointer moved onto it aims at it.
	s.move(at.Add(geom.Pt(3, 0)))
	s.run(1)
	s.click(at.Add(geom.Pt(3, 0)))
	s.run(1)
	if s.showing(older) {
		t.Fatal("a click from a pointer moved onto the older toast did not close it")
	}
}

// The buttons of a toast that glides under a still pointer take no press either: a press there neither runs one
// nor closes the toast.
func TestAToastsButtonsGlidingUnderAStillPointerTakeNoPress(t *testing.T) {
	s := newAimStage(t)
	ran := 0
	ask := Toast{Title: "Older asks", Key: "older", Buttons: []ToastButton{{Label: "Remove", OnClick: func(bool, *gunim.UI) gunim.Intent { ran++; return nil }}}}
	s.on(func(u *gunim.UI) { s.ts.Show(ask, u) })
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Newer", Key: "newer"}, u) })
	s.run(90)
	older, newer := s.ts.cards[0], s.ts.cards[1]
	// Where the older toast's button will stand once the newer has gone: its place now, moved down by how far the
	// older will glide.
	button := older.face.buttons
	b, ok := s.u.Bounds(button)
	if !ok {
		t.Fatal("the older toast's buttons are not drawn")
	}
	drop := s.rect(newer).Max.Y - s.rect(older).Max.Y
	at := geom.Pt(b.Min.X+8, b.Center().Y+drop)
	if !s.rect(newer).Contains(at) {
		t.Fatalf("the newer toast does not stand at %v, where the older's button will: the test needs it to", at)
	}
	s.move(at)
	s.run(1)
	s.on(func(u *gunim.UI) { s.ts.Close("newer", u) })
	for f := range 50 {
		s.click(at)
		if ran != 0 {
			t.Fatalf("frame %d after the newer toast went: the older's button, gliding under a still pointer, ran", f)
		}
		if !s.showing(older) {
			t.Fatalf("frame %d after the newer toast went: the older, gliding under a still pointer, closed", f)
		}
		s.run(1)
	}
	if b, _ := s.u.Bounds(button); !b.Contains(at) {
		t.Fatalf("the older's button stands at %v, not under %v: the test needs it to", b, at)
	}
}

// aimedClick moves the pointer to x, y and clicks there, as a hand does: a toast standing there is the pointer's.
func aimedClick(w *gunim.Window, x, y float32) {
	w.Input(input.PointerMove{Pos: geom.Pt(x, y), Time: time.Now()})
	click(w, x, y)
}

// In a corner at the bottom, where the stack stands on its foot, the toasts over one that comes or goes glide to
// their new places on every frame: none jumps, and none moves at rest.
func TestToastsOnTheFootGlideAsOneComesAndGoes(t *testing.T) {
	s := newAimStage(t)
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Older", Key: "older"}, u) })
	s.run(90)
	older := s.ts.cards[0]
	low := s.rect(older)
	follow := func(what string, want float32) {
		t.Helper()
		was := s.rect(older).Min.Y
		moved := false
		for f := range 90 {
			s.run(1)
			y := s.rect(older).Min.Y
			if d := y - was; d > 8 || d < -8 {
				t.Fatalf("%s: on frame %d the older toast moved %v px", what, f, d)
			}
			moved = moved || y != was
			was = y
		}
		if !moved || was < want-0.5 || was > want+0.5 || older.up.Active() {
			t.Fatalf("%s: the older toast moved %v and stands at %v, want %v, at rest", what, moved, was, want)
		}
	}
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Newer", Key: "newer"}, u) })
	follow("as the newer comes", low.Min.Y-s.rect(s.ts.cards[1]).Size().H-ToastGap.Default())
	if s.rect(s.ts.cards[1]).Max.Y != low.Max.Y {
		t.Fatalf("the newer toast stands with its foot at %v, want the stack's foot %v", s.rect(s.ts.cards[1]).Max.Y, low.Max.Y)
	}
	s.on(func(u *gunim.UI) { s.ts.Close("newer", u) })
	follow("as the newer goes", low.Min.Y)
}

// A toast shown in the place of one under a still pointer brings new buttons there: a click from that pointer, on
// every frame of the handover and a moment after, runs none of them and closes nothing. Moved there, the pointer's
// click runs the button.
func TestNewWordsUnderAStillPointerTakeNoPress(t *testing.T) {
	s := newAimStage(t)
	s.on(func(u *gunim.UI) { s.ts.Show(Toast{Title: "Exporting", Key: "k"}, u) })
	s.run(90)
	card := s.ts.cards[0]
	at := s.rect(card).Center()
	s.move(at)
	s.run(1)
	ran := 0
	s.on(func(u *gunim.UI) {
		s.ts.Show(Toast{Title: "Exported", Key: "k", Beside: true,
			Buttons: []ToastButton{{Label: "Remove the original", OnClick: func(bool, *gunim.UI) gunim.Intent { ran++; return nil }}}}, u)
	})
	s.run(1)
	b, _ := s.u.Bounds(card.face.buttons.Children()[0])
	at = b.Center()
	for f := range 30 {
		s.click(at)
		if ran != 0 || !s.showing(card) {
			t.Fatalf("frame %d of the handover: a click from a still pointer ran the new button %d times, and the toast shows %v", f, ran, s.showing(card))
		}
		s.run(1)
	}
	// The button has come to rest elsewhere, as the card glided to the new words' height.
	s.run(30)
	b, _ = s.u.Bounds(card.face.buttons.Children()[0])
	s.move(b.Center())
	s.click(b.Center())
	s.run(1)
	if ran != 1 {
		t.Fatalf("a click from the pointer moved onto the new button ran it %d times", ran)
	}
}

// A pointer resting where a toast glided under it lights the toast, and keeps it, once the toast has stood a
// moment, with no move: the stack wakes for it.
func TestAStillPointerTakesAToastThatStoodAMoment(t *testing.T) {
	s := newAimStage(t)
	s.ts.Life = 3 * time.Second
	// Taller than the newer, so that the older's new place takes in the point over its old one.
	s.on(func(u *gunim.UI) {
		s.ts.Show(Toast{Title: "Older", Body: "Two lines of body, so that the older toast stands taller than the newer one does.", Key: "older"}, u)
	})
	s.run(90)
	older := s.ts.cards[0]
	at := geom.Pt(s.rect(older).Center().X, s.rect(older).Min.Y-12)
	s.move(at)
	s.run(1)
	// The newer asks, so it stays, and the older stays where it glided.
	s.on(func(u *gunim.UI) {
		s.ts.Show(Toast{Title: "Newer", Key: "newer", Buttons: []ToastButton{{Label: "Fine"}}}, u)
	})
	lit := -1
	for f := range 120 {
		if !s.rect(older).Contains(at) {
			if older.hovered {
				t.Fatalf("frame %d: the older toast is lit with the pointer off it", f)
			}
		} else if older.hovered && lit < 0 {
			lit = f
		}
		s.run(1)
	}
	if lit < 0 {
		t.Fatal("the pointer resting on the older toast never lit it")
	}
	t.Logf("lit %d frames after the newer toast came", lit)
	// Kept while the pointer rests there, long past its time.
	s.run(60 * 4)
	if !s.showing(older) {
		t.Fatal("the toast under the resting pointer went")
	}
}
