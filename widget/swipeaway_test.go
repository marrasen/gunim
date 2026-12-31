package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

type swipedAway struct{}

// swipeStage is a page 400 by 600 with a SwipeAway at its foot, 64 high, holding a button and a part that takes no
// press, under a part that grows to fill the rest.
type swipeStage struct {
	s     *SwipeAway
	b     *Button
	page  *spot
	frame *frame
	w     *gunim.Window
	run   func(int)
	// top is where the SwipeAway stands, at rest.
	top float32
}

func newSwipeStage(t *testing.T, th ...theme.Theme) *swipeStage {
	t.Helper()
	st := &swipeStage{b: NewButton("Pause"), page: newSpot(1, 1)}
	st.b.OnClick = Sends(pressed{1})
	st.s = NewSwipeAway(topRow(st.b, newSpot(300, 64)))
	st.s.Label = "Now playing"
	st.s.OnDismiss = Sends(swipedAway{})
	st.frame = &frame{child: Column(st.page, st.s).Grow(st.page, 1), size: geom.Sz(400, 600)}
	look := Dark()
	if len(th) > 0 {
		look = th[0]
	}
	st.w = gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(800, 600), Theme: look})
	st.w.PaintWhenLooked(false)
	gunim.RegisterView(st.w, "stage", func(struct{}) gunim.Node { return st.frame }, nil)
	if err := st.w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	st.run = func(n int) {
		for range n {
			st.w.Frame(time.Second / 60)
		}
	}
	st.run(2)
	st.top = 600 - 64
	if st.s.box.H != 64 {
		t.Fatalf("the SwipeAway takes %v, want 64 high", st.s.box)
	}
	return st
}

// button is the middle of the button, and bare a point of the SwipeAway that takes no press.
func (st *swipeStage) button() geom.Point { return geom.Pt(st.b.size.W/2, st.top+st.b.size.H/2) }
func (st *swipeStage) bare() geom.Point   { return geom.Pt(st.b.size.W+150, st.top+40) }

// count returns how many of each the window sent.
func count(got []gunim.Intent) (presses, dismissed int) {
	for _, in := range got {
		switch in.(type) {
		case pressed:
			presses++
		case swipedAway:
			dismissed++
		}
	}
	return presses, dismissed
}

// A finger's drag down moves the child with the finger on every frame, from where the finger leaves the slop. Let go
// past the reach, it goes on down, OnDismiss runs once, and the room closes up, gliding, with what lies above it
// growing into it.
func TestASwipeDownSendsTheChildAway(t *testing.T) {
	st := newSwipeStage(t)
	from := st.bare()
	t0 := time.Now()
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	last := float32(0)
	for i := 1; i <= 10; i++ {
		y := from.Y + float32(i)*5
		st.w.Input(input.PointerMove{Pos: geom.Pt(from.X, y), Touch: true, Time: t0.Add(time.Duration(i) * 20 * time.Millisecond)})
		st.run(1)
		dy := st.s.dy.Value()
		if want := max(0, y-from.Y-8); abs32(dy-want) > 0.5 {
			t.Fatalf("the finger %v down: the child stands %v down, want %v", y-from.Y, dy, want)
		}
		if dy < last {
			t.Fatalf("frame %d: the child went back up, from %v to %v", i, last, dy)
		}
		last = dy
		if st.s.box.H != 64 {
			t.Fatalf("frame %d of the drag: the room is %v high, want 64 while the finger holds it", i, st.s.box.H)
		}
	}
	if _, n := count(sent(st.w)); n != 0 {
		t.Fatal("OnDismiss ran before the finger let go")
	}
	// Held still for a moment, so it is let go with no fling.
	st.w.Input(input.PointerUp{Pos: geom.Pt(from.X, from.Y+50), Button: input.ButtonPrimary, Touch: true, Time: t0.Add(400 * time.Millisecond)})
	st.run(1)
	if !st.s.Gone() {
		t.Fatal("let go 42 of 64 down, the child stayed")
	}
	room := st.s.box.H
	for i := range 60 {
		st.run(1)
		if st.s.box.H > room {
			t.Fatalf("frame %d after letting go: the room grew from %v to %v", i, room, st.s.box.H)
		}
		if st.s.dy.Value() < last-0.5 {
			t.Fatalf("frame %d after letting go: the child came back up from %v to %v", i, last, st.s.dy.Value())
		}
		room, last = st.s.box.H, st.s.dy.Value()
	}
	if st.s.box.H != 0 || st.page.at.Y != 0 {
		t.Fatalf("gone, the SwipeAway takes %v and the page stands at %v", st.s.box, st.page.at)
	}
	if _, n := count(sent(st.w)); n != 1 {
		t.Fatalf("OnDismiss ran %d times, want once", n)
	}
	// Gone, it takes no pointer: a click where its button stood presses nothing.
	click(st.w, st.button().X, st.button().Y)
	st.run(1)
	if p, _ := count(sent(st.w)); p != 0 {
		t.Fatal("a click where the gone button stood pressed it")
	}
}

