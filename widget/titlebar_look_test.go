package widget

import (
	"context"
	"errors"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// appPalettes are themes an application builds from a few base colours, as kakel builds its themes from a terminal's
// palette: light ones, a dim one and a dark one, each setting the base colours alone.
func appPalettes() map[string]theme.Theme {
	mk := func(name string, ink, ground, bar, accent, divider color.NRGBA) theme.Theme {
		return theme.Make(name, theme.Set(Ink, ink), theme.Set(Background, ground), theme.Set(MenubarFill, bar),
			theme.Set(Accent, accent), theme.Set(DividerInk, divider))
	}
	hex := func(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xff} }
	return map[string]theme.Theme{
		"paper":           mk("paper", hex(0x1f, 0x23, 0x28), hex(0xff, 0xff, 0xff), hex(0xf0, 0xf2, 0xf5), hex(0x09, 0x69, 0xda), hex(0xd0, 0xd7, 0xde)),
		"solarized light": mk("solarized light", hex(0x65, 0x7b, 0x83), hex(0xfd, 0xf6, 0xe3), hex(0xee, 0xe8, 0xd5), hex(0x26, 0x8b, 0xd2), hex(0x93, 0xa1, 0xa1)),
		"one light":       mk("one light", hex(0x38, 0x3a, 0x42), hex(0xfa, 0xfa, 0xfa), hex(0xea, 0xea, 0xeb), hex(0x40, 0x78, 0xf2), hex(0xd4, 0xd4, 0xd4)),
		"dim":             mk("dim", hex(0xad, 0xba, 0xc7), hex(0x22, 0x27, 0x2e), hex(0x1c, 0x21, 0x28), hex(0x53, 0x9b, 0xf5), hex(0x44, 0x4c, 0x56)),
		"gunim dark":      Dark(),
		"gunim light":     Light(),
	}
}

// The title bar's and the menu bar's quieter inks are made from the theme's own colours where it leaves them unset,
// and stay readable on the bar: text at 4.5:1 or more, the window buttons' glyphs at 3:1 or more, at rest, lit and
// held. Where the theme's own ink is under that, the quieter one is that ink.
func TestTheBarsInksMeetTheirContrastInAnAppsTheme(t *testing.T) {
	for name, th := range appPalettes() {
		live := theme.NewLive(th)
		bar := opaque(MenubarFill.Get(live))
		inkOn := paint.ContrastRatio(opaque(Ink.Get(live)), bar)
		want := func(least float64) float64 { return min(least, inkOn) }
		check := func(what string, ink, ground color.NRGBA, least float64) {
			t.Helper()
			if r := paint.ContrastRatio(overGround(opaque(ink), ground, float64(ink.A)/255), ground); r < want(least)-0.01 {
				t.Errorf("%s: %s, %v on %v, has a contrast of %.2f, want %.1f or more", name, what, ink, ground, r, want(least))
			}
		}
		lit := func(fill color.NRGBA) color.NRGBA {
			return overGround(opaque(fill), bar, float64(fill.A)/255)
		}
		check("the title", fieldColor(TitleBarTitleInk, live, titleInk), bar, 4.5)
		check("a menu's title at rest", fieldColor(MenubarInk, live, menubarInk), bar, 4.5)
		check("a menu's title lit", inkOr(MenubarHotInk, live), lit(MenubarHot.Get(live)), 4.5)
		rest := fieldColor(WindowButtonInk, live, windowButtonInk)
		check("a window button's glyph at rest", rest, bar, 3)
		check("a window button's glyph lit", inkOr(WindowButtonHotInk, live), lit(WindowButtonHot.Get(live)), 3)
		heldFill := lit(fieldColor(WindowButtonPressed, live, windowButtonPressed))
		check("a held window button's glyph", heldGlyph(inkOr(WindowButtonHotInk, live), heldFill), heldFill, 3)
		closeFill := lit(fieldColor(WindowClosePressed, live, windowClosePressed))
		check("the close glyph lit", WindowCloseHotInk.Get(live), lit(WindowCloseHot.Get(live)), 3)
		check("the close glyph held", heldGlyph(WindowCloseHotInk.Get(live), closeFill), closeFill, 3)
		// Quieter than the full ink, where the theme leaves room for it.
		if inkOn > 6 && rest.A >= Ink.Get(live).A {
			t.Errorf("%s: a window button's glyph at rest is %v, as strong as the ink", name, rest)
		}
		if held := fieldColor(WindowClosePressed, live, windowClosePressed); held == WindowCloseHot.Get(live) {
			t.Errorf("%s: a held close button is %v, the same as a lit one", name, held)
		}
	}
}

