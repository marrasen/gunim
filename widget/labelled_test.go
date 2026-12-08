package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
)

// A lead with its control beside it stands above the control once the
// row is too narrow for it, gliding there and back on every frame, the
// lead never set narrower than its room, and what is under it moving
// with it.
func TestLabelledStacksWhenNarrow(t *testing.T) {
	name := NewLabel("Name of the share")
	field := newSpot(260, 28)
	l := NewLabelled(name, field)
	under := newSpot(50, 10)
	col := Column(l, under)
	col.Cross = CrossStretch
	fr := &frame{child: col, size: geom.Sz(600, 300)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	th := u.Theme()
	box := func() (lead, ctl geom.Rect) {
		a, _ := u.Bounds(name)
		b, _ := u.Bounds(field)
		return a, b
	}
	lead, ctl := box()
	if l.Stacked() || ctl.Min.X != 600-260 || lead.Size().W != 600-260-LabelledGap.Get(th) {
		t.Fatalf("at 600, stacked %v, the lead %v, the control %v", l.Stacked(), lead, ctl)
	}
	// The frame the width changes, the row takes it at once, as a window
	// resized does; from there the parts glide.
	watch := func(what string, toX float32) {
		t.Helper()
		run(1)
		lead, ctl = box()
		was := ctl.Min.X
		far := abs32(toX - was)
		for i := range 60 {
			run(1)
			lead, ctl = box()
			if lead.Size().W < LabelledRoom.Get(th) {
				t.Fatalf("%s, frame %d: the lead set %v wide, narrower than its room", what, i, lead.Size().W)
			}
			if abs32(ctl.Min.X-was) > 0.25*far {
				t.Fatalf("%s, frame %d: the control jumped from %v to %v", what, i, was, ctl.Min.X)
			}
			lb, _ := u.Bounds(l)
			// Within half a pixel, as one may stand still on whole pixels and the other glide.
			if abs32(under.at.Y-(lb.Max.Y+Gap.Get(th))) > 0.5 {
				t.Fatalf("%s, frame %d: what is under starts at %v, %v from the end %v", what, i, under.at.Y, Gap.Get(th), lb.Max.Y)
			}
			was = ctl.Min.X
		}
	}
	fr.size = geom.Sz(300, 300)
	u.Invalidate()
	watch("stacking", 0)
	if !l.Stacked() || ctl.Min.X != 0 || ctl.Min.Y < lead.Max.Y {
		t.Fatalf("at 300, stacked %v, the lead %v, the control %v, want the control under the lead", l.Stacked(), lead, ctl)
	}
	fr.size = geom.Sz(600, 300)
	u.Invalidate()
	watch("going beside", 600-260)
	if l.Stacked() || ctl.Min.X != 600-260 {
		t.Fatalf("at 600 again, stacked %v, the control %v", l.Stacked(), ctl)
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// With Whole set, a lead stands above its control as soon as it would
// not fit beside it on one line, whatever Room says, gliding there on
// every frame, and is never set narrower than its own width.
func TestLabelledWholeStacksBeforeTheLeadWraps(t *testing.T) {
	name := NewLabel("Made when remote access is turned on")
	buttons := newSpot(240, 28)
	l := NewLabelled(name, buttons)
	l.Whole = true
	fr := &frame{child: l, size: geom.Sz(900, 300)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	th := u.Theme()
	// The lead's own width, as a row sets it.
	alone := NewLabel(name.Text)
	w2, run2 := stage(t, &frame{child: topRow(alone), size: geom.Sz(900, 300)})
	box, _ := stageUI(t, w2, run2).Bounds(alone)
	own := box.Size().W
	if l.Stacked() {
		t.Fatal("stacked at 900")
	}
	gap := LabelledGap.Get(th)
	run(30)
	lead, _ := u.Bounds(name)
	if lead.Size().W < own {
		t.Fatalf("at 900 the lead is %v wide, narrower than its own %v", lead.Size().W, own)
	}
	// Just too narrow for the lead whole, though far wider than Room.
	tight := own + gap + 240 - 20
	if tight-gap-240 < LabelledRoom.Get(th) {
		t.Fatalf("the lead %v is too short for this test", own)
	}
	fr.size = geom.Sz(tight, 300)
	u.Invalidate()
	for i := range 60 {
		run(1)
		lead, _ = u.Bounds(name)
		if l.Stacked() && lead.Size().W < own-0.01 {
			t.Fatalf("frame %d: the lead set %v wide, narrower than its own %v", i, lead.Size().W, own)
		}
	}
	if !l.Stacked() {
		t.Fatalf("at %v, the lead %v wide beside a 240 control is not stacked", tight, own)
	}
	ctl, _ := u.Bounds(buttons)
	if ctl.Min.X != 0 || ctl.Min.Y < lead.Max.Y {
		t.Fatalf("stacked, the lead %v and the control %v, want the control under it", lead, ctl)
	}
	fr.size = geom.Sz(own+gap+240+20, 300)
	u.Invalidate()
	run(60)
	if l.Stacked() {
		t.Fatal("room enough again, and still stacked")
	}
}

// With LeadWidth, the lead stands LeadWidth wide and the control fills the rest of
// the row, both from its top; once the control would be narrower than
// its room, the lead stands above and both take the whole width, gliding
// there and back on every frame, with no jump in the control's place or
// width, and what is under it moving with it.
func TestLabelledLeadFillsTheRest(t *testing.T) {
	name := NewLabel("Where they reach it")
	body := newSpot(10, 120)
	l := NewLabelled(name, body)
	l.LeadWidth = LabelledLead
	under := newSpot(50, 10)
	col := Column(l, under)
	col.Cross = CrossStretch
	fr := &frame{child: col, size: geom.Sz(900, 400)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	th := u.Theme()
	gap := LabelledGap.Get(th)
	box := func() (lead, ctl geom.Rect) {
		a, _ := u.Bounds(name)
		b, _ := u.Bounds(body)
		return a, b
	}
	lead, ctl := box()
	if l.Stacked() || lead.Size().W != LabelledLead.Get(th) || ctl.Min.X != 220+gap || ctl.Size().W != 900-220-gap || ctl.Min.Y != lead.Min.Y {
		t.Fatalf("at 900, stacked %v, the lead %v, the control %v", l.Stacked(), lead, ctl)
	}
	watch := func(what string, width, toX float32) {
		t.Helper()
		run(1)
		lead, ctl = box()
		wasX, wasW := ctl.Min.X, ctl.Size().W
		far := max(abs32(toX-wasX), 1)
		for i := range 60 {
			run(1)
			lead, ctl = box()
			if abs32(ctl.Min.X-wasX) > 0.25*far+1 || abs32(ctl.Size().W-wasW) > 0.25*width+1 {
				t.Fatalf("%s, frame %d: the control jumped from %v wide at %v to %v", what, i, wasW, wasX, ctl)
			}
			if ctl.Max.X > width+0.5 {
				t.Fatalf("%s, frame %d: the control %v runs past the row's end %v", what, i, ctl, width)
			}
			lb, _ := u.Bounds(l)
			if abs32(under.at.Y-(lb.Max.Y+Gap.Get(th))) > 0.5 {
				t.Fatalf("%s, frame %d: what is under starts at %v, not under the end %v", what, i, under.at.Y, lb.Max.Y)
			}
			wasX, wasW = ctl.Min.X, ctl.Size().W
		}
	}
	// Narrower than 220, the gap and the body's room: stacked.
	fr.size = geom.Sz(500, 400)
	u.Invalidate()
	watch("stacking", 500, 0)
	if !l.Stacked() || ctl.Min.X != 0 || ctl.Size().W != 500 || lead.Size().W != 500 || ctl.Min.Y < lead.Max.Y {
		t.Fatalf("at 500, stacked %v, the lead %v, the control %v, want both 500 wide, the control under", l.Stacked(), lead, ctl)
	}
	fr.size = geom.Sz(900, 400)
	u.Invalidate()
	watch("going beside", 900, 220+gap)
	if l.Stacked() || ctl.Min.X != 220+gap || ctl.Size().W != 900-220-gap {
		t.Fatalf("at 900 again, stacked %v, the control %v", l.Stacked(), ctl)
	}
	// Room is the lead's, and has no say with LeadWidth.
	l.Room = theme.Fixed[float32](700)
	u.Invalidate()
	run(40)
	if l.Stacked() {
		t.Fatal("with Room 700 at 900 wide, stacked: Room has no say with LeadWidth")
	}
	// BodyRoom set, it stacks by that instead.
	l.BodyRoom = theme.Fixed[float32](700)
	u.Invalidate()
	run(40)
	if !l.Stacked() {
		t.Fatal("with the body's room 700 at 900 wide, not stacked")
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest")
	}
}

// A section's lead, and the room its choices need, grow with the text
// size, so a larger text wraps the lead no more than the usual one.
func TestLabelledLeadGrowsWithTheText(t *testing.T) {
	th := theme.ScaleText(Dark(), 1.5)
	if got := LabelledLead.In(th); got != 1.5*LabelledLead.Default() {
		t.Errorf("at text size 1.5 the lead is %v wide, want %v", got, 1.5*LabelledLead.Default())
	}
	if got := LabelledBody.In(th); got != 1.5*LabelledBody.Default() {
		t.Errorf("at text size 1.5 the body's room is %v, want %v", got, 1.5*LabelledBody.Default())
	}
}

// A section that comes into sight on a narrow page, laid out in a row
// that tries it at a page's full width before it shrinks it to the room
// there is, stands stacked from its first frame, with no glide from
// beside; and once still, it lets the window rest, the row's try at the
// full width each frame moving nothing.
func TestLabelledArrivesInTheLayoutItsWidthGives(t *testing.T) {
	name := NewLabel("Where they reach it")
	body := newSpot(10, 120)
	l := NewLabelled(name, body)
	l.LeadWidth = LabelledLead
	col := Column(l)
	col.Cross = CrossStretch
	page := Row(NewSized(col, 980, 0))
	page.Justify = JustifyStart
	fr := &frame{child: page, size: geom.Sz(420, 600)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	for i := range 30 {
		if i > 0 {
			run(1)
		}
		lead, _ := u.Bounds(name)
		ctl, _ := u.Bounds(body)
		if !l.Stacked() || ctl.Min.X != 0 || ctl.Min.Y < lead.Max.Y {
			t.Fatalf("frame %d: stacked %v, the lead %v, the control %v, want the control under the lead from the first", i, l.Stacked(), lead, ctl)
		}
	}
	run(30)
	if !w.Still() {
		t.Fatal("still asking for frames at rest, narrow")
	}
	// Wide in sight, it glides beside.
	fr.size = geom.Sz(1100, 600)
	u.Invalidate()
	run(2)
	ctl, _ := u.Bounds(body)
	if ctl.Min.X <= 0 || ctl.Min.X >= LabelledLead.Get(u.Theme())+LabelledGap.Get(u.Theme()) {
		t.Fatalf("two frames after going wide, the control at %v, want it on its way beside", ctl.Min.X)
	}
	run(60)
	if l.Stacked() || !w.Still() {
		t.Fatalf("wide and still: stacked %v, still %v", l.Stacked(), w.Still())
	}
}
