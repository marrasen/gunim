package widget

import (
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

type chose struct{ I int }

// labelsOf, hintsOf, iconsOf, checkedOf and disabledOf return a field of each item, in order.
func labelsOf(items []MenuItem) []string {
	return fieldOf(items, func(it MenuItem) string { return it.Label })
}
func hintsOf(items []MenuItem) []string {
	return fieldOf(items, func(it MenuItem) string { return it.Hint })
}
func iconsOf(items []MenuItem) []*icon.Icon {
	return fieldOf(items, func(it MenuItem) *icon.Icon { return it.Icon })
}
func checkedOf(items []MenuItem) []bool {
	return fieldOf(items, func(it MenuItem) bool { return it.Checked })
}
func disabledOf(items []MenuItem) []bool {
	return fieldOf(items, func(it MenuItem) bool { return it.Disabled })
}

func fieldOf[T any](items []MenuItem, f func(MenuItem) T) []T {
	out := make([]T, len(items))
	for i, it := range items {
		out[i] = f(it)
	}
	return out
}

func newPicker(t *testing.T) (*gunim.Window, func(int), *Dropdown) {
	t.Helper()
	d := NewDropdown(Labels("Apple", "Banana", "Cherry"))
	d.OnChange = func(i int, u *gunim.UI) gunim.Intent { return chose{i} }
	w, run := stage(t, &frame{child: d, size: geom.Sz(200, 36)})
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 18)})
	run(1)
	return w, run, d
}

func TestDropdownOpensOnClickAndClosesOnSecondClick(t *testing.T) {
	w, run, d := newPicker(t)
	if !d.IsOpen() {
		t.Fatal("a click did not open the list")
	}
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Clicks: 1})
	run(1)
	if d.IsOpen() {
		t.Fatal("a second click on the drop-down left the list open")
	}
}

func TestDropdownPicksWithTheKeyboard(t *testing.T) {
	w, run, d := newPicker(t)
	for _, k := range []input.Key{input.KeyDown, input.KeyDown, input.KeyEnter} {
		w.Input(input.KeyPress{Key: k})
		run(1)
	}
	if d.IsOpen() || d.Selected() != 2 {
		t.Fatalf("open %v, selected %d; want closed on 2", d.IsOpen(), d.Selected())
	}
	select {
	case e := <-w.Client().Intents():
		if e.Intent != (chose{2}) {
			t.Fatalf("intent %v, want chose{2}", e.Intent)
		}
	default:
		t.Fatal("no intent for the change")
	}
}

func TestAPickRunsInTheWindowToo(t *testing.T) {
	w, run, d := newPicker(t)
	got := -1
	d.OnChange = func(i int, u *gunim.UI) gunim.Intent {
		if u == nil {
			t.Fatal("OnChange ran without the UI")
		}
		got = i
		return chose{i}
	}
	for _, k := range []input.Key{input.KeyDown, input.KeyEnter} {
		w.Input(input.KeyPress{Key: k})
		run(1)
	}
	if got != 1 {
		t.Fatalf("picking Banana told the window %d", got)
	}
	if in := sent(w); len(in) != 1 || in[0] != (chose{1}) {
		t.Fatalf("picking Banana sent %v, want chose{1} once", in)
	}
}

func TestDropdownClosesOnEscapeAndOutsideClick(t *testing.T) {
	w, run, d := newPicker(t)
	w.Input(input.KeyPress{Key: input.KeyEscape})
	run(1)
	if d.IsOpen() {
		t.Fatal("Escape left the list open")
	}
	w.Input(input.KeyPress{Key: input.KeySpace})
	w.Input(input.KeyRelease{Key: input.KeySpace})
	run(1)
	if !d.IsOpen() {
		t.Fatal("Space did not open the list")
	}
	w.Input(input.PointerDown{Pos: geom.Pt(500, 400), Clicks: 1})
	run(1)
	if d.IsOpen() {
		t.Fatal("a click outside left the list open")
	}
}

