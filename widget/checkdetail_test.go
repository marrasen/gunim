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
	// Unset, they take the medium face, or the theme's Font where it sets only that, as a button does.
	regular := text.Inter(text.Regular, false)
	for th, want := range map[string]*text.Face{"plain": MediumFont.Default(), "family": regular} {
		tm := theme.Make(th)
		if th == "family" {
			tm = theme.Make(th, theme.Set(Font, regular))
		}
		live := theme.NewLive(tm)
		if f := widgetFace(noFace, CheckFont, live); f != want {
			t.Errorf("in %s a checkbox's label is in %v, want %v", th, f, want)
		}
		if f := widgetFace(noFace, SwitchFont, live); f != want {
			t.Errorf("in %s a switch's label is in %v, want %v", th, f, want)
		}
	}
}

// Space flips a checkbox only while the checkbox holds the keyboard. A slider below it takes Space to nothing, and
// the Space it lets pass flips nothing.
func TestSpaceOnWhatGoesBelowFlipsNothing(t *testing.T) {
	c := NewCheckbox("Links last")
	c.Detail = "A link nobody opens stops working after this."
	s := NewSlider(0, 1)
	c.Below = NewSized(s, 200, 0)
	c.OnChange = func(on bool, _ *gunim.UI) gunim.Intent { return flipped{on} }
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	focused := focusProbe(t, w, run)
	tab(w, run, 0)
	tab(w, run, 0)
	if f := focused(); f != s {
		t.Fatalf("two Tabs put the keyboard on %T, want the slider below", f)
	}
	key(w, run, input.KeySpace, 0)
	if got := sent(w); c.Checked() || len(got) != 0 {
		t.Fatalf("Space on the slider below sent %v and left the checkbox %v; want nothing", got, c.Checked())
	}
	tab(w, run, input.ModShift)
	if f := focused(); f != c {
		t.Fatalf("Shift+Tab put the keyboard on %T, want the checkbox", f)
	}
	key(w, run, input.KeySpace, 0)
	if got := sent(w); !c.Checked() || len(got) != 1 {
		t.Fatalf("Space on the checkbox sent %v and left it %v; want it ticked", got, c.Checked())
	}
}

// A press on plain content below the label is nobody's: the box neither lights nor squashes, and a press there
// dragged onto the label and let go flips nothing. The pointer over the label lights it.
func TestAPressOnPlainContentBelowIsNotTheCheckboxs(t *testing.T) {
	c := NewCheckbox("A code")
	c.Detail = "Lasts until you make a new one."
	c.Below = NewLabel("QW7P-3XKD")
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	run(1)
	u := stageUI(t, w, run)
	cb, _ := u.Bounds(c)
	below := geom.Pt(cb.Min.X+40, cb.Min.Y+c.head+CheckBelowGap.Default()+4)
	w.Input(input.PointerMove{Pos: below, Time: time.Now()})
	w.Input(input.PointerDown{Pos: below, Clicks: 1, Time: time.Now()})
	for f := range 10 {
		run(1)
		if c.hover.Value() != 0 || c.squash.Value() != 0 {
			t.Fatalf("frame %d: a press below the label lit the box %v and squashed it %v", f, c.hover.Value(),
				c.squash.Value())
		}
	}
	label := geom.Pt(cb.Min.X+40, cb.Min.Y+c.row/2)
	w.Input(input.PointerMove{Pos: label, Time: time.Now()})
	w.Input(input.PointerUp{Pos: label, Time: time.Now()})
	run(30)
	if c.Checked() {
		t.Fatal("a press below the label let go on the label ticked the box")
	}
	if c.hover.Value() < 0.99 {
		t.Fatalf("the pointer on the label lights the box %v, want it lit", c.hover.Value())
	}
}

