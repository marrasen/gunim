package widget

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// onDevice reports whether v, in logical pixels, falls on a whole device pixel at scale.
func onDevice(v, scale float32) bool {
	d := float64(v * scale)
	return math.Abs(d-math.Round(d)) < 1e-3
}

// photoGrid returns a grid of n square tiles, four to a line, with the gap and the padding given.
func photoGrid(n int, gap, pad theme.Token[float32]) *TileGrid {
	g := NewTileGrid(geom.Sz(1, 1))
	g.PerRow, g.Gap, g.Padding = 4, gap, pad
	g.n = n
	return g
}

// Four tiles to a line fill the width exactly at any width and scale: each column's edges on device pixels, the
// first at the padding, the last ending at the padding with no seam, each next to the one before past the gap, the
// widths no more than a device pixel apart, the tiles square to within a device pixel, and the rows a tile and a
// gap apart on device pixels.
func TestTilesPerRowFillTheWidthOnDevicePixels(t *testing.T) {
	live := theme.NewLive(Dark())
	for _, scale := range []float32{1, 2, 2.625, 3.5} {
		for _, px := range []float32{1080, 1079, 1441, 721} {
			for _, gp := range [][2]theme.Token[float32]{{theme.Fixed[float32](0), theme.Fixed[float32](0)},
				{theme.Fixed[float32](2), theme.Fixed[float32](0)}, {{}, {}}} {
				w := px / scale
				g := photoGrid(100, gp[0], gp[1])
				g.Layout(gunim.Tight(geom.Sz(w, 800)), gunim.Frame{Scale: scale, Theme: live}, gunim.Children{})
				gap, pad := g.lay.gap, g.lay.pad
				what := func() string {
					return "at " + ftoa(scale) + "x, " + ftoa(px) + " px, gap " + ftoa(gap) + ", padding " + ftoa(pad)
				}
				if g.Columns() != 4 {
					t.Fatalf("%s: %d columns, want 4", what(), g.Columns())
				}
				if !onDevice(gap, scale) || !onDevice(pad, scale) {
					t.Fatalf("%s: the gap or the padding is off device pixels", what())
				}
				least, most := float32(math.MaxFloat32), float32(0)
				for c := range 4 {
					r := g.target(c)
					if !onDevice(r.Min.X, scale) || !onDevice(r.Max.X, scale) || !onDevice(r.Min.Y, scale) ||
						!onDevice(r.Max.Y, scale) {
						t.Fatalf("%s: tile %d at %v is off device pixels", what(), c, r)
					}
					switch c {
					case 0:
						if r.Min.X != pad {
							t.Fatalf("%s: the first tile starts at %v, want the padding", what(), r.Min.X)
						}
					default:
						if prev := g.target(c - 1); math.Abs(float64(r.Min.X-prev.Max.X-gap)) > 1e-3 {
							t.Fatalf("%s: tile %d starts %v past tile %d, want the gap", what(), c, r.Min.X-prev.Max.X, c-1)
						}
					}
					if c == 3 && math.Abs(float64(w-pad-r.Max.X)) > 1e-3 {
						t.Fatalf("%s: the last tile ends %v before the edge, want the padding", what(), w-r.Max.X)
					}
					if d := r.Size().W - r.Size().H; math.Abs(float64(d)) > 1/float64(scale)+1e-3 {
						t.Fatalf("%s: tile %d is %v, want it square to a device pixel", what(), c, r.Size())
					}
					least, most = min(least, r.Size().W), max(most, r.Size().W)
				}
				if most-least > 1/scale+1e-3 {
					t.Fatalf("%s: the tiles are %v to %v wide, want them a device pixel apart at most", what(), least, most)
				}
				if d := g.target(4).Min.Y - g.target(0).Min.Y; d != g.target(0).Size().H+gap || !onDevice(d, scale) {
					t.Fatalf("%s: the rows are %v apart, want a tile and a gap on device pixels", what(), d)
				}
			}
		}
	}
}

// ftoa writes v for a test's message.
func ftoa(v float32) string { return strconv.FormatFloat(float64(v), 'g', -1, 32) }