func TestTooltipShowsAfterItsDelay(t *testing.T) {
	b := NewButton("Hover me")
	tip := NewTooltip(b, "Hello")
	w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(1)
	if tip.tip.popup != nil {
		t.Fatal("the tooltip showed at once")
	}
	run(60) // a second
	if tip.tip.popup == nil {
		t.Fatal("the tooltip did not show after its delay")
	}
	w.Input(input.PointerLeave{Time: time.Now()})
	run(1)
	if tip.tip.popup != nil {
		t.Fatal("the tooltip stayed after the pointer left")
	}
}

func TestATooltipsWordsTurnOverAsTheyChange(t *testing.T) {
	// A button that turns through settings, its tooltip saying which: a
	// press, which the button takes, leaves the tooltip up.
	b := NewButton("Turn")
	tip := NewTooltip(b, "As far through")
	w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(60)
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 18), Time: time.Now()})
	tip.Text = "At the same time"
	run(2)
	c := tip.tip.card
	if c == nil || c.words != "At the same time" || c.was != "As far through" || c.turn.Value() >= 1 {
		t.Fatal("its text changed, the tooltip's words do not turn over")
	}
	run(60)
	if c.turn.Value() < 0.99 {
		t.Fatalf("a second on, the words are %.2f turned", c.turn.Value())
	}
}

func TestADropdownKeepsWithinItsMaxWidth(t *testing.T) {
	d := NewDropdown(Labels("All sessions", "#12  2024-02-15 10:17:39+01:00  v5.4.1  3 err"))
	d.MaxWidth = 150
	d.SetSelected(1, nil)
	stage(t, &frame{child: topRow(d), size: geom.Sz(600, 100)})
	if d.size.W != 150 {
		t.Fatalf("the drop-down is %v wide, want its MaxWidth of 150", d.size.W)
	}
	if w := d.shown.run.Advance; w <= 150-2*FieldPadding.Default()-chevron {
		t.Fatalf("the uncut item is only %v wide; the test needs one that is cut", w)
	}
}

func TestAnOpenDropdownShowsItsItemsAsTheyAreNow(t *testing.T) {
	_, run, d := newPicker(t)
	d.SetItems(Labels("Date", "Apple", "Banana", "Cherry"))
	run(1)
	m := d.menu
	at := slices.Index(labelsOf(m.Items()), "Cherry")
	r := m.RowRect(at)
	p := geom.Pt(r.Min.X+20, r.Center().Y)
	d.popup.Input(input.PointerMove{Pos: p, Time: time.Now()})
	d.popup.Input(input.PointerDown{Pos: p, Clicks: 1, Time: time.Now()})
	d.popup.Input(input.PointerUp{Pos: p, Time: time.Now()})
	run(2)
	if got := d.Items()[d.Selected()].Label; got != "Cherry" {
		t.Fatalf("a click on the Cherry shown chose %q", got)
	}
}

func TestADropdownDisabledWhileFocusedClosesAndLetsItsRingGo(t *testing.T) {
	d := NewDropdown(Labels("Apple", "Banana"))
	col := Column(d, NewTextField())
	w, run := stage(t, &frame{child: col, size: geom.Sz(300, 200)})
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(20)
	if d.ring.Value() < 0.99 {
		t.Fatalf("Tab to the drop-down rings it %v", d.ring.Value())
	}
	w.Input(input.KeyPress{Key: input.KeySpace})
	w.Input(input.KeyRelease{Key: input.KeySpace})
	run(1)
	if !d.IsOpen() {
		t.Fatal("Space did not open the list")
	}
	d.Disabled = true
	run(1)
	if d.IsOpen() {
		t.Fatal("the list stayed open as the drop-down was disabled")
	}
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(60)
	if d.ring.Value() > 0.01 {
		t.Fatalf("the focus gone, the disabled drop-down's ring is %v", d.ring.Value())
	}
}

