package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// sectionOpened is the intent the tests' sections send as the user opens or shuts them.
type sectionOpened struct{ open bool }

// sectionStage is a section titled "Advanced" whose body is a checkbox over a spot, a spot under the section, and a
// button after both.
type sectionStage struct {
	s     *Section
	tick  *Checkbox
	below *spot
	after *Button
	w     *gunim.Window
	u     *gunim.UI
	run   func(int)
}

// stageSection mounts an open section at zoom, under th where th is set.
func stageSection(t *testing.T, zoom float32, th theme.Theme) *sectionStage {
	t.Helper()
	st := &sectionStage{tick: NewCheckbox("Send keystrokes"), below: newSpot(300, 10), after: NewButton("After")}
	st.s = NewSection("Advanced", Column(st.tick, newSpot(200, 40)), true)
	st.s.OnChange = func(open bool, _ *gunim.UI) gunim.Intent { return sectionOpened{open} }
	st.w, st.run = stage(t, &frame{child: Column(st.s, st.below, st.after), size: geom.Sz(400, 400)})
	st.w.Offscreen().SetZoom(zoom)
	st.u = stageUI(t, st.w, st.run)
	if th.Name != "" {
		st.u.UseTheme(th)
	}
	st.run(60)
	return st
}

// bounds is where n was drawn in the last frame.
func (st *sectionStage) bounds(t *testing.T, n gunim.Node) geom.Rect {
	t.Helper()
	r, ok := st.u.Bounds(n)
	if !ok {
		t.Fatalf("%T was drawn nowhere", n)
	}
	return r
}

// focused is the node with the keyboard.
func (st *sectionStage) focused(t *testing.T) gunim.Node {
	t.Helper()
	return st.u.Focused()
}

// chevronTurn is how far the chevron in the last frame is turned, in quarter turns, and its colour.
func chevronTurn(t *testing.T, w *gunim.Window) (float32, color.NRGBA) {
	t.Helper()
	for _, m := range masksIn(w.Offscreen().Ops()) {
		if s, ok := m.Shape.(icon.Stroke); ok && s.Icon == icon.ChevronRight {
			tr := m.Transform
			return float32(math.Abs(math.Atan2(float64(tr.D), float64(tr.A)))) / (math.Pi / 2), m.Color
		}
	}
	t.Fatal("the frame drew no chevron")
	return 0, color.NRGBA{}
}

// headFill is the header row's fill in the last frame, or clear where it drew none.
func headFill(w *gunim.Window, s *Section) color.NRGBA {
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Rect.Size() == s.head.size && r.Stroke.Width == 0 {
			return r.Fill.Solid
		}
	}
	return color.NRGBA{}
}

// A click on the header shuts the body, and a click a few frames into the glide opens it again. On every frame, at
// zoom 1 and 1.5, the section's height moves by less than a jump, what lies under it moves with it, and the chevron
// is turned as far as the body is open.
func TestASectionOpensAndShutsOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		st := stageSection(t, zoom, theme.Theme{})
		open := st.bounds(t, st.s).Size().H
		head := st.s.head.size.H
		if open <= head+40 {
			t.Fatalf("zoom %v: an open section is %v tall, its header %v", zoom, open, head)
		}
		// The column's gap lies between the section and the spot under it.
		gap := st.bounds(t, st.below).Min.Y - st.bounds(t, st.s).Max.Y
		check := func(what string, i int, was float32) float32 {
			t.Helper()
			box := st.bounds(t, st.s)
			if d := box.Size().H - was; d > open/4 || d < -open/4 {
				t.Fatalf("zoom %v: %s, frame %d: the section jumped from %v to %v tall", zoom, what, i, was, box.Size().H)
			}
			if under := st.bounds(t, st.below); math.Abs(float64(under.Min.Y-box.Max.Y-gap)) > 0.01 {
				t.Fatalf("zoom %v: %s, frame %d: the spot under the section is at %v, the section ends at %v",
					zoom, what, i, under.Min.Y, box.Max.Y)
			}
			turn, _ := chevronTurn(t, st.w)
			if shown := st.s.fold.Shown(); math.Abs(float64(turn-shown)) > 1e-3 {
				t.Fatalf("zoom %v: %s, frame %d: the chevron is turned %v of the way, the body is %v open",
					zoom, what, i, turn, shown)
			}
			return box.Size().H
		}
		at := geom.Pt(40, head/2)
		click(st.w, at.X, at.Y)
		h := open
		for i := range 3 {
			st.run(1)
			h = check("shutting", i, h)
		}
		if h >= open || h <= head {
			t.Fatalf("zoom %v: three frames into shutting, the section is %v tall, from %v", zoom, h, open)
		}
		click(st.w, at.X, at.Y)
		for i := range 90 {
			st.run(1)
			h = check("opening again", i, h)
		}
		if h != open || !st.s.Open() {
			t.Fatalf("zoom %v: opened again, the section is %v tall, want %v", zoom, h, open)
		}
		click(st.w, at.X, at.Y)
		for i := range 90 {
			st.run(1)
			h = check("shutting", i, h)
		}
		if h != head || st.s.Open() {
			t.Fatalf("zoom %v: shut, the section is %v tall, want its header's %v", zoom, h, head)
		}
		if got := sent(st.w); len(got) != 3 || got[0] != (sectionOpened{false}) || got[1] != (sectionOpened{true}) ||
			got[2] != (sectionOpened{false}) {
			t.Fatalf("zoom %v: intents %v, want shut, open, shut", zoom, got)
		}
	}
}

