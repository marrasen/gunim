package widget

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// layIn lays n out in th, inside most.
func layIn(n gunim.Node, th *theme.Live, most geom.Size) geom.Size {
	return n.Layout(gunim.Constraints{Max: most}, gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
}

// ringed returns the rounded rectangles among ops that ring themselves inside their edge.
func ringed(ops []paint.Op) []*paint.RRectOp {
	var out []*paint.RRectOp
	for _, r := range rrects(ops) {
		if r.Inset[0].Color.A > 0 {
			out = append(out, r)
		}
	}
	return out
}

// A button sets its label in the medium face, or in the face its theme or its own field gives; a theme that picks
// only another Font keeps its buttons in that family.
func TestAButtonSetsItsLabelInItsOwnFace(t *testing.T) {
	medium, bold, regular := text.Inter(text.Medium, false), text.Inter(text.SemiBold, false), text.Inter(text.Regular, false)
	cases := []struct {
		name string
		th   theme.Theme
		face theme.Token[*text.Face]
		want *text.Face
	}{
		{"by default", theme.Make("plain"), noFace, MediumFont.Default()},
		{"with button.font", theme.Make("bold", theme.Set(ButtonFont, bold)), noFace, bold},
		{"with its Face", theme.Make("bold", theme.Set(ButtonFont, bold)), theme.Fixed(regular), regular},
		{"with only Font set", theme.Make("family", theme.Set(Font, regular)), noFace, regular},
		{"with Font and MediumFont set", theme.Make("both", theme.Set(Font, regular), theme.Set(MediumFont, medium)), noFace, medium},
	}
	for _, c := range cases {
		b := NewButton("Save")
		b.Face = c.face
		layIn(b, theme.NewLive(c.th), geom.Sz(400, 100))
		if b.text.face != c.want {
			t.Errorf("%s, the label is set in %v, want %v", c.name, b.text.face, c.want)
		}
	}
	h := NewHoldButton("Revoke")
	layIn(h, theme.NewLive(theme.Make("plain")), geom.Sz(400, 100))
	if h.text.face != MediumFont.Default() {
		t.Errorf("a hold button's label is in %v, want a button's face", h.text.face)
	}
}

// A button's edge is a ring inside its edge, in the same op as its fill, as CSS's box-shadow: inset 0 0 0 1px. A
// ghost button's ring comes in with its fill, and each kind has its own.
func TestAButtonsEdgeIsARingInsideIt(t *testing.T) {
	edge, primary := color.NRGBA{R: 0x32, G: 0x38, B: 0x44, A: 0xff}, color.NRGBA{R: 0x5b, G: 0x8c, B: 0xff, A: 0xff}
	th := theme.NewLive(theme.Make("edged", theme.Set(ButtonEdge, edge), theme.Set(ButtonPrimaryEdge, primary),
		theme.Set(ButtonEdgeWidth, 1.5)))
	b := NewButton("Save")
	box := layIn(b, th, geom.Sz(400, 100))
	rs := ringed(paintedIn(b, box, th))
	if len(rs) != 1 {
		t.Fatalf("the button drew %d ringed shapes, want its fill ringed once", len(rs))
	}
	if r := rs[0]; r.Rect != (geom.Rect{Max: box.Point()}) || r.Inset[0] != (paint.Shadow{Spread: 1.5, Color: edge}) ||
		r.Fill.Solid != ButtonFill.Default() || r.Stroke.Width != 0 {
		t.Fatalf("the ring is %+v over %v, want a 1.5 px ring of the edge inside the whole button", r.Inset[0], r.Rect)
	}

	b.Kind = ButtonPrimary
	layIn(b, th, geom.Sz(400, 100))
	b.tone.Jump(1)
	if rs := ringed(paintedIn(b, box, th)); len(rs) != 1 || rs[0].Inset[0].Color != primary {
		t.Fatalf("a primary button drew %d rings, want one in its own edge", len(rs))
	}

	g := NewButton("Discard")
	g.Ghost = true
	box = layIn(g, th, geom.Sz(400, 100))
	if rs := ringed(paintedIn(g, box, th)); len(rs) != 0 {
		t.Fatalf("a ghost button at rest drew %d rings, want none", len(rs))
	}
	g.hover.Jump(1)
	if rs := ringed(paintedIn(g, box, th)); len(rs) != 1 || rs[0].Inset[0].Color != edge {
		t.Fatalf("a ghost button under the pointer drew %d rings, want its edge", len(rs))
	}

	if rs := ringed(paintedIn(NewButton("Plain"), box, theme.NewLive(theme.Make("plain")))); len(rs) != 0 {
		t.Fatalf("with no edge set, a button drew %d rings, want none", len(rs))
	}
}

// At rest the ring's straight edges sit on whole device pixels, so a 1 px ring covers one row.
func TestAButtonsRingIsCrispAtRest(t *testing.T) {
	edge := color.NRGBA{R: 0x32, G: 0x38, B: 0x44, A: 0xff}
	b := NewButton("Save")
	w, run := stage(t, &frame{child: Column(NewSized(NewSpacer(), 0, 10.4), b), size: geom.Sz(400, 100)})
	u := stageUI(t, w, run)
	u.UseTheme(theme.Make("edged", theme.Set(ButtonEdge, edge)))
	run(30)
	rs := ringed(w.Offscreen().Ops())
	if len(rs) != 1 {
		t.Fatalf("the button drew %d rings, want one", len(rs))
	}
	r := rs[0].Rect
	top := rs[0].Transform.Apply(r.Min).Y
	if top != float32(int(top)) || r.Size().H != ButtonHeight.Default() {
		t.Fatalf("the ring's box starts at y %v and is %v high, want a whole pixel and the button's height", top, r.Size().H)
	}
}

// A button's icon takes IconInk where it is set, and the label keeps the kind's ink.
func TestAButtonsIconTakesItsOwnInk(t *testing.T) {
	dim := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}
	b := NewButton("Copy")
	b.Icon, b.IconInk = icon.Copy, theme.Fixed(dim)
	box := layIn(b, nil, geom.Sz(400, 100))
	ops := painted(b, box)
	if ms := masksIn(ops); len(ms) != 1 || ms[0].Color != dim {
		t.Fatalf("the icon drew in %v, want the icon's own ink", ms)
	}
	if ts := textOps(ops); len(ts) != 1 || ts[0].Color != Ink.Default() {
		t.Fatalf("the label drew in %v, want the plain ink", ts[0].Color)
	}
}