// controlsStage mounts window buttons at the end of a 30 px bar in a chromeless window at zoom, and returns the
// window, its pretend system's frame, the controls' bounds and a function that runs n frames.
func controlsStage(t *testing.T, zoom float32) (*gunim.Window, *WindowControls, geom.Rect, func(int)) {
	t.Helper()
	c := NewWindowControls()
	w := gunimtest.New(t, geom.Sz(600, 300), nil)
	w.MakeChromeless(true)
	w.Offscreen().SetZoom(zoom)
	sp := NewSpacer()
	row := Row(sp, c).Grow(sp, 1)
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return &frame{child: row, size: geom.Sz(380, 30)} }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	var r geom.Rect
	do(t, w, func(u *gunim.UI) { r, _ = u.Bounds(c) })
	run(1)
	return w, c, r, run
}

// buttonLight returns the light drawn over the button i of controls at r, bw wide, if one is drawn.
func buttonLight(ops []paint.Op, r geom.Rect, i int, bw float32) (color.NRGBA, bool) {
	for _, op := range rrects(ops) {
		at := op.Transform.Apply(op.Rect.Min)
		if op.Rect.Size() == geom.Sz(bw, r.Size().H) && near(at.X, r.Min.X+float32(i)*bw) == nil && near(at.Y, r.Min.Y) == nil {
			return op.Fill.Solid, true
		}
	}
	return color.NRGBA{}, false
}

// closeGlyph returns the colour of the close button's cross: the two strokes 14 px long.
func closeGlyph(t *testing.T, ops []paint.Op) color.NRGBA {
	t.Helper()
	var found []color.NRGBA
	for _, op := range rrects(ops) {
		if s := op.Rect.Size(); s.W == 14 && s.H == 1 {
			found = append(found, op.Fill.Solid)
		}
	}
	if len(found) != 2 || found[0] != found[1] {
		t.Fatalf("the close button's cross is drawn as %v, want two strokes in one colour", found)
	}
	return found[0]
}

