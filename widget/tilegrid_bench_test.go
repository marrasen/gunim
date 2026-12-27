package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// BenchmarkTileGrid100000 times a frame of a grid of 100,000 tiles scrolling, half of them selected and one under
// the pointer, with tiles built and dropped as they pass.
func BenchmarkTileGrid100000(b *testing.B) {
	g := NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.n = 100_000
	g.runs = [][2]int{{0, 50_000}}
	g.cursor = 3
	w, run := stage(b, &frame{child: g, size: geom.Sz(400, 300)})
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(68, 44), Time: time.Now()})
	run(30)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -60)})
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(g.Built()), "tiles/frame")
}

// BenchmarkTileGridSelecting100000 times a frame of a grid of 100,000 tiles scrolling while a finger selects them,
// each tile in view with its check box, every other run of a thousand selected.
func BenchmarkTileGridSelecting100000(b *testing.B) {
	g := NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.TouchSelect = true
	g.n = 100_000
	for i := 0; i < g.n; i += 2000 {
		g.runs = append(g.runs, [2]int{i, i + 1000})
	}
	g.SetSelecting(true, nil)
	w, run := stage(b, &frame{child: g, size: geom.Sz(400, 300)})
	run(30)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -60)})
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(g.Built()), "tiles/frame")
}

// BenchmarkTileGridPerRow100000 times a frame of a phone's photo page of 100,000 square tiles, four to a line edge to
// edge under sticky headers, scrolling, with tiles built and dropped as they pass.
func BenchmarkTileGridPerRow100000(b *testing.B) { benchPerRow(b, false) }

// BenchmarkTileGridPerRowUnderATop100000 is the same, with a folder page's sort line and rows above the tiles, in
// the grid's one scroll.
func BenchmarkTileGridPerRowUnderATop100000(b *testing.B) { benchPerRow(b, true) }

func benchPerRow(b *testing.B, top bool) {
	g := photoGrid(100_000, theme.Fixed[float32](2), theme.Fixed[float32](0))
	if top {
		g.SetTop(Column(NewLabel("Sort by date"), NewLabel("Holiday"), NewLabel("Shared with you")), nil)
	}
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.Header = func(int) gunim.Node { return &blank{} }
	g.StickyHeaders = true
	for i := 0; i < g.n; i += 100 {
		g.groups = append(g.groups, i)
	}
	g.regroup = true
	w, run := stage(b, &frame{child: g, size: geom.Sz(393, 851)})
	run(30)
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		w.Input(input.Scroll{Pos: geom.Pt(200, 400), Delta: geom.Pt(0, -60)})
		w.Frame(time.Second / 60)
	}
	b.ReportMetric(float64(g.Built()), "tiles/frame")
}
