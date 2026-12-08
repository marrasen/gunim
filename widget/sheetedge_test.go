package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// sheetRows stages a window 390 by 560 at zoom, opens a titled sheet over it holding n rows 40 tall, and returns the
// sheet, its rows, the window's UI and a function that runs frames, the sheet still on its way up.
func sheetRows(t *testing.T, zoom float32, n int) (*BottomSheet, []*spot, *gunim.UI, func(int)) {
	t.Helper()
	w, g, run := phoneStage(t, geom.Sz(390*zoom, 560*zoom), Column(NewButton("Open")))
	w.Offscreen().SetZoom(zoom)
	run(2)
	rows := make([]*spot, 0, n)
	kids := make([]gunim.Node, 0, n)
	for range n {
		r := newSpot(300, 40)
		rows = append(rows, r)
		kids = append(kids, r)
	}
	s := NewBottomSheet("Share", Column(kids...))
	g.ui.Insert(g.ui.Root(), s)
	run(1)
	return s, rows, g.ui, run
}

// sheetBoxOf is n's box in the window, at its last layout.
func sheetBoxOf(t *testing.T, u *gunim.UI, n gunim.Node) geom.Rect {
	t.Helper()
	b, ok := u.Bounds(n)
	if !ok {
		t.Fatalf("%T was not laid out", n)
	}
	return b
}

// A body taller than the sheet is cut at the panel's bottom edge, not above it inside the sheet's padding: on every
// frame of the sheet coming up, the body's view runs to the edge or past it, and resting it ends at the edge. Scrolled
// to its end, the body shows the sheet's padding under its last row. A body that fits stands where it did, with the
// padding under it and nothing to scroll. At zoom 1 and 1.5.
func TestASheetCutsATallBodyAtItsEdge(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		under := func(s *BottomSheet) float32 { return s.pad + SheetBodyPadding.Default().Bottom }
		s, rows, u, run := sheetRows(t, zoom, 8)
		view, ok := s.held().(*Scroll)
		if !ok {
			t.Fatalf("zoom %v: the sheet holds its body in no scroll", zoom)
		}
		for i := range 90 {
			run(1)
			edge := s.panel.Min.Y + s.pos.Value()
			box := sheetBoxOf(t, u, view)
			if box.Max.Y < edge-0.5 {
				t.Fatalf("zoom %v, frame %d: the body's view ends at %v, above the panel's edge at %v", zoom, i, box.Max.Y, edge)
			}
			if !s.pos.Active() && abs32(box.Max.Y-edge) > 0.5 {
				t.Fatalf("zoom %v, frame %d: resting, the body's view ends at %v, want at the panel's edge %v", zoom, i,
					box.Max.Y, edge)
			}
		}
		if s.top <= s.half {
			t.Fatalf("zoom %v: the body fits the half sheet, %v up; the test wants one that overflows", zoom, s.half)
		}
		view.ScrollTo(1e6, Settle.Get(u.Theme()))
		run(90)
		edge := s.panel.Min.Y + s.pos.Value()
		last := sheetBoxOf(t, u, rows[len(rows)-1])
		if d := edge - last.Max.Y; abs32(d-under(s)) > 0.5 {
			t.Errorf("zoom %v: scrolled to its end, the last row ends %v above the panel's edge, want %v", zoom, d, under(s))
		}

		// A body that fits.
		s, rows, u, run = sheetRows(t, zoom, 2)
		run(90)
		view = s.held().(*Scroll)
		edge = s.panel.Min.Y + s.pos.Value()
		last = sheetBoxOf(t, u, rows[1])
		if d := edge - last.Max.Y; abs32(d-under(s)) > 0.5 {
			t.Errorf("zoom %v: a body that fits ends %v above the panel's edge, want %v", zoom, d, under(s))
		}
		gap := sheetBoxOf(t, u, rows[1]).Min.Y - sheetBoxOf(t, u, rows[0]).Max.Y
		if want := s.header + SheetBodyPadding.Default().Top + 80 + gap + under(s); abs32(s.pos.Value()-want) > 0.5 {
			t.Errorf("zoom %v: a sheet whose body fits stands %v up, want %v", zoom, s.pos.Value(), want)
		}
		view.ScrollTo(100, Settle.Get(u.Theme()))
		run(60)
		if o := view.Offset(); o != 0 {
			t.Errorf("zoom %v: a body that fits scrolls to %v", zoom, fmt.Sprint(o))
		}
	}
}