// Under the pointer the header row lights, and pressed it fills deeper, on every frame toward each, at zoom 1 and
// 1.5. Its fill and chevron are made from the theme's Ink, in the dark theme and in an app's light one that sets only
// its base colours.
func TestASectionHeaderLightsUnderThePointerAndFillsWhilePressed(t *testing.T) {
	ink := color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}
	light := Dark().With(theme.Set(Ink, ink), theme.Set(Background, color.NRGBA{R: 0xfa, G: 0xfa, B: 0xfb, A: 0xff}),
		theme.Set(Accent, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}))
	for _, th := range []theme.Theme{{}, light} {
		for _, zoom := range []float32{1, 1.5} {
			st := stageSection(t, zoom, th)
			want := Ink.Get(st.u.Theme())
			if c := headFill(st.w, st.s); c.A != 0 {
				t.Fatalf("zoom %v: at rest the header is filled %v", zoom, c)
			}
			if _, c := chevronTurn(t, st.w); c.R != want.R || c.G != want.G || c.B != want.B || c.A == 0xff {
				t.Fatalf("theme %q, zoom %v: the chevron is %v, want a quieter Ink %v", th.Name, zoom, c, want)
			}
			moves := func(what string, to uint8) {
				t.Helper()
				was := headFill(st.w, st.s).A
				for i := range 60 {
					st.run(1)
					c := headFill(st.w, st.s)
					if c.A > 0 && (c.R != want.R || c.G != want.G || c.B != want.B) {
						t.Fatalf("theme %q, zoom %v: %s, frame %d: the header is %v, want Ink %v", th.Name, zoom, what, i, c, want)
					}
					if (int(to)-int(was))*(int(c.A)-int(was)) < 0 {
						t.Fatalf("theme %q, zoom %v: %s, frame %d: the fill went from %v to %v, away from %v",
							th.Name, zoom, what, i, was, c.A, to)
					}
					was = c.A
				}
				if d := int(was) - int(to); d < -1 || d > 1 {
					t.Fatalf("theme %q, zoom %v: %s: the fill settled at %v, want %v", th.Name, zoom, what, was, to)
				}
			}
			// The header lights as a row of a list does.
			lit := RowInk(RowHover, st.u.Theme()).A
			at := geom.Pt(40, st.s.head.size.H/2)
			st.w.Input(input.PointerMove{Pos: at, Time: time.Now()})
			moves("under the pointer", lit)
			st.w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
			moves("pressed", 0x1f)
			st.w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
			moves("let go", lit)
			st.w.Input(input.PointerMove{Pos: geom.Pt(40, st.s.head.size.H+20), Time: time.Now()})
			moves("over the body", 0)
		}
	}
}

