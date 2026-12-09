package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// baseOnly is a light theme that sets only the base colours, as an app's own theme may: every quiet ink must come
// from them.
func baseOnly() theme.Theme {
	return theme.Make("base only",
		theme.Set(Ink, color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}),
		theme.Set(Background, color.NRGBA{R: 0xf7, G: 0xf8, B: 0xfa, A: 0xff}),
		theme.Set(Accent, color.NRGBA{R: 0x2f, G: 0x6f, B: 0xe0, A: 0xff}),
	)
}

// inkThemes are the themes a quiet ink is checked in, with the ink each gives the words.
func inkThemes() []struct {
	name string
	th   theme.Theme
	ink  color.NRGBA
} {
	return []struct {
		name string
		th   theme.Theme
		ink  color.NRGBA
	}{
		{"dark", Dark(), Ink.Default()},
		{"base colours only", baseOnly(), color.NRGBA{R: 0x1c, G: 0x20, B: 0x28, A: 0xff}},
	}
}

// iconMask returns the mask op that draws ic in ops, or nil.
func iconMask(t *testing.T, ops []paint.Op, ic *icon.Icon) *paint.MaskOp {
	t.Helper()
	for _, op := range ops {
		if m, ok := op.(*paint.MaskOp); ok {
			if s, ok := m.Shape.(icon.Stroke); ok && s.Icon == ic {
				return m
			}
		}
	}
	return nil
}

// firstGlyphX returns where the first text run in ops starts, in the window's space.
func firstGlyphX(t *testing.T, ops []paint.Op) float32 {
	t.Helper()
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) > 0 {
			return tx.Transform.Apply(tx.Glyphs[0].At).X
		}
	}
	t.Fatal("no text was drawn")
	return 0
}

// The cross that removes a chip is half the chip's ink at rest, and brightens to the whole ink as the pointer comes
// over it, on every frame, in a theme that sets only its base colours too. The pointer leaves half way and comes
// back: the ink turns once each time, carrying on from how fast it moves, and never leaves the span from rest to the
// whole ink.
func TestAChipsCrossIsQuietAtRestAndBrightensUnderThePointer(t *testing.T) {
	for _, c := range inkThemes() {
		chip := NewChip("", "Anna Berg")
		w, run := stageLook(t, &frame{child: topRow(chip), size: geom.Sz(400, 40)}, c.th, 1)
		run(2)
		cross := func() color.NRGBA {
			m := iconMask(t, w.Offscreen().Ops(), icon.X)
			if m == nil {
				t.Fatalf("%s: the chip drew no cross", c.name)
			}
			return m.Color
		}
		rest, hot := fadedBy(c.ink, 0.5), c.ink
		if got := cross(); got != rest {
			t.Fatalf("%s: the cross at rest is %v, want the chip's ink at half its strength, %v", c.name, got, rest)
		}
		over := geom.Pt(chip.crossX, chip.size.H/2)
		w.Input(input.PointerMove{Pos: over, Time: time.Now()})
		// turns counts the times the ink has turned: once as the pointer leaves, and once as it comes back.
		was, turns, rising := cross().A, 0, true
		for f := range 60 {
			if f == 4 {
				w.Input(input.PointerLeave{Time: time.Now()})
			}
			if f == 12 {
				w.Input(input.PointerMove{Pos: over, Time: time.Now()})
			}
			run(1)
			got := cross()
			if got.R != c.ink.R || got.G != c.ink.G || got.B != c.ink.B {
				t.Fatalf("%s, frame %d: the cross is %v, want the chip's ink %v", c.name, f, got, c.ink)
			}
			if got.A < rest.A || got.A > hot.A {
				t.Fatalf("%s, frame %d: the cross's alpha %d left the span from %d to %d", c.name, f, got.A, rest.A, hot.A)
			}
			if rising && got.A < was || !rising && got.A > was {
				rising, turns = !rising, turns+1
				if turns > 2 || f < 4 {
					t.Fatalf("%s, frame %d: the cross turned back once too often, from %d to %d", c.name, f, was, got.A)
				}
			}
			was = got.A
		}
		if got := cross(); got != hot {
			t.Fatalf("%s: the cross under the pointer ends %v, want the chip's ink %v", c.name, got, hot)
		}
	}
}