// A held window button shows that it is held: the close button deepens its red and dims its cross a touch, on every
// frame from the press. Dragged off the button, the press lets go of it, and released there it does nothing. At zoom 1
// and 1.5.
func TestAHeldWindowButtonDeepensAndLetsGoOffIt(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		w, c, r, run := controlsStage(t, zoom)
		u := stageUI(t, w, run)
		th := u.Theme()
		bw := c.laidWidth()
		closeAt := geom.Pt(r.Min.X+2.5*bw, r.Center().Y)
		hot, held := WindowCloseHot.Get(th), windowClosePressed(th)
		white := WindowCloseHotInk.Get(th)
		heldInk := heldGlyph(white, held)
		var was color.NRGBA
		for f := range 60 {
			switch f {
			case 0:
				w.Input(input.PointerMove{Pos: closeAt, Time: time.Now()})
			case 15:
				w.Input(input.PointerDown{Pos: closeAt, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
			case 35:
				w.Input(input.PointerMove{Pos: geom.Pt(40, r.Center().Y), Time: time.Now()})
			case 50:
				w.Input(input.PointerUp{Pos: geom.Pt(40, r.Center().Y), Button: input.ButtonPrimary, Time: time.Now()})
			}
			run(1)
			ops := w.Offscreen().Ops()
			light, lit := buttonLight(ops, r, 2, bw)
			glyph := closeGlyph(t, ops)
			switch {
			case f >= 1 && f < 15 && f > 10:
				if !lit || light != hot || glyph != white {
					t.Fatalf("zoom %v, frame %d: the hovered close button is %v (lit %v) with a %v cross, want %v with %v",
						zoom, f, light, lit, glyph, hot, white)
				}
			case f >= 15 && f < 35:
				// Deepening, from the first frame of the press, and never back.
				if !lit || light.R > was.R || (f == 15 && light.R >= hot.R) {
					t.Fatalf("zoom %v, frame %d: the held close button is %v after %v, want it deepening from %v",
						zoom, f, light, was, hot)
				}
				if f > 30 && (light != held || glyph != heldInk) {
					t.Fatalf("zoom %v, frame %d: the held close button settles at %v with a %v cross, want %v with %v",
						zoom, f, light, glyph, held, heldInk)
				}
			case f >= 35 && f < 50:
				// Dragged off: the light fades and never comes back.
				if lit && light.A > was.A {
					t.Fatalf("zoom %v, frame %d: dragged off, the close button's light grows from %v to %v", zoom, f, was, light)
				}
				if f > 45 && lit {
					t.Fatalf("zoom %v, frame %d: dragged off, the close button still shows %v", zoom, f, light)
				}
			}
			if lit {
				was = light
			} else {
				was = color.NRGBA{}
			}
		}
		// An open window waits for a frame to take the input; a closed one refuses it at once.
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		if err := w.Client().Input(ctx, input.PointerMove{Pos: geom.Pt(10, 10)}); errors.Is(err, gunim.ErrWindowClosed) {
			t.Fatalf("zoom %v: released off the close button, the window closed: %v", zoom, err)
		}
		cancel()
		if slices.ContainsFunc(c.press[:], func(p *anim.Float) bool { return p.Target() != 0 }) {
			t.Fatalf("zoom %v: after the release, a button is still held", zoom)
		}
	}
}

// The title takes the title bar's size, ink and face: unset, 13/14 of the text size, the ink faded towards the bar's
// fill, and Font; set, the theme's own.
func TestTheTitleFollowsTheTitleBarsTokens(t *testing.T) {
	gunim.RegisterTitleBar(func() gunim.TitleBar { return NewTitleBar("") })
	w := gunimtest.New(t, geom.Sz(600, 300), nil)
	w.MakeChromeless(true)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return newSpot(10, 10) }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		t.Fatal(err)
	}
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(2)
	var th *theme.Live
	on := func(fn func(u *gunim.UI)) {
		do(t, w, func(u *gunim.UI) { fn(u); th = u.Theme() })
		run(60)
	}
	on(func(u *gunim.UI) { u.SetTitle("Notes") })
	title := func() *paint.TextOp {
		t.Helper()
		// The application draws no text: the one text is the title.
		for _, op := range textOps(w.Offscreen().Ops()) {
			return op
		}
		t.Fatal("the title bar drew no title")
		return nil
	}
	got := title()
	regular := got.Glyphs[0].Face
	if want := TextSize.Get(th) * 13 / 14; got.Size != want {
		t.Errorf("the title is %v, want %v", got.Size, want)
	}
	if want := titleInk(th); got.Color != want || want.A >= Ink.Get(th).A {
		t.Errorf("the title is in %v, want %v, quieter than the ink", got.Color, want)
	}
	ink := color.NRGBA{R: 0x80, G: 0x10, B: 0x10, A: 0xff}
	bold := text.Inter(text.SemiBold, false)
	on(func(u *gunim.UI) {
		u.UseTheme(Dark().With(theme.Set(TitleBarTitleSize, 15), theme.Set(TitleBarTitleInk, ink),
			theme.Set(TitleBarTitleFont, bold)))
	})
	got = title()
	if got.Size != 15 || got.Color != ink {
		t.Errorf("with the tokens set, the title is %v in %v, want 15 in %v", got.Size, got.Color, ink)
	}
	if got.Glyphs[0].Face == regular {
		t.Errorf("with the title's face set, the title keeps face %d", regular)
	}
	// Switching to a theme that leaves the size at zero, and back, the title glides between its sizes, and never
	// shrinks past them on the way, on any frame.
	for _, to := range []theme.Theme{Dark(), Dark().With(theme.Set(TitleBarTitleSize, 15))} {
		do(t, w, func(u *gunim.UI) { u.UseTheme(to) })
		for f := range 60 {
			run(1)
			if got := title(); got.Size < 13-0.01 || got.Size > 15+0.01 {
				t.Fatalf("frame %d of a switch, the title is %v, outside 13 to 15", f, got.Size)
			}
		}
	}
	// The user's text size scales every size of text, the title's zero included, which stays 13/14 of the text.
	on(func(u *gunim.UI) { u.UseTheme(theme.ScaleText(Dark().With(Touch()...), 1.25)) })
	got = title()
	if want := TextSize.Get(th) * 13 / 14; got.Size != want || want <= 17 {
		t.Errorf("with the touch kit's text at 1.25, the title is %v, want %v", got.Size, want)
	}
}