// A drag let go short of the reach springs back up, gliding, and sends nothing.
func TestAShortSwipeSpringsBack(t *testing.T) {
	st := newSwipeStage(t)
	from := st.bare()
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(0, 24)), 6, 120*time.Millisecond, 200*time.Millisecond)
	st.run(1)
	if st.s.Gone() {
		t.Fatal("a drag of 16 past the slop, of 64, sent the child away")
	}
	last := st.s.dy.Value()
	if last <= 0 {
		t.Fatalf("on the frame it is let go the child stands at %v: it jumped back", last)
	}
	for i := range 60 {
		st.run(1)
		if d := st.s.dy.Value(); d > last+0.01 {
			t.Fatalf("frame %d: the child went down again, from %v to %v", i, last, d)
		}
		last = st.s.dy.Value()
	}
	if last > 0.01 {
		t.Fatalf("a second after, the child stands %v down", last)
	}
	if p, n := count(sent(st.w)); p != 0 || n != 0 {
		t.Fatalf("a short swipe sent %d presses and %d dismissals", p, n)
	}
}

// A quick flick down, 32 in 24 ms, sends the child away, short of the reach as it is.
func TestAFlingDownSendsTheChildAway(t *testing.T) {
	st := newSwipeStage(t)
	from := st.bare()
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(0, 32)), 4, 24*time.Millisecond, 0)
	st.run(1)
	if !st.s.Gone() {
		t.Fatal("a flick down left the child")
	}
	st.run(60)
	// The fling after the flick is the SwipeAway's, and goes no further.
	if st.frame.wheel != 0 {
		t.Fatalf("the page heard %d scrolls of the flick", st.frame.wheel)
	}
	if _, n := count(sent(st.w)); n != 1 {
		t.Fatalf("OnDismiss ran %d times, want once", n)
	}
}

// A tap on a button in the child presses it. A swipe that starts on the button drags the child, and the button does
// nothing.
func TestAFingerPressWithinTheSlopIsTheChilds(t *testing.T) {
	st := newSwipeStage(t)
	tap(st.w, st.run, st.button())
	if p, n := count(sent(st.w)); p != 1 || n != 0 {
		t.Fatalf("a tap on the button sent %d presses and %d dismissals", p, n)
	}
	at := st.button()
	fingerDrag(st.w, st.run, at, at.Add(geom.Pt(0, 50)), 8, 160*time.Millisecond, 200*time.Millisecond)
	st.run(30)
	if p, n := count(sent(st.w)); p != 0 || n != 1 {
		t.Fatalf("a swipe down from the button sent %d presses and %d dismissals", p, n)
	}
}

