package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
)

// stepBarFills returns how wide the accent is drawn on each bar of b, box wide.
func stepBarFills(b *StepBar, box geom.Size, th *theme.Live) []float32 {
	n := len(b.labels)
	gap := StepBarGap.Get(th)
	w := (box.W - gap*float32(n-1)) / float32(n)
	out := make([]float32, n)
	for _, op := range rrects(paintedIn(b, box, th)) {
		if op.Fill.Solid != Accent.Get(th) {
			continue
		}
		i := int(op.Rect.Min.X/(w+gap) + 0.5)
		out[i] = op.Rect.Size().W
	}
	return out
}

// A step bar fills its bars up to and with the step it is at, set before its first layout at once, and glides to the
// next step with no jump. A screen reader hears the step.
func TestAStepBarFillsToItsStep(t *testing.T) {
	b := NewStepBar("Pi's screen", "Code", "Scan", "Check")
	b.SetCurrent(1, nil)
	w0, run := stage(t, &frame{child: b, size: geom.Sz(306, 20)})
	u := stageUI(t, w0, run)
	th := u.Theme()
	box := geom.Sz(306, StepBarHeight.Get(th))
	w := (box.W - 3*StepBarGap.Get(th)) / 4
	if got := stepBarFills(b, box, th); got[0] != w || got[1] != w || got[2] != 0 || got[3] != 0 {
		t.Fatalf("at step 1, the fills are %v, want the first two whole", got)
	}
	if got := b.Access(); got.Role != access.RoleStatus || got.Name != "Step 2 of 4: Code" {
		t.Fatalf("a screen reader hears %+v", got)
	}
	b.SetCurrent(3, u)
	was := stepBarFills(b, box, th)
	for i := range 60 {
		run(1)
		now := stepBarFills(b, box, th)
		for k := range now {
			if now[k] < was[k]-0.01 || now[k]-was[k] > w*0.75 {
				t.Fatalf("frame %d: bar %d went from %v to %v", i, k, was[k], now[k])
			}
		}
		was = now
	}
	if was[2] != w || was[3] != w {
		t.Fatalf("settled at step 3, the fills are %v", was)
	}
	b.SetCurrent(9, u)
	if b.Current() != 3 {
		t.Fatalf("held to the steps there are, it is at %d", b.Current())
	}
}

// A run asked before the bar is laid out starts at its first layout, goes at an even pace, and ends at its time.
func TestAProgressBarRunsOverItsTime(t *testing.T) {
	b := NewProgressBar()
	b.SetValueOver(1, 1500*time.Millisecond, nil)
	w, run := stage(t, &frame{child: b, size: geom.Sz(300, 8)})
	if got := b.Shown(); got > 0.05 {
		t.Fatalf("at its first layout the run is at %v, want its start", got)
	}
	u := stageUI(t, w, run)
	run(44) // 0.75 s with the frame before
	if got := b.Shown(); got < 0.45 || got > 0.55 {
		t.Fatalf("half way through its time, the run is at %v", got)
	}
	run(50)
	if got := b.Shown(); got != 1 {
		t.Fatalf("after its time, the run is at %v", got)
	}
	b.SetValueOver(0, time.Second, u)
	run(30)
	if got := b.Shown(); got < 0.45 || got > 0.55 {
		t.Fatalf("half way through a run laid out, it is at %v", got)
	}
}
