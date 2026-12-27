package widget

import (
	"image/color"
	"math"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

type filterOn struct{ Label string }

type filterOff struct{ Label string }

// standsAt places its child at at, as wide and as high as it asks, in a box of size.
type standsAt struct {
	child gunim.Node
	at    geom.Point
	size  geom.Size
}

func (s *standsAt) Children() []gunim.Node { return []gunim.Node{s.child} }

func (s *standsAt) Layout(_ gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	k := kids.At(0)
	k.Layout(gunim.Loose(geom.Sz(s.size.W-s.at.X, s.size.H-s.at.Y)))
	k.Place(s.at)
	return s.size
}

func (s *standsAt) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	kids.At(0).Paint(p)
}

// phoneChips is a phone's theme with filter chips 32 high, as a search page sets them, so a press reaches past them.
func phoneChips(base theme.Theme) theme.Theme {
	return base.With(Touch()...).With(theme.Set(ChipHeight, 32), theme.Set(ChipRadius, 8))
}

// stageIn is stage in th.
func stageIn(t *testing.T, root gunim.Node, th theme.Theme) (w *gunim.Window, run func(int)) {
	t.Helper()
	w = gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(600, 400), Theme: th})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return root }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	run = func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(1)
	return w, run
}

// newFilter returns a filter chip named label that sends filterOn as it is pressed and filterOff as its cross is.
func newFilter(label string) *Chip {
	c := NewChip("", label)
	c.Filter = true
	c.OnClick = func(*gunim.UI) gunim.Intent { return filterOn{label} }
	c.OnRemove = func(*gunim.UI) gunim.Intent { return filterOff{label} }
	return c
}

// fingerPress lands a finger at p and lifts it there.
func fingerPress(w *gunim.Window, run func(int), p geom.Point) {
	w.Input(input.PointerDown{Pos: p, Clicks: 1, Touch: true, Time: time.Now()})
	run(1)
	w.Input(input.PointerUp{Pos: p, Touch: true, Time: time.Now()})
	run(1)
}

// A finger's press on a filter chip 32 high reaches its body and its cross each over 48 each way, in the chip's box
// 48 high and past its end, and the body keeps 48 across beside the cross's 48; the mouse has to be in the box.
func TestAFilterChipsBodyAndCrossEachTakeAFingerOver48(t *testing.T) {
	for _, short := range []string{"PDF", "Shared with me"} {
		c := newFilter(short)
		at := geom.Pt(100, 100)
		w, run := stageIn(t, &standsAt{child: c, at: at, size: geom.Sz(600, 400)}, phoneChips(Light()))
		run(2)
		box := geom.Rect{Min: at, Max: at.Add(c.size.Point())}
		if c.size.H != 48 || c.faceH() != 32 {
			t.Fatalf("%s: the chip's box is %v high and the chip %v, want 48 and 32", short, c.size.H, c.faceH())
		}
		cross := at.X + c.crossX
		// The body keeps 48 across inside the chip's own box, where a neighbour's box takes none of it.
		if c.crossX-24 < 48 {
			t.Fatalf("%s: the body is %v across inside the chip, before the cross's target, want 48", short, c.crossX-24)
		}
		// The cross's target: 48 across round the cross's middle, 48 high round the chip's.
		mid := box.Min.Y + 24
		for _, p := range []geom.Point{{X: cross - 23.5, Y: mid}, {X: cross + 23.5, Y: mid}, {X: cross, Y: mid - 23.5},
			{X: cross, Y: mid + 23.5}} {
			fingerPress(w, run, p)
			if got := sent(w); len(got) != 1 || got[0] != (filterOff{short}) {
				t.Fatalf("%s: a finger at %v, on the cross's target, sent %v, want the filter off", short, p, got)
			}
		}
		// The body's: from 48 before the cross's target starts, as high.
		bodyEnd := cross - 24
		for _, p := range []geom.Point{{X: bodyEnd - 0.5, Y: mid}, {X: bodyEnd - 47.5, Y: mid},
			{X: bodyEnd - 24, Y: mid - 23.5}, {X: bodyEnd - 24, Y: mid + 23.5}} {
			fingerPress(w, run, p)
			if got := sent(w); len(got) != 1 || got[0] != (filterOn{short}) {
				t.Fatalf("%s: a finger at %v, on the body's target, sent %v, want the filter on", short, p, got)
			}
		}
		// Past the targets, nothing; and the mouse beside the chip, nothing.
		for _, p := range []geom.Point{{X: cross + 25, Y: mid}, {X: cross, Y: mid - 25}} {
			fingerPress(w, run, p)
			if got := sent(w); len(got) != 0 {
				t.Fatalf("%s: a finger at %v, past the targets, sent %v", short, p, got)
			}
		}
		click(w, cross, box.Min.Y-4)
		run(1)
		if got := sent(w); len(got) != 0 {
			t.Fatalf("%s: the mouse above the chip sent %v, want nothing", short, got)
		}
		click(w, cross, mid)
		run(1)
		if got := sent(w); len(got) != 1 || got[0] != (filterOff{short}) {
			t.Fatalf("%s: the mouse on the cross sent %v, want the filter off", short, got)
		}
	}
}