// The mouse drags the child as a finger does, from a button too, and a press let go within the slop is a click.
func TestTheMouseDragsTheChildAsAFingerDoes(t *testing.T) {
	st := newSwipeStage(t)
	at := st.button()
	t0 := time.Now()
	st.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: t0})
	st.w.Input(input.PointerMove{Pos: at.Add(geom.Pt(0, 4)), Time: t0.Add(20 * time.Millisecond)})
	st.w.Input(input.PointerUp{Pos: at.Add(geom.Pt(0, 4)), Button: input.ButtonPrimary, Time: t0.Add(40 * time.Millisecond)})
	st.run(1)
	if p, n := count(sent(st.w)); p != 1 || n != 0 || st.s.dy.Value() != 0 {
		t.Fatalf("a click moved 4 down sent %d presses and %d dismissals, and moved the child %v", p, n, st.s.dy.Value())
	}
	t0 = time.Now()
	st.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: t0})
	st.run(1)
	last := float32(0)
	for i := 1; i <= 10; i++ {
		y := at.Y + float32(i)*5
		st.w.Input(input.PointerMove{Pos: geom.Pt(at.X, y), Time: t0.Add(time.Duration(i) * 20 * time.Millisecond)})
		st.run(1)
		dy := st.s.dy.Value()
		if dy < last || dy > y-at.Y {
			t.Fatalf("the mouse %v down: the child stands %v down, after %v", y-at.Y, dy, last)
		}
		last = dy
	}
	if last < 35 {
		t.Fatalf("the mouse 50 down took the child %v down", last)
	}
	if st.b.click.held {
		t.Fatal("the button still holds the press the drag took")
	}
	st.w.Input(input.PointerUp{Pos: geom.Pt(at.X, at.Y+50), Button: input.ButtonPrimary, Time: t0.Add(400 * time.Millisecond)})
	st.run(30)
	if p, n := count(sent(st.w)); p != 0 || n != 1 || !st.s.Gone() {
		t.Fatalf("a mouse's drag down from the button sent %d presses and %d dismissals, gone %v", p, n, st.s.Gone())
	}
}

// The mouse drags from a part that takes no press too, and springs back short of the reach.
func TestTheMouseDragsFromABarePart(t *testing.T) {
	st := newSwipeStage(t)
	drag := func(to float32) {
		at := st.bare()
		t0 := time.Now()
		st.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: t0})
		for i := 1; i <= 8; i++ {
			st.w.Input(input.PointerMove{Pos: geom.Pt(at.X, at.Y+to*float32(i)/8), Time: t0.Add(time.Duration(i) * 25 * time.Millisecond)})
			st.run(1)
		}
		st.w.Input(input.PointerUp{Pos: geom.Pt(at.X, at.Y+to), Button: input.ButtonPrimary, Time: t0.Add(500 * time.Millisecond)})
		st.run(60)
	}
	drag(20)
	if st.s.Gone() || st.s.dy.Value() > 0.01 {
		t.Fatalf("a short drag: gone %v, %v down", st.s.Gone(), st.s.dy.Value())
	}
	drag(50)
	if !st.s.Gone() {
		t.Fatal("a long drag from a bare part left the child")
	}
}

// A drag that starts up or sideways leaves the child where it is, and goes on to what lies round it.
func TestASwipeUpOrSidewaysIsLeftToThePage(t *testing.T) {
	st := newSwipeStage(t)
	from := st.bare()
	for _, to := range []geom.Point{from.Add(geom.Pt(0, -60)), from.Add(geom.Pt(80, 10))} {
		st.frame.wheel = 0
		fingerDrag(st.w, st.run, from, to, 6, 120*time.Millisecond, 200*time.Millisecond)
		st.run(30)
		if st.s.dy.Value() != 0 || st.s.Gone() {
			t.Fatalf("a drag to %v moved the child %v down", to.Sub(from), st.s.dy.Value())
		}
		if st.frame.wheel == 0 {
			t.Fatalf("a drag to %v never reached the page", to.Sub(from))
		}
	}
}

// A screen reader hears a group named by Label, whose Dismiss sends the child away and runs OnDismiss. Gone, it is
// offered nothing.
func TestAScreenReaderDismisses(t *testing.T) {
	st := newSwipeStage(t)
	st.w.Offscreen().ListenForAccess()
	st.run(2)
	g := find(st.w.Offscreen().AccessTree().Root, access.RoleGroup, "Now playing")
	if g == nil {
		t.Fatal("no group named Now playing")
	}
	if len(g.Actions) != 2 || g.Actions[0] != access.ActionClose || g.Actions[1] != "Dismiss" {
		t.Fatalf("the group offers %v, want close and Dismiss", g.Actions)
	}
	st.w.Input(access.Request{ID: g.ID, Action: "Dismiss"})
	st.run(60)
	if !st.s.Gone() {
		t.Fatal("Dismiss left the child")
	}
	if _, n := count(sent(st.w)); n != 1 {
		t.Fatalf("Dismiss ran OnDismiss %d times", n)
	}
	if g := find(st.w.Offscreen().AccessTree().Root, access.RoleGroup, "Now playing"); g != nil && len(g.Actions) != 0 {
		t.Fatalf("gone, the group offers %v", g.Actions)
	}
}