// Tab brings the keyboard to the header, whose ring fades in on every frame. Space shuts the body and Enter opens it.
// Space on the checkbox in the body flips the checkbox alone. Shutting the body with the keyboard inside it moves the
// keyboard to the header, and Tab from there passes the shut body by.
func TestASectionOpensAndShutsFromTheKeyboard(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		st := stageSection(t, zoom, theme.Theme{})
		tab(st.w, st.run, 0)
		if f := st.focused(t); f != gunim.Node(st.s.head) {
			t.Fatalf("zoom %v: Tab put the keyboard on %T, want the header", zoom, f)
		}
		was := st.s.ring.Value()
		for i := range 30 {
			st.run(1)
			if now := st.s.ring.Value(); now < was-1e-4 {
				t.Fatalf("zoom %v: frame %d: the ring faded from %v to %v as it came", zoom, i, was, now)
			}
			was = st.s.ring.Value()
		}
		if was < 0.99 {
			t.Fatalf("zoom %v: the ring came to %v", zoom, was)
		}
		key(st.w, st.run, input.KeySpace, 0)
		if st.s.Open() {
			t.Fatalf("zoom %v: Space left the body open", zoom)
		}
		key(st.w, st.run, input.KeyEnter, 0)
		if !st.s.Open() {
			t.Fatalf("zoom %v: Enter left the body shut", zoom)
		}
		st.run(60)
		tab(st.w, st.run, 0)
		if f := st.focused(t); f != gunim.Node(st.tick) {
			t.Fatalf("zoom %v: Tab from the header went to %T, want the checkbox in the body", zoom, f)
		}
		key(st.w, st.run, input.KeySpace, 0)
		if !st.s.Open() || !st.tick.Checked() {
			t.Fatalf("zoom %v: Space on the checkbox: section open %v, checkbox ticked %v", zoom, st.s.Open(), st.tick.Checked())
		}
		st.s.SetOpen(false, st.u)
		st.run(60)
		if f := st.focused(t); f != gunim.Node(st.s.head) {
			t.Fatalf("zoom %v: shutting the body moved the keyboard to %T, want the header", zoom, f)
		}
		tab(st.w, st.run, 0)
		if f := st.focused(t); f != gunim.Node(st.after) {
			t.Fatalf("zoom %v: Tab past a shut body went to %T, want the button after it", zoom, f)
		}
		// Held, a key opens and shuts the body once.
		st.u.Focus(st.s.head)
		st.run(1)
		st.w.Input(input.KeyPress{Key: input.KeySpace})
		st.w.Input(input.KeyPress{Key: input.KeySpace, Repeat: true})
		st.w.Input(input.KeyPress{Key: input.KeySpace, Repeat: true})
		st.w.Input(input.KeyRelease{Key: input.KeySpace})
		st.run(1)
		if !st.s.Open() {
			t.Fatalf("zoom %v: a held Space left the body shut", zoom)
		}
	}
}

// A screen reader hears the header as a button, expanded or collapsed, whose press opens and shuts the body; while
// disabled, it hears it disabled, and a press does nothing.
func TestAScreenReaderHearsASectionsHeaderAsAButton(t *testing.T) {
	st := stageSection(t, 1, theme.Theme{})
	st.w.Offscreen().ListenForAccess()
	st.run(2)
	heard := func() *access.Node {
		t.Helper()
		n := find(st.w.Offscreen().AccessTree().Root, access.RoleButton, "Advanced")
		if n == nil {
			t.Fatal("a screen reader hears no button called Advanced")
		}
		if !n.State.Has(access.StateExpandable) {
			t.Fatalf("the header's state is %v, want expandable", n.State)
		}
		return n
	}
	if n := heard(); !n.State.Has(access.StateExpanded) || n.Bounds.Size().H != st.s.head.size.H {
		t.Fatalf("open, the header is %v, %v tall, want expanded and %v tall", n.State, n.Bounds.Size().H, st.s.head.size.H)
	}
	if !st.s.head.AccessAct(access.Request{Action: access.ActionPress}, st.u) {
		t.Fatal("the header refused a press")
	}
	st.run(60)
	if n := heard(); n.State.Has(access.StateExpanded) || st.s.Open() {
		t.Fatalf("pressed, the header is %v and the body open %v, want collapsed and shut", n.State, st.s.Open())
	}
	st.s.Disabled = true
	st.run(60)
	if n := heard(); !n.State.Has(access.StateDisabled) || len(n.Actions) != 0 {
		t.Fatalf("disabled, the header is %v with actions %v", n.State, n.Actions)
	}
	if st.s.head.AccessAct(access.Request{Action: access.ActionPress}, st.u) {
		t.Fatal("a disabled header took a press")
	}
	click(st.w, 40, st.s.head.size.H/2)
	st.run(60)
	if st.s.Open() {
		t.Fatal("a click opened a disabled section")
	}
}

