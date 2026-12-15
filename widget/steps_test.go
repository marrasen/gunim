package widget

import (
	"strings"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// stepsStage mounts s, wide wide, and returns its box and a function that runs frames.
func stepsStage(t *testing.T, s *Steps, wide float32) (w *gunim.Window, run func(int), u *gunim.UI, box func() geom.Rect) {
	t.Helper()
	w, run = stage(t, &frame{child: topRow(s), size: geom.Sz(wide, 60)})
	u = stageUI(t, w, run)
	return w, run, u, func() geom.Rect { r, _ := u.Bounds(s); return r }
}

// stepFills returns how wide each step's fill is drawn, and how far each line is filled, from the ops s paints.
func stepFills(s *Steps, box geom.Size, u *gunim.UI) (fills, lines []float32) {
	th := u.Theme()
	fills, lines = make([]float32, len(s.marks)), make([]float32, len(s.marks))
	for _, op := range rrects(paintedIn(s, box, th)) {
		if op.Fill.Solid != Accent.Get(th) {
			continue
		}
		sz := op.Rect.Size()
		for i, m := range s.marks {
			mid := m.x + StepsDisc.Get(th)/2
			switch {
			case abs32(sz.W-sz.H) < 0.01 && abs32(op.Rect.Center().X-mid) < 0.01:
				fills[i] = sz.W
			case abs32(sz.H-StepsStroke.Get(th)) < 0.01 && i > 0 && op.Rect.Min.X > s.marks[i-1].x && op.Rect.Min.X < m.x:
				lines[i] = sz.W
			}
		}
	}
	return fills, lines
}

// The fill goes from step to step with no jump, the line between filling with it, turned round half way too, and
// rests on the step it was sent to, over no label on the way.
func TestStepsGlide(t *testing.T) {
	s := NewSteps("Test", "home", "picard", "Start page")
	if s.SetCurrent(1, nil); s.Current() != 1 {
		t.Fatalf("at step %d, want 1", s.Current())
	}
	w, run, u, box := stepsStage(t, s, 900)
	disc := StepsDisc.Get(u.Theme())
	for i, m := range s.marks {
		if m.room < m.swap.size.Value().W-0.1 {
			t.Fatalf("with room to spare, label %d has %v of %v", i, m.room, m.swap.size.Value().W)
		}
	}
	if fills, lines := stepFills(s, box().Size(), u); fills[1] != disc || fills[0] != 0 || lines[1] == 0 || lines[2] != 0 {
		t.Fatalf("set before the first layout, the fills are %v and the lines %v, want step 1's at once", fills, lines)
	}
	was, wasLines := stepFills(s, box().Size(), u)
	watch := func(frames int) {
		t.Helper()
		for i := range frames {
			run(1)
			fills, lines := stepFills(s, box().Size(), u)
			for k := range fills {
				if abs32(fills[k]-was[k]) > disc*0.75 || abs32(lines[k]-wasLines[k]) > 30 {
					t.Fatalf("frame %d: a fill jumped: %v from %v, lines %v from %v", i, fills, was, lines, wasLines)
				}
			}
			was, wasLines = fills, lines
			if out := spills(paintedIn(s, box().Size(), u.Theme()), box().Size(), 0.5); len(out) > 0 {
				t.Fatalf("frame %d: drawn outside the box: %v", i, out)
			}
		}
	}
	s.SetCurrent(2, u)
	watch(6)
	if v := s.at.Value(); v <= 1 || v >= 2 {
		t.Fatalf("six frames in the task is at %v, want it on its way", v)
	}
	s.SetCurrent(0, u)
	watch(90)
	if was[0] != disc || was[1] != 0 || was[2] != 0 || wasLines[1] != 0 {
		t.Fatalf("at rest the fills are %v and the lines %v, want step 0's alone", was, wasLines)
	}
	if s.SetCurrent(9, u); s.Current() != 3 {
		t.Fatalf("past the end it is at step %d, want the last", s.Current())
	}
	run(120)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// ticks counts the ticks drawn and the width of the widest.
func ticks(ops []paint.Op) (n int, wide float32) {
	for _, op := range ops {
		if m, ok := op.(*paint.MaskOp); ok {
			n++
			wide = max(wide, m.Rect.Size().W)
		}
	}
	return n, wide
}

// A step done gets its tick grown in over its number, and a step added at the end grows in and shrinks out again, the
// width gliding with it: on every frame, each change made while the one before is on its way.
func TestStepsTickAndGrow(t *testing.T) {
	s := NewSteps("Test", "home")
	s.SetItems([]StepItem{{Label: "Test", Done: true}, {Label: "home"}}, nil)
	w, run, u, box := stepsStage(t, s, 900)
	draw := func() []paint.Op { return paintedIn(s, box().Size(), u.Theme()) }
	n, whole := ticks(draw())
	if n != 1 {
		t.Fatalf("a step done before the first layout draws %d ticks, want 1 at once", n)
	}
	s.SetItems([]StepItem{{Label: "Test", Done: true}, {Label: "home", Done: true}}, u)
	run(2)
	if got := s.tickOf(1); got <= 0 || got >= 1 {
		t.Fatalf("two frames in the tick is %v in, want it growing", got)
	}
	s.SetItems([]StepItem{{Label: "Test", Done: true}, {Label: "home", Done: true}, {Label: "picard"}}, u)
	wide := box().Size().W
	from := wide
	for i := range 90 {
		run(1)
		now := box().Size().W
		if now < wide-1 || now > wide+40 {
			t.Fatalf("frame %d: the steps went from %v to %v wide", i, wide, now)
		}
		wide = now
	}
	if n, got := ticks(draw()); n != 2 || abs32(got-whole) > 0.1 {
		t.Fatalf("%d ticks, %v wide, want 2 of %v", n, got, whole)
	}
	if len(s.marks) != 3 || wide < from+40 {
		t.Fatalf("%d steps, %v wide from %v, want a third grown in", len(s.marks), wide, from)
	}
	s.SetCurrent(2, u)
	run(3)
	s.SetItems([]StepItem{{Label: "Test", Done: true}, {Label: "home again", Done: true}}, u)
	if s.Current() != 1 {
		t.Fatalf("the step it was at went: it is at %d, want 1", s.Current())
	}
	for i := range 120 {
		was := box().Size().W
		run(1)
		if now := box().Size().W; abs32(now-was) > 40 {
			t.Fatalf("frame %d: the steps jumped from %v to %v wide", i, was, now)
		}
	}
	if len(s.marks) != 2 {
		t.Fatalf("%d steps drawn at rest, want the third let go", len(s.marks))
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// Short of room, the steps stay inside it: the lines shorten, and then the labels are cut.
func TestStepsFitTheirRoom(t *testing.T) {
	for _, wide := range []float32{700, 420, 300, 200} {
		s := NewSteps("Test the relays", "home-in-the-house", "picard-the-server", "The start page")
		_, run, u, box := stepsStage(t, s, wide)
		run(2)
		if got := box().Size().W; got > wide {
			t.Errorf("in %v the steps are %v wide", wide, got)
		}
		if out := spills(paintedIn(s, box().Size(), u.Theme()), box().Size(), 0.5); len(out) > 0 {
			t.Errorf("in %v, drawn outside the box: %v", wide, out)
		}
	}
}

// A screen reader hears which step it is, out of how many, and that it is done.
func TestStepsSayWhereTheyAre(t *testing.T) {
	s := NewSteps("Test", "home")
	s.SetCurrent(1, nil)
	if got := s.Access().Name; got != "Step 2 of 2: home" {
		t.Errorf("it says %q", got)
	}
	s.SetItems([]StepItem{{Label: "Test", Done: true}, {Label: "home", Done: true}}, nil)
	if got := s.Access().Name; !strings.HasSuffix(got, "home, done") {
		t.Errorf("done, it says %q", got)
	}
}