// With less motion the child goes as it is let go, and comes back at once.
func TestWithLessMotionTheChildGoesAtOnce(t *testing.T) {
	st := newSwipeStage(t, Dark().With(theme.Set(theme.Scale, 0)))
	from := st.bare()
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(0, 50)), 8, 160*time.Millisecond, 200*time.Millisecond)
	st.run(2)
	if !st.s.Gone() || st.s.box.H != 0 {
		t.Fatalf("with less motion, let go: gone %v, %v high", st.s.Gone(), st.s.box.H)
	}
	var u *gunim.UI
	st.frame.handle = func(_ input.Event, ui *gunim.UI) bool { u = ui; return false }
	st.w.Input(input.PointerMove{Pos: geom.Pt(10, 10), Time: time.Now()})
	st.run(1)
	st.s.SetGone(false, u)
	st.run(2)
	if st.s.box.H != 64 || st.s.dy.Value() != 0 {
		t.Fatalf("with less motion, brought back: %v high, %v down", st.s.box.H, st.s.dy.Value())
	}
}

// SetGone brings the child back: the room opens and the child slides up into it, gliding on every frame, and nothing
// is sent. Before the first layout it jumps.
func TestSetGoneBringsTheChildBack(t *testing.T) {
	st := newSwipeStage(t)
	var u *gunim.UI
	st.frame.handle = func(_ input.Event, ui *gunim.UI) bool { u = ui; return false }
	st.w.Input(input.PointerMove{Pos: geom.Pt(10, 10), Time: time.Now()})
	st.run(1)
	st.s.SetGone(true, u)
	st.run(60)
	if st.s.box.H != 0 {
		t.Fatalf("SetGone(true): %v high", st.s.box.H)
	}
	st.s.SetGone(false, u)
	room, dy := st.s.box.H, st.s.dy.Value()
	for i := range 60 {
		st.run(1)
		if st.s.box.H < room || st.s.dy.Value() > dy {
			t.Fatalf("frame %d of coming back: %v high, %v down, after %v and %v", i, st.s.box.H, st.s.dy.Value(), room, dy)
		}
		room, dy = st.s.box.H, st.s.dy.Value()
	}
	if room != 64 || dy != 0 {
		t.Fatalf("back: %v high, %v down", room, dy)
	}
	if p, n := count(sent(st.w)); p != 0 || n != 0 {
		t.Fatalf("SetGone sent %d presses and %d dismissals", p, n)
	}
	early := NewSwipeAway(newSpot(100, 40))
	early.SetGone(true, nil)
	_, run := stage(t, &frame{child: Column(early), size: geom.Sz(400, 600)})
	run(1)
	if early.box.H != 0 {
		t.Fatalf("gone before its first layout, its first frame takes %v", early.box)
	}
}

// Disabled, it holds the child: no drag moves it.
func TestADisabledSwipeAwayHoldsTheChild(t *testing.T) {
	st := newSwipeStage(t)
	st.s.Disabled = true
	from := st.bare()
	fingerDrag(st.w, st.run, from, from.Add(geom.Pt(0, 50)), 8, 160*time.Millisecond, 200*time.Millisecond)
	st.run(30)
	if st.s.Gone() || st.s.dy.Value() != 0 {
		t.Fatalf("disabled, a swipe: gone %v, %v down", st.s.Gone(), st.s.dy.Value())
	}
}