// A chip's icon is quieter than its label, and ChipInk, ChipIconInk, ChipCrossInk and ChipCrossHover take over where
// a theme sets them.
func TestAChipsInksFollowTheTheme(t *testing.T) {
	for _, c := range inkThemes() {
		chip := NewChip("", "Add a person")
		chip.Icon = icon.Plus
		w, run := stageLook(t, &frame{child: topRow(chip), size: geom.Sz(400, 40)}, c.th, 1)
		run(2)
		if m := iconMask(t, w.Offscreen().Ops(), icon.Plus); m == nil || m.Color != fadedBy(c.ink, iconQuiet) {
			t.Fatalf("%s: the chip's icon is %v, want its ink, quieter", c.name, m)
		}
	}
	label, quiet, cross, hot := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}, color.NRGBA{R: 0x7b, A: 0xff},
		color.NRGBA{G: 0x82, A: 0xff}, color.NRGBA{B: 0x91, A: 0xff}
	th := Dark().With(theme.Set(ChipInk, label), theme.Set(ChipIconInk, quiet), theme.Set(ChipCrossInk, cross),
		theme.Set(ChipCrossHover, hot))
	chip := NewChip("", "Add a person")
	chip.Icon = icon.Plus
	w, run := stageLook(t, &frame{child: topRow(chip), size: geom.Sz(400, 40)}, th, 1)
	run(2)
	ops := w.Offscreen().Ops()
	if m := iconMask(t, ops, icon.Plus); m == nil || m.Color != quiet {
		t.Fatalf("the icon is %v, want chip.icon.ink %v", m, quiet)
	}
	if m := iconMask(t, ops, icon.X); m == nil || m.Color != cross {
		t.Fatalf("the cross is %v, want chip.cross.ink %v", m, cross)
	}
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && tx.Color != label {
			t.Fatalf("the label is %v, want chip.ink %v", tx.Color, label)
		}
	}
	w.Input(input.PointerMove{Pos: geom.Pt(chip.crossX, chip.size.H/2), Time: time.Now()})
	run(60)
	if m := iconMask(t, w.Offscreen().Ops(), icon.X); m == nil || m.Color != hot {
		t.Fatalf("the cross under the pointer is %v, want chip.cross.hover %v", m, hot)
	}
}

// A menu item's icon is its row's ink, quieter, ControlGap from its words, and MenuIconInk and MenuIconGap take over
// where a theme sets them. A theme with its text scaled keeps the gap, and a danger item's icon keeps the danger ink.
func TestAMenusIconsAreQuietAndStandApartFromTheirWords(t *testing.T) {
	items := []MenuItem{{Label: "Rename", Icon: icon.Pencil}, {Label: "Delete", Icon: icon.Trash2, Danger: true}}
	check := func(name string, th theme.Theme, ink color.NRGBA, gap float32) {
		t.Helper()
		m := NewMenu(items)
		w, run := stageLook(t, &frame{child: topRow(m), size: geom.Sz(400, 300)}, th, 1)
		run(30)
		ops := w.Offscreen().Ops()
		pencil := iconMask(t, ops, icon.Pencil)
		if pencil == nil || pencil.Color != ink {
			t.Fatalf("%s: the icon is %v, want %v", name, pencil, ink)
		}
		if bin := iconMask(t, ops, icon.Trash2); bin == nil || bin.Color != MenuDanger.Get(theme.NewLive(th)) {
			t.Fatalf("%s: the danger item's icon is %v, want the danger ink", name, bin)
		}
		x := pencil.Transform.Apply(pencil.Rect.Max).X
		if d := firstGlyphX(t, ops) - x; math.Abs(float64(d-gap)) > 0.01 {
			t.Fatalf("%s: the words stand %v from the icon, want %v", name, d, gap)
		}
	}
	for _, c := range inkThemes() {
		check(c.name, c.th, fadedBy(c.ink, iconQuiet), ControlGap.Default())
	}
	check("scaled text", theme.ScaleText(Dark(), 1.5), fadedBy(Ink.Default(), iconQuiet), ControlGap.Default())
	own := color.NRGBA{R: 0xa2, G: 0xa8, B: 0xb5, A: 0xff}
	check("set", Dark().With(theme.Set(MenuIconInk, own), theme.Set(MenuIconGap, 10)), own, 10)
}

// A closed drop-down draws its chosen item's icon as its menu does: quieter than the words, and the menu's icon gap
// from them.
func TestADropdownsIconTakesTheMenusInkAndGap(t *testing.T) {
	items := []MenuItem{{Label: "relay.example.com", Icon: icon.Server}}
	for _, c := range []struct {
		name string
		th   theme.Theme
		ink  color.NRGBA
		gap  float32
	}{
		{"default", Dark(), fadedBy(Ink.Default(), iconQuiet), ControlGap.Default()},
		{"set", Dark().With(theme.Set(MenuIconInk, color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}),
			theme.Set(MenuIconGap, 10)), color.NRGBA{R: 0x7b, G: 0x82, B: 0x91, A: 0xff}, 10},
	} {
		d := NewDropdown(items)
		w, run := stageLook(t, &frame{child: topRow(d), size: geom.Sz(400, 60)}, c.th, 1)
		run(2)
		ops := w.Offscreen().Ops()
		m := iconMask(t, ops, icon.Server)
		if m == nil || m.Color != c.ink {
			t.Fatalf("%s: the icon is %v, want %v", c.name, m, c.ink)
		}
		if d := firstGlyphX(t, ops) - m.Transform.Apply(m.Rect.Max).X; math.Abs(float64(d-c.gap)) > 0.01 {
			t.Fatalf("%s: the words stand %v from the icon, want %v", c.name, d, c.gap)
		}
	}
}

