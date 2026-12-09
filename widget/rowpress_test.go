package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/anim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// RowLook's Press lights a row deeper than its hover, in RowPress, made from Ink at 12% where a theme leaves it
// unset. The hover and the press are one quad, which glides from the one fill to the other.
func TestARowsPressIsADeeperHoverInOneQuad(t *testing.T) {
	ink := color.NRGBA{R: 0x20, G: 0x24, B: 0x30, A: 0xff}
	paper := theme.NewLive(theme.Make("paper", theme.Set(Ink, ink)))
	band := geom.Rc(4, 0, 200, 28)
	for _, c := range []struct {
		name string
		th   *theme.Live
		want color.NRGBA
	}{
		{"the dark theme", theme.NewLive(Dark()), RowPress.Default()},
		{"a theme that sets only its ink", paper, alpha(ink, 0x1f)},
	} {
		if got := RowInk(RowPress, c.th); got != c.want {
			t.Errorf("in %s RowInk(RowPress) is %v, want %v", c.name, got, c.want)
		}
		hover := RowInk(RowHover, c.th)
		for _, l := range []RowLook{{Press: 1}, {Hover: 1, Press: 1}, {Hover: 1, Press: 0.5}, {Hover: 1}, {Press: 0.3}} {
			var p paint.Painter
			PaintRow(&p, band, l, c.th)
			ops := rrects(p.Ops())
			want := anim.MixColor(paint.Faded(hover, l.Hover), c.want, l.Press)
			if len(ops) != 1 || ops[0].Fill.Solid != want {
				t.Errorf("in %s %+v draws %v, want one quad in %v", c.name, l, ops, want)
			}
		}
	}
}

// A tree acts on a row as it is let go, so a held row lights deeper than its hover: on every frame of a press it
// glides up to the press's light and never down, and after the release it glides back, never up, to the hover.
func TestATreeRowLightsWhileItIsHeld(t *testing.T) {
	w, tr, run, _ := newTreeStage(t)
	h := TreeRowHeight.Default()
	at := geom.Pt(50, h*1.5)
	w.Input(input.PointerMove{Pos: at})
	run(30)
	b := heldRow(t, tr, "b")
	if b.press.at() != 0 || b.hot.at() < 0.99 {
		t.Fatalf("b under the pointer shows a press of %v and a hover of %v, want 0 and 1", b.press.at(), b.hot.at())
	}
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	last := float32(0)
	for f := range 30 {
		run(1)
		v := b.press.at()
		if v < last || v-last > 0.6 {
			t.Fatalf("frame %d of the press: the light went from %v to %v", f, last, v)
		}
		last = v
	}
	if last < 0.99 {
		t.Fatalf("a held row shows a press of %v, want 1", last)
	}
	var p paint.Painter
	th := theme.NewLive(Dark())
	b.Paint(&p, gunim.Frame{Scale: 1, Theme: th}, geom.Sz(300, h), gunim.Children{})
	if ops := rrects(p.Ops()); len(ops) == 0 || ops[0].Fill.Solid != RowInk(RowPress, th) {
		t.Fatalf("the held row paints its band with %v, want one quad in %v", ops, RowInk(RowPress, th))
	}
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Time: time.Now()})
	for f := range 40 {
		run(1)
		v := b.press.at()
		if v > last || last-v > 0.6 {
			t.Fatalf("frame %d after the release: the light went from %v to %v", f, last, v)
		}
		last = v
	}
	if last > 0.01 || b.hot.at() < 0.99 {
		t.Fatalf("let go, b shows a press of %v and a hover of %v, want 0 and 1", last, b.hot.at())
	}
}

// A finger's tap on a tree's row lights it, though a finger has no hover, and the light goes after the tap.
func TestAFingersTapLightsATreeRow(t *testing.T) {
	w, tr, run, _ := newTreeStage(t)
	h := TreeRowHeight.Default()
	at := geom.Pt(50, h*1.5)
	b := heldRow(t, tr, "b")
	w.Input(input.PointerDown{Pos: at, Button: input.ButtonPrimary, Clicks: 1, Touch: true, Time: time.Now()})
	run(12)
	held := b.press.at()
	w.Input(input.PointerUp{Pos: at, Button: input.ButtonPrimary, Touch: true, Time: time.Now()})
	run(40)
	if held < 0.99 || b.press.at() > 0.01 {
		t.Fatalf("a finger's tap lit b to %v while held and left %v after, want 1 and 0", held, b.press.at())
	}
}

// heldRow is the row of tr built for k.
func heldRow(t *testing.T, tr *Tree, k Key) *treeRow {
	t.Helper()
	r := treeRowOf(tr, k)
	if r == nil {
		t.Fatalf("the tree built no row for %q", k)
	}
	return r
}