// A filter chip with a ▾ is all body: a press anywhere on it, or beside it within 48, opens its menu, and it reads
// as a button that opens a popup.
func TestAFilterChipWithAMenuIsAllBody(t *testing.T) {
	c := newFilter("Type")
	c.Menu = true
	at := geom.Pt(100, 100)
	w, run := stageIn(t, &standsAt{child: c, at: at, size: geom.Sz(600, 400)}, phoneChips(Dark()))
	run(2)
	if c.size.W < 48 {
		t.Fatalf("the chip is %v wide, want 48 at least", c.size.W)
	}
	fingerPress(w, run, geom.Pt(at.X+c.crossX, at.Y+24))
	if got := sent(w); len(got) != 1 || got[0] != (filterOn{"Type"}) {
		t.Fatalf("a finger on the ▾ sent %v, want the menu opened", got)
	}
	info := c.Access()
	if !info.State.Has(access.StateHasPopup|access.StateExpandable|access.StateCheckable) ||
		info.State.Has(access.StateChecked) {
		t.Fatalf("the chip reads %v, want a checkable button that opens a popup, not checked", info.State)
	}
	// Delete still takes the filter off.
	tab(w, run, 0)
	key(w, run, input.KeyDelete, 0)
	if got := sent(w); len(got) != 1 || got[0] != (filterOff{"Type"}) {
		t.Fatalf("Delete on the chip sent %v, want the filter off", got)
	}
}

// A filter chip without OnRemove shows no cross and keeps no room for one, and one with a ▾ keeps the cross's room
// for it.
func TestAFilterChipsEndShowsWhatItDoes(t *testing.T) {
	th := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: th}
	width := func(c *Chip) float32 { return c.Layout(gunim.Loose(geom.Sz(600, 100)), f, gunim.Children{}).W }
	plain := newFilter("Photos")
	plain.OnRemove = nil
	withCross := newFilter("Photos")
	menu := newFilter("Photos")
	menu.Menu = true
	if wp, wc, wm := width(plain), width(withCross), width(menu); wp >= wc || wm != wc {
		t.Fatalf("widths: no cross %v, a cross %v, a ▾ %v; want the cross's and the ▾'s room the same, past none", wp,
			wc, wm)
	}
	if n := len(rrects(paintedIn(plain, plain.size, th))); n != 1 {
		t.Fatalf("a filter chip without a cross painted %d rounded rectangles, want its ground alone", n)
	}
}