// cutEnd returns where the first text in ops that ends in an ellipsis ends, in the painter's space, and false where
// none does.
func cutEnd(ops []paint.Op) (float32, bool) {
	face := faceIn(Font, nil)
	for _, op := range ops {
		tx, ok := op.(*paint.TextOp)
		if !ok || len(tx.Glyphs) == 0 {
			continue
		}
		ell := face.Shape("…", tx.Size)
		if last := tx.Glyphs[len(tx.Glyphs)-1]; last.ID == ell.Glyphs[0].ID {
			return tx.Transform.C + last.At.X + ell.Advance, true
		}
	}
	return 0, false
}

// textAt returns the text in ops whose glyphs are those of run, and false where none is.
func textAt(ops []paint.Op, run text.Run) (*paint.TextOp, bool) {
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) == len(run.Glyphs) && len(run.Glyphs) > 0 &&
			tx.Glyphs[0].ID == run.Glyphs[0].ID && tx.Glyphs[len(tx.Glyphs)-1].ID == run.Glyphs[len(run.Glyphs)-1].ID {
			return tx, true
		}
	}
	return nil, false
}

func TestAMenuKeepsToItsBoxAndCutsALongItemShortBeforeItsHint(t *testing.T) {
	// A list of completions, in its box of 360 by 320
	m := NewMenu([]MenuItem{{Label: "Short"}, {Label: strings.Repeat("A very long completion label ", 20), Hint: "Ctrl+Shift+L"}})
	m.Layout(gunim.Loose(geom.Sz(360, 320)), gunim.Frame{Scale: 1}, gunim.Children{})
	if m.card.Max.X > 360 {
		t.Fatalf("the menu reaches %v, past its box's 360", m.card.Max.X)
	}
	ops := painted(m, geom.Sz(360, 320))
	hint := faceIn(Font, nil).Shape("Ctrl+Shift+L", TextSize.Default()*0.9)
	h, ok := textAt(ops, hint)
	if !ok {
		t.Fatal("the hint is not drawn")
	}
	if left, right := h.Transform.C, h.Transform.C+hint.Advance; right > m.card.Max.X || left < m.card.Min.X {
		t.Fatalf("the hint runs from %v to %v, outside the card %v", left, right, m.card)
	}
	end, ok := cutEnd(ops)
	if !ok {
		t.Fatal("the long item is not cut short")
	}
	if end > h.Transform.C {
		t.Fatalf("the long item runs to %v, into its hint at %v", end, h.Transform.C)
	}
}

// A hint too long for the menu's box is cut short with an ellipsis inside the card, and the item's short text is drawn
// whole before it.
func TestAMenuCutsALongHintShortInsideItsCard(t *testing.T) {
	m := NewMenu([]MenuItem{{Label: "Input", Hint: "Gain"}, {Label: "EQ", Hint: strings.Repeat("LF gain, LF freq, ", 12)}})
	m.Layout(gunim.Loose(geom.Sz(360, 320)), gunim.Frame{Scale: 1}, gunim.Children{})
	ops := painted(m, geom.Sz(360, 320))
	face := faceIn(Font, nil)
	label, ok := textAt(ops, face.Shape("EQ", TextSize.Default()))
	if !ok {
		t.Fatal("the short item's text is not drawn whole")
	}
	end, ok := cutEnd(ops)
	if !ok {
		t.Fatal("the long hint is not cut short")
	}
	var cut *paint.TextOp
	ell := face.Shape("…", TextSize.Default()*0.9).Glyphs[0].ID
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) > 0 && tx.Glyphs[len(tx.Glyphs)-1].ID == ell {
			cut = tx
		}
	}
	if cut == nil {
		t.Fatal("no cut hint found")
	}
	if left := cut.Transform.C; left < label.Transform.C+face.Shape("EQ", TextSize.Default()).Advance+menuHintGap ||
		end > m.card.Max.X {
		t.Fatalf("the cut hint runs from %v to %v: over the item's text at %v, or outside the card %v", left, end,
			label.Transform.C, m.card)
	}
	if _, ok := textAt(ops, face.Shape("Gain", TextSize.Default()*0.9)); !ok {
		t.Error("a short hint is not drawn whole")
	}
}

