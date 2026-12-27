package inbox

import (
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

func TestInboxDeliversInOrderAndCloses(t *testing.T) {
	quit := make(chan struct{})
	defer close(quit)
	q := New(quit)
	for i := range 100 {
		q.Push(i)
	}
	q.Close()
	q.Push("after close")

	want := 0
	for ev := range q.Out() {
		if ev != want {
			t.Fatalf("got %v, want %d", ev, want)
		}
		want++
	}
	if want != 100 {
		t.Fatalf("delivered %d events, want 100", want)
	}
}

func TestInboxMergesQueuedMoves(t *testing.T) {
	move := func(x float32, mods input.Mods) input.PointerMove {
		return input.PointerMove{Pos: geom.Pt(x, 0), Mods: mods}
	}
	down := input.PointerDown{Pos: geom.Pt(3, 0), Button: input.ButtonPrimary}
	up := input.PointerUp{Pos: geom.Pt(6, 0), Button: input.ButtonPrimary}
	q := &Inbox{items: []any{
		move(1, 0), move(2, 0), move(3, 0),
		down,
		move(4, 0), move(5, 0), move(6, input.ModShift),
		up,
		move(7, 0),
	}}

	var got []any
	for len(q.items) > 0 {
		ev := q.items[0]
		q.items = q.items[1:]
		got = append(got, q.lastMove(ev))
	}
	want := []any{move(3, 0), down, move(5, 0), move(6, input.ModShift), up, move(7, 0)}
	if len(got) != len(want) {
		t.Fatalf("got %d events %v, want %d %v", len(got), got, len(want), want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("event %d: got %v, want %v", i, got[i], want[i])
		}
	}
}

func TestInboxSwapsAWaitingMove(t *testing.T) {
	quit := make(chan struct{})
	defer close(quit)
	q := New(quit)
	drained := func() {
		t.Helper()
		deadline := time.Now().Add(5 * time.Second)
		for {
			q.mu.Lock()
			n := len(q.items)
			q.mu.Unlock()
			if n == 0 {
				return
			}
			if time.Now().After(deadline) {
				t.Fatalf("%d events still queued", n)
			}
			time.Sleep(time.Millisecond)
		}
	}
	q.Push(input.PointerMove{Pos: geom.Pt(0, 0)})
	drained()
	for x := 1; x < 4; x++ {
		q.Push(input.PointerMove{Pos: geom.Pt(float32(x), 0)})
	}
	drained()
	q.Close()

	var got []any
	for ev := range q.Out() {
		got = append(got, ev)
	}
	if want := (input.PointerMove{Pos: geom.Pt(3, 0)}); len(got) != 1 || got[0] != want {
		t.Fatalf("got %v, want only %v", got, want)
	}
}

func TestInboxWaitingCountsWhatIsNotYetRead(t *testing.T) {
	quit := make(chan struct{})
	defer close(quit)
	q := New(quit)
	if q.Waiting() {
		t.Fatal("an empty inbox is waiting")
	}
	q.Push(1)
	if !q.Waiting() {
		t.Fatal("an item pushed isn't waiting")
	}
	// The goroutine has the item in hand, and it is still unread.
	time.Sleep(10 * time.Millisecond)
	if !q.Waiting() {
		t.Fatal("an item on its way out isn't waiting")
	}
	<-q.Out()
	for give := time.Now().Add(5 * time.Second); q.Waiting(); time.Sleep(time.Millisecond) {
		if time.Now().After(give) {
			t.Fatal("still waiting with everything read")
		}
	}
}

// Two fingers moving at once, the first as the pointer too, leave no more waiting than one move of each, and no move
// passes a finger coming down or lifting.
func TestInboxMergesEachFingersMoves(t *testing.T) {
	finger := func(id int, x float32, ph input.FingerPhase) input.Finger {
		return input.Finger{ID: id, Pos: geom.Pt(x, 0), Phase: ph}
	}
	pointer := func(x float32) input.PointerMove { return input.PointerMove{Pos: geom.Pt(x, 0), Touch: true} }
	q := &Inbox{}
	for x := range 50 {
		q.items = append(q.items, finger(1, float32(x), input.FingerMove), pointer(float32(x)), finger(2, float32(-x), input.FingerMove))
	}
	q.items = append(q.items, finger(2, -49, input.FingerUp), finger(1, 60, input.FingerMove), pointer(60))

	var got []any
	for len(q.items) > 0 {
		ev := q.items[0]
		q.items = q.items[1:]
		got = append(got, q.lastMove(ev))
	}
	want := []any{
		finger(1, 49, input.FingerMove), pointer(49), finger(2, -49, input.FingerMove),
		finger(2, -49, input.FingerUp), finger(1, 60, input.FingerMove), pointer(60),
	}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}

// A finger's moves queued back to back arrive as the last of them, which carries the others, oldest first, each with
// its own time; a mouse's carry none.
func TestInboxKeepsAFingersSamples(t *testing.T) {
	t0 := time.Now()
	touch := func(y float32, ms int) input.PointerMove {
		return input.PointerMove{Pos: geom.Pt(0, y), Touch: true, Time: t0.Add(time.Duration(ms) * time.Millisecond)}
	}
	q := &Inbox{items: []any{touch(2, 4), touch(3, 8), input.PointerMove{Pos: geom.Pt(9, 9)}, input.PointerMove{Pos: geom.Pt(8, 8)}}}
	got, ok := q.lastMove(touch(1, 0)).(input.PointerMove)
	if !ok || got.Pos.Y != 3 || got.Earlier == nil {
		t.Fatalf("the finger's moves came as %+v", got)
	}
	want := input.Samples{{Pos: geom.Pt(0, 1), Time: t0}, {Pos: geom.Pt(0, 2), Time: t0.Add(4 * time.Millisecond)}}
	if e := *got.Earlier; len(e) != 2 || e[0] != want[0] || e[1] != want[1] {
		t.Fatalf("the finger's earlier samples are %v, want %v", e, want)
	}
	first := q.items[0]
	q.items = q.items[1:]
	if m := q.lastMove(first).(input.PointerMove); m.Earlier != nil || m.Pos != geom.Pt(8, 8) {
		t.Fatalf("the mouse's moves came as %+v", m)
	}
}

// A finger that moves on its own keeps its samples the same way, each finger its own.
func TestInboxKeepsEachFingersSamples(t *testing.T) {
	t0 := time.Now()
	finger := func(id int, y float32, ms int) input.Finger {
		return input.Finger{ID: id, Pos: geom.Pt(0, y), Phase: input.FingerMove, Time: t0.Add(time.Duration(ms) * time.Millisecond)}
	}
	q := &Inbox{items: []any{finger(1, 50, 2), finger(2, 2, 4), finger(2, 3, 8)}}
	got, ok := q.lastMove(finger(2, 1, 0)).(input.Finger)
	if !ok || got.Pos.Y != 3 || got.Earlier == nil {
		t.Fatalf("the second finger's moves came as %+v", got)
	}
	want := input.Samples{{Pos: geom.Pt(0, 1), Time: t0}, {Pos: geom.Pt(0, 2), Time: t0.Add(4 * time.Millisecond)}}
	if e := *got.Earlier; len(e) != 2 || e[0] != want[0] || e[1] != want[1] {
		t.Fatalf("the second finger's earlier samples are %v, want %v", e, want)
	}
	if f := q.items[0].(input.Finger); f.ID != 1 || f.Earlier != nil {
		t.Fatalf("the first finger's move came as %+v", f)
	}
}
