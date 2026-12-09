package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// opener is a button that opens a menu, as a test works it: how to stage it, and what it reports.
type opener struct {
	name   string
	node   gunim.Node
	open   func() bool // whether the menu shows
	held   func() bool // whether the button holds its open look
	button *Button
}

// openers returns a menu button and a button that opens a context menu through ToggleBy, each taking the focus as
// it is pressed or keeping it where it is.
func openers() []opener {
	var out []opener
	for _, keep := range []bool{false, true} {
		mb := NewMenuButton("Sort", Labels("Name", "Date"))
		mb.KeepFocus = keep
		out = append(out, opener{name: "menu button", node: mb, open: mb.IsOpen, held: mb.Open, button: &mb.Button})

		b := NewButton("More")
		b.KeepFocus = keep
		var c *ContextMenu
		b.OnClick = func(u *gunim.UI) gunim.Intent { c.ToggleBy(b, u); return nil }
		c = NewContextMenu(Column(b), Labels("Rename", "Duplicate"))
		out = append(out, opener{name: "button", node: c, button: b, held: b.Open,
			open: func() bool { return c.popup != nil && c.popup.Open() }})
		if keep {
			out[len(out)-2].name += " that keeps the focus"
			out[len(out)-1].name += " that keeps the focus"
		}
	}
	return out
}

// A button that opens a menu opens it on a click, holds its open look while it shows, the look gliding in on every
// frame, and closes it on a second press: the menu stays through every frame the press is held, and the look glides
// out once it is let go. It does the same whether it takes the focus as it is pressed or keeps it where it is.
func TestAButtonOpensItsMenuAndASecondPressClosesIt(t *testing.T) {
	for _, o := range openers() {
		w, run := stageLook(t, &frame{child: Column(o.node), size: geom.Sz(800, 600)}, Dark(), 1)
		run(2)
		u := stageUI(t, w, run)
		r, ok := u.Bounds(o.button.node())
		if !ok {
			t.Fatalf("%s: the button was not drawn", o.name)
		}
		at := r.Center()
		click(w, at.X, at.Y)
		was := uint8(0)
		for f := range 30 {
			run(1)
			if !o.open() {
				t.Fatalf("%s: frame %d after a click, the menu is shut", o.name, f+1)
			}
			a := edgeOf(w.Offscreen().Ops(), Accent.Default())
			if a < was {
				t.Fatalf("%s: frame %d of opening, the open look faded from %d to %d", o.name, f+1, was, a)
			}
			was = a
		}
		if !o.held() || was != Accent.Default().A {
			t.Fatalf("%s: with its menu open, the button is open %v, its line at %d", o.name, o.held(), was)
		}
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
		for f := range 10 {
			run(1)
			if !o.open() || !o.held() {
				t.Fatalf("%s: frame %d of the second press held, the menu shows %v, the look held %v", o.name, f+1,
					o.open(), o.held())
			}
		}
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
		for f := range 30 {
			run(1)
			if o.open() {
				t.Fatalf("%s: frame %d after the second press, the menu still shows", o.name, f+1)
			}
			a := edgeOf(w.Offscreen().Ops(), Accent.Default())
			if a > was {
				t.Fatalf("%s: frame %d of closing, the open look came back from %d to %d", o.name, f+1, was, a)
			}
			was = a
		}
		if o.held() || was != 0 {
			t.Fatalf("%s: with its menu closed, the button is open %v, its line at %d", o.name, o.held(), was)
		}
		// A third press opens it again.
		click(w, at.X, at.Y)
		run(2)
		if !o.open() {
			t.Fatalf("%s: a third press left the menu shut", o.name)
		}
	}
}

// With the keyboard on it, Down opens a menu button's menu, the menu takes the keys, and Escape closes it and gives
// the keyboard back to the button, which lets its open look go frame by frame.
func TestAMenuButtonOpensOnDownAndEscapeGivesTheKeyboardBack(t *testing.T) {
	b := NewMenuButton("Sort", Labels("Name", "Date"))
	w, run := stage(t, &frame{child: topRow(b), size: geom.Sz(400, 300)})
	focused := focusProbe(t, w, run)
	tab(w, run, 0)
	if f := focused(); f != b {
		t.Fatalf("Tab put the keyboard on %T, want the menu button", f)
	}
	w.Input(input.KeyPress{Key: input.KeyDown, Time: time.Now()})
	run(10)
	if !b.IsOpen() || !b.Open() {
		t.Fatalf("Down left the menu open %v, the look held %v", b.IsOpen(), b.Open())
	}
	w.Input(input.KeyPress{Key: input.KeyDown, Time: time.Now()})
	run(1)
	if h := b.menu().Highlighted(); h != 0 {
		t.Fatalf("Down in the open menu highlighted %d, want the first item", h)
	}
	w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
	last := b.open.Value()
	for f := range 30 {
		run(1)
		v := b.open.Value()
		// A spring may bounce a little past where it rests.
		if v > last+0.02 {
			t.Fatalf("frame %d after Escape, the open look came back from %v to %v", f+1, last, v)
		}
		last = v
	}
	if b.IsOpen() || last > 0.01 {
		t.Fatalf("after Escape the menu is open %v, the look at %v", b.IsOpen(), last)
	}
	if f := focused(); f != b {
		t.Fatalf("after Escape the keyboard is on %T, want the menu button", f)
	}
}

