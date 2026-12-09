package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// edgedTheme is th with a plain button's edge set, as a design that rings its buttons sets it.
func edgedTheme(th theme.Theme) theme.Theme {
	return th.With(theme.Set(ButtonEdge, color.NRGBA{R: 0x55, G: 0x5c, B: 0x6b, A: 0xff}))
}

// toolFill returns the op that fills button n, found by its centre inside n's drawn box, in device pixels.
func toolFill(t *testing.T, ops []paint.Op, u *gunim.UI, n gunim.Node, scale float32) *paint.RRectOp {
	t.Helper()
	r, ok := u.Bounds(n)
	if !ok {
		t.Fatal("the button was not drawn")
	}
	box := geom.Rect{Min: r.Min.Mul(scale), Max: r.Max.Mul(scale)}
	var found *paint.RRectOp
	for _, op := range rrects(ops) {
		d := devRect(op, scale)
		if op.Stroke.Width > 0 || !box.Contains(d.Center()) || d.Size().W < box.Size().W*0.9 || d.Size().W > box.Size().W*1.1 {
			continue
		}
		if found != nil {
			t.Fatalf("two fills over the button: %v and %v", devRect(found, scale), d)
		}
		found = op
	}
	if found == nil {
		t.Fatal("no fill over the button")
	}
	return found
}

// A toolbar's button lights by its fill alone on every frame, at zooms 1 and 1.5, in a theme that rings its other
// buttons: the pointer comes over it, it is pressed, the theme switches to the light one while it is held, it is let
// go, and the pointer leaves. Its fill glides with no jump, lands on the toolbar's hover and press fills, deepens as
// it is pressed, and it draws no edge.
func TestAToolbarButtonLightsByItsFillAloneOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		a, b := NewIconButton(icon.Smile, "React"), NewIconButton(icon.Reply, "Reply")
		clicks := 0
		b.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
		bar := NewToolbar(a, b, NewIconButton(icon.Pencil, "Edit"))
		w, run := stage(t, &frame{child: offAt(Column(bar)), size: geom.Sz(400, 200)})
		w.Offscreen().SetZoom(zoom)
		u := stageUI(t, w, run)
		u.UseTheme(edgedTheme(Dark()))
		run(60)
		scale := w.Offscreen().Scale()
		th := u.Theme()
		r, _ := u.Bounds(b)
		if size := ToolbarButtonSize.Get(th); abs32(r.Size().W-size) > 0.01 || abs32(r.Size().H-size) > 0.01 {
			t.Fatalf("zoom %v: the button is %v, want %v square", zoom, r.Size(), size)
		}
		mid := r.Center()
		var was color.NRGBA
		want := func(frame int, what string, got, want color.NRGBA) {
			t.Helper()
			if d := apart(got, want); d > 2 {
				t.Errorf("zoom %v, frame %d: %s, the fill is %v, want %v", zoom, frame, what, got, want)
			}
		}
		for frame := range 240 {
			switch frame {
			case 0:
				w.Input(input.PointerMove{Pos: mid})
			case 30:
				w.Input(input.PointerDown{Pos: mid, Button: input.ButtonPrimary, Clicks: 1})
			case 60:
				u.UseTheme(edgedTheme(Light()))
			case 120:
				w.Input(input.PointerUp{Pos: mid, Button: input.ButtonPrimary})
			case 150:
				w.Input(input.PointerMove{Pos: geom.Pt(390, 190)})
			}
			run(1)
			op := toolFill(t, w.Offscreen().Ops(), u, b, scale)
			fill := op.Fill.Solid
			if op.Inset[0].Color.A > 0 && op.Inset[0].Spread > 0 {
				t.Fatalf("zoom %v, frame %d: the button draws an edge in %v", zoom, frame, op.Inset[0].Color)
			}
			if frame > 0 && apart(was, fill) > 0x30 {
				t.Fatalf("zoom %v, frame %d: the fill jumps from %v to %v", zoom, frame, was, fill)
			}
			was = fill
			switch frame {
			case 29:
				want(frame, "under the pointer", fill, fieldColor(ToolbarButtonHover, th, toolHover))
			case 59:
				want(frame, "held", fill, fieldColor(ToolbarButtonPress, th, toolPress))
				if apart(fill, fieldColor(ToolbarButtonHover, th, toolHover)) < 4 {
					t.Errorf("zoom %v: held, the fill %v is the hover fill", zoom, fill)
				}
			case 119:
				want(frame, "held in the light theme", fill, fieldColor(ToolbarButtonPress, th, toolPress))
			case 149:
				want(frame, "let go in the light theme", fill, fieldColor(ToolbarButtonHover, th, toolHover))
			case 239:
				if fill.A > 0 {
					t.Errorf("zoom %v: with the pointer gone the fill is %v, want clear", zoom, fill)
				}
			}
		}
		if clicks != 1 {
			t.Errorf("zoom %v: the button was clicked %d times, want 1", zoom, clicks)
		}
	}
}

