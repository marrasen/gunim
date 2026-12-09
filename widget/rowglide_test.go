package widget

import (
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// paintRowOps paints one row's states with PaintRow and returns the ops.
func paintRowOps(band geom.Rect, l RowLook, th *theme.Live) []paint.Op {
	var p paint.Painter
	PaintRow(&p, band, l, th)
	return p.Ops()
}

// PaintRow draws a row as the views of rows do: the hover, the selection, the cursor's ring and the bar, one quad
// each, in the row tokens' inks through RowInk, each faded by its strength.
func TestPaintRowDrawsTheRowTokens(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
	}{{"dark", Dark()}, {"light", Light()}} {
		th := theme.NewLive(c.th)
		band := RowBand(300, 20, 28, th)
		if in := RowInset.Get(th); band != geom.Rc(in, 20, 300-2*in, 28) {
			t.Fatalf("%s: the band is %v, want RowInset in from the sides", c.name, band)
		}
		if ops := paintRowOps(band, RowLook{}, th); len(ops) != 0 {
			t.Fatalf("%s: a row with no state drew %d ops, want none", c.name, len(ops))
		}
		ops := rrects(paintRowOps(band, RowLook{Hover: 1, Select: 1, Focus: 1, Cursor: 1, Bar: 1}, th))
		if len(ops) != 4 {
			t.Fatalf("%s: a row in every state drew %d quads, want 4", c.name, len(ops))
		}
		radius := RowRadius.Get(th)
		hover, sel, ring, bar := ops[0], ops[1], ops[2], ops[3]
		if hover.Fill.Solid != RowInk(RowHover, th) || hover.Rect != band || hover.Radius != radius {
			t.Fatalf("%s: the hover is %v in %v, want RowHover's ink in the band", c.name, hover.Fill.Solid, hover.Rect)
		}
		if sel.Fill.Solid != RowInk(RowSelect, th) {
			t.Fatalf("%s: the selection with the keyboard is %v, want RowSelect's ink", c.name, sel.Fill.Solid)
		}
		if ring.Stroke.Color != RowInk(RowCursor, th) || ring.Stroke.Width != FocusWidth.Get(th) {
			t.Fatalf("%s: the cursor's ring is %v, %v wide, want RowCursor's ink FocusWidth wide", c.name,
				ring.Stroke.Color, ring.Stroke.Width)
		}
		if bar.Fill.Solid != Accent.Get(th) || bar.Rect.Size() != geom.Sz(RowMarkWidth.Get(th), RowMark.Get(th)) ||
			bar.Rect.Min.X != band.Min.X || bar.Rect.Min.Y+bar.Rect.Size().H/2 != band.Min.Y+band.Size().H/2 {
			t.Fatalf("%s: the bar is %v at %v, want the accent RowMark tall at the middle of the band's left side",
				c.name, bar.Fill.Solid, bar.Rect)
		}
		// Without the keyboard the selection is the quiet grey, and each state fades by its strength. The selection
		// carries the mark, which grows from the middle as it fades in.
		ops = rrects(paintRowOps(band, RowLook{Select: 0.5}, th))
		if want := paint.Faded(RowInk(RowSelectIdle, th), 0.5); len(ops) != 2 || ops[0].Fill.Solid != want {
			t.Fatalf("%s: half selected without the keyboard drew %v, want %v and the mark", c.name, ops, want)
		}
		if mark := ops[1]; mark.Fill.Solid != paint.Faded(RowInk(RowMarkInk, th), 0.5) ||
			mark.Rect.Size() != geom.Sz(RowMarkWidth.Get(th), RowMark.Get(th)/2) {
			t.Fatalf("%s: half selected, the mark is %v in %v, want the mark's ink at half, half as tall", c.name,
				mark.Fill.Solid, mark.Rect)
		}
	}
}

// A row's own fills take the place of the row tokens where a theme sets them, and the row tokens where it leaves
// them.
func TestPaintRowTakesAFillOfItsOwn(t *testing.T) {
	own := color.NRGBA{R: 0x40, G: 0x80, B: 0x40, A: 0xff}
	look := RowLook{Hover: 1, Select: 1, HoverFill: TreeHover, SelectFill: TableMark}
	ops := rrects(paintRowOps(geom.Rc(0, 0, 100, 20), look, theme.NewLive(Dark().With(theme.Set(TableMark, own)))))
	if len(ops) != 3 || ops[0].Fill.Solid != RowInk(RowHover, theme.NewLive(Dark())) || ops[1].Fill.Solid != own {
		t.Fatalf("the fills are %v, want the row's hover and the theme's own selection %v", ops, own)
	}
}

// stepGlide steps g by a frame at 60 Hz.
func stepGlide(g *RowGlide) bool { return g.Step(time.Second / 60) }

