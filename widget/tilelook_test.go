package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// tlInk is the colour every tlTile is filled with.
var tlInk = color.NRGBA{R: 0x33, G: 0x77, B: 0x11, A: 0xff}

// tlTile fills its tile, as a picture would, and keeps the state its grid tells it.
type tlTile struct{ told []RowState }

func (t *tlTile) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size { return c.Max }

func (t *tlTile) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(tlInk))
}

func (t *tlTile) RowState(s RowState) { t.told = append(t.told, s) }

func (t *tlTile) now() RowState {
	if len(t.told) == 0 {
		return RowState{}
	}
	return t.told[len(t.told)-1]
}

// tlStage puts a grid of twelve tiles 80 by 60, with check marks and a picture 4 px in and 40 tall, in a frame 400
// by 300 at zoom in th. The tiles sit 88 apart from x 28, in rows 68 apart from y 14.
func tlStage(t *testing.T, th theme.Theme, zoom float32) (g *TileGrid, w *gunim.Window, run func(int), tiles map[int]*tlTile) {
	t.Helper()
	tiles = map[int]*tlTile{}
	g = NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(i int) gunim.Node {
		tiles[i] = &tlTile{}
		return tiles[i]
	}
	g.Picture = func(_ int, size geom.Size) (geom.Rect, float32) { return geom.Rc(4, 4, size.W-8, 40), 3 }
	g.Checks = true
	g.n = 12
	w, run = stageLook(t, &frame{child: g, size: geom.Sz(400, 300)}, th, zoom)
	run(2)
	return g, w, run, tiles
}

// tlRect is tile i, with the grid at the top.
func tlRect(i int) geom.Rect { return geom.Rc(28+float32(i%4)*88, 14+float32(i/4)*68, 80, 60) }

// tlOrder returns the place in ops of the fill of tile i.
func tlOrder(ops []paint.Op, i int) int {
	for k, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Fill.Solid == tlInk && llNear(llRect(r), tlRect(i)) {
			return k
		}
	}
	return -1
}

// A tile selected sits on the accent at 14%, with a ring of the accent over it, round its picture, and a check
// mark on the picture; both fade in on every frame. The tile learns it is selected.
func TestATileSelectedIsRingedOverItsPicture(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			g, w, run, tiles := tlStage(t, Dark(), z)
			accent := Accent.Default()
			do(t, w, func(u *gunim.UI) { g.SetSelected([][2]int{{1, 2}, {3, 4}}, 3, u) })
			was := map[int]uint8{}
			for f := range 40 {
				run(1)
				ops := w.Offscreen().Ops()
				for _, i := range []int{1, 3} {
					tile := tlOrder(ops, i)
					pic := geom.Rc(tlRect(i).Min.X+4, tlRect(i).Min.Y+4, 72, 40)
					for k, op := range ops {
						r, ok := op.(*paint.RRectOp)
						if !ok || !llSameRGB(r.Stroke.Color, accent) || r.Stroke.Width != 2 || !llNear(llRect(r), pic.Inset(geom.Uniform(-1))) {
							continue
						}
						if k < tile {
							t.Fatalf("frame %d: tile %d's ring is drawn under the tile", f, i)
						}
						if a := r.Stroke.Color.A; a < was[i] {
							t.Fatalf("frame %d: tile %d's ring faded from %#x to %#x on its way in", f, i, was[i], a)
						}
						was[i] = r.Stroke.Color.A
					}
				}
			}
			ops := w.Offscreen().Ops()
			for _, i := range []int{1, 3} {
				if was[i] != 0xff {
					t.Fatalf("tile %d's ring settled at %#x, want the accent in full", i, was[i])
				}
				tile := tlOrder(ops, i)
				var under, check bool
				for k, op := range ops {
					r, ok := op.(*paint.RRectOp)
					if !ok || r.Stroke.Width != 0 || !llSameRGB(r.Fill.Solid, accent) {
						continue
					}
					switch {
					case k < tile && r.Fill.Solid.A == 0x24 && llNear(llRect(r), tlRect(i)):
						under = true
					case k > tile && llNear(llRect(r), geom.Rc(tlRect(i).Min.X+4+6, tlRect(i).Min.Y+4+6, 18, 18)):
						check = true
					}
				}
				if !under || !check {
					t.Fatalf("tile %d: fill under it %v, check mark over its picture %v; want both", i, under, check)
				}
				if !tiles[i].now().Selected {
					t.Fatalf("tile %d was told %+v", i, tiles[i].now())
				}
			}
			if tiles[2].now().Selected {
				t.Fatal("tile 2 was told it is selected")
			}
		})
	}
}

