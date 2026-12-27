package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A list a finger drags moves with the finger on the frame the finger moved, by as far as it went past the slop,
// with no spring left to catch up; and its fling moves it on the same way, frame by frame, to a stop.
func TestAListFollowsTheFingerOnTheFrameItMoves(t *testing.T) {
	s := NewScroll(&wideRow{pressRow{block: block{h: 20000}, presses: new(int)}})
	w, run := stage(t, &frame{child: s, size: geom.Sz(300, 600)})
	run(2)
	t0 := time.Now()
	w.Input(input.PointerDown{Pos: geom.Pt(150, 500), Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: t0})
	run(1)
	// 8 of the first move are the slop's.
	for i, y := range []float32{470, 430, 380, 320} {
		w.Input(input.PointerMove{Pos: geom.Pt(150, y), Touch: true, Time: t0.Add(time.Duration(i+1) * 8 * time.Millisecond)})
		run(1)
		if got, want := s.Offset(), 500-y-8; abs32(got-want) > 0.01 {
			t.Fatalf("the finger at %v has the list at %v, want %v", y, got, want)
		}
	}
	at := s.Offset()
	w.Input(input.PointerUp{Pos: geom.Pt(150, 320), Button: input.ButtonPrimary, Touch: true, Time: t0.Add(33 * time.Millisecond)})
	last := at
	for f := range 600 {
		run(1)
		if s.Offset() < last {
			t.Fatalf("frame %d: the fling went back, from %v to %v", f, last, s.Offset())
		}
		last = s.Offset()
	}
	if last-at < 500 {
		t.Fatalf("a flick at some 6000 px/s flung the list %v on, want it far", last-at)
	}
	run(1)
	if s.Offset() != last {
		t.Fatal("the fling never stopped")
	}
}
