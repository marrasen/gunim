package gunimtest_test

import (
	"image/color"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/widget"
)

// dump is ops as DumpOps writes them.
func dump(t *testing.T, ops []paint.Op) string {
	t.Helper()
	s, err := gunimtest.DumpOps(ops)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// gridFrame paints a fresh grid of two rows, at an address of its own.
func gridFrame(t *testing.T) string {
	t.Helper()
	g := widget.NewCellGrid()
	g.Size = 14
	g.Resize(2, 2)
	g.SetRow(0, []widget.Cell{{Rune: 'l'}, {Rune: 's'}})
	g.SetRow(1, []widget.Cell{{Rune: 'o'}, {Rune: 'k', FG: color.NRGBA{G: 0xc0, A: 0xff}}})
	w := gunimtest.New(t, geom.Sz(200, 60), nil)
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "cells", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "cells", "cells", nil); err != nil {
		t.Fatal(err)
	}
	w.Frame(0)
	return dump(t, w.Offscreen().Ops())
}

func TestDumpOpsIsTheSameForTheSameGridAtAnotherAddress(t *testing.T) {
	a, b := gridFrame(t), gridFrame(t)
	if a != b {
		t.Fatalf("two grids alike dump differently:\n%s", gunimtest.DiffLines(a, b))
	}
	if want := "Grid:#1"; !contains(a, want) {
		t.Fatalf("the grid's rows are not numbered %s:\n%s", want, a)
	}
}

func TestDumpOpsNumbersGridsInTheOrderItMeetsThem(t *testing.T) {
	rows := func(first, second uintptr) []paint.Op {
		return []paint.Op{&paint.CellsOp{Grid: first}, &paint.CellsOp{Grid: second, Row: 1}, &paint.CellsOp{Grid: first, Row: 1}}
	}
	a, b := dump(t, rows(0xdead00, 0xbeef00)), dump(t, rows(0x1200, 0x3400))
	if a != b {
		t.Fatalf("the same grids at other addresses dump differently:\n%s", gunimtest.DiffLines(a, b))
	}
	if want := "CellsOp {Grid:#1}\nCellsOp {Grid:#2 Row:1}\nCellsOp {Grid:#1 Row:1}\n"; a != want {
		t.Fatalf("dump:\n%s\nwant:\n%s", a, want)
	}
}

func TestDumpOpsIsTheSameForAPictureFromAnotherStream(t *testing.T) {
	frame := func() []paint.Op {
		var s paint.Stream
		m := s.Image(2, 1, []byte{1, 2, 3, 255, 4, 5, 6, 255})
		return []paint.Op{&paint.ImageOp{Image: m, Rect: geom.Rc(0, 0, 2, 1), Opacity: 1}}
	}
	if a, b := dump(t, frame()), dump(t, frame()); a != b {
		t.Fatalf("one picture from two streams dumps differently:\n%s", gunimtest.DiffLines(a, b))
	}
}

func TestDumpOpsIsTheSameBeforeAndAfterAnIconIsParsed(t *testing.T) {
	ic := &icon.Icon{Name: "dot", Path: "M2 2h4v4H2z"}
	frame := []paint.Op{&paint.MaskOp{Shape: ic.Stroke(), Rect: geom.Rc(0, 0, 8, 8), Color: paint.RGB(1, 2, 3)}}
	before := dump(t, frame)
	ic.Stroke().Coverage(8, 8)
	if after := dump(t, frame); after != before {
		t.Fatalf("parsing the icon changed its dump:\n%s", gunimtest.DiffLines(before, after))
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}
