package widget

import (
	"image/color"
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

// laneColours are six swatches, as a band's lanes, the last unnamed.
func laneColours() []Swatch {
	return []Swatch{
		{Color: color.NRGBA{R: 0xf2, G: 0x6d, B: 0x5b, A: 0xff}, Name: "Coral"},
		{Color: color.NRGBA{R: 0xf5, G: 0xb9, B: 0x42, A: 0xff}, Name: "Amber"},
		{Color: color.NRGBA{R: 0x6c, G: 0xc6, B: 0x6e, A: 0xff}, Name: "Leaf"},
		{Color: color.NRGBA{R: 0x4f, G: 0xa3, B: 0xf7, A: 0xff}, Name: "Sky"},
		{Color: color.NRGBA{R: 0xa9, G: 0x7c, B: 0xf2, A: 0xff}, Name: "Violet"},
		{Color: color.NRGBA{R: 0x16, G: 0x18, B: 0x1e, A: 0xff}},
	}
}

type swatchChosen struct{ I int }

// stageSwatches mounts s at the top left of a 500 by 300 window, and returns the window, its UI and a function that
// runs frames.
func stageSwatches(t *testing.T, s *SwatchRow) (*gunim.Window, *gunim.UI, func(int)) {
	t.Helper()
	w, run := stage(t, &frame{child: Column(s), size: geom.Sz(500, 300)})
	u := stageUI(t, w, run)
	run(2)
	return w, u, run
}

// centre is swatch i's middle.
func (s *SwatchRow) centre(i int) geom.Point { return s.cellOf(i).Center() }

// A click chooses a swatch and tells the app once. On every frame after, the new ring springs in from nothing, the
// old fades and never comes back, the focus ring glides toward the new swatch, and the name changes.
func TestASwatchRowChoosesByClickAndTheRingSpringsIn(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.OnChange = func(i int, _ *gunim.UI) gunim.Intent { return swatchChosen{i} }
	w, _, run := stageSwatches(t, s)
	if s.ringOf(0) != 1 || s.name.Text != "Coral" {
		t.Fatalf("at first the first ring is at %v and the name %q; want 1, Coral", s.ringOf(0), s.name.Text)
	}
	at := s.centre(3)
	click(w, at.X, at.Y)
	run(1)
	if got := sent(w); s.Selected() != 3 || len(got) != 1 || got[0] != (swatchChosen{3}) {
		t.Fatalf("a click on the fourth swatch chose %d and sent %v", s.Selected(), got)
	}
	if s.name.Text != "Sky" {
		t.Fatalf("the name says %q; want Sky", s.name.Text)
	}
	target := s.cellOf(3).Min.X
	lastOff, lastX := s.ringOf(0), s.ringX.Value()
	for frame := range 60 {
		run(1)
		off, x := s.ringOf(0), s.ringX.Value()
		if off > lastOff+0.001 {
			t.Fatalf("frame %d: the old ring came back from %v to %v", frame, lastOff, off)
		}
		if x < lastX-0.5 && lastX < target || x > target*1.1 {
			t.Fatalf("frame %d: the focus ring went from %v to %v on its way to %v", frame, lastX, x, target)
		}
		lastOff, lastX = off, x
	}
	if s.ringOf(3) < 0.99 || s.ringOf(0) > 0.01 || s.ringX.Value() != target {
		t.Fatalf("settled, the new ring is at %v, the old at %v, the focus ring at %v", s.ringOf(3), s.ringOf(0),
			s.ringX.Value())
	}
}

// The arrows choose the swatch before or after, Home and End the ends, and the ends stop the arrows.
func TestTheKeysChooseASwatch(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.OnChange = func(i int, _ *gunim.UI) gunim.Intent { return swatchChosen{i} }
	w, u, run := stageSwatches(t, s)
	u.Focus(s)
	for _, step := range []struct {
		k    input.Key
		want int
	}{
		{input.KeyLeft, 0}, {input.KeyRight, 1}, {input.KeyDown, 2}, {input.KeyUp, 1}, {input.KeyEnd, 5},
		{input.KeyRight, 5}, {input.KeyHome, 0},
	} {
		w.Input(input.KeyPress{Key: step.k})
		run(1)
		if s.Selected() != step.want {
			t.Fatalf("%v chose %d; want %d", step.k, s.Selected(), step.want)
		}
	}
	if got := sent(w); len(got) != 5 {
		t.Fatalf("the keys sent %v; want one intent for each change, 5", got)
	}
}

// A swatch chosen before the row is first laid out shows ringed on its first frame, with no glide.
func TestASwatchChosenBeforeTheFirstLayoutShowsAtOnce(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.SetSelected(4, nil)
	_, _, _ = stageSwatches(t, s)
	if s.ringOf(4) != 1 || s.ringOf(0) != 0 || s.ringX.Value() != s.cellOf(4).Min.X || s.name.Text != "Violet" {
		t.Fatalf("the ring is at %v round the chosen, %v round the first, the focus ring at %v; want it there at once",
			s.ringOf(4), s.ringOf(0), s.ringX.Value())
	}
}

// A screen reader hears a group of radio buttons named by their swatches, an unnamed one by its colour in hex, the
// chosen one checked; pressing one chooses it.
func TestASwatchRowReadsAsRadioButtons(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.Label = "Your colour"
	_, u, run := stageSwatches(t, s)
	info := s.Access()
	if info.Role != access.RoleGroup || info.Name != "Your colour" || len(info.Parts) != 6 || info.Active != 1 {
		t.Fatalf("a screen reader hears %+v", info)
	}
	if p := info.Parts[0]; p.Role != access.RoleRadioButton || p.Name != "Coral" || !p.State.Has(access.StateChecked) {
		t.Fatalf("the first swatch reads as %+v", p)
	}
	if p := info.Parts[5]; p.Name != "#16181E" || p.State.Has(access.StateChecked) {
		t.Fatalf("the unnamed swatch reads as %+v", p)
	}
	if !s.AccessAct(access.Request{Part: 2, Action: access.ActionPress}, u) || s.Selected() != 2 {
		t.Fatalf("a screen reader's press chose %d", s.Selected())
	}
	run(1)
	s.Disabled = true
	run(30)
	if s.AccessAct(access.Request{Part: 1, Action: access.ActionPress}, u) || s.Selected() != 2 {
		t.Fatal("a disabled row took a screen reader's press")
	}
	if !s.Access().State.Has(access.StateDisabled) {
		t.Fatal("a disabled row reads as enabled")
	}
}

// A disabled row takes no click.
func TestADisabledSwatchRowTakesNoClick(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.Disabled = true
	w, _, run := stageSwatches(t, s)
	at := s.centre(2)
	click(w, at.X, at.Y)
	run(1)
	if s.Selected() != 0 || len(sent(w)) != 0 {
		t.Fatalf("a click on a disabled row chose %d", s.Selected())
	}
}

// A swatch of the ground's own colour still shows its round: its edge reads at 3:1 or more on the ground, and so does
// the ring round the chosen one, in the dark, the light and the contrast themes. A bright swatch keeps the quiet edge.
func TestASwatchOfTheGroundsColourShowsItsRound(t *testing.T) {
	themes := map[string]theme.Theme{"dark": Dark(), "light": Light()}
	for name, th := range contrastThemes() {
		themes[name] = th
	}
	for name, th := range themes {
		live := theme.NewLive(th)
		ground := Background.Get(live)
		edge := swatchEdge(ground, ground, live)
		if r := paint.ContrastRatio(onGround(edge.Color, ground), ground); r < 3 {
			t.Errorf("%s: a swatch of the ground's colour has an edge at %.2f:1 on it; want 3:1", name, r)
		}
		if r := paint.ContrastRatio(onGround(SwatchRing.Get(live), ground), ground); r < 3 {
			t.Errorf("%s: the chosen swatch's ring reads at %.2f:1 on the ground; want 3:1", name, r)
		}
		bright := color.NRGBA{R: 0xf5, G: 0xb9, B: 0x42, A: 0xff}
		if name == "dark" && swatchEdge(bright, ground, live).Color != pickEdgeOf(live).Color {
			t.Errorf("%s: a bright swatch on the dark ground has a strong edge; want the quiet one", name)
		}
	}
}

// The row draws inside its box, a few quads a swatch, and too narrow it wraps onto more lines with the name after
// the last swatch or under them.
func TestASwatchRowDrawsInsideItsBoxAndWraps(t *testing.T) {
	for _, width := range []float32{500, 120, 70} {
		s := NewSwatchRow(laneColours()...)
		s.SetSelected(1, nil)
		w, run := stage(t, &frame{child: Column(NewSized(s, width, 0)), size: geom.Sz(500, 300)})
		u := stageUI(t, w, run)
		u.Focus(s)
		w.Input(input.KeyPress{Key: input.KeyTab, Mods: input.ModShift})
		w.Input(input.KeyPress{Key: input.KeyTab})
		w.Input(input.PointerMove{Pos: s.centre(2), Time: time.Now()})
		run(30)
		r, _ := u.Bounds(s)
		box := r.Size()
		if box.W > width+0.5 {
			t.Fatalf("%v wide, the row took %v", width, box.W)
		}
		ops := painted(s, box)
		if sp := spills(ops, box, 3+FocusGap.Default()+FocusWidth.Default()); len(sp) > 0 {
			t.Fatalf("%v wide, the row drew outside its box: %v", width, sp)
		}
		var quads int
		for _, op := range ops {
			if _, ok := op.(*paint.RRectOp); ok {
				quads++
			}
		}
		if quads > 6+3 {
			t.Fatalf("%v wide, the row drew %d rounded rectangles for 6 swatches; want a swatch, a light and two rings", width, quads)
		}
		if width < 200 && s.perLine >= 6 {
			t.Fatalf("%v wide, the row laid %d swatches on a line", width, s.perLine)
		}
	}
}

// SetItems keeps the chosen swatch's place, inside the new swatches, and the name follows.
func TestSetItemsKeepsTheChosenSwatchInside(t *testing.T) {
	s := NewSwatchRow(laneColours()...)
	s.SetSelected(4, nil)
	_, u, run := stageSwatches(t, s)
	s.SetItems(laneColours()[:2], u)
	run(30)
	if s.Selected() != 1 || s.name.Text != "Amber" {
		t.Fatalf("with two swatches left, the chosen is %d, named %q; want the last, Amber", s.Selected(), s.name.Text)
	}
}

// SetItems keeps the chosen swatch chosen by its key as the swatches move, by its Key where set, else its name, else
// its colour, and its ring glides to its new place on every frame, with no jump.
func TestSetItemsKeepsTheChosenSwatchByKey(t *testing.T) {
	for _, by := range []string{"key", "name", "colour"} {
		t.Run(by, func(t *testing.T) {
			items := laneColours()
			for i := range items {
				if by == "key" {
					items[i].Key = Key(rune('a' + i))
				}
			}
			chosen := 3
			if by == "colour" {
				chosen = 5
			}
			s := NewSwatchRow(items...)
			s.SetSelected(chosen, nil)
			_, u, run := stageSwatches(t, s)
			from := s.cellOf(chosen).Min.X
			moved := slices.Clone(items)
			slices.Reverse(moved)
			if by == "key" {
				moved[len(moved)-1-chosen].Name = "Himmel"
			}
			s.SetItems(moved, u)
			want := len(moved) - 1 - chosen
			if s.Selected() != want {
				t.Fatalf("the chosen swatch moved to %d, and the row chose %d", want, s.Selected())
			}
			to := s.cellOf(want).Min.X
			prev := from
			for frame := range 60 {
				run(1)
				x := s.ringX.Value()
				if frame == 0 && x == to {
					t.Fatalf("the ring jumped from %v to %v", from, to)
				}
				if (x-prev)*(to-from) < -0.01 && (prev-to)*(to-from) < 0 {
					t.Fatalf("frame %d: the ring went back from %v to %v on its way from %v to %v", frame, prev, x, from,
						to)
				}
				prev = x
			}
			if prev != to {
				t.Fatalf("the ring came to %v; want %v", prev, to)
			}
		})
	}
}

// BenchmarkSwatchRowFrame lays out and paints a row of 100 000 swatches in a window that shows a few of them.
func BenchmarkSwatchRowFrame(b *testing.B) {
	items := make([]Swatch, 100_000)
	for i := range items {
		items[i] = Swatch{Color: color.NRGBA{R: uint8(i), G: uint8(i >> 8), B: 0x80, A: 0xff}}
	}
	s := NewSwatchRow(items...)
	w := gunimtest.New(b, geom.Sz(500, 300), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "stage", func(struct{}) gunim.Node { return NewScroll(s) }, nil)
	if err := w.Client().Mount(gunim.Root, "stage", "stage", nil); err != nil {
		b.Fatal(err)
	}
	w.Frame(time.Second / 60)
	b.ResetTimer()
	for i := range b.N {
		w.Input(input.PointerMove{Pos: geom.Pt(float32(10+i%400), 20), Time: time.Now()})
		w.Frame(time.Second / 60)
	}
}
