package widget

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A dialog's problem shows at the size a field's problem does, 12 by default, under the body's 14, and at its own
// size where a theme sets one.
func TestADialogsProblemTakesItsOwnSize(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		want float32
	}{
		{"default", Dark(), FieldErrorSize.Default()},
		{"a field's size", Dark().With(theme.Set(FieldErrorSize, 13)), 13},
		{"its own size", Dark().With(theme.Set(FieldErrorSize, 13), theme.Set(DialogProblemSize, 11)), 11},
	} {
		_, _, w, run := headWindow(t, c.th, 1, "Rename", func(d *Dialog) { d.Check = func() string { return "Taken." } })
		run(60)
		w.Input(input.KeyPress{Key: input.KeyEnter, Time: time.Now()})
		run(120)
		ink := DialogProblem.Get(theme.NewLive(c.th))
		var sizes []float32
		for _, op := range textOps(w.Offscreen().Ops()) {
			if op.Color == ink {
				sizes = append(sizes, op.Size)
			}
		}
		if len(sizes) != 1 || sizes[0] != c.want {
			t.Errorf("%s: the problem's words are set at %v, want %v", c.name, sizes, c.want)
		}
	}
}

// capsTheme heads columns as a design sets small capitals: 11 px, spaced by 0.04 em, in capitals.
func capsTheme() theme.Theme {
	return Dark().With(theme.Set(TableHeaderSize, 11), theme.Set(TableHeaderTracking, 0.04),
		theme.Set(TableHeaderUpper, true))
}

// headerGlyphs returns the glyphs of each text op drawn in the header's ink, from the left.
func headerGlyphs(ops []paint.Op, ink color.NRGBA) [][]uint16 {
	var out [][]uint16
	for _, op := range textOps(ops) {
		if op.Color != ink {
			continue
		}
		var ids []uint16
		for _, g := range op.Glyphs {
			ids = append(ids, uint16(g.ID))
		}
		out = append(out, ids)
	}
	return out
}

// glyphsOf returns the glyphs of s shaped as the header sets its titles in th.
func glyphsOf(s string, th *theme.Live) []uint16 {
	look := headerLookIn(th)
	run := look.face.ShapeStyle(s, look.style)
	ids := make([]uint16, 0, len(run.Glyphs))
	for _, g := range run.Glyphs {
		ids = append(ids, uint16(g.ID))
	}
	return ids
}

// A table's and a grid's titles show in capitals, their letters spaced, where a theme says so, and a screen reader
// still reads each in its own case. Unset, they show as written.
func TestColumnTitlesShowInSpacedCapitals(t *testing.T) {
	for _, upper := range []bool{false, true} {
		th := Dark()
		if upper {
			th = capsTheme()
		}
		live := theme.NewLive(th)
		ink := colorOr(TableHeader, Placeholder, live)
		want := [][]uint16{glyphsOf("Name", live), glyphsOf("Size", live)}
		if upper {
			want = [][]uint16{glyphsOf("NAME", live), glyphsOf("SIZE", live)}
		}

		tb := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Size", Width: 80})
		tb.Row = func(Key) TableRow { return TableRow{Cells: []string{"a", "b"}} }
		w, run := stageLook(t, &frame{child: tb, size: geom.Sz(400, 300)}, th, 1)
		run(2)
		if got := headerGlyphs(w.Offscreen().Ops(), ink); !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("upper %v: the table's titles are glyphs %v, want %v", upper, got, want)
		}

		g := NewDataGrid(GridColumn{Title: "Name"}, GridColumn{Title: "Size", Width: 80})
		g.Row = func(int) (GridRow, bool) { return GridRow{Cells: [][]GridSpan{{{Text: "a"}}, {{Text: "b"}}}}, true }
		g.SetRows(3, nil)
		w, run = stageLook(t, &frame{child: g, size: geom.Sz(400, 300)}, th, 1)
		run(2)
		if got := headerGlyphs(w.Offscreen().Ops(), ink); !slices.EqualFunc(got, want, slices.Equal) {
			t.Errorf("upper %v: the grid's titles are glyphs %v, want %v", upper, got, want)
		}
		if g.Columns[0].Title != "Name" || tb.Columns[0].Title != "Name" {
			t.Errorf("upper %v: the titles changed case: %q and %q", upper, g.Columns[0].Title, tb.Columns[0].Title)
		}
	}
}

