package glfw

import "testing"

func near(a, b float32) bool { return a-b < 0.001 && b-a < 0.001 }

// Two fingers say how far they went together and how much they spread, as long as the same two stay down.
func TestTwoFingersMoveAndSpread(t *testing.T) {
	var f fingers
	if _, same := f.frame([]finger{{id: 3, x: 40, y: 30}, {id: 4, x: 60, y: 30}}); same {
		t.Fatal("two fingers coming down moved")
	}
	// Both 5 mm right and 2 mm down, and 10 mm farther apart: 30 apart from 20.
	mv, same := f.frame([]finger{{id: 4, x: 70, y: 32}, {id: 3, x: 40, y: 32}})
	if !same || !near(mv.dx, 5) || !near(mv.dy, 2) || !near(mv.scale, 1.5) || !near(mv.spread, 1.5) {
		t.Fatalf("the fingers did %+v, want 5, 2 and half again as far apart", mv)
	}
	mv, _ = f.frame([]finger{{id: 3, x: 40, y: 32}, {id: 4, x: 64, y: 32}})
	if !near(mv.scale, 0.8) || !near(mv.spread, 1.2) {
		t.Fatalf("closing to 24 mm did %+v, want 0.8 since the last and 1.2 since they came down", mv)
	}
	// A third finger, or another two, start again.
	if _, same := f.frame([]finger{{id: 3}, {id: 4}, {id: 5}}); same {
		t.Fatal("three fingers moved")
	}
	if _, same := f.frame([]finger{{id: 3, x: 40, y: 32}, {id: 4, x: 64, y: 32}}); same {
		t.Fatal("two fingers after three moved as the two before")
	}
}

// A swipe's wobble doesn't pinch; a clear spread or close does.
func TestASwipePinchesOnlyAsItsFingersClearlySpread(t *testing.T) {
	for _, c := range []struct {
		spread float32
		want   bool
	}{{1, false}, {1.1, false}, {1 / 1.1, false}, {1.2, true}, {0.8, true}, {0, false}} {
		if got := pinchesFrom(c.spread); got != c.want {
			t.Errorf("a spread of %v pinches: %v, want %v", c.spread, got, c.want)
		}
	}
}

// A pinch pans as far for the fingers' millimetre as swipes do, and the same way.
func TestAPinchPansAsSwipesDo(t *testing.T) {
	var s fingersScale
	if !near(s.px(1), fingersPerMMGuess) {
		t.Fatalf("before any swipe a millimetre is %v px, want the guess", s.px(1))
	}
	// A swipe too short says nothing.
	s.swipe(-50, 0)
	s.fingers(5, 0)
	s.end(true)
	if !near(s.px(1), fingersPerMMGuess) {
		t.Fatalf("a 5 mm swipe changed a millimetre to %v px", s.px(1))
	}
	// One that went the other way from the fingers, 12 px for each millimetre, says so.
	s.swipe(-240, 120)
	s.fingers(20, -10)
	s.end(true)
	if !near(s.px(1), -12) {
		t.Fatalf("after a swipe of -12 px a millimetre a millimetre is %v px", s.px(1))
	}
	// One that also pinched says nothing.
	s.swipe(400, 0)
	s.fingers(20, 0)
	s.end(false)
	if !near(s.px(1), -12) {
		t.Fatalf("a swipe that pinched changed a millimetre to %v px", s.px(1))
	}
}

// A touchpad's size comes from its reports' physical range and unit, as on the XPS 13 9350's.
func TestATouchpadsSizeIsItsPhysicalRange(t *testing.T) {
	x := hidValueCaps{physicalMax: 1120, units: hidUnitCM, unitsExp: 0xe}
	inch := hidValueCaps{physicalMax: 400, units: hidUnitInch, unitsExp: 0xe}
	if mm := hidMM(x); !near(mm, 112) {
		t.Errorf("1120 hundredths of a cm is %v mm, want 112", mm)
	}
	if mm := hidMM(inch); !near(mm, 101.6) {
		t.Errorf("4 inches is %v mm, want 101.6", mm)
	}
	if mm := hidMM(hidValueCaps{}); mm != 100 {
		t.Errorf("no unit is %v mm, want 100", mm)
	}
}

// A touchpad's report holds as many fingers as its count says, in its first slots: the slots after them are empty,
// and a finger lifting is in its frame but not on the pad.
func TestATouchpadsFrameIsItsFirstSlots(t *testing.T) {
	var m touchpadFrames
	slots := func(fs ...touchpadSlot) func(int) (touchpadSlot, bool) {
		return func(i int) (touchpadSlot, bool) {
			if i < len(fs) {
				return fs[i], true
			}
			return touchpadSlot{}, true // an empty slot reads as finger 0, not touching
		}
	}
	on := func(id uint32) touchpadSlot { return touchpadSlot{f: finger{id: id}, touching: true} }
	// Three fingers in a report of five slots.
	got, ok := m.report(3, 5, slots(on(0), on(1), on(2)))
	if !ok || len(got) != 3 {
		t.Fatalf("a report of three fingers gave %+v, %v", got, ok)
	}
	// Finger 1 lifting: it is in the frame, not on the pad.
	got, ok = m.report(3, 5, slots(on(0), touchpadSlot{f: finger{id: 1}}, on(2)))
	if !ok || len(got) != 2 || got[0].id != 0 || got[1].id != 2 {
		t.Fatalf("finger 1 lifting gave %+v, %v", got, ok)
	}
	// Seven fingers on a touchpad with five slots a report: the frame goes on in a report with no count.
	if _, ok := m.report(7, 5, slots(on(0), on(1), on(2), on(3), on(4))); ok {
		t.Fatal("the first five of seven fingers made a frame")
	}
	got, ok = m.report(0, 5, slots(on(5), on(6)))
	if !ok || len(got) != 7 {
		t.Fatalf("the last two of seven fingers gave %+v, %v", got, ok)
	}
	// A report with no count and no frame going on gives nothing.
	if _, ok := m.report(0, 5, slots(on(0))); ok {
		t.Fatal("a stray report made a frame")
	}
}