// The tile under the pointer sits on a neutral fill, the ink at 6%, under the tile.
func TestATileGridsHoverIsNeutral(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			_, w, run, tiles := tlStage(t, Dark(), z)
			ink := Ink.Default()
			w.Input(input.PointerMove{Pos: tlRect(0).Center(), Time: time.Now()})
			was := uint8(0)
			for f := range 40 {
				run(1)
				for _, h := range llFills(w.Offscreen().Ops(), ink) {
					if !llNear(llRect(h), tlRect(0)) {
						t.Fatalf("frame %d: a hover fill at %v", f, llRect(h))
					}
					if h.Fill.Solid.A < was {
						t.Fatalf("frame %d: the hover faded from %#x to %#x on its way in", f, was, h.Fill.Solid.A)
					}
					was = h.Fill.Solid.A
				}
			}
			if was != 0x0d || !tiles[0].now().Hot {
				t.Fatalf("the hover settled at %#x, with the tile told %+v; want the ink at 6%% and Hot", was, tiles[0].now())
			}
		})
	}
}

// The grid shows the keyboard with one mark: the ring inside the tile it is on, and the group's ring round the
// grid only while no tile has it.
func TestATileGridShowsItsFocusWithOneMark(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			g, w, run, tiles := tlStage(t, Dark(), z)
			accent := Accent.Default()
			do(t, w, func(u *gunim.UI) { g.SetSelected(nil, 5, u) })
			run(2)
			w.Input(input.KeyPress{Key: input.KeyTab})
			whole := geom.Rc(0, 0, 400, 300)
			for f := range 40 {
				run(1)
				for _, s := range llStrokes(w.Offscreen().Ops(), accent) {
					r := llRect(s)
					if !llInside(r, tlRect(5)) {
						t.Fatalf("frame %d: a focus mark at %v, outside the tile the keyboard is on", f, r)
					}
				}
			}
			if s := llStrokes(w.Offscreen().Ops(), accent); len(s) != 1 || s[0].Stroke.Color.A != 0xff {
				t.Fatalf("focus marks %v, want the tile's ring in full", s)
			}
			if !tiles[5].now().Cursor {
				t.Fatalf("the tile the keyboard is on was told %+v", tiles[5].now())
			}
			do(t, w, func(u *gunim.UI) { g.SetSelected(nil, -1, u) })
			run(40)
			s := llStrokes(w.Offscreen().Ops(), accent)
			if len(s) != 1 || !llNear(llRect(s[0]).Inset(geom.Uniform(-0.5)), whole) {
				t.Fatalf("with no tile under the keyboard the marks are %v, want the group's ring round the grid", s)
			}
		})
	}
}

// A grid with no tiles shows its empty node, and tiles coming fade it out.
func TestAnEmptyTileGridShowsItsEmptyNode(t *testing.T) {
	g := NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &tlTile{} }
	g.SetEmpty(llEmpty{}, nil)
	w, run := stageLook(t, &frame{child: g, size: geom.Sz(400, 300)}, Dark(), 1)
	run(2)
	f := llFills(w.Offscreen().Ops(), llEmptyInk)
	if len(f) != 1 || !llNear(llRect(f[0]), geom.Rc(140, 130, 120, 40)) {
		t.Fatalf("an empty grid drew its empty node as %v, want it once in the middle", f)
	}
	do(t, w, func(u *gunim.UI) { g.SetLen(4, u) })
	run(60)
	if f := llFills(w.Offscreen().Ops(), llEmptyInk); len(f) != 0 {
		t.Fatal("the empty node stayed with tiles in the grid")
	}
	do(t, w, func(u *gunim.UI) { g.SetLen(0, u) })
	run(60)
	if f := llFills(w.Offscreen().Ops(), llEmptyInk); len(f) != 1 {
		t.Fatal("the empty node did not come back as the grid emptied")
	}
}

// A light theme that sets only its base colours gets a hover and a selection made from them.
func TestATileGridFollowsALightThemeThatSetsOnlyItsBaseColours(t *testing.T) {
	ink := color.NRGBA{R: 0x20, G: 0x22, B: 0x28, A: 0xff}
	accent := color.NRGBA{R: 0xc0, G: 0x40, B: 0x80, A: 0xff}
	paper := theme.Make("paper", theme.Set(Ink, ink), theme.Set(Accent, accent),
		theme.Set(Background, color.NRGBA{R: 0xfa, G: 0xf8, B: 0xf0, A: 0xff}))
	g, w, run, _ := tlStage(t, paper, 1)
	do(t, w, func(u *gunim.UI) { g.SetSelected([][2]int{{1, 2}}, 1, u) })
	w.Input(input.PointerMove{Pos: tlRect(0).Center(), Time: time.Now()})
	run(40)
	ops := w.Offscreen().Ops()
	if f := llFills(ops, ink); len(f) != 1 || f[0].Fill.Solid.A != 0x0d {
		t.Errorf("the hover is %v, want the theme's ink at 6%%", f)
	}
	var sel bool
	for _, f := range llFills(ops, accent) {
		if f.Fill.Solid.A == 0x24 && llNear(llRect(f), tlRect(1)) {
			sel = true
		}
	}
	if !sel {
		t.Error("the selection is not the theme's accent at 14%")
	}
}