// A shortcut no wider than half the row shows whole beside a label too long for the menu, which is cut short.
func TestALongLabelLeavesAShortcutWhole(t *testing.T) {
	m := NewMenu([]MenuItem{{Label: strings.Repeat("Transpose up an octave ", 4), Hint: "Ctrl+Alt+Shift+F12"}})
	// At a card 250 wide the shortcut fits in half the row, but not in what the label leaves.
	box := geom.Sz(250+2*MenuMargin.Default(), 100)
	m.Layout(gunim.Loose(box), gunim.Frame{Scale: 1}, gunim.Children{})
	ops := painted(m, box)
	hint := faceIn(Font, nil).Shape("Ctrl+Alt+Shift+F12", TextSize.Default()*0.9)
	h, ok := textAt(ops, hint)
	if !ok {
		t.Fatal("the shortcut is not drawn whole")
	}
	if end, ok := cutEnd(ops); !ok || end > h.Transform.C-menuHintGap+1 {
		t.Fatalf("the long label is not cut short before the shortcut: it ends at %v (cut %v), the shortcut starts at %v",
			end, ok, h.Transform.C)
	}
}

// A menu so narrow that a hint would show only a glyph or two leaves the hint out and draws its text whole.
func TestAHintWithLittleRoomLeavesTheRowToItsText(t *testing.T) {
	m := NewMenu([]MenuItem{{Label: "Transpose", Hint: "Ctrl+Alt+Shift+F12"}})
	m.Layout(gunim.Loose(geom.Sz(130, 100)), gunim.Frame{Scale: 1}, gunim.Children{})
	ops := painted(m, geom.Sz(130, 100))
	face := faceIn(Font, nil)
	if _, ok := textAt(ops, face.Shape("Transpose", TextSize.Default())); !ok {
		t.Fatal("the text is not drawn whole")
	}
	if end, ok := cutEnd(ops); ok {
		t.Fatalf("something is cut short, to %v: want the hint left out and the text whole", end)
	}
}

// Resting the pointer on a row whose hint or text is cut short shows its text and hint whole as a tooltip; a row
// shown whole has none. New items under the resting pointer, no longer cut, close the tooltip.
func TestARowCutShortShowsItsWholeTextAsATooltip(t *testing.T) {
	long := strings.Repeat("LF gain, LF freq, ", 12)
	longLabel := strings.Repeat("Transpose up an octave ", 4)
	m := NewMenu([]MenuItem{{Label: "Input", Hint: "Gain"}, {Label: "EQ", Hint: long}, {Label: longLabel}})
	w, run := stage(t, &frame{child: m, size: geom.Sz(360, 200)})
	rowY := func(i int) float32 { return m.rowY(i) + m.row/2 }
	w.Input(input.PointerMove{Pos: geom.Pt(60, rowY(1)), Time: time.Now()})
	run(60)
	if m.cutTip.tip.popup == nil || m.cutTip.tip.text != "EQ · "+long {
		t.Fatalf("on the cut row the tooltip is %q (showing: %v), want the text and the hint whole",
			m.cutTip.tip.text, m.cutTip.tip.popup != nil)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(60, rowY(0)), Time: time.Now()})
	run(60)
	if m.cutTip.tip.popup != nil {
		t.Fatalf("on a row shown whole a tooltip shows: %q", m.cutTip.tip.text)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(60, rowY(2)), Time: time.Now()})
	run(60)
	if m.cutTip.tip.popup == nil || m.cutTip.tip.text != longLabel {
		t.Fatalf("on a row whose text is cut the tooltip is %q (showing: %v), want the text whole",
			m.cutTip.tip.text, m.cutTip.tip.popup != nil)
	}
	m.SetItems([]MenuItem{{Label: "Input"}, {Label: "EQ"}, {Label: "Gate"}})
	run(60)
	if m.cutTip.tip.popup != nil {
		t.Fatalf("with short items under the pointer the old tooltip %q still shows", m.cutTip.tip.text)
	}
}