// A grid's own gap and padding win over the theme's, 0 among them, and unset they are the theme's.
func TestAGridsOwnGapAndPaddingAreToldFromUnset(t *testing.T) {
	live := theme.NewLive(Dark())
	f := gunim.Frame{Scale: 1, Theme: live}
	for _, c := range []struct {
		gap, pad         theme.Token[float32]
		wantGap, wantPad float32
	}{
		{theme.Token[float32]{}, theme.Token[float32]{}, TileGap.Get(live), TilePadding.Get(live)},
		{theme.Fixed[float32](0), theme.Fixed[float32](0), 0, 0},
		{theme.Fixed[float32](2), theme.Token[float32]{}, 2, TilePadding.Get(live)},
	} {
		for _, perRow := range []int{0, 4} {
			g := photoGrid(20, c.gap, c.pad)
			g.Size, g.PerRow = geom.Sz(80, 80), perRow
			g.Layout(gunim.Tight(geom.Sz(400, 600)), f, gunim.Children{})
			a, b := g.target(0), g.target(1)
			if got := b.Min.X - a.Max.X; got != c.wantGap {
				t.Fatalf("%d to a row, gap %q: the tiles are %v apart, want %v", perRow, c.gap.Key(), got, c.wantGap)
			}
			if perRow > 0 && (a.Min.X != c.wantPad || a.Min.Y != c.wantPad) {
				t.Fatalf("padding %q: the first tile is at %v, want %v in", c.pad.Key(), a.Min, c.wantPad)
			}
			// A press in the gap finds no tile, and on either side of it finds the tile there.
			if c.wantGap > 0 {
				y := a.Min.Y + a.Size().H/2
				for x, want := range map[float32]int{a.Max.X + c.wantGap/2: -1, a.Max.X - 0.25: 0, b.Min.X + 0.25: 1} {
					if got := g.TileAt(geom.Pt(x, y)); got != want {
						t.Fatalf("%d to a row, gap %v: at x %v the grid finds tile %d, want %d", perRow, c.wantGap, x,
							got, want)
					}
				}
			}
		}
	}
}

// A grid of ten thousand photos four to a line builds only the tiles in view and a row or so past them, also with
// sticky headers over its groups, and the headers stand across the rows between the padding.
func TestTenThousandPhotosFourToALineBuildOnlyWhatShows(t *testing.T) {
	g := photoGrid(10000, theme.Fixed[float32](2), theme.Fixed[float32](0))
	g.Tile = func(int) gunim.Node { return &blank{} }
	var headW []float32
	g.Header = func(int) gunim.Node { return &sizeProbe{seen: &headW} }
	g.StickyHeaders = true
	w, run := stage(t, &frame{child: g, size: geom.Sz(360, 640)})
	do(t, w, func(u *gunim.UI) { g.SetGroups([]int{0, 37, 500, 4000}, u) })
	run(30)
	if n := g.Built(); n == 0 || n > 4*(640/88+4) {
		t.Fatalf("%d tiles built for a view of about 8 rows, want only those in view and near it", n)
	}
	if len(headW) == 0 || headW[len(headW)-1] != 360 {
		t.Fatalf("the headers were laid out %v wide, want 360, the rows between no padding", headW)
	}
	// Tile 37 starts the second group: a row of its own under its header.
	if r := g.target(37); r.Min.X != 0 || r.Min.Y <= g.target(36).Max.Y+g.lay.head-1 {
		t.Fatalf("tile 37, the second group's first, is at %v, after tile 36 at %v", r, g.target(36))
	}
	do(t, w, func(u *gunim.UI) { g.JumpToTile(6000, u) })
	run(30)
	if n := g.Built(); n > 4*(640/88+4) {
		t.Fatalf("%d tiles built after a jump, want only those in view and near it", n)
	}
	if r := g.TileRect(6000); r.Min.Y < g.lay.head-1 || r.Max.Y > 640 {
		t.Fatalf("tile 6000 shows at %v, want it in view under the header held at the top", r)
	}
}

// sizeProbe notes the width it is laid out at.
type sizeProbe struct {
	blank
	seen *[]float32
}

func (s *sizeProbe) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	*s.seen = append(*s.seen, c.Max.W)
	return c.Max
}

