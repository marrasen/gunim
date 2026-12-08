package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// benchTable is a table of n rows, mounted in an offscreen window.
func benchTable(b *testing.B, n int) (*Table, *gunim.Window) {
	t := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Size", Width: 80, End: true})
	t.Row = func(k Key) TableRow { return TableRow{Cells: []string{string(k), "4 KB"}} }
	t.SetKeys(keys(n), nil)
	w, _ := stage(b, &frame{child: t, size: geom.Sz(600, 500)})
	return t, w
}

// benchTree is a tree of n rows, mounted in an offscreen window.
func benchTree(b testing.TB, n int) (*Tree, *gunim.Window) {
	t := NewTree()
	t.Item = func(k Key) TreeItem { return TreeItem{Text: string(k), Depth: 1, Detail: "4 KB"} }
	t.SetKeys(keys(n), nil)
	w, _ := stage(b, &frame{child: t, size: geom.Sz(600, 500)})
	return t, w
}

// benchGrid is a data grid of n rows, mounted in an offscreen window.
func benchGrid(b testing.TB, n int) (*DataGrid, *gunim.Window) {
	g := NewDataGrid(GridColumn{Title: "Time", Width: 120}, GridColumn{Title: "Message"})
	g.Multi = true
	g.Row = func(i int) (GridRow, bool) {
		return GridRow{Cells: [][]GridSpan{{{Text: "10:42:07"}}, {{Text: fmt.Sprint("Row ", i)}}}}, true
	}
	g.SetRows(n, nil)
	w, _ := stage(b, &frame{child: g, size: geom.Sz(600, 500)})
	return g, w
}

// hoverFrames times frames of the pointer moving down over the rows, a row at a time, and back, with the hover
// fading from row to row.
func hoverFrames(b *testing.B, w *gunim.Window) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		y := float32(60 + (i%12)*24)
		w.Input(input.PointerMove{Pos: geom.Pt(200, y)})
		w.Frame(time.Second / 120)
	}
}

// scrollFrames times frames of the view scrolling down a notch at a time, rows built and dropped as they pass.
func scrollFrames(b *testing.B, w *gunim.Window) {
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		dy := float32(-60)
		if i%400 >= 200 {
			dy = 60
		}
		w.Input(input.Scroll{Pos: geom.Pt(200, 200), Delta: geom.Pt(0, dy)})
		w.Frame(time.Second / 120)
	}
}

func BenchmarkTable100000Hover(b *testing.B) {
	_, w := benchTable(b, 100_000)
	hoverFrames(b, w)
}

func BenchmarkTable100000Scroll(b *testing.B) {
	_, w := benchTable(b, 100_000)
	scrollFrames(b, w)
}

func BenchmarkTree100000Hover(b *testing.B) {
	_, w := benchTree(b, 100_000)
	hoverFrames(b, w)
}

func BenchmarkTree100000Scroll(b *testing.B) {
	_, w := benchTree(b, 100_000)
	scrollFrames(b, w)
}

func BenchmarkDataGrid100000Hover(b *testing.B) {
	_, w := benchGrid(b, 100_000)
	hoverFrames(b, w)
}

func BenchmarkDataGrid100000Scroll(b *testing.B) {
	_, w := benchGrid(b, 100_000)
	scrollFrames(b, w)
}

// readFrames times scrollFrames with a screen reader listening, so each frame also builds the window's access tree.
func readFrames(b *testing.B, w *gunim.Window) {
	w.Offscreen().ListenForAccess()
	w.Frame(time.Second / 120)
	if w.Offscreen().AccessTree() == nil {
		b.Fatal("no access tree published")
	}
	scrollFrames(b, w)
}

func BenchmarkTable100000ScrollRead(b *testing.B) {
	_, w := benchTable(b, 100_000)
	readFrames(b, w)
}

func BenchmarkTree100000ScrollRead(b *testing.B) {
	_, w := benchTree(b, 100_000)
	readFrames(b, w)
}

func BenchmarkDataGrid100000ScrollRead(b *testing.B) {
	_, w := benchGrid(b, 100_000)
	readFrames(b, w)
}