// The touch theme shows no tooltips, a cut row's neither.
func TestATouchMenuShowsNoTooltipForACutRow(t *testing.T) {
	m := NewMenu([]MenuItem{{Label: "EQ", Hint: strings.Repeat("LF gain, LF freq, ", 12)}})
	w, _, run := touchStage(t, m, geom.Sz(360, 200))
	w.Input(input.PointerMove{Pos: geom.Pt(60, m.rowY(0)+m.row/2), Time: time.Now()})
	run(90)
	if m.cutTip.tip.popup != nil {
		t.Fatalf("on the touch theme a cut row shows the tooltip %q", m.cutTip.tip.text)
	}
}

func TestAMenuKeepsToTheScreensWidth(t *testing.T) {
	d := NewDropdown(Labels("Short", strings.Repeat("A very long item ", 40)))
	d.MaxWidth = 150
	w, run := stage(t, &frame{child: d, size: geom.Sz(150, 36)})
	w.Offscreen().SetWorkArea(geom.Rc(0, 0, 300, 600))
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 18)})
	run(20)
	m := d.menu
	if right := m.card.Max.X + m.margin; right > 300 {
		t.Fatalf("the menu's window is %v wide, on a screen 300 wide", right)
	}
	if size := d.popup.Offscreen().Size(); size.W > 300 {
		t.Fatalf("the menu's window is %v, on a screen 300 wide", size)
	}
	if _, ok := cutEnd(painted(m, geom.Sz(m.card.Max.X+m.margin, m.card.Max.Y+m.margin))); !ok {
		t.Fatal("the long item is not cut short")
	}
}

func TestATooltipKeepsToTheScreensWidth(t *testing.T) {
	tip := NewTooltip(NewButton("Hover me"), strings.Repeat("word ", 400))
	w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
	w.Offscreen().SetWorkArea(geom.Rc(0, 0, 300, 600))
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(60)
	if tip.tip.popup == nil {
		t.Fatal("the tooltip did not show")
	}
	if size := tip.tip.popup.Offscreen().Size(); size.W > 300 {
		t.Fatalf("the tooltip's window is %v, on a screen 300 wide", size)
	}
}

func TestATooltipOfManyWordsWraps(t *testing.T) {
	tip := NewTooltip(NewButton("Hover me"), strings.Repeat("word ", 400))
	w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(60)
	if tip.tip.popup == nil {
		t.Fatal("the tooltip did not show")
	}
	pad := TooltipPadding.Default()
	if size, most := tip.tip.popup.Offscreen().Size(), TooltipMaxWidth.Default()+pad.Left+pad.Right+2*MenuMargin.Default(); size.W > most {
		t.Fatalf("the tooltip's window is %v, wider than %v", size, most)
	}
}

func TestAMenuButtonCutsItsTitleShortBeforeItsChevron(t *testing.T) {
	b := NewMenuButton("Show all the columns", Labels("Time", "Level"))
	spy := &opsSpy{child: b, size: geom.Sz(90, 36)}
	stage(t, spy)
	pad := FieldPadding.Default()
	end, ok := cutEnd(spy.ops)
	if !ok {
		t.Fatal("the title is not cut short")
	}
	if room := 90 - pad - chevron - pad; end > room {
		t.Fatalf("the title runs to %v, past %v, where the chevron's room starts", end, room)
	}
}

// opsSpy lays its child out at size, and keeps what it paints.
type opsSpy struct {
	child gunim.Node
	size  geom.Size
	ops   []paint.Op
}

func (s *opsSpy) Children() []gunim.Node { return []gunim.Node{s.child} }

func (s *opsSpy) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	k.Layout(gunim.Tight(s.size))
	k.Place(geom.Point{})
	return c.Max
}