// A filter chip is outlined while not chosen and filled while chosen, its words in the chosen ink; laid out chosen,
// it shows so at once, and a change glides.
func TestAFilterChipShowsWhetherItIsChosen(t *testing.T) {
	for name, base := range map[string]theme.Theme{"dark": Dark(), "light": Light()} {
		c := newFilter("Photos")
		c.Chosen = true
		w, run := stageIn(t, &standsAt{child: c, at: geom.Pt(20, 20), size: geom.Sz(600, 400)}, base)
		th := theme.NewLive(base)
		ground := func() *paint.RRectOp { return rrects(paintedIn(c, c.size, th))[0] }
		ink := func() color.NRGBA { return textOps(paintedIn(c, c.size, th))[0].Color }
		if g := ground(); g.Fill.Solid != ChipChosenFill.Get(th) || ink() != ChipChosenInk.Get(th) {
			t.Fatalf("%s: laid out chosen, the chip is %v with words in %v, want %v and %v at once", name,
				g.Fill.Solid, ink(), ChipChosenFill.Get(th), ChipChosenInk.Get(th))
		}
		c.Chosen = false
		stageUI(t, w, run).Invalidate()
		run(2)
		if g := ground(); g.Fill.Solid.A == 0 || g.Fill.Solid.A == 0xff {
			t.Fatalf("%s: two frames after it was let go, the fill is %v, want it fading", name, g.Fill.Solid)
		}
		run(60)
		g := ground()
		if g.Fill.Solid.A != 0 || g.Inset[0].Color != ChipFilterEdge.Get(th) {
			t.Fatalf("%s: not chosen, the chip is %v ringed in %v, want no fill and %v", name, g.Fill.Solid,
				g.Inset[0].Color, ChipFilterEdge.Get(th))
		}
		if got, want := ink(), colorOr(ChipInk, Ink, th); got != want {
			t.Fatalf("%s: not chosen, the words are %v, want %v", name, got, want)
		}
	}
}

// Enter and Space press a filter chip, Delete and Backspace take its filter off, and a screen reader hears a
// checkable button, checked while chosen, with Remove as an action of its own.
func TestAFilterChipTakesKeysAndReads(t *testing.T) {
	c := newFilter("Starred")
	w, run := stage(t, &frame{child: topRow(c), size: geom.Sz(400, 40)})
	focused := focusProbe(t, w, run)
	tab(w, run, 0)
	if f := focused(); f != c {
		t.Fatalf("Tab put the keyboard on %T, want the chip", f)
	}
	for _, k := range []input.Key{input.KeyEnter, input.KeySpace} {
		key(w, run, k, 0)
		if got := sent(w); len(got) != 1 || got[0] != (filterOn{"Starred"}) {
			t.Fatalf("%v sent %v, want the filter on", k, got)
		}
	}
	for _, k := range []input.Key{input.KeyDelete, input.KeyBackspace} {
		key(w, run, k, 0)
		if got := sent(w); len(got) != 1 || got[0] != (filterOff{"Starred"}) {
			t.Fatalf("%v sent %v, want the filter off", k, got)
		}
	}
	info := c.Access()
	if info.Role != access.RoleButton || info.Name != "Starred" || !info.State.Has(access.StateCheckable) ||
		info.State.Has(access.StateChecked) || info.State.Has(access.StateHasPopup) {
		t.Fatalf("the chip reads %+v, want a checkable button named Starred, not checked", info)
	}
	if !slices.Equal(info.Actions, []string{access.ActionPress, chipRemove}) {
		t.Fatalf("the chip offers %v, want Press and Remove", info.Actions)
	}
	c.Chosen = true
	if !c.Access().State.Has(access.StateChecked) {
		t.Fatal("chosen, the chip does not read as checked")
	}
	u := stageUI(t, w, run)
	if !c.AccessAct(access.Request{Action: chipRemove}, u) {
		t.Fatal("the screen reader's Remove was not taken")
	}
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (filterOff{"Starred"}) {
		t.Fatalf("the screen reader's Remove sent %v, want the filter off", got)
	}
	c.OnRemove = nil
	if slices.Contains(c.Access().Actions, chipRemove) || c.AccessAct(access.Request{Action: chipRemove}, u) {
		t.Fatal("without OnRemove the chip still offers Remove")
	}
}

