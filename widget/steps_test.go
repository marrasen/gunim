package widget

import (
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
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
	s.SetCurrent(1, nil)
	if s.Current() != 1 {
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
	s.SetCurrent(9, u)
	if s.Current() != 3 {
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

// Short of room, the steps stay inside it: the lines shorten, and then only the current step keeps its label.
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

// labelShows is how much of each step's label shows, from 0 to 1.
func labelShows(s *Steps) []float32 {
	out := make([]float32, len(s.items))
	for i := range s.items {
		m := s.marks[i]
		out[i] = m.room / m.swap.size.Value().W
	}
	return out
}

// Where the labels don't all fit, the first frame shows the current step's whole and the others' numbers alone. Moving
// on, the one label shrinks away as the other grows, and with room again they all come back: no label jumps on any
// frame, and nothing is drawn outside the box.
func TestStepsKeepTheCurrentLabelAlone(t *testing.T) {
	s := NewSteps("Name", "home", "picard", "Start page")
	in := &frame{child: s, size: geom.Sz(320, 60)}
	w, run := stage(t, in)
	u := stageUI(t, w, run)
	want := func(when string, full ...float32) {
		t.Helper()
		for i, got := range labelShows(s) {
			if abs32(got-full[i]) > 0.02 {
				t.Fatalf("%s, the labels show %v, want %v", when, labelShows(s), full)
			}
		}
	}
	want("at first", 1, 0, 0, 0)
	was := labelShows(s)
	watch := func(when string) {
		t.Helper()
		for i := range 120 {
			run(1)
			now := labelShows(s)
			for k := range now {
				if abs32(now[k]-was[k]) > 0.4 {
					t.Fatalf("%s, frame %d: the labels jumped from %v to %v", when, i, was, now)
				}
			}
			was = now
			r, _ := u.Bounds(s)
			if out := spills(paintedIn(s, r.Size(), u.Theme()), r.Size(), 0.5); len(out) > 0 {
				t.Fatalf("%s, frame %d: drawn outside the box: %v", when, i, out)
			}
		}
	}
	s.SetCurrent(2, u)
	watch("moving on")
	want("moved on", 0, 0, 1, 0)
	in.size.W = 700
	u.Invalidate()
	watch("with room")
	want("with room", 1, 1, 1, 1)
	in.size.W = 320
	u.Invalidate()
	run(1)
	if labelShows(s)[0] <= 0 {
		t.Fatal("made narrow, the labels were gone at once")
	}
	was = labelShows(s)
	watch("made narrow")
	want("made narrow", 0, 0, 1, 0)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// cutText reports whether any text in ops fades out where it is cut.
func cutText(ops []paint.Op) bool {
	for _, op := range ops {
		if x, ok := op.(*paint.TextOp); ok && x.FadeTo > x.FadeFrom && x.Color.A > 0 {
			return true
		}
	}
	return false
}

// A label that changes to a shorter one with room to spare never shows its new words cut.
func TestStepsNewLabelShowsWhole(t *testing.T) {
	s := NewSteps("A label of many words", "home")
	_, run, u, box := stepsStage(t, s, 900)
	s.SetItems([]StepItem{{Label: "Name"}, {Label: "home"}}, u)
	for i := range 60 {
		run(1)
		m := s.marks[0]
		if got := s.wordRoom(0, box().Size().W, m.label.run.Advance); got < m.label.run.Advance {
			t.Fatalf("frame %d: the new label has %v of %v", i, got, m.label.run.Advance)
		}
		if m.swap.wasShown() == 0 && cutText(paintedIn(s, box().Size(), u.Theme())) {
			t.Fatalf("frame %d: a label is drawn cut with room to spare", i)
		}
	}
}

// What stands after the steps in a row moves with them on every frame, with room to spare, short of it, and crossing
// from the one to the other.
func TestStepsMoveTheirNeighbourAsFarAsTheyGo(t *testing.T) {
	three := []StepItem{{Label: "Name"}, {Label: "home"}, {Label: "picard"}}
	long := []StepItem{{Label: "A name of a good many words"}, {Label: "home"}, {Label: "picard"}}
	for _, wide := range []float32{700, 430, 360, 300, 260} {
		for _, c := range []struct {
			name string
			from []StepItem
			do   func(s *Steps, u *gunim.UI)
		}{
			{"a longer label", three, func(s *Steps, u *gunim.UI) { s.SetItems(long, u) }},
			{"a shorter label", long, func(s *Steps, u *gunim.UI) { s.SetItems(three, u) }},
			{"a step more", three[:2], func(s *Steps, u *gunim.UI) { s.SetItems(long, u) }},
			{"a step fewer", long, func(s *Steps, u *gunim.UI) { s.SetItems(long[:2], u) }},
			{"moving on", long, func(s *Steps, u *gunim.UI) { s.SetCurrent(1, u) }},
		} {
			s := NewSteps()
			s.SetItems(c.from, nil)
			after := newSpot(60, 20)
			row := topRow(s, after)
			w, run := stage(t, &frame{child: row, size: geom.Sz(wide, 60)})
			u := stageUI(t, w, run)
			run(60)
			c.do(s, u)
			for i := range 120 {
				run(1)
				r, _ := u.Bounds(s)
				n, _ := u.Bounds(after)
				if off := n.Min.X - r.Max.X - row.Gap.Get(u.Theme()); abs32(off) > 2 {
					t.Errorf("%s in %v, frame %d: what follows the steps is %v off, after steps that end at %v", c.name, wide, i, off, r.Max.X)
					break
				}
			}
			if s.SizeMoved().W != 0 {
				t.Errorf("%s in %v: at rest the steps say they moved %v", c.name, wide, s.SizeMoved().W)
			}
		}
	}
}

// The pointer resting on a step whose label doesn't show whole has it said in a tooltip; one that fits says nothing.
func TestStepsSayACutLabel(t *testing.T) {
	s := NewSteps("Name", "home", "picard", "Start page")
	w, run, u, box := stepsStage(t, s, 320)
	disc := StepsDisc.Get(u.Theme())
	rest := func(i int) {
		r := box()
		w.Input(input.PointerMove{Pos: geom.Pt(r.Min.X+s.marks[i].x+disc/2, r.Center().Y)})
		run(int(tipDelay/(time.Second/60)) + 5)
	}
	rest(0)
	if s.tip.tip.popup != nil {
		t.Fatalf("a label that fits has the tooltip %q", s.tip.tip.text)
	}
	rest(2)
	if s.tip.tip.popup == nil || s.tip.tip.text != "picard" {
		t.Fatalf("a step with its number alone says %q, want its label", s.tip.tip.text)
	}
	// Come to that step, its label shows, and the tooltip goes.
	s.SetCurrent(2, u)
	run(60)
	if s.tip.tip.popup != nil {
		t.Fatalf("the label shows whole, and the tooltip still says %q", s.tip.tip.text)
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