func (s *opsSpy) Paint(_ *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	var p paint.Painter
	kids.At(0).Paint(&p)
	s.ops = p.Ops()
}

func TestSetItemsMeasuresTheItemsAgainInTheSameSlice(t *testing.T) {
	items := Labels("One", "Two")
	m := NewMenu(items)
	d := NewDropdown(items)
	f := gunim.Frame{Scale: 1}
	c := gunim.Loose(geom.Sz(800, 400))
	narrow, short := m.Layout(c, f, gunim.Children{}).W, d.Layout(c, f, gunim.Children{}).W
	items[1].Label = strings.Repeat("Two ", 20)
	m.SetItems(items)
	d.SetItems(items)
	if w := m.Layout(c, f, gunim.Children{}).W; w <= narrow {
		t.Fatalf("with a longer item set again the menu is %v wide, as it was before", w)
	}
	if w := d.Layout(c, f, gunim.Children{}).W; w <= short {
		t.Fatalf("with a longer item set again the drop-down is %v wide, as it was before", w)
	}
	if got := m.Items()[1].Label; got != items[1].Label {
		t.Fatalf("Items gives %q", got)
	}
}

func TestLabelsMakesPlainItems(t *testing.T) {
	got := Labels("Cut", "Copy")
	if len(got) != 2 || got[0] != (MenuItem{Label: "Cut"}) || got[1] != (MenuItem{Label: "Copy"}) {
		t.Fatalf("Labels gave %v", got)
	}
}

func TestATooltipHiddenStaysDownUntilThePointerComesBack(t *testing.T) {
	b := NewButton("Open")
	tip := NewTooltip(b, "Hello")
	w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(60)
	if tip.tip.popup == nil {
		t.Fatal("the tooltip did not show after its delay")
	}
	b.OnClick = func(u *gunim.UI) gunim.Intent { tip.Hide(u); return nil }
	w.Input(input.PointerDown{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerUp{Pos: geom.Pt(20, 18), Button: input.ButtonPrimary})
	run(1)
	if tip.tip.popup != nil {
		t.Fatal("hidden, the tooltip stayed up")
	}
	w.Input(input.PointerMove{Pos: geom.Pt(24, 18), Time: time.Now()})
	run(60)
	if tip.tip.popup != nil {
		t.Fatal("hidden, the tooltip came back before the pointer left")
	}
	w.Input(input.PointerLeave{Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
	run(60)
	if tip.tip.popup == nil {
		t.Fatal("the pointer back, the tooltip stayed down")
	}
}

// A menu's item says whether it is ticked or greyed out, and its
// shortcut, to a screen reader.
func TestAMenusItemsSayTheirTickTheirShortcutAndWhetherTheyAreOff(t *testing.T) {
	m := NewMenu([]MenuItem{{Label: "Mute clip", Hint: "M", Checked: true}, {Label: "Split", Disabled: true}, {Label: "Plain"},
		{Label: "Edit", Hint: "›"}, {Label: "Kits", Caption: true}})
	parts := m.Access().Parts
	if len(parts) != 5 {
		t.Fatalf("the menu says %d items", len(parts))
	}
	if p := parts[0]; p.Name != "Mute clip" || p.Description != "M" || !p.State.Has(access.StateChecked) {
		t.Errorf("a ticked item with a shortcut says %+v", p)
	}
	if p := parts[1]; !p.State.Has(access.StateDisabled) || p.State.Has(access.StateChecked) {
		t.Errorf("a greyed out item says %+v", p)
	}
	if p := parts[2]; p.Description != "" || p.State.Has(access.StateChecked) || p.State.Has(access.StateDisabled) {
		t.Errorf("a plain item says %+v", p)
	}
	if p := parts[3]; p.Description != "" {
		t.Errorf("an item marked by a chevron says %q as its shortcut", p.Description)
	}
	if p := parts[4]; p.Role != access.RoleLabel || len(p.Actions) != 0 {
		t.Errorf("a caption says %+v", p)
	}
}
