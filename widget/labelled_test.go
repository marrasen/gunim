package widget

import (
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
)

// A lead with its control beside it stands above the control once the
// row is too narrow for it, and back, on every frame: the lead never set
// narrower than its room, the control fading out where it stands and in
// at its new place, never over the lead's words while it shows, and what
// is under it moving with it.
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
	words := ownWidth(t, name.Text)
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
	// resized does; from there the parts move.
	watch := func(what string) {
		t.Helper()
		run(1)
		lead, ctl = box()
		was, wasFade := ctl, l.fade
		checkFade(t, what+", resized", 0, l, ctl, was, wasFade, textBox(lead, words))
		for i := range 60 {
			run(1)
			lead, ctl = box()
			if lead.Size().W < LabelledRoom.Get(th) {
				t.Fatalf("%s, frame %d: the lead set %v wide, narrower than its room", what, i, lead.Size().W)
			}
			checkFade(t, what, i, l, ctl, was, wasFade, textBox(lead, words))
			lb, _ := u.Bounds(l)
			// Within half a pixel, as one may stand still on whole pixels and the other glide.
			if abs32(under.at.Y-(lb.Max.Y+Gap.Get(th))) > 0.5 {
				t.Fatalf("%s, frame %d: what is under starts at %v, %v from the end %v", what, i, under.at.Y, Gap.Get(th), lb.Max.Y)
			}
			was, wasFade = ctl, l.fade
		}
	}
	fr.size = geom.Sz(300, 300)
	u.Invalidate()
	watch("stacking")
	if !l.Stacked() || ctl.Min.X != 0 || ctl.Min.Y < lead.Max.Y {
		t.Fatalf("at 300, stacked %v, the lead %v, the control %v, want the control under the lead", l.Stacked(), lead, ctl)
	}
	fr.size = geom.Sz(600, 300)
	u.Invalidate()
	watch("going beside")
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
// its room, the lead stands above and both take the whole width, and
// back, on every frame: the control fading out where it stands and in at
// its new place, never over the lead's words while it shows, never past
// the row's end, and what is under it moving with it.
func TestLabelledLeadFillsTheRest(t *testing.T) {
	name := NewLabel("Where they reach it, from another computer on the way")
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
	words := ownWidth(t, name.Text)
	box := func() (lead, ctl geom.Rect) {
		a, _ := u.Bounds(name)
		b, _ := u.Bounds(body)
		return a, b
	}
	lead, ctl := box()
	if l.Stacked() || lead.Size().W != LabelledLead.Get(th) || ctl.Min.X != 220+gap || ctl.Size().W != 900-220-gap || ctl.Min.Y != lead.Min.Y {
		t.Fatalf("at 900, stacked %v, the lead %v, the control %v", l.Stacked(), lead, ctl)
	}
	watch := func(what string, width float32) {
		t.Helper()
		run(1)
		lead, ctl = box()
		was, wasFade := ctl, l.fade
		checkFade(t, what+", resized", 0, l, ctl, was, wasFade, textBox(lead, words))
		for i := range 60 {
			run(1)
			lead, ctl = box()
			checkFade(t, what, i, l, ctl, was, wasFade, textBox(lead, words))
			if ctl.Max.X > width+0.5 {
				t.Fatalf("%s, frame %d: the control %v runs past the row's end %v", what, i, ctl, width)
			}
			lb, _ := u.Bounds(l)
			if abs32(under.at.Y-(lb.Max.Y+Gap.Get(th))) > 0.5 {
				t.Fatalf("%s, frame %d: what is under starts at %v, not under the end %v", what, i, under.at.Y, lb.Max.Y)
			}
			was, wasFade = ctl, l.fade
		}
	}
	// Narrower than 220, the gap and the body's room: stacked.
	fr.size = geom.Sz(500, 400)
	u.Invalidate()
	watch("stacking", 500)
	if !l.Stacked() || ctl.Min.X != 0 || ctl.Size().W != 500 || lead.Size().W != 500 || ctl.Min.Y < lead.Max.Y {
		t.Fatalf("at 500, stacked %v, the lead %v, the control %v, want both 500 wide, the control under", l.Stacked(), lead, ctl)
	}
	fr.size = geom.Sz(900, 400)
	u.Invalidate()
	watch("going beside", 900)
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
	if l.fade <= 0 || l.fade >= 1 || l.stacked.Value() <= 0.5 {
		t.Fatalf("two frames after going wide, the control shows %v at %v of the way, want it fading out under the lead", l.fade, l.stacked.Value())
	}
	run(60)
	if l.Stacked() || !w.Still() {
		t.Fatalf("wide and still: stacked %v, still %v", l.Stacked(), w.Still())
	}
}

// ownWidth is how wide text sets on one line, as a row sets a label.
func ownWidth(t *testing.T, text string) float32 {
	t.Helper()
	alone := NewLabel(text)
	w, run := stage(t, &frame{child: topRow(alone), size: geom.Sz(2000, 300)})
	box, _ := stageUI(t, w, run).Bounds(alone)
	return box.Size().W
}

// textBox is where a label laid out in box sets words of one-line width
// own: the box, cut to the words where they are narrower.
func textBox(box geom.Rect, own float32) geom.Rect {
	box.Max.X = min(box.Max.X, box.Min.X+own)
	return box
}

// checkFade fails where, on a Labelled's way between its layouts, the
// control shows over the lead's words, changes place while it still
// shows, or fades in a jump.
func checkFade(t *testing.T, what string, i int, l *Labelled, ctl, was geom.Rect, wasFade float32, words geom.Rect) {
	t.Helper()
	if l.fade > 0.01 && overlaps(ctl, words) {
		t.Fatalf("%s, frame %d: the control %v shows at %v over the lead's words %v", what, i, ctl, l.fade, words)
	}
	if ctl.Min != was.Min && max(l.fade, wasFade) > 0.3 {
		t.Fatalf("%s, frame %d: the control moved from %v to %v showing %v", what, i, was.Min, ctl.Min, max(l.fade, wasFade))
	}
	if abs32(l.fade-wasFade) > 0.6 {
		t.Fatalf("%s, frame %d: the control went from showing %v to %v at once", what, i, wasFade, l.fade)
	}
}

// overlaps reports whether a and b share any area.
func overlaps(a, b geom.Rect) bool {
	return a.Min.X < b.Max.X && b.Min.X < a.Max.X && a.Min.Y < b.Max.Y && b.Min.Y < a.Max.Y
}