// A small button takes the small height, padding, corners and icon.
func TestASmallButtonTakesTheSmallSize(t *testing.T) {
	big, small := NewButton("Copy"), NewButton("Copy")
	big.Icon, small.Icon, small.Small = icon.Copy, icon.Copy, true
	bs, ss := layIn(big, nil, geom.Sz(400, 100)), layIn(small, nil, geom.Sz(400, 100))
	if ss.H != ButtonSmallHeight.Default() {
		t.Fatalf("the small button is %v high, want %v", ss.H, ButtonSmallHeight.Default())
	}
	if d := bs.W - ss.W; d != 2*(ButtonPadding.Default()-ButtonSmallPadding.Default())+IconSize.Default()-ButtonSmallIcon.Default() {
		t.Fatalf("the small button is %v narrower, want the padding and the icon less", d)
	}
	ops := painted(small, ss)
	if ms := masksIn(ops); len(ms) != 1 || ms[0].Rect.Size().W != ButtonSmallIcon.Default() {
		t.Fatalf("the small button's icon is %v, want %v wide", ms[0].Rect, ButtonSmallIcon.Default())
	}
	if rs := rrects(ops); len(rs) == 0 || rs[0].Radius != ButtonSmallRadius.Default() {
		t.Fatalf("the small button's corners are %v, want %v", rs[0].Radius, ButtonSmallRadius.Default())
	}
	gap := theme.NewLive(theme.Make("gap", theme.Set(ButtonGap, 9)))
	if s := layIn(NewButton("Copy"), gap, geom.Sz(400, 100)); s.W == 0 {
		t.Fatal("no size")
	}
	g := NewButton("Copy")
	g.Icon = icon.Copy
	if d := layIn(g, gap, geom.Sz(400, 100)).W - bs.W; d != 9-IconGap.Default() {
		t.Fatalf("with button.gap 9, the button is %v wider, want the gap's difference", d)
	}
}

// A badge with Dot draws a dot in its ink before its words, and takes room for it; Fill fills it in place of the tint;
// its words are in the badge's face, medium by default; and its edge rings it.
func TestABadgeTakesADotAFillAFaceAndAnEdge(t *testing.T) {
	plain, dotted := NewBadge("Live"), NewBadge("Live")
	dotted.Dot = true
	green := theme.Fixed(color.NRGBA{R: 0x3f, G: 0xbf, B: 0x7f, A: 0xff})
	dotted.Ink = green
	ps, ds := layIn(plain, nil, geom.Sz(400, 100)), layIn(dotted, nil, geom.Sz(400, 100))
	if d := ds.W - ps.W; d != BadgeDot.Default()+BadgeDotGap.Default() {
		t.Fatalf("the badge with a dot is %v wider, want room for the dot and its gap", d)
	}
	if plain.shaped.face != MediumFont.Default() {
		t.Fatalf("the badge's words are in %v, want the medium face", plain.shaped.face)
	}
	ops := painted(dotted, ds)
	d, pad := BadgeDot.Default(), BadgePadding.Default()
	var dot bool
	for _, r := range rrects(ops) {
		if r.Rect == geom.Rc(pad, (ds.H-d)/2, d, d) && r.Radius == d/2 && r.Fill.Solid == green.Get(nil) {
			dot = true
		}
	}
	if !dot {
		t.Fatal("the badge drew no dot in its ink at its start")
	}
	if ts := textOps(ops); len(ts) != 1 || ts[0].Transform.Apply(ts[0].Glyphs[0].At).X < pad+d+BadgeDotGap.Default()-1 {
		t.Fatal("the words start before the dot ends")
	}

	muted := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x0d}
	edge := color.NRGBA{R: 0x26, G: 0x2a, B: 0x33, A: 0xff}
	th := theme.NewLive(theme.Make("edged", theme.Set(BadgeEdge, edge)))
	m := NewBadge("Off")
	m.Fill = theme.Fixed(muted)
	ms := layIn(m, th, geom.Sz(400, 100))
	rs := ringed(paintedIn(m, ms, th))
	if len(rs) != 1 || rs[0].Fill.Solid != muted || rs[0].Inset[0].Color != edge {
		t.Fatalf("the muted badge drew %d ringed fills, want one in its own fill, ringed in the edge", len(rs))
	}
}