// A disabled filter chip takes no press, from a finger beside it or on it, and reaches past its box no more.
func TestADisabledFilterChipTakesNoPress(t *testing.T) {
	c := newFilter("Large files")
	c.Disabled = true
	at := geom.Pt(100, 100)
	w, run := stageIn(t, &standsAt{child: c, at: at, size: geom.Sz(600, 400)}, phoneChips(Dark()))
	run(2)
	if c.TouchReach() != (geom.Insets{}) {
		t.Fatalf("disabled, the chip reaches %v past its box, want nothing", c.TouchReach())
	}
	for _, p := range []geom.Point{at.Add(geom.Pt(20, 24)), at.Add(geom.Pt(c.crossX, 24)), at.Add(geom.Pt(-4, 24))} {
		fingerPress(w, run, p)
		if got := sent(w); len(got) != 0 {
			t.Fatalf("a finger at %v sent %v, want nothing from a disabled chip", p, got)
		}
	}
	if !c.Access().State.Has(access.StateDisabled) || len(c.Access().Actions) != 0 {
		t.Fatalf("disabled, the chip reads %+v", c.Access())
	}
}

// With text twice its size, a filter chip in a row no wider than a phone keeps its whole width and its words whole,
// and the row slides to bring its end into view.
func TestALargeTextFilterChipKeepsItsWidthInARow(t *testing.T) {
	c := newFilter("Shared with me by the people in my family")
	c.Chosen = true
	row := NewChipRow(c)
	big := theme.ScaleText(phoneChips(Light()), 2)
	w, run := stageIn(t, &standsAt{child: row, at: geom.Point{}, size: geom.Sz(360, 200)}, big)
	run(2)
	pad := ChipRowPadding.Get(theme.NewLive(Light()))
	if c.size.W < c.natural-0.5 || c.size.W <= 360-2*pad {
		t.Fatalf("the chip is %v wide in a row 360 wide, want its whole %v", c.size.W, c.natural)
	}
	ops := textOps(paintedIn(c, c.size, theme.NewLive(big)))
	if len(ops) != 1 || len(ops[0].Glyphs) != len(c.labelText.run.Glyphs) {
		t.Fatal("the label is cut short")
	}
	if want := c.size.W + 2*pad - 360; math.Abs(float64(row.most-want)) > 0.5 {
		t.Fatalf("the row slides %v, want %v, to the chip's end", row.most, want)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(180, 20), Time: time.Now()})
	w.Input(input.Scroll{Pos: geom.Pt(180, 20), Delta: geom.Pt(-2000, 0)})
	run(60)
	if at := row.shift.Value(); math.Abs(float64(at-row.most)) > 0.5 {
		t.Fatalf("the wheel slid the row to %v, want its end at %v", at, row.most)
	}
}

// The filter chip's colours read: the chosen ink on the chosen fill at 4.5:1, the words on the window, and on the
// pointer's light, at 4.5:1, and the edge of one not chosen, and the chosen fill, at 3:1 on the window, in the
// dark theme and the light.
func TestAFilterChipsColoursRead(t *testing.T) {
	for name, base := range map[string]theme.Theme{"dark": Dark(), "light": Light()} {
		th := theme.NewLive(base)
		window := Background.Get(th)
		chosen := overColor(window, ChipChosenFill.Get(th))
		ink := colorOr(ChipInk, Ink, th)
		for _, c := range []struct {
			what   string
			fg, bg color.NRGBA
			least  float64
		}{
			{"the chosen ink on the chosen fill", ChipChosenInk.Get(th), chosen, 4.5},
			{"the chosen ink under the pointer", ChipChosenInk.Get(th), overColor(chosen, RowInk(RowPress, th)), 4.5},
			{"the words on the window", ink, window, 4.5},
			{"the words under a press", ink, overColor(window, RowInk(RowPress, th)), 4.5},
			{"the edge on the window", overColor(window, ChipFilterEdge.Get(th)), window, 3},
			{"the chosen fill on the window", chosen, window, 3},
		} {
			if r := paint.ContrastRatio(c.fg, c.bg); r < c.least {
				t.Errorf("%s: %s reads at %.2f:1, want %.1f:1", name, c.what, r, c.least)
			}
		}
	}
}