// The header's size tokens: its height grows with the text, a touch theme makes it 48 high, and the body stands under
// the title's words where SectionIndent is 0 and at SectionIndent where a theme sets it.
func TestASectionsHeaderFollowsItsTokens(t *testing.T) {
	st := stageSection(t, 1, theme.Theme{})
	if h := st.s.head.size.H; h != SectionHeight.Default() {
		t.Fatalf("the header is %v high, want SectionHeight's %v", h, SectionHeight.Default())
	}
	th := st.u.Theme()
	lead := SectionPadding.Default().Left + IconSize.Get(th) + ControlGap.Get(th)
	if x := st.bounds(t, st.tick).Min.X; x != lead {
		t.Fatalf("the body stands at %v, want under the title at %v", x, lead)
	}
	if got := st.s.head.face(th); got != faceIn(BoldFont, th) {
		t.Fatal("the title is not set in BoldFont by default")
	}
	st.u.UseTheme(theme.ScaleText(Dark(), 1.5))
	st.run(60)
	if h := st.s.head.size.H; h != SectionHeight.Default()*1.5 {
		t.Fatalf("with text at 1.5 the header is %v high, want %v", h, SectionHeight.Default()*1.5)
	}
	if x := st.bounds(t, st.tick).Min.X; x != lead {
		t.Fatalf("with text at 1.5 the body stands at %v, want %v", x, lead)
	}
	st.u.UseTheme(Dark().With(Touch()...))
	st.run(60)
	if h := st.s.head.size.H; h != 48 {
		t.Fatalf("in the touch kit the header is %v high, want 48", h)
	}
	st.u.UseTheme(Dark().With(theme.Set(SectionIndent, 12)))
	st.run(60)
	if x := st.bounds(t, st.tick).Min.X; x != 12 {
		t.Fatalf("with SectionIndent 12 the body stands at %v", x)
	}
	semi := text.Inter(text.SemiBold, false)
	st.s.Face = theme.Fixed(semi)
	if st.s.head.face(st.u.Theme()) != semi {
		t.Fatal("the section's own Face does not win")
	}
}

// The trailing node stands at the header's end, centred down it. A click on it opens and shuts the body, and a new
// Trail takes the old one's place in the tree.
func TestASectionsTrailStandsAtTheHeadersEnd(t *testing.T) {
	st := stageSection(t, 1, theme.Theme{})
	count := NewLabel("3 settings")
	st.s.Trail = count
	st.run(2)
	head, at := st.bounds(t, st.s.head), st.bounds(t, count)
	pad := SectionPadding.Default()
	if math.Abs(float64(at.Max.X-(head.Max.X-pad.Right))) > 0.01 ||
		math.Abs(float64(at.Center().Y-head.Center().Y)) > 0.51 {
		t.Fatalf("the count is at %v in a header at %v", at, head)
	}
	st.w.Input(input.PointerMove{Pos: geom.Pt(40, head.Center().Y), Time: time.Now()})
	st.w.Input(input.PointerMove{Pos: at.Center(), Time: time.Now()})
	st.run(60)
	if c := headFill(st.w, st.s); c != RowInk(RowHover, st.u.Theme()) {
		t.Fatalf("with the pointer on the count, the header is filled %v, want lit", c)
	}
	click(st.w, at.Center().X, at.Center().Y)
	st.run(60)
	if st.s.Open() {
		t.Fatal("a click on the count left the body open")
	}
	other := NewLabel("none")
	st.s.Trail = other
	st.run(2)
	st.run(60)
	held, gone := st.u.Holds(other), !st.u.Holds(count)
	if !held || !gone {
		t.Fatalf("a new Trail is in the tree %v, the old one gone %v", held, gone)
	}
}

