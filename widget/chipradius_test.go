package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A chip is a pill by default, as before; a theme's chip.radius squares its corners, and its press ring follows, and
// a radius past half its height still makes a pill.
func TestAChipsCornersFollowTheTheme(t *testing.T) {
	for _, c := range []struct {
		radius float32
		want   func(h float32) float32
	}{
		{-1, func(h float32) float32 { return h / 2 }},
		{8, func(float32) float32 { return 8 }},
		{500, func(h float32) float32 { return h / 2 }},
	} {
		th := Light()
		if c.radius >= 0 {
			th = th.With(theme.Set(ChipRadius, c.radius))
		}
		live := theme.NewLive(th)
		ch := NewChip("", "Field notes")
		ch.OnClick = func(*gunim.UI) gunim.Intent { return nil }
		size := ch.Layout(gunim.Loose(geom.Sz(300, 100)), gunim.Frame{Scale: 1, Theme: live}, gunim.Children{})
		ch.ring.Jump(1)
		ops := paintedIn(ch, size, live)
		var fill *paint.RRectOp
		for _, op := range ops {
			if o, ok := op.(*paint.RRectOp); ok && o.Fill.Solid == ChipFill.Get(live) {
				fill = o
			}
		}
		if fill == nil {
			t.Fatalf("radius %v: the chip draws no fill", c.radius)
		}
		if want := c.want(size.H); fill.Radius != want {
			t.Fatalf("radius %v: the chip %v high has corners %v, want %v", c.radius, size.H, fill.Radius, want)
		}
		ring := float32(-1)
		for _, op := range ops {
			if o, ok := op.(*paint.RRectOp); ok && o.Stroke.Width == FocusWidth.Get(live) && o.Fill == (paint.Fill{}) {
				ring = o.Radius
			}
		}
		if FocusRings(ops, live) != 1 || ring < fill.Radius {
			t.Fatalf("radius %v: the ring's corners are %v round the chip's %v", c.radius, ring, fill.Radius)
		}
	}
}
