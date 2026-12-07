package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

type copiedCode struct{}

// checkBox returns the box a checkbox paints into box: its rounded rectangle with the 1.5 px border.
func checkBox(t *testing.T, c *Checkbox, box geom.Size) geom.Rect {
	t.Helper()
	for _, op := range painted(c, box) {
		if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width == 1.5 {
			return r.Rect
		}
	}
	t.Fatal("the checkbox painted no box")
	return geom.Rect{}
}

// A bare checkbox keeps the control's height and centres in it, so it lines up with buttons. One with a detail
// is as tall as its words, with the box beside the label's first line and the detail under the label.
func TestACheckboxWithADetailStandsItsBoxBesideTheFirstLine(t *testing.T) {
	bare := NewCheckbox("Tick")
	full := NewCheckbox("People you know")
	full.Detail = "Their kakel's key, remembered when you let them in."
	w, run := stage(t, &frame{child: Column(bare, full), size: geom.Sz(600, 300)})
	run(1)
	u := stageUI(t, w, run)
	bb, _ := u.Bounds(bare)
	fb, _ := u.Bounds(full)
	if h := bb.Size().H; h != ControlHeight.Default() {
		t.Fatalf("a bare checkbox is %v high, want the control's %v", h, ControlHeight.Default())
	}
	s := CheckSize.Default()
	if r := checkBox(t, bare, bb.Size()); r.Min.Y != (bb.Size().H-s)/2 {
		t.Fatalf("a bare checkbox's box is at %v, want it centred at %v", r.Min.Y, (bb.Size().H-s)/2)
	}

	want := full.row + CheckDetailGap.Default() + full.detail.p.Size.H
	if h := fb.Size().H; h != want || h <= full.row {
		t.Fatalf("a checkbox with a detail is %v high, want its first row %v, the gap and the detail: %v", h, full.row,
			want)
	}
	if r := checkBox(t, full, fb.Size()); r.Min.Y != (full.row-s)/2 {
		t.Fatalf("the box is at %v, want it beside the first line at %v", r.Min.Y, (full.row-s)/2)
	}
	if a := full.Access(); a.Description != full.Detail || a.Name != full.Label {
		t.Fatalf("a screen reader hears %q, %q; want the label and the detail", a.Name, a.Description)
	}
}

// The detail wraps to the room the checkbox is given, and the checkbox grows to hold it.
func TestACheckboxDetailWrapsToItsRoom(t *testing.T) {
	c := NewCheckbox("A code")
	c.Detail = "Typed into Connect to Another kakel. Lasts until you make a new one."
	fr := &frame{child: topRow(c), size: geom.Sz(600, 200)}
	w, run := stage(t, fr)
	run(1)
	u := stageUI(t, w, run)
	wide, _ := u.Bounds(c)
	fr.size = geom.Sz(200, 200)
	u.Invalidate()
	run(1)
	narrow, _ := u.Bounds(c)
	if narrow.Size().W > 200 || narrow.Size().H <= wide.Size().H || len(c.detail.p.Lines) < 2 {
		t.Fatalf("in 200 px the checkbox is %v with %d detail lines; in 600 it was %v. Want it wrapped and taller",
			narrow.Size(), len(c.detail.p.Lines), wide.Size())
	}
}