// A section paints inside its box, allowing the focus ring round its header, and cuts a long title short.
func TestASectionPaintsInsideItsBox(t *testing.T) {
	s := NewSection("A title long enough to run well past the header's end, and further still", newSpot(100, 20), true)
	s.Trail = NewLabel("12")
	box := geom.Sz(200, 80)
	w, run := stage(t, &frame{child: s, size: box})
	run(2)
	ops := w.Offscreen().Ops()
	if out := spills(ops, box, 3); len(out) > 0 {
		t.Fatalf("drew outside the section: %v", out)
	}
	if s.whole == "" {
		t.Fatal("a title cut short shows no whole title in the tooltip")
	}
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) > 0 {
			return
		}
	}
	t.Fatal("drew no title")
}

// Tab and a click into the body as it starts to shut pass the body by: on every frame after, at zoom 1 and 1.5, Tab
// has put the keyboard on the button after the section, and a click has left it on the header, where Space opens the
// section again. The checkbox in the body stays as it was.
func TestTheKeyboardPassesASectionsBodyByAsItShuts(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for _, how := range []string{"Tab", "click"} {
			st := stageSection(t, zoom, theme.Theme{})
			tab(st.w, st.run, 0)
			key(st.w, st.run, input.KeySpace, 0)
			if st.s.Open() {
				t.Fatalf("zoom %v: Space left the body open", zoom)
			}
			want := gunim.Node(st.s.head)
			if how == "Tab" {
				tab(st.w, st.run, 0)
				want = st.after
			} else {
				box := st.bounds(t, st.tick)
				click(st.w, box.Min.X+8, box.Center().Y)
				st.run(1)
			}
			for i := range 60 {
				st.run(1)
				if f := st.focused(t); f != want {
					t.Fatalf("zoom %v: %s while shutting, frame %d: the keyboard is on %T, want %T", zoom, how, i, f, want)
				}
			}
			ticked := st.tick.Checked()
			key(st.w, st.run, input.KeySpace, 0)
			if st.s.Open() != (how == "click") || st.tick.Checked() != ticked {
				t.Fatalf("zoom %v: %s: Space after the shut: section open %v, checkbox flipped %v",
					zoom, how, st.s.Open(), st.tick.Checked() != ticked)
			}
		}
	}
}

// With no limit on its width, a section is as wide as its body stands out, and the body keeps its own width.
func TestASectionWithNoLimitTakesItsBodysWidth(t *testing.T) {
	body := newSpot(300, 20)
	s := NewSection("A", body, true)
	_, run := stage(t, &frame{child: Row(s), size: geom.Sz(600, 200)})
	run(2)
	lead := s.head.lead(theme.NewLive(Dark()))
	if body.box.W != 300 {
		t.Fatalf("the body is laid out %v wide, want its own 300", body.box.W)
	}
	if s.head.size.W != lead+300 {
		t.Fatalf("the header is %v wide, want across the body to %v", s.head.size.W, lead+300)
	}
}

// A theme's own RowHover lights a section's header too, and a theme's SectionHover wins over it.
func TestASectionLightsAsARowDoes(t *testing.T) {
	row := color.NRGBA{R: 0x40, G: 0x80, B: 0xc0, A: 0x30}
	own := color.NRGBA{R: 0xc0, G: 0x40, B: 0x40, A: 0x28}
	for _, c := range []struct {
		th   theme.Theme
		want color.NRGBA
	}{
		{Dark().With(theme.Set(RowHover, row)), row},
		{Dark().With(theme.Set(RowHover, row), theme.Set(SectionHover, own)), own},
	} {
		th := theme.NewLive(c.th)
		if got := sectionFill(th, 1, 0); got != c.want {
			t.Fatalf("the header lights %v, want %v", got, c.want)
		}
	}
}