// ruleUnder returns the colours of the shapes drawn across the bottom px of a bar box wide and h tall.
func ruleUnder(ops []paint.Op, w, h float32) []color.NRGBA {
	var out []color.NRGBA
	for _, op := range rrects(ops) {
		at := op.Transform.Apply(op.Rect.Min)
		if op.Rect.Size() == geom.Sz(w, 1) && at.Y == h-1 {
			out = append(out, op.Fill.Solid)
		}
	}
	return out
}

// A title bar and a menu bar draw a line under them, inside their bottom edge: in the divider's ink unset, in their
// own rule where the theme sets it, and none where that is clear.
func TestTheBarsDrawARuleUnderThem(t *testing.T) {
	rule := color.NRGBA{R: 0x50, G: 0x60, B: 0x70, A: 0xff}
	for _, c := range []struct {
		name  string
		token theme.Token[color.NRGBA]
		bar   func() gunim.Node
		h     float32
	}{
		{"title bar", TitleBarRule, func() gunim.Node { return NewTitleBar("Notes") }, 30},
		{"menu bar", MenubarRule, func() gunim.Node { return NewMenubar(BarMenu{Title: "File", Items: Labels("New")}) }, 30},
	} {
		for _, tc := range []struct {
			th   theme.Theme
			want []color.NRGBA
		}{
			{Dark(), []color.NRGBA{DividerInk.Default()}},
			{Dark().With(theme.Set(c.token, rule)), []color.NRGBA{rule}},
			{Dark().With(theme.Set(c.token, color.NRGBA{})), nil},
		} {
			spy := &opsSpy{child: c.bar(), size: geom.Sz(400, c.h)}
			w, run := stage(t, spy)
			w.MakeChromeless(true)
			do(t, w, func(u *gunim.UI) { u.UseTheme(tc.th) })
			// Long enough for the switch to land: a rule a theme clears glides out from the divider's ink.
			run(120)
			if got := ruleUnder(spy.ops, 400, c.h); !slices.Equal(got, tc.want) {
				t.Errorf("the %s draws %v under it, want %v", c.name, got, tc.want)
			}
		}
	}
	// A menu bar inside another's row leaves its rule to that row.
	b := NewMenubar(BarMenu{Title: "File", Items: Labels("New")})
	b.NoRule = true
	spy := &opsSpy{child: b, size: geom.Sz(400, 30)}
	_, run := stage(t, spy)
	run(2)
	if got := ruleUnder(spy.ops, 400, 30); len(got) != 0 {
		t.Errorf("a menu bar with NoRule draws %v under it", got)
	}
}