// A menu opened from a button is at least as wide as MenuMinWidth, at least as wide as the button, and as wide as its
// items.
func TestAMenuFromAButtonIsAtLeastAsWideAsTheButtonAndMenuMinWidth(t *testing.T) {
	long := "A very long item that runs far past the narrowest a menu gets"
	for _, c := range []struct {
		name  string
		width float32 // the button's width, or 0 for its own
		items []MenuItem
	}{
		{"a short button", 0, Labels("A", "B")},
		{"a wide button", 320, Labels("A", "B")},
		{"long items", 0, Labels("A", long)},
	} {
		b := NewMenuButton("Go", c.items)
		var n gunim.Node = b
		if c.width > 0 {
			n = NewSized(b, c.width, 0)
		}
		w, run := stage(t, &frame{child: topRow(n), size: geom.Sz(800, 600)})
		click(w, 10, 10)
		run(10)
		if !b.IsOpen() {
			t.Fatalf("%s: a click did not open the menu", c.name)
		}
		m := b.menu()
		got := m.card.Size().W
		if want := max(MenuMinWidth.Default(), b.size.W); got < want-0.5 {
			t.Fatalf("%s: the menu is %v wide, want at least %v", c.name, got, want)
		}
		if c.width > 0 && got < c.width-0.5 {
			t.Fatalf("%s: the menu is %v wide, narrower than its %v px button", c.name, got, c.width)
		}
		live := theme.NewLive(Dark())
		var widest float32
		for _, it := range c.items {
			var st shapedText
			widest = max(widest, st.shape(faceIn(Font, live), it.Label, TextSize.Get(live)).Advance)
		}
		if words := widest + 2*MenuRowPadding.Default(); got < words {
			t.Fatalf("%s: the menu is %v wide, narrower than its words, %v", c.name, got, words)
		}
	}
}

// A menu button is drawn as a button: ButtonHeight tall, with ButtonRadius corners and ButtonEdge round it, and its
// chevron in the quieter ButtonChevron.
func TestAMenuButtonIsDrawnAsAButtonWithAQuietChevron(t *testing.T) {
	edge := color.NRGBA{R: 0x50, G: 0x60, B: 0x70, A: 0xff}
	chev := color.NRGBA{R: 0x77, G: 0x88, B: 0x99, A: 0xff}
	th := Dark().With(theme.Set(ButtonEdge, edge), theme.Set(ButtonChevron, chev), theme.Set(ButtonRadius, 7),
		theme.Set(FieldHeight, 44), theme.Set(FieldRadius, 2))
	b := NewMenuButton("Newest first", nil)
	w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 300)}, th, 1)
	run(1)
	if b.size.H != ButtonHeight.Default() {
		t.Fatalf("the menu button is %v tall, want a button's %v", b.size.H, ButtonHeight.Default())
	}
	ringed := false
	for _, op := range w.Offscreen().Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Inset[0].Spread > 0 && r.Inset[0].Color == edge {
			ringed = true
			if r.Radius != 7 {
				t.Fatalf("the menu button's corners are %v, want the button's 7", r.Radius)
			}
		}
	}
	if !ringed {
		t.Fatal("the menu button has no ButtonEdge round it")
	}
	var chevs []*paint.MaskOp
	for _, m := range maskOps(w.Offscreen()) {
		if strokeOf(t, m).Icon == icon.ChevronDown {
			chevs = append(chevs, m)
		}
	}
	if len(chevs) != 1 || chevs[0].Color != chev {
		t.Fatalf("the menu button drew %d chevrons, want one in %v", len(chevs), chev)
	}
}