// Spaced capitals are wider, and a grid's column that fits its title fits them.
func TestAFittedColumnFitsSpacedCapitals(t *testing.T) {
	widths, advance := map[bool]float32{}, map[bool]float32{}
	for _, upper := range []bool{false, true} {
		th := Dark().With(theme.Set(TableHeaderSize, 11))
		if upper {
			th = capsTheme()
		}
		g := NewDataGrid(GridColumn{Title: "Modified", Fit: true}, GridColumn{Title: "Name"})
		g.Row = func(int) (GridRow, bool) { return GridRow{Cells: [][]GridSpan{{{Text: "a"}}, {{Text: "b"}}}}, true }
		g.SetRows(3, nil)
		_, run := stageLook(t, &frame{child: g, size: geom.Sz(600, 300)}, th, 1)
		run(30)
		widths[upper] = g.xs[0][1]
		look := headerLookIn(theme.NewLive(th))
		title := "Modified"
		if upper {
			title = "MODIFIED"
		}
		advance[upper] = look.face.ShapeStyle(title, look.style).Advance
	}
	if d, want := widths[true]-widths[false], advance[true]-advance[false]; abs32(d-want) > 0.5 {
		t.Errorf("spaced capitals widen the fitted column by %v, want their extra width %v", d, want)
	}
	if widths[true] <= widths[false] {
		t.Errorf("the column of spaced capitals is %v wide, no wider than the plain title's %v", widths[true], widths[false])
	}
}

// A title's capitals are made once for each text: showing it again allocates nothing.
func TestCapitalsAreMadeOnce(t *testing.T) {
	var c capitals
	if got := c.of("Name", true); got != "NAME" {
		t.Fatalf("capitals of Name = %q", got)
	}
	if n := testing.AllocsPerRun(100, func() { c.of("Name", true) }); n != 0 {
		t.Fatalf("showing the same title in capitals allocates %v times, want none", n)
	}
	if got := c.of("Name", false); got != "Name" {
		t.Fatalf("with capitals off, Name shows as %q", got)
	}
}

// A grid's icon stands ControlGap from its words, as a list's, a tree's and a menu's do, until a theme sets its own
// gap.
func TestAGridsIconGapFollowsTheControlGap(t *testing.T) {
	span := GridSpan{Icon: icon.Folder, Text: "Photos"}
	for _, c := range []struct {
		name string
		th   theme.Theme
		want float32
	}{
		{"default", Dark(), ControlGap.Default()},
		{"a control gap of 10", Dark().With(theme.Set(ControlGap, 10)), 10},
		{"its own gap", Dark().With(theme.Set(ControlGap, 10), theme.Set(GridIconGap, 4)), 4},
	} {
		if got := spanIconWidth(span, 12, theme.NewLive(c.th)) - 12; got != c.want {
			t.Errorf("%s: the icon stands %v from its words, want %v", c.name, got, c.want)
		}
	}
	if got := spanIconWidth(GridSpan{Icon: icon.Folder}, 12, theme.NewLive(Dark())); got != 12 {
		t.Errorf("an icon with no words takes %v, want its own 12", got)
	}
}

// trackEdge is the edge colour the track tests set.
var trackEdge = color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0x40}

// edgeAndTrack returns the track drawn among ops, the widest square op, and the 1 px line down its left side. At rest
// the engine puts the line's sides on whole device pixels, so at zoom 1.5 it is 2/3 or 4/3 of a logical pixel wide.
func edgeAndTrack(ops []paint.Op) (track, edge *paint.RRectOp) {
	for _, op := range ops {
		r, ok := op.(*paint.RRectOp)
		if !ok || r.Radius > 0 {
			continue
		}
		switch {
		case r.Fill.Solid.R == trackEdge.R && r.Rect.Size().W <= 1.5:
			edge = r
		case track == nil || r.Rect.Size().W > track.Rect.Size().W:
			track = r
		}
	}
	return track, edge
}

