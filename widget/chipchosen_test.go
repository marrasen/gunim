package widget

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// paleChosen is a theme that fills a chosen chip in a pale colour, barely off the light window, its words in the
// window's ink, and tells it by a tick or an edge.
func paleChosen(tick bool, edge color.NRGBA) theme.Theme {
	light := Light()
	return phoneChips(light).With(theme.Set(ChipChosenFill, color.NRGBA{R: 0xe8, G: 0xee, B: 0xfa, A: 0xff}),
		theme.Set(ChipChosenInk, Ink.Get(theme.NewLive(light))), theme.Set(ChipChosenTick, tick),
		theme.Set(ChipChosenEdge, edge))
}

// ticksIn returns the masks among ops that draw a tick.
func ticksIn(t *testing.T, ops []paint.Op) []*paint.MaskOp {
	t.Helper()
	var out []*paint.MaskOp
	for _, op := range ops {
		if m, ok := op.(*paint.MaskOp); ok && strokeOf(t, m).Icon == icon.Check {
			out = append(out, m)
		}
	}
	return out
}

// A theme that keeps the defaults draws no tick and no edge on a chosen chip, as before.
func TestAChosenChipHasNoTickUnlessTheThemeAsks(t *testing.T) {
	for name, base := range map[string]theme.Theme{"dark": Dark(), "light": Light(), "phone": phoneChips(Light())} {
		c := newFilter("Photos")
		c.Chosen = true
		_, run := stageIn(t, &standsAt{child: c, size: geom.Sz(600, 400)}, base)
		run(2)
		th := theme.NewLive(base)
		ops := paintedIn(c, c.size, th)
		if n := len(ticksIn(t, ops)); n != 0 {
			t.Fatalf("%s: the chosen chip drew %d ticks, want none", name, n)
		}
		if g := rrects(ops)[0]; g.Inset[0].Color.A != 0 {
			t.Fatalf("%s: the chosen chip is ringed in %v, want no edge", name, g.Inset[0].Color)
		}
	}
}

// With ChipChosenTick, a chosen chip without an icon widens for a tick at its start, in the chosen ink, gliding as it
// is chosen and let go; the tick on its pale fill reads at 3:1 or more.
func TestAChosenChipWidensForItsTick(t *testing.T) {
	base := paleChosen(true, color.NRGBA{})
	th := theme.NewLive(base)
	c := newFilter("Photos")
	w, run := stageIn(t, &standsAt{child: c, size: geom.Sz(600, 400)}, base)
	run(2)
	plain := c.size.W
	if n := len(ticksIn(t, paintedIn(c, c.size, th))); n != 0 {
		t.Fatalf("a chip not chosen drew %d ticks", n)
	}
	c.Chosen = true
	stageUI(t, w, run).Invalidate()
	run(3)
	if c.size.W <= plain+0.5 || c.size.W >= plain+IconSize.Get(th)+ChipGap.Get(th)-0.5 {
		t.Fatalf("three frames after it was chosen the chip is %v wide, from %v, want it widening", c.size.W, plain)
	}
	if c.SizeMoved().W <= 0 {
		t.Fatalf("the chip widens by %v, want its motion told", c.SizeMoved().W)
	}
	run(60)
	room := IconSize.Get(th) + lengthOr(ChipGap, IconGap, th)
	if math.Abs(float64(c.size.W-plain-room)) > 0.5 {
		t.Fatalf("chosen, the chip is %v wide, want %v, %v wider for its tick", c.size.W, plain+room, room)
	}
	ops := paintedIn(c, c.size, th)
	ticks := ticksIn(t, ops)
	if len(ticks) != 1 || ticks[0].Color != ChipChosenInk.Get(th) || strokeOf(t, ticks[0]).Progress != 1 {
		t.Fatalf("chosen, the chip drew ticks %v, want one whole, in the chosen ink", ticks)
	}
	label := textOps(ops)[0]
	if x := label.Transform.Apply(label.Glyphs[0].At).X; ticks[0].Rect.Max.X > x {
		t.Fatalf("the tick at %v runs into the label at %v", ticks[0].Rect, x)
	}
	if r := paint.ContrastRatio(ChipChosenInk.Get(th), ChipChosenFill.Get(th)); r < 3 {
		t.Fatalf("the tick reads at %.2f:1 on the pale fill, want 3:1", r)
	}
	c.Chosen = false
	stageUI(t, w, run).Invalidate()
	run(60)
	if math.Abs(float64(c.size.W-plain)) > 0.5 || len(ticksIn(t, paintedIn(c, c.size, th))) != 0 {
		t.Fatalf("let go, the chip is %v wide, want %v, with no tick", c.size.W, plain)
	}
}