// barStageAt mounts a menubar of File, Edit and View over a field, at zoom, and returns the window, the bar and a
// function that runs n frames.
func barStageAt(t *testing.T, zoom float32) (*gunim.Window, *Menubar, func(int)) {
	t.Helper()
	b := NewMenubar(
		BarMenu{Title: "File", Items: Labels("New", "Open")},
		BarMenu{Title: "Edit", Items: Labels("Undo", "Redo")},
		BarMenu{Title: "View", Items: Labels("Zoom in")},
	)
	col := Column(b, NewTextField())
	col.Cross = CrossStretch
	w, run := stage(t, &frame{child: col, size: geom.Sz(500, 300)})
	w.Offscreen().SetZoom(zoom)
	run(3)
	return w, b, run
}

// titleInks returns the inks of the bar's titles, from the start, as drawn in the last frame.
func titleInks(t *testing.T, ops []paint.Op, n int) []color.NRGBA {
	t.Helper()
	var titles []*paint.TextOp
	for _, op := range textOps(ops) {
		if op.Transform.F < 30 {
			titles = append(titles, op)
		}
	}
	if len(titles) != n {
		t.Fatalf("the bar drew %d titles, want %d", len(titles), n)
	}
	slices.SortFunc(titles, func(a, b *paint.TextOp) int {
		return int(a.Transform.Apply(a.Glyphs[0].At).X - b.Transform.Apply(b.Glyphs[0].At).X)
	})
	out := make([]color.NRGBA, n)
	for i, op := range titles {
		out[i] = op.Color
	}
	return out
}

