package widget

import (
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// footFor is a theme's room for a floating button over a page's foot.
var footFor = theme.Length("test.tiles.foot", 0)

// belowPage stages a phone's photo page of n tiles four to a line, edge to edge, in a view 360 by 640, with room below
// the last row, in th.
func belowPage(t *testing.T, n int, below theme.Token[float32], th theme.Theme) (g *TileGrid, run func(int)) {
	t.Helper()
	return belowPageAt(t, n, below, th, 1)
}

// belowPageAt is belowPage in a window zoomed to zoom.
func belowPageAt(t *testing.T, n int, below theme.Token[float32], th theme.Theme,
	zoom float32) (g *TileGrid, run func(int)) {
	t.Helper()
	g = photoGrid(n, theme.Fixed[float32](2), theme.Fixed[float32](0))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.Below = below
	var w *gunim.Window
	w, run = stageLook(t, &frame{child: g, size: geom.Sz(360, 640)}, th, zoom)
	run(2)
	w.Input(input.Scroll{Pos: geom.Pt(180, 300), Delta: geom.Pt(0, -1e6)})
	run(90)
	return g, run
}

// Room below the last row lets it scroll out from under a floating button: at the end the last row stands that far
// above the view's foot, with no room at the tiles' sides. Unset, the grid ends at its last row as before.
func TestRoomBelowTheLastRowScrollsWithTheTiles(t *testing.T) {
	const n = 103
	plain, _ := belowPage(t, n, theme.Token[float32]{}, Dark())
	g, _ := belowPage(t, n, theme.Fixed[float32](80), Dark())
	if d := g.content - plain.content; d != 80 {
		t.Fatalf("the grid with 80 below is %v taller than one without, want 80", d)
	}
	for _, c := range []struct {
		g    *TileGrid
		room float32
	}{{plain, 0}, {g, 80}} {
		foot := c.g.target(n-1).Max.Y - c.g.Offset()
		if math.Abs(float64(foot-(640-c.room))) > 0.5 {
			t.Fatalf("at the end, the last row ends at %v in the view, want %v, %v above its foot", foot, 640-c.room,
				c.room)
		}
	}
	if x := g.target(0).Min.X; x != 0 {
		t.Fatalf("the first tile stands at %v, want the tiles edge to edge", x)
	}
}

// The room may come from the theme, and lies on whole device pixels.
func TestRoomBelowTheLastRowFollowsTheTheme(t *testing.T) {
	plain, _ := belowPage(t, 50, theme.Token[float32]{}, Dark())
	g, _ := belowPage(t, 50, footFor, Dark().With(theme.Set(footFor, 56)))
	if d := g.content - plain.content; d != 56 {
		t.Fatalf("the theme's 56 below made the grid %v taller", d)
	}
	plain, _ = belowPageAt(t, 50, theme.Token[float32]{}, Dark(), 1.5)
	g, _ = belowPageAt(t, 50, theme.Fixed[float32](80.3), Dark(), 1.5)
	d := (g.content - plain.content) * 1.5
	if math.Abs(float64(d-float32(math.Round(float64(d))))) > 1e-3 || math.Abs(float64(d-80.3*1.5)) > 0.75 {
		t.Fatalf("80.3 below at a scale of 1.5 is %v device pixels, want the nearest whole one", d)
	}
}
