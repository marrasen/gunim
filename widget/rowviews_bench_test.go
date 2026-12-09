package widget

import (
	"fmt"
	"slices"
	"strings"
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

// BenchmarkTree100000ToggleRead times frames that each open or shut the first branch of a tree of 1000 branches of
// 99 rows, 100 000 rows open, with a screen reader listening: every frame hands the tree new keys, so each counts
// where every row stands among its branch's rows again.
func BenchmarkTree100000ToggleRead(b *testing.B) {
	open, shut := make([]Key, 0, 100_000), make([]Key, 0, 100_000)
	for f := range 1000 {
		branch := Key(fmt.Sprintf("f%03d", f))
		open = append(open, branch)
		if f > 0 {
			shut = append(shut, branch)
		}
		for i := range 99 {
			open = append(open, Key(fmt.Sprintf("f%03d/%02d", f, i)))
			if f > 0 {
				shut = append(shut, Key(fmt.Sprintf("f%03d/%02d", f, i)))
			}
		}
	}
	shut = append([]Key{"f000"}, shut...)
	t := NewTree()
	t.Item = func(k Key) TreeItem {
		depth := strings.Count(string(k), "/")
		return TreeItem{Text: string(k), Depth: depth, Branch: depth == 0, Open: depth == 0, Detail: "4 KB"}
	}
	t.SetKeys(open, nil)
	w, _ := stage(b, &frame{child: t, size: geom.Sz(600, 500)})
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
	w.Offscreen().ListenForAccess()
	w.Frame(time.Second / 120)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		keys := open
		if i%2 == 0 {
			keys = shut
		}
		if err := w.Client().Patch("stage", doPatch{func(u *gunim.UI) { t.SetKeys(keys, u) }}); err != nil {
			b.Fatal(err)
		}
		w.Frame(time.Second / 120)
	}
}

// BenchmarkTable100000SetKeys times SetKeys alone on a table of 100 000 rows, as one row is renamed and back: the
// frames between are left out. The keys are the strings the table holds. "busy" renames a row in view on each frame,
// so rows are always leaving; "rest" renames one with the table at rest, after the frames that settle it.
func BenchmarkTable100000SetKeys(b *testing.B) {
	for _, c := range []struct {
		name       string
		row, rests int
	}{{"busy", 3, 1}, {"rest", 3, 120}} {
		b.Run(c.name, func(b *testing.B) {
			t, w := benchTable(b, 100_000)
			// The same strings the table holds, as an application that keeps its keys hands them back.
			before := slices.Clone(t.keys)
			after := slices.Clone(before)
			after[c.row] = "renamed"
			gunim.RegisterPatch(w, "stage", func(_ gunim.Node, p doPatch, u *gunim.UI) { p.fn(u) })
			w.Frame(time.Second / 120)
			b.ReportAllocs()
			b.ResetTimer()
			b.StopTimer()
			for i := range b.N {
				next := before
				if i%2 == 0 {
					next = after
				}
				if err := w.Client().Patch("stage", doPatch{func(u *gunim.UI) {
					b.StartTimer()
					t.SetKeys(next, u)
					b.StopTimer()
				}}); err != nil {
					b.Fatal(err)
				}
				for range c.rests {
					w.Frame(time.Second / 120)
				}
			}
		})
	}
}
