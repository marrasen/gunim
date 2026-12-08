package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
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
