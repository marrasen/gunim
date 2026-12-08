package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// A grid's bar looks as a scroll view's does under the pointer: on the track the thumb widens, to fill the grid's
// track, and lights in the hover colour over the track's colour, on every frame one way, and back as the pointer
// leaves. At rest it is where it always was.
func TestADataGridsBarWidensAndLightsUnderThePointer(t *testing.T) {
	g := NewDataGrid(GridColumn{Title: "Message"})
	g.Row = func(int) (GridRow, bool) { return GridRow{}, true }
	g.rows = 1000
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	track, thumb, ok := g.barRect(nil)
	if !ok {
		t.Fatal("no scrollbar on a grid of 1000 rows")
	}
	if thumb.Min.X != 392 || thumb.Size().W != 6 {
		t.Fatalf("at rest the thumb is %v, want 6 wide at x 392 as before", thumb)
	}
	// opOf returns the op the grid drew r with.
	opOf := func(r geom.Rect) *paint.RRectOp {
		for _, op := range w.Offscreen().Ops() {
			if o, ok := op.(*paint.RRectOp); ok && o.Rect == r {
				return o
			}
		}
		return nil
	}
	if o := opOf(thumb); o == nil || o.Fill.Solid != ScrollbarColor.Default() {
		t.Fatalf("at rest the thumb drew as %v, want in %v", o, ScrollbarColor.Default())
	}
	follow := func(name string, to geom.Point, dir float32) {
		t.Helper()
		w.Input(input.PointerMove{Pos: to, Time: time.Now()})
		prev := g.barHotness()
		turned := false
		for i := range 60 {
			run(1)
			_, th, _ := g.barRect(nil)
			if th.Max.X > track.Max.X || th.Min.X < track.Min.X {
				t.Fatalf("%s, frame %d: the thumb %v leaves the track %v", name, i, th, track)
			}
			if w := th.Size().W; w < 6 || w > 10 {
				t.Fatalf("%s, frame %d: the thumb is %v wide", name, i, w)
			}
			d := (g.barHotness() - prev) * dir
			if d > 0 {
				turned = true
			}
			if turned && d < -0.0001 {
				t.Fatalf("%s, frame %d: the thumb went back from %v to %v", name, i, prev, g.barHotness())
			}
			prev = g.barHotness()
		}
	}
	follow("onto the track", geom.Pt(395, 200), 1)
	track, thumb, _ = g.barRect(nil)
	if thumb.Size().W != 10 || thumb.Max.X != 400 {
		t.Fatalf("on the track the thumb is %v, want the track's 10 wide", thumb)
	}
	if o := opOf(thumb); o == nil || o.Fill.Solid != ScrollbarHover.Default() {
		t.Fatalf("on the track the thumb drew as %v, want in %v", o, ScrollbarHover.Default())
	}
	if o := opOf(track); o == nil || o.Fill.Solid != ScrollbarTrack.Default() {
		t.Fatalf("on the track the track drew as %v, want in %v", o, ScrollbarTrack.Default())
	}
	follow("off the track", geom.Pt(100, 200), -1)
	if _, thumb, _ = g.barRect(nil); thumb.Min.X != 392 || thumb.Size().W != 6 {
		t.Fatalf("off the track the thumb is %v, want back to 6 wide at x 392", thumb)
	}
}