// A chip's words are chip.size, its edge rings it, and its padding sets the room at its ends.
func TestAChipTakesItsSizeEdgeAndPadding(t *testing.T) {
	edge := color.NRGBA{R: 0x26, G: 0x2a, B: 0x33, A: 0xff}
	th := theme.NewLive(theme.Make("chip", theme.Set(ChipSize, 13), theme.Set(ChipEdge, edge), theme.Set(ChipPadding, 8)))
	c := NewChip("", "Add a person")
	c.SetCross(false, nil)
	box := layIn(c, th, geom.Sz(400, 100))
	if c.labelText.style.Size != 13 {
		t.Fatalf("the chip's words are %v, want chip.size", c.labelText.style.Size)
	}
	if want := 8 + c.labelText.run.Advance + 8; box.W != want {
		t.Fatalf("the chip is %v wide, want %v: the padding at each end", box.W, want)
	}
	ops := paintedIn(c, box, th)
	if rs := ringed(ops); len(rs) != 1 || rs[0].Inset[0].Color != edge {
		t.Fatalf("the chip drew %d rings, want one in its edge", len(rs))
	}
	if ts := textOps(ops); len(ts) != 1 || ts[0].Transform.Apply(ts[0].Glyphs[0].At).X > 9 {
		t.Fatal("the label starts past the chip's padding")
	}
	// Unset, chip.size follows the theme's text size, as 0.9 of it, and the user's text scale too.
	for i, th := range []theme.Theme{theme.Make("plain"), theme.Make("big", theme.Set(TextSize, 16)),
		theme.ScaleText(theme.Make("scaled", theme.Set(TextSize, 13)), 1.5)} {
		live := theme.NewLive(th)
		old := NewChip("level", "error")
		layIn(old, live, geom.Sz(400, 100))
		if want := TextSize.Get(live) * 0.9; old.labelText.style.Size != want {
			t.Errorf("in theme %d the chip's words are %v, want %v", i, old.labelText.style.Size, want)
		}
	}
}

// A quiet danger button draws red words and a red ring on a faint red, which fills in more under the pointer.
func TestAQuietDangerButtonIsRedWordsAndARingOnAFaintRed(t *testing.T) {
	b := NewButton("Stop all sharing")
	b.Kind = ButtonQuietDanger
	box := layIn(b, nil, geom.Sz(400, 100))
	b.tone.Jump(1)
	ops := painted(b, box)
	rs := ringed(ops)
	if len(rs) != 1 || rs[0].Fill.Solid != ButtonQuietFill.Default() || rs[0].Inset[0].Color != ButtonQuietEdge.Default() {
		t.Fatalf("the quiet button drew %d ringed fills, want its faint fill ringed in its edge", len(rs))
	}
	if ts := textOps(ops); len(ts) != 1 || ts[0].Color != ButtonQuietInk.Default() {
		t.Fatal("the quiet button's words are not in its ink")
	}
	b.hover.Jump(1)
	if rs := ringed(painted(b, box)); rs[0].Fill.Solid != ButtonQuietHover.Default() {
		t.Fatalf("under the pointer the quiet button is %v, want its hover fill", rs[0].Fill.Solid)
	}
}

// A chip of keys shows its lead before the keys, and takes room for it.
func TestAChipOfKeysShowsItsLead(t *testing.T) {
	plain := NewChip("", "Find")
	plain.Keys = []string{"Ctrl", "K"}
	c := NewChip("", "Find")
	c.Keys = []string{"Ctrl", "K"}
	dot := NewStatusDot(theme.Token[color.NRGBA]{})
	c.Lead = dot
	w, _ := stage(t, &frame{child: Column(topRow(plain), topRow(c)), size: geom.Sz(400, 100)})
	h, d := ChipHeight.Default(), StatusDotSize.Default()
	if want := plain.size.W + (h-d)/2 + d + IconGap.Default(); c.size.W != want {
		t.Fatalf("the chip of keys with a lead is %v wide, want %v", c.size.W, want)
	}
	var drawn bool
	for _, r := range rrects(w.Offscreen().Ops()) {
		if r.Fill.Solid == StatusOn.Default() {
			drawn = true
		}
	}
	if !drawn {
		t.Fatal("the chip of keys drew no lead")
	}
}