// What goes below the label stands under the detail, lined up with the label. A click on it goes to it, and a
// click on the label or the detail flips the checkbox. Below may change while the checkbox is in the tree.
func TestACheckboxPutsWhatGoesBelowUnderItsDetailAndLeavesItsClicksToIt(t *testing.T) {
	c := NewCheckbox("A code")
	c.Detail = "Lasts until you make a new one."
	c.OnChange = func(on bool, _ *gunim.UI) gunim.Intent { return flipped{on} }
	copyB := NewButton("Copy")
	copyB.OnClick = Sends(copiedCode{})
	c.Below = copyB
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	run(1)
	u := stageUI(t, w, run)
	cb, _ := u.Bounds(c)
	bb, ok := u.Bounds(copyB)
	if !ok {
		t.Fatal("the button below is not in the tree")
	}
	x := CheckSize.Default() + ControlGap.Default()
	if got := bb.Min.Sub(cb.Min); got != geom.Pt(x, c.head+CheckBelowGap.Default()) {
		t.Fatalf("the button below is at %v in the checkbox, want %v", got, geom.Pt(x, c.head+CheckBelowGap.Default()))
	}
	if cb.Max.Y < bb.Max.Y {
		t.Fatalf("the checkbox ends at %v, above the button's foot at %v", cb.Max.Y, bb.Max.Y)
	}
	mid := bb.Center()
	click(w, mid.X, mid.Y)
	run(1)
	if got := sent(w); c.Checked() || len(got) != 1 || got[0] != (copiedCode{}) {
		t.Fatalf("a click on the button below sent %v and left the checkbox %v; want the button's alone", got,
			c.Checked())
	}
	// Beside the button, in the row below, a click flips nothing.
	click(w, bb.Max.X+20, mid.Y)
	run(1)
	if got := sent(w); c.Checked() || len(got) != 0 {
		t.Fatalf("a click beside the button below sent %v and left the checkbox %v", got, c.Checked())
	}
	// On the detail, a click flips it.
	click(w, cb.Min.X+x+10, cb.Min.Y+c.row+CheckDetailGap.Default()+4)
	run(1)
	if got := sent(w); !c.Checked() || len(got) != 1 || got[0] != (flipped{true}) {
		t.Fatalf("a click on the detail sent %v and left the checkbox %v; want it ticked", got, c.Checked())
	}

	// A new Below takes the old one's place, and the old one leaves the tree.
	newB := NewButton("New code")
	c.Below = newB
	u.Invalidate()
	run(2)
	if _, ok := u.Bounds(copyB); ok {
		t.Fatal("the button replaced is still in the tree")
	}
	nb, ok := u.Bounds(newB)
	if !ok || nb.Min != bb.Min {
		t.Fatalf("the new button below is in the tree %v at %v, want it where the old one was, %v", ok, nb.Min, bb.Min)
	}
	c.Below = nil
	u.Invalidate()
	run(2)
	if _, ok := u.Bounds(newB); ok {
		t.Fatal("with no Below, the button is still in the tree")
	}
	if cb, _ := u.Bounds(c); cb.Size().H != c.head {
		t.Fatalf("with no Below the checkbox is %v high, want its label and detail's %v", cb.Size().H, c.head)
	}
}

// As the box ticks and the pointer lights it, on every frame, the box stays beside the first line and what goes
// below stays where it is.
func TestACheckboxWithContentBelowHoldsStillAsItTicks(t *testing.T) {
	c := NewCheckbox("People you know")
	c.Detail = "Their kakel's key."
	below := NewButton("Add a person")
	c.Below = below
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	run(1)
	u := stageUI(t, w, run)
	cb, _ := u.Bounds(c)
	bb, _ := u.Bounds(below)
	w.Input(input.PointerMove{Pos: cb.Min.Add(geom.Pt(4, 4)), Time: time.Now()})
	click(w, cb.Min.X+4, cb.Min.Y+4)
	s := CheckSize.Default()
	for f := range 40 {
		run(1)
		if !c.Checked() {
			t.Fatalf("frame %d: the click left the checkbox off", f)
		}
		now, _ := u.Bounds(c)
		nb, _ := u.Bounds(below)
		if now != cb || nb != bb {
			t.Fatalf("frame %d: the checkbox is at %v and its button at %v, was %v and %v", f, now, nb, cb, bb)
		}
		if r := checkBox(t, c, now.Size()); r.Min.Y != (c.row-s)/2 {
			t.Fatalf("frame %d: the box is at %v, want %v", f, r.Min.Y, (c.row-s)/2)
		}
	}
}

// A theme's check.font sets a checkbox's label, and switch.font a switch's.
func TestACheckboxAndASwitchTakeTheirLabelFaceFromTheTheme(t *testing.T) {
	const words = "Ask me each time"
	for name, tok := range map[string]theme.Token[*text.Face]{"checkbox": CheckFont, "switch": SwitchFont} {
		t.Run(name, func(t *testing.T) {
			var tg *toggle
			var n gunim.Node
			if name == "checkbox" {
				c := NewCheckbox(words)
				n, tg = c, &c.toggle
			} else {
				s := NewSwitch(words)
				n, tg = s, &s.toggle
			}
			semi := text.InterSemiBold()
			fr := &frame{child: NewThemed(n, theme.Make("t", theme.Set(tok, semi))), size: geom.Sz(600, 100)}
			_, run := stage(t, fr)
			run(1)
			if tg.words.face != semi {
				t.Fatalf("the label is set in %v, want the theme's semibold face", tg.words.face)
			}
		})
	}
	if CheckFont.Default() != text.InterMedium() || SwitchFont.Default() != text.InterMedium() {
		t.Fatal("a checkbox's and a switch's label default to a face other than Inter Medium")
	}
}