// A tick takes the place of a chosen chip's icon, which keeps its width.
func TestATickTakesTheIconsPlace(t *testing.T) {
	base := paleChosen(true, color.NRGBA{})
	th := theme.NewLive(base)
	c := newFilter("Photos")
	c.Icon = icon.Image
	w, run := stageIn(t, &standsAt{child: c, size: geom.Sz(600, 400)}, base)
	run(2)
	plain := c.size.W
	c.Chosen = true
	stageUI(t, w, run).Invalidate()
	run(60)
	if c.size.W != plain {
		t.Fatalf("chosen, the chip with an icon is %v wide, want %v as before", c.size.W, plain)
	}
	ms := maskOpsIn(paintedIn(c, c.size, th))
	if len(ms) != 2 || strokeOf(t, ms[0]).Icon != icon.Check {
		t.Fatalf("chosen, the chip drew %d masks, want the tick in the icon's place and the cross", len(ms))
	}
	if ms[1].Rect == ms[0].Rect {
		t.Fatal("the icon still shows under the tick")
	}
}

// ChipChosenEdge rings a chosen chip, so a pale fill is enough: the edge reads at 3:1 on the window.
func TestAChosenChipTakesTheThemesEdge(t *testing.T) {
	edge := color.NRGBA{R: 0x3d, G: 0x5a, B: 0xa8, A: 0xff}
	base := paleChosen(false, edge)
	th := theme.NewLive(base)
	c := newFilter("Photos")
	w, run := stageIn(t, &standsAt{child: c, size: geom.Sz(600, 400)}, base)
	run(2)
	if g := rrects(paintedIn(c, c.size, th))[0]; g.Inset[0].Color != ChipFilterEdge.Get(th) {
		t.Fatalf("not chosen, the chip is ringed in %v, want %v", g.Inset[0].Color, ChipFilterEdge.Get(th))
	}
	c.Chosen = true
	stageUI(t, w, run).Invalidate()
	run(60)
	if g := rrects(paintedIn(c, c.size, th))[0]; g.Inset[0].Color != edge || g.Fill.Solid != ChipChosenFill.Get(th) {
		t.Fatalf("chosen, the chip is %v ringed in %v, want %v ringed in %v", g.Fill.Solid, g.Inset[0].Color,
			ChipChosenFill.Get(th), edge)
	}
	window := Background.Get(th)
	if r := paint.ContrastRatio(edge, window); r < 3 {
		t.Fatalf("the edge reads at %.2f:1 on the window, want 3:1", r)
	}
	if r := paint.ContrastRatio(ChipChosenFill.Get(th), window); r >= 3 {
		t.Fatalf("setup: the pale fill reads at %.2f:1 on the window, want it pale", r)
	}
}

// AccessField names a chip for a screen reader alone: the chip shows its label, and is read with the field first.
func TestAChipsFieldForAScreenReaderAlone(t *testing.T) {
	c := newFilter("Documents")
	c.AccessField = "Type"
	th := theme.NewLive(phoneChips(Light()))
	_, run := stageIn(t, &standsAt{child: c, size: geom.Sz(600, 400)}, phoneChips(Light()))
	run(2)
	if got := c.Access().Name; got != "Type, Documents" {
		t.Fatalf("the chip is read as %q, want \"Type, Documents\"", got)
	}
	bare := newFilter("Documents")
	_, run = stageIn(t, &standsAt{child: bare, size: geom.Sz(600, 400)}, phoneChips(Light()))
	run(2)
	if c.size != bare.size || len(textOps(paintedIn(c, c.size, th))) != 1 {
		t.Fatalf("the chip with a spoken field is %v and draws %d words, want %v as one without and its label "+
			"alone", c.size, len(textOps(paintedIn(c, c.size, th))), bare.size)
	}
	shown := NewChip("Type", "Documents")
	if got := shown.Access().Name; got != "Remove Type Documents" {
		t.Fatalf("a chip that shows its field is read as %q, want it as before", got)
	}
}

// maskOpsIn returns the masks among ops.
func maskOpsIn(ops []paint.Op) []*paint.MaskOp {
	var out []*paint.MaskOp
	for _, op := range ops {
		if m, ok := op.(*paint.MaskOp); ok {
			out = append(out, m)
		}
	}
	return out
}
