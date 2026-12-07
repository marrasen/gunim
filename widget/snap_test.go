package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
	"github.com/marrasen/gunim/theme"
)

// labelBaseline is the row the window's last frame drew the label's
// baseline on, as the renderer rounds it, and the row its button's top
// was drawn on.
func labelBaseline(t *testing.T, ops []paint.Op, label string) float32 {
	t.Helper()
	for _, op := range ops {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) == len([]rune(label)) {
			return paint.Round(tx.Transform.Apply(tx.Glyphs[0].At).Y)
		}
	}
	t.Fatalf("the frame drew no %q", label)
	return 0
}

// A button centred in a bar with an odd number of pixels to spare is laid
// out on a half pixel. Chrome draws the button's box on the whole pixel
// nearest, and its label's baseline on the row nearest where it lies in
// that box. So does gunim, for bars of odd and even heights. The button
// is the HTML mockup's: Inter at 13 px, 32 px tall.
func TestAButtonsLabelSitsWhereChromePutsIt(t *testing.T) {
	const label = "Save changes"
	b := NewButton(label)
	col := Column(b)
	col.Justify = JustifyCenter
	fr := &frame{child: col, size: geom.Sz(300, 60)}
	w, run := stage(t, fr)
	u := stageUI(t, w, run)
	do(t, w, func(u *gunim.UI) {
		u.UseTheme(theme.Make("mockup", theme.Set(Font, text.Inter(false)), theme.Set(TextSize, 13),
			theme.Set(ButtonHeight, 32)))
	})
	run(240)
	r, _ := u.Bounds(b)
	bh := r.Size().H
	if bh != 32 {
		t.Fatalf("the button is %v tall, want the mockup's 32", bh)
	}
	// Where the label lies in its box, from a bar that leaves the box on a
	// whole pixel.
	fr.size.H = bh + 20
	u.Invalidate()
	run(2)
	r, _ = u.Bounds(b)
	if r.Min.Y != 10 {
		t.Fatalf("a %v tall button in a bar %v tall stands at %v", bh, fr.size.H, r.Min.Y)
	}
	var in float32
	for _, op := range w.Offscreen().Ops() {
		if tx, ok := op.(*paint.TextOp); ok && len(tx.Glyphs) == len([]rune(label)) {
			in = tx.Transform.Apply(tx.Glyphs[0].At).Y - 10
		}
	}
	apart := false
	for h := bh + 1; h <= bh+8; h++ {
		fr.size.H = h
		u.Invalidate()
		run(2)
		top := (h - bh) / 2
		chrome := paint.Round(paint.Round(top) + in)
		if paint.Round(top+in) != chrome {
			apart = true
		}
		got := labelBaseline(t, w.Offscreen().Ops(), label)
		r, _ := u.Bounds(b)
		if r.Min.Y != paint.Round(top) || got != chrome {
			t.Errorf("in a bar %v tall: the button is drawn at y %v and its label's baseline on row %v, want %v and row %v, as Chrome",
				h, r.Min.Y, got, paint.Round(top), chrome)
		}
	}
	if !apart {
		t.Fatalf("the label lies %v down its box, which rounds alike from a half pixel: the test tells nothing", in)
	}
}