// checkTrackEdge asserts one frame, with the track shown of the way in: the edge 1 px down the track's left at left,
// height tall, faded as far as the track is, and drawn only while that leaves some of it. It reports whether it drew.
func checkTrackEdge(t *testing.T, what string, ops []paint.Op, shown, left, height float32) (drawn bool) {
	t.Helper()
	track, edge := edgeAndTrack(ops)
	want := fadeColor(trackEdge, min(max(shown, 0), 1))
	if want.A == 0 {
		if edge != nil {
			t.Fatalf("%s: the edge %v is drawn with the track %v of the way in", what, edge.Rect, shown)
		}
		return false
	}
	if edge == nil {
		t.Fatalf("%s: the track is %v of the way in with no edge", what, shown)
	}
	if er := edge.Rect; abs32(er.Min.X-left) > 0.5 || abs32(er.Size().H-height) > 0.5 || edge.Fill.Solid != want {
		t.Fatalf("%s: the edge is %v in %v, want 1 px at x %v, %v tall, in %v", what, er, edge.Fill.Solid, left, height,
			want)
	}
	if track != nil && abs32(track.Rect.Min.X-edge.Rect.Min.X) > 0.01 {
		t.Fatalf("%s: the track starts at x %v, apart from its edge at %v", what, track.Rect.Min.X, left)
	}
	return true
}

// A scroll bar's track draws its edge down its inner side where a theme sets one, fading in and out with the track on
// every frame: the pointer comes onto the bar half scrolled, mid-fade, and leaves it half way through the growth.
// Clear, the default, draws none.
func TestTheTrackDrawsItsEdgeWithIt(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint(zoom), func(t *testing.T) {
			s := NewScroll(&hollow{h: 3000})
			w, run := stageLook(t, s, Dark().With(theme.Set(ScrollbarTrackEdge, trackEdge)), zoom)
			run(2)
			s.ScrollTo(900, Quick.Default())
			run(40)
			width := s.width
			check := func(what string) bool {
				t.Helper()
				return checkTrackEdge(t, what, w.Offscreen().Ops(), s.ybar.wide.Value(), width-scrollStrip(s.th), s.viewport)
			}
			w.Input(input.PointerMove{Pos: geom.Pt(width-3, 300), Time: time.Now()})
			seen := false
			for i := range 4 {
				run(1)
				seen = check(fmt.Sprint("onto the bar, frame ", i)) || seen
			}
			if !seen || s.ybar.wide.Value() >= 0.99 {
				t.Fatalf("4 frames onto the bar the track is %v of the way in", s.ybar.wide.Value())
			}
			w.Input(input.PointerMove{Pos: geom.Pt(width/2, 300), Time: time.Now()})
			for i := range 60 {
				run(1)
				check(fmt.Sprint("off the bar, frame ", i))
			}
			w.Input(input.PointerMove{Pos: geom.Pt(width-1, 200), Time: time.Now()})
			run(60)
			if s.ybar.wide.Value() != 1 || !check("on the bar") {
				t.Fatalf("on the bar the track is %v of the way in", s.ybar.wide.Value())
			}
		})
	}
	s := NewScroll(&hollow{h: 3000})
	w, run := stageLook(t, s, Dark(), 1)
	run(2)
	w.Input(input.PointerMove{Pos: geom.Pt(s.width-1, 200), Time: time.Now()})
	run(60)
	for _, op := range w.Offscreen().Ops() {
		if r, ok := op.(*paint.RRectOp); ok && r.Rect.Size().W == 1 {
			t.Fatalf("by default the bar draws a 1 px line at %v", r.Rect)
		}
	}
}

// A grid's track draws the same edge as its own bar lights.
func TestAGridsTrackDrawsItsEdge(t *testing.T) {
	g := NewDataGrid(GridColumn{Title: "Message"})
	g.Row = func(int) (GridRow, bool) { return GridRow{}, true }
	g.rows = 1000
	w, run := stageLook(t, &frame{child: g, size: geom.Sz(400, 300)}, Dark().With(theme.Set(ScrollbarTrackEdge, trackEdge)), 1)
	run(2)
	track, _, _ := g.barRect(nil)
	check := func(what string) {
		t.Helper()
		checkTrackEdge(t, what, gridOps(w.Offscreen().Ops()), g.barHotness(), track.Min.X, track.Size().H)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(395, 200), Time: time.Now()})
	for i := range 60 {
		run(1)
		check(fmt.Sprint("onto the track, frame ", i))
	}
	w.Input(input.PointerMove{Pos: geom.Pt(100, 200), Time: time.Now()})
	for i := range 60 {
		run(1)
		check(fmt.Sprint("off the track, frame ", i))
	}
}

// gridOps leaves out of ops the grid's square ops that are no part of its bar: the header's fill and rule.
func gridOps(ops []paint.Op) []paint.Op {
	var out []paint.Op
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Radius == 0 && r.Rect.Min.X < 380 {
			continue
		}
		out = append(out, op)
	}
	return out
}
