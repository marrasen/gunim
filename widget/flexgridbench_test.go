package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// benchLayout times laying out root again in a window 800 by 600, by
// changing the window's width each frame, so nothing is carried over.
func benchLayout(b *testing.B, root gunim.Node) {
	fr := &frame{child: root, size: geom.Sz(800, 600)}
	w, run := stage(b, fr)
	run(2)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		fr.size.W = 800 + float32(i%2)
		run(1)
	}
	b.ReportMetric(float64(len(w.Offscreen().Ops())), "ops/frame")
}

// BenchmarkFlex1000 times a frame of a column of 1 000 children, too tall
// for its window, so it shrinks them, with one growing and one stretched.
func BenchmarkFlex1000(b *testing.B) {
	_, nodes := spotColumn(1000)
	col := Column(nodes...).Grow(nodes[10], 1).Align(nodes[20], CrossStretch)
	benchLayout(b, col)
}

// BenchmarkGrid1000 times a frame of a grid of 1 000 children in a fixed,
// an auto and two shared columns.
func BenchmarkGrid1000(b *testing.B) {
	_, nodes := spotColumn(1000)
	benchLayout(b, NewGrid([]Track{Px(60), Auto(), Fr(1), Fr(2)}, nodes...))
}