// Turned from upright to on its side, a grid of photos four to a line, then six, keeps the first tile that showed
// in view, and the tiles fill the new width.
func TestATurnedPhotoGridKeepsTheFirstTileShownInView(t *testing.T) {
	g := photoGrid(5000, theme.Fixed[float32](2), theme.Fixed[float32](0))
	g.Tile = func(int) gunim.Node { return &blank{} }
	fr := &frame{child: g, size: geom.Sz(360, 760)}
	w, run := stage(t, fr)
	do(t, w, func(u *gunim.UI) { g.JumpToTile(1201, u) })
	run(30)
	r0, _ := g.lay.rowAt(g.offset.Value())
	first := g.lay.rowFirst(r0)
	if r := g.TileRect(first); r.Max.Y <= 0 {
		t.Fatalf("setup: the first tile shown, %d, is at %v", first, r)
	}
	fr.size = geom.Sz(760, 360)
	do(t, w, func(u *gunim.UI) {
		g.PerRow = 6
		u.Invalidate()
	})
	run(60)
	if g.Columns() != 6 {
		t.Fatalf("turned, %d columns, want 6", g.Columns())
	}
	if r := g.TileRect(first); r.Max.Y <= 0 || r.Min.Y >= 360 {
		t.Fatalf("turned, the first tile shown before, %d, is at %v, out of a view 360 high", first, r)
	}
	if last := g.target(5); last.Max.X != 760 {
		t.Fatalf("turned, the row ends at %v, want 760", last.Max.X)
	}
}

// The arrows move by row in a grid four to a line, as in one of columns of Size, also across a group's header, and
// a tile pressed at its edge is the one there.
func TestArrowsMoveByRowFourToALine(t *testing.T) {
	g := photoGrid(30, theme.Fixed[float32](0), theme.Fixed[float32](0))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.Header = func(int) gunim.Node { return &blank{} }
	g.HeaderHeight = 30
	w, run := stage(t, &frame{child: g, size: geom.Sz(361, 700)})
	do(t, w, func(u *gunim.UI) { g.SetGroups([]int{0, 6}, u) })
	run(60)
	r5 := g.target(5)
	press(w, geom.Pt(r5.Max.X-0.5, r5.Min.Y+1), 1, 0)
	run(1)
	if _, c := g.Selected(); c != 5 {
		t.Fatalf("a press at tile 5's right edge picked %d", c)
	}
	for _, c := range []struct {
		key  input.Key
		want int
	}{
		// Down from tile 2 goes to the last of the short row under it, then into the next group's first row.
		{input.KeyUp, 1}, {input.KeyRight, 2}, {input.KeyDown, 5}, {input.KeyDown, 7}, {input.KeyDown, 11},
		{input.KeyRight, 12}, {input.KeyUp, 8},
	} {
		w.Input(input.KeyPress{Key: c.key, Time: time.Now()})
		run(1)
		if _, cur := g.Selected(); cur != c.want {
			t.Fatalf("after %v the keyboard is on %d, want %d", c.key, cur, c.want)
		}
	}
	// Every point of the first rows, the headers between them included, finds the tile drawn there, and a point
	// under none finds none.
	hits := 0
	for y := float32(0.25); y < 300; y += 7 {
		for x := float32(0.25); x < 361; x += 5 {
			pt, want := geom.Pt(x, y), -1
			for i := range 30 {
				if g.target(i).Contains(pt) {
					want = i
					break
				}
			}
			if got := g.TileAt(pt); got != want {
				t.Fatalf("at %v the grid finds tile %d, want %d", pt, got, want)
			}
			if want >= 0 {
				hits++
			}
		}
	}
	if hits == 0 {
		t.Fatal("no point of the first rows fell on a tile")
	}
}