// A menu bar's titles rest in a quieter ink, and each brightens as the light comes over it: under the pointer, open,
// and on every frame of the light's glide from one open menu to the next. At zoom 1 and 1.5.
func TestAMenubarsTitlesBrightenWithTheLight(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		w, b, run := barStageAt(t, zoom)
		u := stageUI(t, w, run)
		th := u.Theme()
		rest, hot := menubarInk(th), Ink.Get(th)
		if rest == hot {
			t.Fatalf("the titles rest in %v, the full ink", rest)
		}
		// lit is how far title ink c is from rest to hot.
		lit := func(c color.NRGBA) float32 { return float32(int(c.A)-int(rest.A)) / float32(int(hot.A)-int(rest.A)) }
		mid := func(i int) geom.Point { s := b.span(i); return geom.Pt((s[0]+s[1])/2, 15) }
		was := []float32{0, 0, 0}
		for f := range 90 {
			switch f {
			case 0:
				w.Input(input.PointerMove{Pos: mid(1), Time: time.Now()})
			case 20:
				clickAt(w, func(int) {}, mid(0))
			case 40:
				// With File open, the pointer onto View opens it, and the light glides there past Edit.
				w.Input(input.PointerMove{Pos: mid(2), Time: time.Now()})
			case 70:
				w.Input(input.PointerDown{Pos: mid(2), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
				w.Input(input.PointerUp{Pos: mid(2), Button: input.ButtonPrimary, Time: time.Now()})
			}
			run(1)
			inks := titleInks(t, w.Offscreen().Ops(), 3)
			now := make([]float32, 3)
			for i, c := range inks {
				now[i] = lit(c)
				if c.R != rest.R || c.G != rest.G || c.B != rest.B || now[i] < -0.01 || now[i] > 1.01 {
					t.Fatalf("zoom %v, frame %d: title %d is in %v, outside %v to %v", zoom, f, i, c, rest, hot)
				}
			}
			switch {
			case f >= 15 && f < 20:
				if now[1] < 0.99 || now[0] > 0.01 || now[2] > 0.01 {
					t.Fatalf("zoom %v, frame %d: with the pointer on Edit the titles are lit %v", zoom, f, now)
				}
			case f >= 35 && f < 40:
				if now[0] < 0.99 || now[1] > 0.01 {
					t.Fatalf("zoom %v, frame %d: with File open the titles are lit %v", zoom, f, now)
				}
			case f > 40 && f < 70:
				// File fades and View brightens, each one way only, and Edit only as the light passes.
				// The light's springs may overshoot View a touch, and the ink follows them.
				if now[0] > was[0]+0.02 || now[2] < was[2]-0.02 {
					t.Fatalf("zoom %v, frame %d: gliding from File to View the titles go from %v to %v", zoom, f, was, now)
				}
				if f > 65 && (now[2] < 0.98 || now[0] > 0.01 || now[1] > 0.01) {
					t.Fatalf("zoom %v, frame %d: with View open the titles are lit %v", zoom, f, now)
				}
			case f > 85:
				// Closed, with the pointer still on View.
				if now[2] < 0.99 || now[0] > 0.01 {
					t.Fatalf("zoom %v, frame %d: closed under the pointer the titles are lit %v", zoom, f, now)
				}
			}
			was = now
		}
		if b.IsOpen() {
			t.Fatalf("zoom %v: a click on the open title left its menu open", zoom)
		}
	}
}

// The bar's spacing comes from its own tokens: the first title starts MenubarInset in, each title is padded by
// MenubarPadding, and the menus' rows' padding leaves the bar as it is.
func TestAMenubarsSpacingComesFromItsTokens(t *testing.T) {
	spans := func(th theme.Theme) [][2]float32 {
		b := NewMenubar(BarMenu{Title: "File"}, BarMenu{Title: "Edit"})
		b.Layout(gunim.Constraints{Max: geom.Sz(400, 30)}, gunim.Frame{Scale: 1, Theme: theme.NewLive(th)}, gunim.Children{})
		return slices.Clone(b.spans)
	}
	base := spans(Dark())
	if base[0][0] != MenubarInset.Default() {
		t.Fatalf("the first title starts at %v, want %v", base[0][0], MenubarInset.Default())
	}
	for i, s := range base {
		if s[0] != float32(int(s[0])) || s[1] != float32(int(s[1])) {
			t.Fatalf("title %d spans %v, want whole pixels", i, s)
		}
	}
	if got := spans(Dark().With(theme.Set(MenuRowPadding, 30))); !slices.Equal(got, base) {
		t.Fatalf("padding the menus' rows moved the bar's titles from %v to %v", base, got)
	}
	got := spans(Dark().With(theme.Set(MenubarInset, 9), theme.Set(MenubarPadding, MenubarPadding.Default()+3)))
	if got[0][0] != 9 || got[0][1]-got[0][0] < base[0][1]-base[0][0]+5 {
		t.Fatalf("with the inset at 9 and the padding 3 more, the titles span %v, from %v", got, base)
	}
}

// A finger has no hover: a tap lights the button it lands on, and as the finger lifts the light fades on every frame
// until it is gone, with no leave to take it away. At zoom 1 and 1.5.
func TestATappedWindowButtonLetsItsLightGo(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		w, c, r, run := controlsStage(t, zoom)
		bw := c.laidWidth()
		// Maximize: a tap on minimize would hide the window, which then draws no more frames to check.
		at := geom.Pt(r.Min.X+1.5*bw, r.Center().Y)
		w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
		run(10)
		if light, lit := buttonLight(w.Offscreen().Ops(), r, 1, bw); !lit || light.A == 0 {
			t.Fatalf("zoom %v: under a finger, the maximize button shows no light", zoom)
		}
		w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
		// The press lets go as the light fades: the light may pass through the hover's, and goes no further.
		hover := WindowButtonHot.Default().A
		for f := range 40 {
			run(1)
			light, lit := buttonLight(w.Offscreen().Ops(), r, 1, bw)
			if lit && light.A > hover {
				t.Fatalf("zoom %v, frame %d after the lift: the light grows to %v, past the hover's", zoom, f, light)
			}
			if f >= 25 && lit {
				t.Fatalf("zoom %v, frame %d after the lift: the maximize button still shows %v", zoom, f, light)
			}
		}
		if c.hot[maximizeButton].Target() != 0 {
			t.Fatalf("zoom %v: after the lift, the maximize button stays lit", zoom)
		}
	}
}