// A ticked item's tick takes MenuCheckInk where the theme sets it, and its row's ink where it does not.
func TestATickTakesMenuCheckInk(t *testing.T) {
	tick := color.NRGBA{R: 0x7c, G: 0xa4, B: 0xff, A: 0xff}
	for _, set := range []bool{false, true} {
		th := Dark()
		want := Ink.Default()
		if set {
			th, want = th.With(theme.Set(MenuCheckInk, tick)), tick
		}
		m := NewMenu([]MenuItem{{Label: "Newest first", Checked: true}, {Label: "Oldest first"}})
		w, run := stageLook(t, &frame{child: topRow(m), size: geom.Sz(400, 300)}, th, 1)
		run(20)
		found := false
		for _, op := range maskOps(w.Offscreen()) {
			if strokeOf(t, op).Icon == icon.Check {
				found = true
				if op.Color != want {
					t.Fatalf("set %v: the tick is %v, want %v", set, op.Color, want)
				}
			}
		}
		if !found {
			t.Fatalf("set %v: the menu drew no tick", set)
		}
	}
}

// A menu button disabled while its menu shows closes the menu, and lets its open look go.
func TestAMenuButtonDisabledWhileOpenClosesItsMenu(t *testing.T) {
	b := NewMenuButton("Sort", Labels("Name", "Date"))
	ms := []member{{"menu button", b, &b.Control}}
	w, run, disable := familyStage(t, ms)
	click(w, 10, 10)
	run(10)
	if !b.IsOpen() {
		t.Fatal("a click did not open the menu")
	}
	disable(true)
	run(30)
	if b.IsOpen() || b.Open() {
		t.Fatalf("disabled, the menu is open %v, the look held %v", b.IsOpen(), b.Open())
	}
}

// A disabled button fades once, as every control does, through its layer: the fill under it keeps its colour, so a
// disabled button shows as much as a disabled field.
func TestADisabledButtonFadesOnce(t *testing.T) {
	mb := NewMenuButton("Sort", nil)
	for _, c := range []struct {
		node gunim.Node
		b    *Button
	}{{NewButton("Save"), nil}, {mb, &mb.Button}} {
		b := c.b
		if b == nil {
			b = c.node.(*Button)
		}
		b.Disabled = true
		w, run := stage(t, topRow(c.node))
		run(1)
		layer, filled := float32(1), false
		for _, op := range w.Offscreen().Ops() {
			switch op := op.(type) {
			case *paint.LayerOp:
				if !op.Opts.Clip {
					layer = op.Opts.Opacity
				}
			case *paint.RRectOp:
				if op.Fill.Solid == ButtonFill.Default() {
					filled = true
				}
			}
		}
		if layer < FaintOpacity.Default()-0.001 || layer > FaintOpacity.Default()+0.001 || !filled {
			t.Fatalf("%q disabled shows at %v, want %v, its fill whole %v", b.Label, layer, float32(FaintOpacity.Default()), filled)
		}
	}
}

// keyed is a button that opens a menu, in a row before a button "Next", as a test works it with the keyboard.
type keyed struct {
	name   string
	root   gunim.Node
	button gunim.Node // what Tab reaches first, and a screen reader hears has the focus
	ring   func() float32
	open   func() bool
	next   *Button
}

// keyedOpeners returns a menu button and a plain button that opens a context menu through ToggleBy, each in a row
// before a button "Next".
func keyedOpeners() []keyed {
	mb, next := NewMenuButton("Sort", Labels("Name", "Date")), NewButton("Next")
	b, next2 := NewButton("More"), NewButton("Next")
	var c *ContextMenu
	b.OnClick = func(u *gunim.UI) gunim.Intent { c.ToggleBy(b, u); return nil }
	c = NewContextMenu(topRow(b, next2), Labels("Rename", "Duplicate"))
	return []keyed{
		{name: "menu button", root: topRow(mb, next), button: mb, next: next, open: mb.IsOpen, ring: mb.ring.Value},
		{name: "button", root: c, button: b, next: next2, ring: b.ring.Value,
			open: func() bool { return c.popup != nil && c.popup.Open() }},
	}
}

// Tab with the menu open closes it and moves the keyboard on to the next control, as Tab does from a drop-down.
func TestTabWithTheMenuOpenMovesOn(t *testing.T) {
	for _, k := range keyedOpeners() {
		w, run := stage(t, &frame{child: k.root, size: geom.Sz(400, 300)})
		focused := focusProbe(t, w, run)
		tab(w, run, 0)
		if f := focused(); f != k.button {
			t.Fatalf("%s: Tab put the keyboard on %T, want the button", k.name, f)
		}
		w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
		run(5)
		if !k.open() {
			t.Fatalf("%s: Enter did not open the menu", k.name)
		}
		tab(w, run, 0)
		run(5)
		if k.open() {
			t.Fatalf("%s: Tab left the menu open", k.name)
		}
		if f := focused(); f != gunim.Node(k.next) {
			t.Fatalf("%s: Tab from the open menu put the keyboard on %T, want Next", k.name, f)
		}
	}
}