// A drag down and then back up past where it began holds the child at its place, never above it.
func TestTheChildNeverGoesAboveItsPlace(t *testing.T) {
	st := newSwipeStage(t)
	from := st.bare()
	t0 := time.Now()
	st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	st.run(1)
	for i, dy := range []float32{10, 20, 30, 20, 10, 0, -10, -20, -30} {
		st.w.Input(input.PointerMove{Pos: from.Add(geom.Pt(0, dy)), Touch: true, Time: t0.Add(time.Duration(i+1) * 20 * time.Millisecond)})
		st.run(1)
		if d := st.s.dy.Value(); d < 0 {
			t.Fatalf("the finger at %v: the child stands %v above its place", dy, -d)
		}
	}
	st.w.Input(input.PointerUp{Pos: from.Add(geom.Pt(0, -30)), Button: input.ButtonPrimary, Touch: true, Time: t0.Add(time.Second)})
	st.run(30)
	if st.s.Gone() || st.s.dy.Value() != 0 {
		t.Fatalf("let go above where it began: gone %v, %v down", st.s.Gone(), st.s.dy.Value())
	}
}

// A drag past the reach, and moving fast, that the system calls off, or that a second finger cuts short, or that a new
// press follows with no end, springs back and sends nothing: only a lift sends the child away.
func TestADragCalledOffSpringsBack(t *testing.T) {
	ends := map[string]func(w *gunim.Window, at geom.Point, now time.Time){
		"called off": func(w *gunim.Window, _ geom.Point, now time.Time) {
			w.Input(input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: now})
		},
		"a second finger": func(w *gunim.Window, at geom.Point, now time.Time) {
			// A driver calls the first finger off as the second comes down, and the pinch starts.
			w.Input(input.PointerUp{Pos: input.Away, Button: input.ButtonPrimary, Touch: true, Time: now})
			w.Input(input.Pinch{Pos: at, Scale: 1, Phase: input.PinchStart, Time: now})
			w.Input(input.Pinch{Pos: at, Scale: 1, Phase: input.PinchEnd, Time: now.Add(50 * time.Millisecond)})
		},
		"a new press": func(w *gunim.Window, _ geom.Point, now time.Time) {
			w.Input(input.PointerDown{Pos: geom.Pt(10, 10), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: now})
			w.Input(input.PointerUp{Pos: geom.Pt(10, 10), Button: input.ButtonPrimary, Touch: true, Time: now.Add(30 * time.Millisecond)})
		},
	}
	for name, end := range ends {
		t.Run(name, func(t *testing.T) {
			st := newSwipeStage(t)
			from := st.bare()
			t0 := time.Now()
			st.w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
			st.run(1)
			at := from
			for i := 1; i <= 6; i++ {
				at = geom.Pt(from.X, from.Y+float32(i)*10)
				st.w.Input(input.PointerMove{Pos: at, Touch: true, Time: t0.Add(time.Duration(i) * 10 * time.Millisecond)})
				st.run(1)
			}
			if d := st.s.dy.Value(); d < 64*0.4 {
				t.Fatalf("the drag stands %v down, want past the reach", d)
			}
			end(st.w, at, t0.Add(70*time.Millisecond))
			st.run(60)
			if st.s.Gone() {
				t.Fatal("the child went")
			}
			if d := st.s.dy.Value(); d > 0.01 {
				t.Fatalf("a second after, the child stands %v down", d)
			}
			if st.s.box.H != 64 {
				t.Fatalf("the SwipeAway takes %v, want 64 high", st.s.box)
			}
			if _, n := count(sent(st.w)); n != 0 {
				t.Fatalf("OnDismiss ran %d times", n)
			}
		})
	}
}

// Gone, the SwipeAway says nothing to a screen reader: no empty group stays where it stood.
func TestAGoneSwipeAwayIsNoGroup(t *testing.T) {
	st := newSwipeStage(t)
	st.w.Offscreen().ListenForAccess()
	st.run(2)
	g := find(st.w.Offscreen().AccessTree().Root, access.RoleGroup, "Now playing")
	if g == nil {
		t.Fatal("no group named Now playing")
	}
	st.w.Input(access.Request{ID: g.ID, Action: "Dismiss"})
	st.run(60)
	if !st.s.Gone() {
		t.Fatal("Dismiss left the child")
	}
	if g := find(st.w.Offscreen().AccessTree().Root, access.RoleGroup, "Now playing"); g != nil {
		t.Fatalf("gone, a screen reader still hears the group, with %v", g.Actions)
	}
}