// In a row that slides, as a phone's row of filters does where they don't fit, and in one that fits, a finger 6 px
// above or below a filter chip 32 high still presses it, with ChipBox at its default: the chip's box is 48 high,
// and the chip paints 32 high in its middle. A row of plain chips keeps its height.
func TestAFilterChipKeepsItsTargetInARowThatSlides(t *testing.T) {
	for _, slides := range []bool{true, false} {
		labels := []string{"Unread", "Starred"}
		if slides {
			labels = append(labels, "Photos", "Videos", "Documents", "Shared with me")
		}
		chips := make([]gunim.Node, 0, len(labels))
		for _, l := range labels {
			chips = append(chips, newFilter(l))
		}
		row := NewChipRow(chips...)
		at := geom.Pt(0, 100)
		w, run := stageIn(t, &standsAt{child: row, at: at, size: geom.Sz(300, 400)}, phoneChips(Light()))
		run(2)
		if (row.most > 0) != slides {
			t.Fatalf("slides %v: the row slides %v past its width", slides, row.most)
		}
		first := chips[0].(*Chip)
		if row.size.H != 48 || first.size.H != 48 || first.faceH() != 32 {
			t.Fatalf("slides %v: the row is %v high and the chip's box %v with the chip %v, want 48, 48 and 32", slides,
				row.size.H, first.size.H, first.faceH())
		}
		if g := rrects(paintedIn(first, first.size, theme.NewLive(phoneChips(Light()))))[0]; g.Rect.Size().H != 32 {
			t.Fatalf("slides %v: the chip paints %v high, want 32", slides, g.Rect.Size().H)
		}
		x := ChipRowPadding.Get(theme.NewLive(Light())) + 20
		for _, y := range []float32{at.Y + 8 + 2, at.Y + 48 - 8 - 2, at.Y + 1, at.Y + 47} {
			fingerPress(w, run, geom.Pt(x, y))
			if got := sent(w); len(got) != 1 || got[0] != (filterOn{"Unread"}) {
				t.Fatalf("slides %v: a finger at y %v, %v into the row, sent %v, want Unread on", slides, y, y-at.Y, got)
			}
		}
	}
	plain := NewChip("", "Plain")
	_, run := stageIn(t, &standsAt{child: NewChipRow(plain), size: geom.Sz(300, 400)}, phoneChips(Light()))
	run(1)
	if plain.size.H != 32 {
		t.Fatalf("a plain chip's box is %v high in a phone's theme with chips 32 high, want 32 as before", plain.size.H)
	}
}

// Two filter chips side by side share the gap between them down the middle: a finger just short of the second
// presses it, and one just past the first's end takes the first's filter off.
func TestTwoFilterChipsShareTheGapBetweenThem(t *testing.T) {
	a, b := newFilter("Unread"), newFilter("Starred")
	row := NewChipRow(a, b)
	at := geom.Pt(0, 100)
	w, run := stageIn(t, &standsAt{child: row, at: at, size: geom.Sz(400, 400)}, phoneChips(Light()))
	run(2)
	pad, gap := ChipRowPadding.Get(theme.NewLive(Light())), ChipRowGap.Get(theme.NewLive(Light()))
	aEnd := pad + a.size.W
	y := at.Y + 24
	for _, c := range []struct {
		x    float32
		want gunim.Intent
	}{
		{aEnd + 1, filterOff{"Unread"}}, {aEnd + gap/2 - 0.5, filterOff{"Unread"}},
		{aEnd + gap/2 + 0.5, filterOn{"Starred"}}, {aEnd + gap - 1, filterOn{"Starred"}},
	} {
		fingerPress(w, run, geom.Pt(c.x, y))
		if got := sent(w); len(got) != 1 || got[0] != c.want {
			t.Fatalf("a finger %v past Unread's end, in a gap of %v, sent %v, want %v", c.x-aEnd, gap, got, c.want)
		}
	}
}