// A toolbar's buttons take toolbar.button.size, 48 in the touch kit, and a button outside a toolbar keeps its own
// size and its edge under the pointer.
func TestAToolbarSizesItsButtons(t *testing.T) {
	for _, c := range []struct {
		th   theme.Theme
		want float32
	}{
		{Dark(), 32},
		{Dark().With(theme.Set(ToolbarButtonSize, 28)), 28},
		{Dark().With(Touch()...), 48},
	} {
		th := theme.NewLive(c.th)
		in, out := NewIconButton(icon.Reply, "Reply"), NewIconButton(icon.Reply, "Reply")
		NewToolbar(in)
		f := gunim.Frame{Scale: 1, Theme: th}
		if s := in.Layout(gunim.Loose(geom.Sz(400, 400)), f, gunim.Children{}); s != geom.Sz(c.want, c.want) {
			t.Errorf("toolbar.button.size %v: a toolbar's button is %v", ToolbarButtonSize.Get(th), s)
		}
		if s := out.Layout(gunim.Loose(geom.Sz(400, 400)), f, gunim.Children{}); s.H != ButtonHeight.Get(th) {
			t.Errorf("a button outside a toolbar is %v, want %v high", s, ButtonHeight.Get(th))
		}
	}
	th := theme.NewLive(edgedTheme(Dark()))
	out := NewIconButton(icon.Reply, "Reply")
	out.hover.Jump(1)
	out.Layout(gunim.Loose(geom.Sz(400, 400)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
	if op := rrects(paintedIn(out, out.size, th))[0]; op.Inset[0].Color != ButtonEdge.Get(th) {
		t.Errorf("a ghost button outside a toolbar under the pointer has the edge %v, want %v", op.Inset[0].Color,
			ButtonEdge.Get(th))
	}
}

// toolbarShadowsOf returns the shadows a toolbar paints in th: the one on its fill's op first, then the others.
func toolbarShadowsOf(t *testing.T, th *theme.Live) []paint.Shadow {
	t.Helper()
	bar := NewToolbar()
	ops := rrects(paintedIn(bar, geom.Sz(120, 40), th))
	var fill *paint.RRectOp
	var more []paint.Shadow
	for _, op := range ops {
		if op.Fill.Solid == ToolbarFill.Get(th) {
			fill = op
		} else if op.Shadow.Color.A > 0 {
			more = append(more, op.Shadow)
		}
	}
	if fill == nil {
		t.Fatal("the toolbar draws no fill")
	}
	if fill.Inset[0].Color != ToolbarBorder.Get(th) || fill.Inset[0].Spread != 1 {
		t.Errorf("the toolbar's edge is %v, want 1 px of %v in its fill's op", fill.Inset[0], ToolbarBorder.Get(th))
	}
	var out []paint.Shadow
	if fill.Shadow.Color.A > 0 {
		out = append(out, fill.Shadow)
	}
	// The others are drawn from the last to the second, under the first.
	for i := len(more) - 1; i >= 0; i-- {
		out = append(out, more[i])
	}
	return out
}

// A toolbar casts the shadows in toolbar.shadows. Unset, it casts a soft one and a close one in toolbar.shadow, and
// none where that is clear, as in a contrast theme. A switch between two lists glides on every frame.
func TestAToolbarCastsItsShadows(t *testing.T) {
	shade := color.NRGBA{A: 0x60}
	unset := toolbarShadowsOf(t, theme.NewLive(Dark().With(theme.Set(ToolbarShadow, shade))))
	if want := toolbarShadows(shade); len(unset) != 2 || unset[0] != want[0] || unset[1] != want[1] {
		t.Errorf("unset, the toolbar casts %v, want %v", unset, want)
	}
	if got := toolbarShadowsOf(t, theme.NewLive(Dark().With(theme.Set(ToolbarShadow, color.NRGBA{})))); len(got) != 0 {
		t.Errorf("with a clear toolbar.shadow the toolbar casts %v", got)
	}
	three := []paint.Shadow{
		{Offset: geom.Pt(0, 12), Blur: 24, Color: color.NRGBA{A: 0x40}},
		{Offset: geom.Pt(0, 4), Blur: 8, Color: color.NRGBA{A: 0x30}},
		{Offset: geom.Pt(0, 1), Blur: 1, Color: color.NRGBA{A: 0x20}},
	}
	if got := toolbarShadowsOf(t, theme.NewLive(Dark().With(theme.Set(ToolbarShadows, three)))); len(got) != 3 ||
		got[0] != three[0] || got[1] != three[1] || got[2] != three[2] {
		t.Errorf("the toolbar casts %v, want %v", got, three)
	}
	one := []paint.Shadow{{Offset: geom.Pt(0, 2), Blur: 6, Color: color.NRGBA{A: 0x70}}}
	live := theme.NewLive(Dark().With(theme.Set(ToolbarShadows, one)))
	// A token read before the switch glides through it.
	ToolbarShadows.Get(live)
	live.Use(Light().With(theme.Set(ToolbarShadows, three)))
	was := one
	for frame := range 120 {
		live.Step(time.Second / 60)
		got := ToolbarShadows.Get(live)
		// A shadow new to the list fades in at its place.
		for i := range min(len(got), len(was)) {
			from := was[i]
			if d := got[i].Offset.Y - from.Offset.Y; d > 3 || d < -3 || abs32(got[i].Blur-from.Blur) > 6 {
				t.Fatalf("frame %d: shadow %d jumps from %v to %v", frame, i, from, got[i])
			}
		}
		was = got
	}
	if got := ToolbarShadows.Get(live); len(got) != 3 || got[0] != three[0] {
		t.Errorf("the switch lands on %v, want %v", got, three)
	}
}

// An app's light theme that sets only its base colours gets toolbar buttons lit from its own toolbar fill and ink:
// a hover that shows on the fill, a press deeper still, and ink that reads on both. The bar's badge rings in the
// app's bar fill, filled as its danger buttons are.
func TestAnAppsLightThemeLightsItsToolbarAndBadges(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	ink := color.NRGBA{R: 0x1d, G: 0x22, B: 0x2b, A: 0xff}
	side := color.NRGBA{R: 0xf3, G: 0xf4, B: 0xf6, A: 0xff}
	th := theme.NewLive(theme.Make("app", theme.Set(Background, white), theme.Set(Ink, ink),
		theme.Set(Accent, color.NRGBA{R: 0x1f, G: 0x6f, B: 0x3a, A: 0xff}), theme.Set(ToolbarFill, white),
		theme.Set(ToolbarBorder, color.NRGBA{R: 0xd5, G: 0xd9, B: 0xe0, A: 0xff}), theme.Set(MenubarFill, side)))
	hover, press := fieldColor(ToolbarButtonHover, th, toolHover), fieldColor(ToolbarButtonPress, th, toolPress)
	if d := apart(hover, white); d < 0x0c {
		t.Errorf("the hover fill %v is %d from the toolbar's white, too near to see", hover, d)
	}
	if paint.Luminance(press) >= paint.Luminance(hover) {
		t.Errorf("the press fill %v is no deeper than the hover fill %v", press, hover)
	}
	for _, c := range []color.NRGBA{hover, press} {
		if r := paint.ContrastRatio(ink, c); r < 4.5 {
			t.Errorf("the ink reads at %.2f:1 on %v, want 4.5:1", r, c)
		}
	}
	b := NewBottomBar([]BarItem{{Label: "Home"}, {Label: "Inbox", Count: 3}})
	s := b.strip
	s.laid, s.th = true, th
	s.size = geom.Sz(390, s.barHeight(th))
	ops := rrects(paintedIn(s, s.size, th))
	badge := badgeOp(t, ops)
	if badge.Fill.Solid != ButtonDangerFill.Get(th) || badge.Shadow.Color != side || badge.Shadow.Spread != 2 {
		t.Errorf("the badge is %v ringed with %v, want %v ringed 2 wide with the bar's %v", badge.Fill.Solid,
			badge.Shadow, ButtonDangerFill.Get(th), side)
	}
	if r := paint.ContrastRatio(ButtonStrongInk.Get(th), badge.Fill.Solid); r < 4.5 {
		t.Errorf("the count reads at %.2f:1 on its badge, want 4.5:1", r)
	}
}

// badgeOp returns the one badge among ops: the shape ringed outside it.
func badgeOp(t *testing.T, ops []*paint.RRectOp) *paint.RRectOp {
	t.Helper()
	var found *paint.RRectOp
	for _, op := range ops {
		if op.Shadow.Outside && op.Shadow.Spread > 0 {
			if found != nil {
				t.Fatalf("two ringed shapes: %v and %v", found.Rect, op.Rect)
			}
			found = op
		}
	}
	if found == nil {
		t.Fatal("no ringed badge")
	}
	return found
}

// A place's count stands in a ring of the bar's fill on every frame, at zooms 1 and 1.5, set in the badge's face:
// it shrinks away as the count goes, grows back mid-way when it returns, turns to "99+", and glides through a
// switch to the light theme. Its fade, its ring and its colours move with no jump.
func TestABarsCountStandsInARingOnEveryFrame(t *testing.T) {
	semi := text.Inter(text.SemiBold, false)
	items := func(n int) []BarItem {
		return []BarItem{{Key: "home", Label: "Home", Icon: icon.House}, {Key: "mail", Label: "Mail", Icon: icon.Mail,
			Count: n}, {Key: "you", Label: "You", Icon: icon.User}}
	}
	for _, zoom := range []float32{1, 1.5} {
		b := NewBottomBar(items(4), newSpot(10, 10), newSpot(10, 10), newSpot(10, 10))
		w, g, run := phoneStage(t, geom.Sz(390, 700), b)
		w.Offscreen().SetZoom(zoom)
		g.ui.UseTheme(Dark().With(theme.Set(BadgeFont, semi)))
		run(60)
		var wasOpacity float32 = 1
		var wasFill color.NRGBA
		for frame := range 160 {
			switch frame {
			case 0:
				b.SetItems(items(0), g.ui)
			case 3:
				// Back while it still shrinks.
				b.SetItems(items(7), g.ui)
			case 40:
				b.SetItems(items(120), g.ui)
			case 60:
				g.ui.UseTheme(Light().With(theme.Set(BadgeFont, semi)))
			}
			run(1)
			th := g.ui.Theme()
			ops := w.Offscreen().Ops()
			var layer *paint.LayerOp
			var badge *paint.RRectOp
			for _, op := range ops {
				switch o := op.(type) {
				case *paint.LayerOp:
					if badge == nil {
						layer = o
					}
				case *paint.RRectOp:
					if o.Shadow.Outside && o.Shadow.Spread > 0 {
						if badge != nil {
							t.Fatalf("zoom %v, frame %d: two ringed shapes", zoom, frame)
						}
						badge = o
					}
				}
			}
			if badge == nil {
				// Gone, as far as it shrank.
				wasOpacity = 0
				continue
			}
			if layer == nil {
				t.Fatalf("zoom %v, frame %d: the count is drawn outside a layer, as a dot", zoom, frame)
			}
			opacity := layer.Opts.Opacity
			if d := opacity - wasOpacity; d > 0.35 || d < -0.35 {
				t.Fatalf("zoom %v, frame %d: the count's fade jumps from %v to %v", zoom, frame, wasOpacity, opacity)
			}
			wasOpacity = opacity
			if badge.Shadow.Spread != BarBadgeRing.Get(th) || apart(badge.Shadow.Color, MenubarFill.Get(th)) > 1 {
				t.Fatalf("zoom %v, frame %d: the ring is %v, want %v of the bar's %v", zoom, frame, badge.Shadow,
					BarBadgeRing.Get(th), MenubarFill.Get(th))
			}
			if frame > 4 && wasFill.A > 0 && apart(wasFill, badge.Fill.Solid) > 0x30 {
				t.Fatalf("zoom %v, frame %d: the badge's fill jumps from %v to %v", zoom, frame, wasFill, badge.Fill.Solid)
			}
			wasFill = badge.Fill.Solid
			if f := b.strip.shaped[1].count.face; f != semi {
				t.Fatalf("zoom %v, frame %d: the count is set in %v, want the badge's face", zoom, frame, f)
			}
			switch frame {
			case 39, 159:
				if opacity != 1 || badge.Fill.Solid != ButtonDangerFill.Get(th) {
					t.Errorf("zoom %v, frame %d: the count shows at %v in %v, want whole in %v", zoom, frame, opacity,
						badge.Fill.Solid, ButtonDangerFill.Get(th))
				}
			}
		}
		if got := b.strip.shaped[1].count.s; got != "99+" {
			t.Errorf("zoom %v: the count shows %q, want 99+", zoom, got)
		}
	}
}

// A bar's count takes bar.badge.fill, bar.badge.font, bar.badge.height and bar.badge.size where a theme sets them,
// and the dot takes the fill and the ring too.
func TestABarsBadgeTakesItsTokens(t *testing.T) {
	fill := color.NRGBA{R: 0x20, G: 0x60, B: 0xd0, A: 0xff}
	mono := text.Inter(text.Regular, true)
	th := theme.NewLive(Dark().With(theme.Set(BarBadgeFill, fill), theme.Set(BarBadgeFont, mono),
		theme.Set(BarBadgeHeight, 16), theme.Set(BarBadgeSize, 10), theme.Set(BarBadgeRing, 3)))
	for _, it := range []BarItem{{Label: "Inbox", Count: 3}, {Label: "You", Dot: true}} {
		b := NewBottomBar([]BarItem{it})
		s := b.strip
		s.laid, s.th = true, th
		s.size = geom.Sz(390, s.barHeight(th))
		badge := badgeOp(t, rrects(paintedIn(s, s.size, th)))
		if badge.Fill.Solid != fill || badge.Shadow.Spread != 3 {
			t.Errorf("%s: the badge is %v ringed %v wide, want %v ringed 3 wide", it.Label, badge.Fill.Solid,
				badge.Shadow.Spread, fill)
		}
		if it.Count == 0 {
			continue
		}
		if h := badge.Rect.Size().H; h != 16 {
			t.Errorf("the count is %v high, want 16", h)
		}
		if c := s.shaped[0].count; c.face != mono || c.style.Size != 10 {
			t.Errorf("the count is set in %v at %v, want bar.badge.font at 10", c.face, c.style.Size)
		}
	}
}

// The rail's places stand bar.rail.gap apart, each as tall as its pill and label with the padding round them, and
// the pointer in a gap reaches the place it is nearer.
func TestTheRailsPlacesStandTheirGapApart(t *testing.T) {
	th := theme.NewLive(Dark().With(theme.Set(BarRailGap, 6)))
	b := NewBottomBar([]BarItem{{Label: "Home"}, {Label: "Search"}, {Label: "Inbox"}})
	s := b.strip
	s.laid, s.th, s.rail = true, th, true
	s.size = geom.Sz(80, 600)
	first, second := s.slot(0, th), s.slot(1, th)
	if gap := second.Min.Y - first.Max.Y; abs32(gap-6) > 0.01 {
		t.Errorf("the places stand %v apart, want 6", gap)
	}
	if h := first.Size().H; abs32(h-s.placeHeight(th)) > 0.01 || h >= BarHeight.Get(th)+8 {
		t.Errorf("a place in the rail is %v tall, want its pill and label's %v", h, s.placeHeight(th))
	}
	if i := s.at(geom.Pt(40, first.Max.Y+2), th); i != 0 {
		t.Errorf("the pointer just under the first place reaches %d", i)
	}
	if i := s.at(geom.Pt(40, second.Min.Y-2), th); i != 1 {
		t.Errorf("the pointer just over the second place reaches %d", i)
	}
}

// A menu button in a toolbar takes the toolbar's look, with an icon alone and with a label: the toolbar's size, no
// edge under the pointer, and the toolbar's hover fill. While its menu shows it holds its open look, the hover fill
// and an accent line, with the pointer gone, and lets it go as the menu closes.
func TestAMenuButtonInAToolbarTakesItsLook(t *testing.T) {
	for _, label := range []string{"", "Sort"} {
		m := NewMenuButton(label, Labels("Newest", "Oldest"))
		m.Icon, m.Tooltip = icon.Ellipsis, "More"
		bar := NewToolbar(NewIconButton(icon.Reply, "Reply"), m)
		w, run := stage(t, &frame{child: offAt(Column(bar)), size: geom.Sz(400, 300)})
		u := stageUI(t, w, run)
		u.UseTheme(edgedTheme(Dark()))
		run(60)
		th := u.Theme()
		r, _ := u.Bounds(m)
		if size := ToolbarButtonSize.Get(th); abs32(r.Size().H-size) > 0.01 || label == "" && abs32(r.Size().W-size) > 0.01 {
			t.Fatalf("%q: the menu button is %v, want %v high", label, r.Size(), size)
		}
		hover, accent := fieldColor(ToolbarButtonHover, th, toolHover), Accent.Get(th)
		look := func(when string, fill, edge color.NRGBA) {
			t.Helper()
			op := toolFill(t, w.Offscreen().Ops(), u, m, 1)
			if apart(op.Fill.Solid, fill) > 2 || apart(op.Inset[0].Color, edge) > 2 {
				t.Errorf("%q, %s: the fill is %v and the edge %v, want %v and %v", label, when, op.Fill.Solid,
					op.Inset[0].Color, fill, edge)
			}
		}
		w.Input(input.PointerMove{Pos: r.Center()})
		run(30)
		look("under the pointer", hover, color.NRGBA{})
		click(w, r.Center().X, r.Center().Y)
		run(5)
		if !m.IsOpen() {
			t.Fatalf("%q: a click left the menu shut", label)
		}
		w.Input(input.PointerMove{Pos: geom.Pt(390, 5)})
		run(30)
		look("open, the pointer gone", hover, accent)
		w.Input(input.KeyPress{Key: input.KeyEscape})
		run(60)
		if m.IsOpen() {
			t.Fatalf("%q: Escape left the menu open", label)
		}
		look("shut", color.NRGBA{}, color.NRGBA{})
	}
}

// A bar's count follows the user's text size: the badge's own height and size scale with it, and so do
// bar.badge.height and bar.badge.size where a theme sets them.
func TestABarsCountFollowsTheTextSize(t *testing.T) {
	for _, c := range []struct {
		what    string
		th      theme.Theme
		h, size float32
	}{
		{"the badge's", Dark().With(theme.Set(BadgeHeight, 24), theme.Set(BadgeSize, 14)), 30, 17.5},
		{"the bar's own", Dark().With(theme.Set(BadgeHeight, 24), theme.Set(BadgeSize, 14),
			theme.Set(BarBadgeHeight, 16), theme.Set(BarBadgeSize, 10)), 20, 12.5},
	} {
		th := theme.NewLive(theme.ScaleText(c.th, 1.25))
		b := NewBottomBar([]BarItem{{Label: "Inbox", Count: 3}})
		s := b.strip
		s.laid, s.th = true, th
		s.size = geom.Sz(390, s.barHeight(th))
		badge := badgeOp(t, rrects(paintedIn(s, s.size, th)))
		if h := badge.Rect.Size().H; abs32(h-c.h) > 0.01 {
			t.Errorf("%s sizes at text 1.25: the count is %v high, want %v", c.what, h, c.h)
		}
		if size := s.shaped[0].count.style.Size; abs32(size-c.size) > 0.01 {
			t.Errorf("%s sizes at text 1.25: the count is set at %v, want %v", c.what, size, c.size)
		}
	}
}

// A toolbar's button draws its focus ring inside itself, over its fill, so the ring stays clear of the toolbar's
// edge and of the buttons beside it. A button outside a toolbar rings itself outside its edge.
func TestAToolbarButtonsRingStandsInsideIt(t *testing.T) {
	th := theme.NewLive(Dark())
	in, out := NewIconButton(icon.Reply, "Reply"), NewIconButton(icon.Reply, "Reply")
	NewToolbar(in)
	for _, b := range []*IconButton{in, out} {
		b.Layout(gunim.Loose(geom.Sz(400, 400)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
		b.ring.Jump(1)
		b.hover.Jump(1)
		ops := rrects(paintedIn(b, b.size, th))
		fill, ring := -1, -1
		for i, op := range ops {
			switch {
			case op.Stroke.Width > 0:
				ring = i
			case op.Rect == geom.Rect{Max: b.size.Point()}:
				fill = i
			}
		}
		if ring < 0 || fill < 0 {
			t.Fatalf("the button draws no ring or no fill: %d, %d", ring, fill)
		}
		op := ops[ring]
		outer := op.Rect.Inset(geom.Uniform(-op.Stroke.Width / 2))
		inside := outer.Min.X >= 0 && outer.Min.Y >= 0 && outer.Max.X <= b.size.W && outer.Max.Y <= b.size.H
		if b == in && (!inside || ring < fill) {
			t.Errorf("a toolbar's button rings %v in a box %v, ring op %d after fill op %d; want inside, over the fill",
				outer, b.size, ring, fill)
		}
		if b == out && inside {
			t.Errorf("a button outside a toolbar rings %v inside its box %v", outer, b.size)
		}
	}
}