// A disabled checkbox fades its own parts and leaves what goes below as it is, taking clicks.
func TestADisabledCheckboxLeavesWhatGoesBelowAsItIs(t *testing.T) {
	c := NewCheckbox("A code")
	c.Detail = "Lasts."
	copyB := NewButton("Copy")
	copyB.OnClick = Sends(copiedCode{})
	c.Below = copyB
	c.Disabled = true
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	run(30)
	faint, whole, depth := 0, 0, 0
	for _, op := range w.Offscreen().Ops() {
		switch o := op.(type) {
		case *paint.LayerOp:
			if o.Opts.Opacity < 1 {
				depth++
			}
		case *paint.LayerEndOp:
			if depth > 0 {
				depth--
			}
		case *paint.TextOp:
			if depth > 0 {
				faint++
			} else {
				whole++
			}
		}
	}
	if faint != 2 || whole != 1 {
		t.Fatalf("%d text runs drew faint and %d whole; want the label and the detail faint, the button whole", faint,
			whole)
	}
	u := stageUI(t, w, run)
	bb, _ := u.Bounds(copyB)
	click(w, bb.Center().X, bb.Center().Y)
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (copiedCode{}) || c.Checked() {
		t.Fatalf("a click on the button below a disabled checkbox sent %v; want the button's", got)
	}
}

// A label with a line break draws every line, and the detail follows the last.
func TestACheckboxLabelDrawsEveryLine(t *testing.T) {
	c := NewCheckbox("First line\nSecond line")
	c.Detail = "Detail"
	w, run := stage(t, &frame{child: Column(c), size: geom.Sz(400, 300)})
	run(1)
	ops := textOps(w.Offscreen().Ops())
	ys := make([]float32, 0, len(ops))
	for _, op := range ops {
		ys = append(ys, op.Transform.F)
	}
	if len(ys) != 3 || !(ys[0] < ys[1] && ys[1] < ys[2]) {
		t.Fatalf("the checkbox drew text at %v; want both label lines and the detail, one under another", ys)
	}
	if c.wordsH < 2*c.words.p.LineHeight {
		t.Fatalf("the label takes %v, want two lines of %v", c.wordsH, c.words.p.LineHeight)
	}
}

// A new detail fades in as the one before fades out, and what stands below glides to its new height, on every frame,
// also where the detail comes, wraps to more lines, changes again halfway, and goes.
func TestACheckboxDetailFadesToTheNext(t *testing.T) {
	c := NewCheckbox("Bank")
	c.DetailFades = true
	after := newSpot(20, 10)
	w, run := stage(t, &frame{child: Column(c, after), size: geom.Sz(200, 300)})
	u := stageUI(t, w, run)
	th := u.Theme()
	alphas := func() (as []float32) {
		r, _ := u.Bounds(c)
		for _, op := range paintedIn(c, r.Size(), th) {
			if tx, ok := op.(*paint.TextOp); ok && tx.Color != Ink.Get(th) {
				as = append(as, float32(tx.Color.A)/float32(Placeholder.Get(th).A))
			}
		}
		return as
	}
	last := after.at.Y
	step := func(when string, i int) {
		t.Helper()
		run(1)
		if d := after.at.Y - last; abs32(d) > 9 {
			t.Fatalf("%s, frame %d: what stands below jumped %v", when, i, d)
		}
		last = after.at.Y
	}
	long := "robin@example.com, ticked by you on another of your computers"
	for _, to := range []string{"robin", long, "robin", ""} {
		c.Detail = to
		u.Invalidate()
		run(1)
		full := 0
		for _, a := range alphas() {
			if a > 0.95 {
				full++
			}
		}
		if to != "" && len(alphas()) > 0 && full == len(alphas()) {
			t.Fatalf("to %q: every text at full strength a frame after the change: it popped", to)
		}
		last = after.at.Y
		for i := range 60 {
			step(to, i)
		}
		for _, a := range alphas() {
			if a < 0.99 {
				t.Errorf("to %q: at rest a line is drawn at %v", to, a)
			}
		}
		if to == "" && len(alphas()) != 0 {
			t.Errorf("a detail taken away still shows")
		}
	}
	// Changed again halfway, the newest leads.
	c.Detail = "one"
	u.Invalidate()
	run(3)
	c.Detail = "two"
	u.Invalidate()
	run(60)
	if c.swap.fading() || c.swap.now != "two" {
		t.Errorf("at rest the detail shows %q, fading %v", c.swap.now, c.swap.fading())
	}
	// With no fade asked for it changes at once, as before.
	c.DetailFades, c.Detail = false, "three"
	u.Invalidate()
	run(1)
	if as := alphas(); len(as) != 1 || as[0] < 0.99 {
		t.Errorf("without DetailFades the new detail is drawn at %v", as)
	}
}