// While its menu holds the keyboard, the button keeps its focus ring lit on every frame, and a screen reader hears
// the button has the focus, expanded. Escape closes the menu with the ring still lit, and Tab then takes it on.
func TestTheButtonKeepsItsRingAndTheFocusWhileItsMenuIsOpen(t *testing.T) {
	for _, k := range keyedOpeners() {
		w, run := stage(t, &frame{child: k.root, size: geom.Sz(400, 300)})
		tab(w, run, 0)
		run(20)
		if r := k.ring(); r < 0.99 {
			t.Fatalf("%s: after Tab the ring is at %v", k.name, r)
		}
		w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
		for f := range 20 {
			run(1)
			if r := k.ring(); r < 0.99 {
				t.Fatalf("%s: frame %d with the menu open, the ring went to %v", k.name, f+1, r)
			}
		}
		if !k.open() {
			t.Fatalf("%s: Enter did not open the menu", k.name)
		}
		focus := w.Access().Focus
		if focus == nil {
			t.Fatalf("%s: with the menu open, a screen reader hears nothing has the focus", k.name)
		}
		if want := k.button.(gunim.Accessible).Access().Name; focus.Name != want {
			t.Fatalf("%s: with the menu open, a screen reader hears %q has the focus, want %q", k.name,
				focus.Name, want)
		}
		if !focus.State.Has(access.StateExpanded) {
			t.Fatalf("%s: the focused button is not expanded", k.name)
		}
		w.Input(input.KeyPress{Key: input.KeyEscape, Time: time.Now()})
		for f := range 20 {
			run(1)
			if r := k.ring(); r < 0.99 {
				t.Fatalf("%s: frame %d after Escape, the ring went to %v", k.name, f+1, r)
			}
		}
		if k.open() {
			t.Fatalf("%s: Escape left the menu open", k.name)
		}
		tab(w, run, 0)
		run(30)
		if r := k.ring(); r > 0.01 {
			t.Fatalf("%s: with the keyboard on Next, the button's ring is at %v", k.name, r)
		}
	}
}

// Where a theme leaves ButtonChevron unset, the chevron follows the button's own ink and fill, so it reads at 3:1 or
// more on a light theme that sets only the base colours, and stays quieter than the label.
func TestAChevronReadsOnAThemeOfItsOwn(t *testing.T) {
	fill, ink := color.NRGBA{R: 0xe6, G: 0xe2, B: 0xd8, A: 0xff}, color.NRGBA{R: 0x2a, G: 0x27, B: 0x22, A: 0xff}
	th := theme.Make("paper", theme.Set(Background, color.NRGBA{R: 0xfa, G: 0xf7, B: 0xf0, A: 0xff}),
		theme.Set(Ink, ink), theme.Set(ButtonFill, fill), theme.Set(ButtonHover, fill))
	b := NewMenuButton("Newest first", nil)
	w, run := stageLook(t, &frame{child: topRow(b), size: geom.Sz(400, 300)}, th, 1)
	run(1)
	found := false
	for _, m := range maskOps(w.Offscreen()) {
		if strokeOf(t, m).Icon != icon.ChevronDown {
			continue
		}
		found = true
		if r := paint.ContrastRatio(m.Color, fill); r < 3 {
			t.Fatalf("the chevron %v reads at %.2f:1 on the fill %v, want 3:1 or more", m.Color, r, fill)
		}
		if r := paint.ContrastRatio(m.Color, fill); r >= paint.ContrastRatio(ink, fill) {
			t.Fatalf("the chevron reads at %.2f:1, as loud as the label", r)
		}
	}
	if !found {
		t.Fatal("the menu button drew no chevron")
	}
}

// An Active menu button shows in the accent, and a screen reader hears no tick: it is no toggle.
func TestAnActiveMenuButtonIsNotChecked(t *testing.T) {
	b := NewMenuButton("2 kinds", nil)
	b.Active = true
	if st := b.Access().State; st.Has(access.StateChecked) || st.Has(access.StateCheckable) {
		t.Fatalf("an active menu button says it is checked: %v", st)
	}
	if st := b.Access().State; !st.Has(access.StateHasPopup) {
		t.Fatalf("a menu button does not say it has a popup: %v", st)
	}
}