// A tooltip's arrow points at the pointer from TooltipGap past the pointer's arrow, under it. The offscreen driver
// opens every popup below its anchor, so the room over the pointer, where a tooltip low on the screen opens, is the
// same sum taken the other way.
func TestATooltipKeepsItsGapFromThePointer(t *testing.T) {
	for _, gap := range []float32{4, 9} {
		th := Dark().With(theme.Set(TooltipArrow, 5), theme.Set(TooltipGap, gap))
		b := NewButton("Hover me")
		tip := NewTooltip(b, "Works once")
		w, run := stageLook(t, &frame{child: Column(Row(NewSpacer(), tip)), size: geom.Sz(800, 600)}, th, 1)
		w.Offscreen().SetWorkArea(geom.Rc(0, 0, 800, 600))
		run(2)
		u := stageUI(t, w, run)
		r, _ := u.Bounds(b)
		w.Input(input.PointerMove{Pos: r.Center(), Time: time.Now()})
		pointer := w.Offscreen().ToScreen(r.Center())
		for range 90 {
			tickPopup(tip.tip.popup)
			run(1)
		}
		if tip.tip.popup == nil || tip.tip.popup.Offscreen() == nil {
			t.Fatalf("gap %v: no tooltip opened", gap)
		}
		pw := tip.tip.popup.Offscreen()
		_, point := arrowOf(t, lookOf(pw.Ops()))
		if got, want := pw.ToScreen(point).Y, pointer.Y+pointerTall+gap; math.Abs(float64(got-want)) > 0.5 {
			t.Errorf("gap %v: the arrow's point is at y %v, want %v, the pointer at %v", gap, got, want, pointer.Y)
		}
	}
}

// In a contrast theme a chip's cross, its icon and its words stand out from the chip's fill: the cross and the icon
// by 3:1 at rest, under the pointer and with the keyboard's ring, and the words by 4.5:1. A menu's icons stand out
// from the menu by 3:1.
func TestAChipsCrossAndIconsReadInAContrastTheme(t *testing.T) {
	for name, th := range contrastThemes() {
		live := theme.NewLive(th)
		fill := ChipFill.Get(live)
		chip := NewChip("", "Anna Berg")
		chip.Icon = icon.User
		w, run := stageLook(t, &frame{child: topRow(chip), size: geom.Sz(400, 40)}, th, 1)
		run(2)
		check := func(when string) {
			t.Helper()
			ops := w.Offscreen().Ops()
			for _, ic := range []*icon.Icon{icon.X, icon.User} {
				m := iconMask(t, ops, ic)
				if m == nil {
					t.Fatalf("%s, %s: the chip drew no %v", name, when, ic)
				}
				if r := paint.ContrastRatio(onGround(m.Color, fill), fill); r < 3 {
					t.Errorf("%s, %s: an icon in %v on the chip's %v is %.2f:1, want 3:1", name, when, m.Color, fill, r)
				}
			}
			for _, op := range ops {
				if tx, ok := op.(*paint.TextOp); ok {
					if r := paint.ContrastRatio(onGround(tx.Color, fill), fill); r < 4.5 {
						t.Errorf("%s, %s: the words in %v on the chip's %v are %.2f:1, want 4.5:1", name, when, tx.Color, fill, r)
					}
				}
			}
		}
		check("at rest")
		w.Input(input.PointerMove{Pos: geom.Pt(chip.crossX, chip.size.H/2), Time: time.Now()})
		run(60)
		check("under the pointer")

		m := NewMenu([]MenuItem{{Label: "Rename", Icon: icon.Pencil}})
		mw, mrun := stageLook(t, &frame{child: topRow(m), size: geom.Sz(400, 200)}, th, 1)
		mrun(30)
		menu := MenuFill.Get(live)
		if ic := iconMask(t, mw.Offscreen().Ops(), icon.Pencil); ic == nil {
			t.Fatalf("%s: the menu drew no icon", name)
		} else if r := paint.ContrastRatio(onGround(ic.Color, menu), menu); r < 3 {
			t.Errorf("%s: a menu icon in %v on %v is %.2f:1, want 3:1", name, ic.Color, menu, r)
		}
	}
}

// A chip with the keyboard brightens its cross as the pointer does, on every frame of the ring's arrival.
func TestAChipsCrossBrightensWithTheKeyboard(t *testing.T) {
	chip := NewChip("", "Anna Berg")
	w, run := stageLook(t, &frame{child: topRow(chip), size: geom.Sz(400, 40)}, Dark(), 1)
	run(2)
	cross := func() color.NRGBA { return iconMask(t, w.Offscreen().Ops(), icon.X).Color }
	rest := cross()
	w.Input(input.KeyPress{Key: input.KeyTab})
	was := rest.A
	for f := range 60 {
		run(1)
		if a := cross().A; a < was {
			t.Fatalf("frame %d: the cross dimmed from %d to %d as the ring came", f, was, a)
		}
		was = cross().A
	}
	if got := cross(); got != Ink.Default() {
		t.Fatalf("with the keyboard the cross is %v, want the chip's whole ink %v", got, Ink.Default())
	}
}