// A grid too narrow for its tiles PerRow to a line, with their gaps and its padding, lays out as many as it holds,
// one at the least, and no tile less than nought wide: each a device pixel wide or more where the width holds one.
func TestANarrowGridLaysOutNoTileLessThanNoughtWide(t *testing.T) {
	live := theme.NewLive(Dark())
	for _, scale := range []float32{1, 2.625} {
		px := 1 / scale
		for _, gp := range [][2]float32{{0, 0}, {2, 0}, {2, 8}, {6, 3}} {
			for _, w := range []float32{0, 0.4, 1, 3, 6, 9, 13, 16, 40} {
				g := photoGrid(12, theme.Fixed(gp[0]), theme.Fixed(gp[1]))
				g.Layout(gunim.Tight(geom.Sz(w, 400)), gunim.Frame{Scale: scale, Theme: live}, gunim.Children{})
				gap, pad := g.lay.gap, g.lay.pad
				what := "at " + ftoa(scale) + "x, " + ftoa(w) + " wide, gap " + ftoa(gap) + ", padding " + ftoa(pad)
				n := g.Columns()
				if n < 1 || n > 4 {
					t.Fatalf("%s: %d columns, want 1 to 4", what, n)
				}
				// As many as hold a device pixel each past a gap, four at the most.
				if want := max(1, min(4, int((max(w-2*pad, 0)+gap)/(gap+px)+1e-3))); n != want {
					t.Fatalf("%s: %d columns, want %d", what, n, want)
				}
				holds := w-2*pad >= px-1e-3
				for i := range 12 {
					r := g.target(i)
					if r.Size().W < 0 || r.Size().H < 0 {
						t.Fatalf("%s: tile %d is %v, less than nought", what, i, r.Size())
					}
					if holds && r.Size().W < px-1e-3 {
						t.Fatalf("%s: tile %d is %v wide, want a device pixel at least", what, i, r.Size().W)
					}
				}
				// Where the width holds a tile, the row ends on the device pixel nearest the padding.
				if end := g.target(n - 1).Max.X; holds && end > w-pad+px/2+1e-3 {
					t.Fatalf("%s: the row ends at %v, past the padding", what, end)
				}
			}
		}
	}
}

// A header's height is held to device pixels, so the rows under it stand on whole pixels too, and the headers stand
// across the rows between the padding, at its left.
func TestTileHeadersStandOnDevicePixelsBetweenThePadding(t *testing.T) {
	live := theme.NewLive(Dark())
	for _, scale := range []float32{1, 2, 2.625, 3.5} {
		g := photoGrid(40, theme.Fixed[float32](2), theme.Fixed[float32](8))
		g.HeaderHeight = 30.3
		g.groups = []int{0, 6, 17}
		g.regroup = true
		g.Layout(gunim.Tight(geom.Sz(1080/scale, 800)), gunim.Frame{Scale: scale, Theme: live}, gunim.Children{})
		if !onDevice(g.lay.head, scale) || math.Abs(float64(g.lay.head-30.3)) > 0.5/float64(scale)+1e-3 {
			t.Fatalf("at %vx the headers are %v high, want 30.3 on the nearest device pixel", scale, g.lay.head)
		}
		for k := range 3 {
			if y := g.lay.headerY(k); !onDevice(y, scale) {
				t.Fatalf("at %vx header %d starts at %v, off device pixels", scale, k, y)
			}
		}
		for _, i := range []int{0, 5, 6, 10, 17, 39} {
			if r := g.target(i); !onDevice(r.Min.Y, scale) || !onDevice(r.Max.Y, scale) {
				t.Fatalf("at %vx tile %d at %v is off device pixels", scale, i, r)
			}
		}
	}

	g := photoGrid(1000, theme.Fixed[float32](2), theme.Fixed[float32](8))
	g.Tile = func(int) gunim.Node { return &blank{} }
	var headW []float32
	g.Header = func(int) gunim.Node { return &sizeProbe{seen: &headW} }
	// 360.4 wide, off device pixels: the row ends on the pixel nearest the padding, at 352, and the headers with it.
	w, run := stage(t, &frame{child: g, size: geom.Sz(360.4, 640)})
	do(t, w, func(u *gunim.UI) { g.SetGroups([]int{0, 37, 500}, u) })
	run(30)
	last := g.target(3)
	if len(headW) == 0 || headW[len(headW)-1] != 344 || last.Max.X != 352 {
		t.Fatalf("the headers were laid out %v wide and the row ends at %v, want 344 wide, from 8 to 352", headW,
			last.Max.X)
	}
	if g.lay.left != 8 {
		t.Fatalf("the headers stand at %v, want at the padding, 8", g.lay.left)
	}
}