// The band shows at once on its first row, glides to a new row from where it is drawn, keeps to its row as the row
// moves, and fades out and back in where a pick finds it hidden. Checked at every frame.
func TestARowGlideGlidesToTheRowPicked(t *testing.T) {
	th := theme.NewLive(Dark())
	g := NewRowGlide()
	g.Pick(0, 0, 28, th)
	if top, h := g.Place(); top != 0 || h != 28 || g.Shown() != 1 {
		t.Fatalf("the first pick put the band at %v, %v tall, shown %v; want on row 0 at once", top, h, g.Shown())
	}
	// To a row lower down and taller: every frame on the way, between the two, past them by no more than Quick's
	// small overshoot, and no step a jump.
	g.Pick(3, 90, 40, th)
	last := float32(0)
	for frame := 0; ; frame++ {
		top, h := g.Place()
		if top < 0 || top > 92 || h < 28 || h > 41 || top-last > 30 {
			t.Fatalf("frame %d: the band is at %v, %v tall, from %v; want from 0 toward 90 and from 28 toward 40",
				frame, top, h, last)
		}
		if frame == 0 && top != 0 {
			t.Fatalf("the band jumped to %v as the pick changed, want it to start where it was drawn", top)
		}
		last = top
		if !stepGlide(g) {
			break
		}
		g.Pick(3, 90, 40, th)
		if frame > 120 {
			t.Fatal("the glide never settled")
		}
	}
	if top, h := g.Place(); top != 90 || h != 40 || g.Gliding() {
		t.Fatalf("settled, the band is at %v, %v tall, want on row 3 at 90, 40 tall", top, h)
	}
	// Its row moves, as a row above opens: the band keeps to it on the same frame.
	g.Pick(3, 130, 40, th)
	if top, _ := g.Place(); top != 130 || g.Gliding() {
		t.Fatalf("the picked row moved to 130 and the band is at %v, gliding %v; want with it at once", top, g.Gliding())
	}
	// Picked again part way through a glide, it turns from where it is drawn.
	g.Pick(5, 200, 40, th)
	for range 4 {
		stepGlide(g)
		g.Pick(5, 200, 40, th)
	}
	mid, _ := g.Place()
	g.Pick(1, 30, 40, th)
	if top, _ := g.Place(); top != mid {
		t.Fatalf("picked again mid-glide, the band moved from %v to %v at once, want it to turn where it was", mid, top)
	}
	// Dropped, it fades where it stands; picked while gone, it shows on the new row at once.
	g.Drop(th)
	for range 60 {
		stepGlide(g)
	}
	if g.Shown() != 0 {
		t.Fatalf("dropped, the band still shows at %v", g.Shown())
	}
	g.Pick(9, 400, 28, th)
	if top, _ := g.Place(); top != 400 {
		t.Fatalf("picked while hidden, the band is at %v, want at the row at 400 at once", top)
	}
	for frame := 0; stepGlide(g); frame++ {
		g.Pick(9, 400, 28, th)
		if top, _ := g.Place(); top != 400 {
			t.Fatalf("frame %d: fading in, the band moved to %v", frame, top)
		}
	}
	// Snap has the next pick land at once.
	g.Snap()
	g.Pick(2, 50, 28, th)
	if top, _ := g.Place(); top != 50 || g.Gliding() {
		t.Fatalf("after Snap the pick put the band at %v, gliding %v; want at 50 at once", top, g.Gliding())
	}
}

// A band set before its first layout, dropped, shows nothing and fades in on its first pick after that.
func TestARowGlideDroppedFirstFadesIn(t *testing.T) {
	th := theme.NewLive(Dark())
	g := NewRowGlide()
	g.Drop(th)
	if g.Shown() != 0 {
		t.Fatalf("dropped first, the band shows at %v", g.Shown())
	}
	g.Pick("a", 10, 28, th)
	stepGlide(g)
	if v := g.Shown(); v <= 0 || v >= 1 {
		t.Fatalf("a frame after its first pick the band shows at %v, want fading in", v)
	}
	var p paint.Painter
	g.Paint(&p, 200, -10, RowLook{Select: 1, Focus: 1}, th)
	ops := rrects(p.Ops())
	if len(ops) != 2 || ops[0].Rect != RowBand(200, 0, 28, th) {
		t.Fatalf("the band drew %v, want one fill at its row, moved up by the scroll, and its mark", ops)
	}
	if want := paint.Faded(RowInk(RowSelect, th), g.Shown()); ops[0].Fill.Solid != want {
		t.Fatalf("the band's fill is %v, want the selection faded by how far it shows, %v", ops[0].Fill.Solid, want)
	}
}

// Snap mid-glide leaves the band where it is drawn, and the next pick puts it on its row at once.
func TestARowGlideSnapsOnlyAtTheNextPick(t *testing.T) {
	th := theme.NewLive(Dark())
	g := NewRowGlide()
	g.Pick(0, 0, 28, th)
	g.Pick(1, 100, 28, th)
	for range 3 {
		stepGlide(g)
	}
	mid, _ := g.Place()
	g.Snap()
	if top, _ := g.Place(); top != mid {
		t.Fatalf("Snap moved the band from %v to %v, want it where it was drawn", mid, top)
	}
	g.Pick(4, 300, 28, th)
	if top, _ := g.Place(); top != 300 || g.Gliding() {
		t.Fatalf("the pick after Snap put the band at %v, gliding %v; want at 300 at once", top, g.Gliding())
	}
}

// A band with no height, as a row closing to nothing, draws nothing: no empty fill and no ring turned inside out. A
// band shorter than the ring is wide draws its fills and no ring.
func TestPaintRowSkipsABandWithNoRoom(t *testing.T) {
	th := theme.NewLive(Dark())
	all := RowLook{Hover: 1, Select: 1, Focus: 1, Cursor: 1, Bar: 1}
	if ops := paintRowOps(geom.Rc(4, 10, 200, 0), all, th); len(ops) != 0 {
		t.Fatalf("a band with no height drew %d ops, want none", len(ops))
	}
	thin := geom.Rc(4, 10, 200, FocusWidth.Get(th)/2)
	for _, r := range rrects(paintRowOps(thin, all, th)) {
		if r.Stroke.Width > 0 {
			t.Fatalf("a band %v tall drew a ring in %v", thin.Size().H, r.Rect)
		}
		if r.Rect.Max.Y < r.Rect.Min.Y || r.Rect.Max.X < r.Rect.Min.X {
			t.Fatalf("a band %v tall drew a rectangle turned inside out, %v", thin.Size().H, r.Rect)
		}
	}
}
