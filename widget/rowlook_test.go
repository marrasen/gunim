package widget

import (
	"fmt"
	"image/color"
	"math"
	"strconv"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// pair lays out two views side by side, each half the width, the room's height.
type pair struct{ a, b gunim.Node }

func (p *pair) Children() []gunim.Node { return []gunim.Node{p.a, p.b} }
func (p *pair) Layout(c gunim.Constraints, _ gunim.Frame, kids gunim.Children) geom.Size {
	half := geom.Sz(c.Max.W/2, c.Max.H)
	kids.At(0).Layout(gunim.Tight(half))
	kids.At(0).Place(geom.Point{})
	kids.At(1).Layout(gunim.Tight(half))
	kids.At(1).Place(geom.Pt(half.W, 0))
	return c.Max
}
func (p *pair) Paint(pt *paint.Painter, _ gunim.Frame, _ geom.Size, kids gunim.Children) {
	for k := range kids.All {
		k.Paint(pt)
	}
}

// rowTable is a table of n rows, row 0 on, whose Row counts its calls in *calls.
func rowTable(n int, calls *int) *Table {
	t := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Size", Width: 80, End: true})
	t.Row = func(k Key) TableRow {
		*calls++
		return TableRow{Cells: []string{"row " + string(k), "4 KB"}}
	}
	t.SetKeys(keys(n), nil)
	return t
}

// rowTree is a tree of n rows, row 0 on, whose Item counts its calls in *calls.
func rowTree(n int, calls *int) *Tree {
	t := NewTree()
	t.Item = func(k Key) TreeItem {
		*calls++
		return TreeItem{Text: "row " + string(k), Detail: "4 KB"}
	}
	t.SetKeys(keys(n), nil)
	return t
}

// rowGrid is a grid of n rows.
func rowGrid(n int) *DataGrid {
	g := NewDataGrid(GridColumn{Title: "Time", Width: 100}, GridColumn{Title: "Message"})
	g.Row = func(i int) (GridRow, bool) {
		return GridRow{Cells: [][]GridSpan{{{Text: "10:42"}}, {{Text: fmt.Sprint("row ", i)}}}}, true
	}
	g.SetRows(n, nil)
	return g
}

func tableRowOf(t *Table, k Key) *tableRow {
	if r, ok := t.list.live[k]; ok {
		if tr, ok := r.child.(*tableRow); ok {
			return tr
		}
	}
	return nil
}

func treeRowOf(t *Tree, k Key) *treeRow {
	if r, ok := t.list.live[k]; ok {
		if tr, ok := r.child.(*treeRow); ok {
			return tr
		}
	}
	return nil
}

// fades checks a fade on every frame, kept from 0 to 1 as the widgets draw it: it moves only toward to. It returns a
// function that takes the frame's value.
func fades(t *testing.T, what string, to float32) func(frame int, v float32) {
	t.Helper()
	last := float32(math.NaN())
	return func(frame int, v float32) {
		t.Helper()
		v = min(max(v, 0), 1)
		if !math.IsNaN(float64(last)) {
			if to > 0.5 && v < last-0.001 || to < 0.5 && v > last+0.001 {
				t.Fatalf("%s: frame %d went from %v to %v, away from %v", what, frame, last, v, to)
			}
		}
		last = v
	}
}

// The row under the pointer lights and the row it leaves fades, on every frame, at zoom 1 and 1.5, in Table, Tree
// and DataGrid.
func TestARowsHoverFadesInAndOutOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint("zoom ", zoom), func(t *testing.T) {
			calls := 0
			tbl := rowTable(40, &calls)
			w, run := stageLook(t, tbl, Dark(), zoom)
			run(5)
			head, rowH := tbl.Header(), tbl.rowH
			over := func(i int) { w.Input(input.PointerMove{Pos: geom.Pt(100, head+rowH*float32(i)+rowH/2)}) }
			over(2)
			in := fades(t, "row 2 lighting", 1)
			for f := range 40 {
				run(1)
				in(f, tableRowOf(tbl, "2").hot.at())
			}
			if v := tableRowOf(tbl, "2").hot.at(); v < 0.999 {
				t.Fatalf("row 2 under the pointer is lit %v after 40 frames, want 1", v)
			}
			over(3)
			out, in3 := fades(t, "row 2 fading", 0), fades(t, "row 3 lighting", 1)
			for f := range 40 {
				run(1)
				out(f, tableRowOf(tbl, "2").hot.at())
				in3(f, tableRowOf(tbl, "3").hot.at())
			}
			if a, b := tableRowOf(tbl, "2").hot.at(), tableRowOf(tbl, "3").hot.at(); a > 0.001 || b < 0.999 {
				t.Fatalf("after the pointer moved down a row, row 2 is lit %v and row 3 %v, want 0 and 1", a, b)
			}
		})
		t.Run(fmt.Sprint("tree at zoom ", zoom), func(t *testing.T) {
			calls := 0
			tr := rowTree(30, &calls)
			w, run := stageLook(t, tr, Dark(), zoom)
			run(5)
			over := func(i int) { w.Input(input.PointerMove{Pos: geom.Pt(100, tr.rowH*float32(i)+tr.rowH/2)}) }
			over(2)
			in := fades(t, "row 2 lighting", 1)
			for f := range 40 {
				run(1)
				in(f, treeRowOf(tr, "2").hot.at())
			}
			over(3)
			out := fades(t, "row 2 fading", 0)
			for f := range 40 {
				run(1)
				out(f, treeRowOf(tr, "2").hot.at())
			}
			if a, b := treeRowOf(tr, "2").hot.at(), treeRowOf(tr, "3").hot.at(); a > 0.001 || b < 0.999 {
				t.Fatalf("row 2 is lit %v and row 3 %v, want 0 and 1", a, b)
			}
		})
		t.Run(fmt.Sprint("grid at zoom ", zoom), func(t *testing.T) {
			g := rowGrid(60)
			w, run := stageLook(t, &frame{child: g, size: geom.Sz(600, 400)}, Dark(), zoom)
			run(5)
			over := func(i int) {
				w.Input(input.PointerMove{Pos: geom.Pt(200, g.header+g.rowH*float32(i)+g.rowH/2)})
			}
			over(2)
			in := fades(t, "row 2 lighting", 1)
			for f := range 40 {
				run(1)
				if g.hover.row != 2 {
					t.Fatalf("frame %d: the grid lights row %d under the pointer on row 2", f, g.hover.row)
				}
				in(f, g.hover.in.Value())
			}
			over(3)
			out, in3 := fades(t, "row 2 fading", 0), fades(t, "row 3 lighting", 1)
			for f := range 40 {
				run(1)
				if g.hover.was == 2 {
					out(f, g.hover.out.Value())
				}
				in3(f, g.hover.in.Value())
			}
			if g.hover.row != 3 || g.hover.in.Value() < 0.999 || g.hover.out.Value() > 0.001 {
				t.Fatalf("after the move the grid lights row %d at %v, the row left at %v", g.hover.row,
					g.hover.in.Value(), g.hover.out.Value())
			}
			w.Input(input.PointerLeave{})
			gone := fades(t, "row 3 fading as the pointer leaves", 0)
			for f := range 40 {
				run(1)
				gone(f, g.hover.out.Value())
			}
		})
	}
}

// As the rows scroll under a pointer at rest, the light stays on the row under the pointer on every frame.
func TestARowsHoverFollowsTheRowsAsTheyScroll(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint("grid at zoom ", zoom), func(t *testing.T) {
			g := rowGrid(400)
			w, run := stageLook(t, &frame{child: g, size: geom.Sz(600, 400)}, Dark(), zoom)
			run(5)
			at := geom.Pt(200, 150)
			w.Input(input.PointerMove{Pos: at})
			run(2)
			for n := range 6 {
				w.Input(input.Scroll{Pos: at, Delta: geom.Pt(0, -45)})
				for f := range 12 {
					run(1)
					if want := g.rowAtY(at.Y); g.hover.row != want {
						t.Fatalf("scroll %d, frame %d: the grid lights row %d, and row %d is under the pointer",
							n, f, g.hover.row, want)
					}
				}
			}
		})
		t.Run(fmt.Sprint("table at zoom ", zoom), func(t *testing.T) {
			calls := 0
			tbl := rowTable(400, &calls)
			w, run := stageLook(t, tbl, Dark(), zoom)
			run(5)
			at := geom.Pt(100, 150)
			w.Input(input.PointerMove{Pos: at})
			run(2)
			for n := range 6 {
				w.Input(input.Scroll{Pos: at, Delta: geom.Pt(0, -45)})
				for f := range 12 {
					run(1)
					// The window finds the row under the pointer anew after each frame, from where the rows were
					// drawn, so the light may be on the row the pointer is just reaching.
					under, ok := tbl.RowAt(at)
					if !ok {
						continue
					}
					var lit []Key
					for k, r := range tbl.list.live {
						if tr, ok := r.child.(*tableRow); ok && tr.hot.Target() > 0 {
							lit = append(lit, k)
						}
					}
					if len(lit) != 1 {
						t.Fatalf("scroll %d, frame %d: rows %v lit, want one, with row %s under the pointer", n, f, lit, under)
					}
					a, _ := strconv.Atoi(string(lit[0]))
					b, _ := strconv.Atoi(string(under))
					if a != b && a != b+1 {
						t.Fatalf("scroll %d, frame %d: row %s lit with row %s under the pointer", n, f, lit[0], under)
					}
				}
			}
		})
	}
}

// The cursor's row sits on the selection's fill, which turns from grey to the accent as the table has the keyboard,
// and the ring inside it fades in; both fade back as the keyboard leaves, on every frame.
func TestTheSelectionAndTheCursorFollowTheFocusOnEveryFrame(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		t.Run(fmt.Sprint("zoom ", zoom), func(t *testing.T) {
			calls := 0
			a, b := rowTable(20, &calls), rowTable(20, &calls)
			a.SetCursor("1", nil)
			w, run := stageLook(t, &pair{a, b}, Dark(), zoom)
			run(5)
			r := tableRowOf(a, "1")
			if r.sel.at() != 1 || r.focus.at() != 0 || r.ring.at() != 0 {
				t.Fatalf("without the keyboard the cursor's row is selected %v, focused %v, ringed %v; want 1, 0, 0",
					r.sel.at(), r.focus.at(), r.ring.at())
			}
			if other := tableRowOf(a, "2"); other.sel.at() != 0 {
				t.Fatalf("a row off the cursor is selected %v", other.sel.at())
			}
			w.Input(input.KeyPress{Key: input.KeyTab})
			focus, ring := fades(t, "the fill turning to the accent", 1), fades(t, "the ring fading in", 1)
			for f := range 40 {
				run(1)
				focus(f, r.focus.at())
				ring(f, r.ring.at())
			}
			if !a.focused || r.focus.at() < 0.999 || r.ring.at() < 0.999 {
				t.Fatalf("with the keyboard by Tab: focused %v, fill %v, ring %v; want all the way", a.focused,
					r.focus.at(), r.ring.at())
			}
			// Down moves the cursor: the ring fades off row 1 and onto row 2.
			w.Input(input.KeyPress{Key: input.KeyDown})
			off, on := fades(t, "the ring leaving row 1", 0), fades(t, "the ring coming to row 2", 1)
			for f := range 40 {
				run(1)
				off(f, r.ring.at())
				on(f, tableRowOf(a, "2").ring.at())
			}
			r = tableRowOf(a, "2")
			// Tab on to the other table: the fill greys and the ring goes.
			w.Input(input.KeyPress{Key: input.KeyTab})
			grey, gone := fades(t, "the fill greying", 0), fades(t, "the ring fading out", 0)
			for f := range 40 {
				run(1)
				grey(f, r.focus.at())
				gone(f, r.ring.at())
			}
			if a.focused || r.focus.at() > 0.001 || r.ring.at() > 0.001 || r.sel.at() < 0.999 {
				t.Fatalf("with the keyboard gone: focused %v, fill %v, ring %v, selected %v", a.focused,
					r.focus.at(), r.ring.at(), r.sel.at())
			}
		})
	}
}

// Marked rows are the selection: the cursor's row is selected only while none is marked.
func TestMarkedRowsAreTheTablesSelection(t *testing.T) {
	calls := 0
	tbl := rowTable(20, &calls)
	_, run := stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	tbl.SetCursor("4", nil)
	tbl.SetMarked([]Key{"1", "2"})
	run(30)
	for k, want := range map[Key]float32{"1": 1, "2": 1, "3": 0, "4": 0} {
		if got := tableRowOf(tbl, k).sel.at(); got != want {
			t.Errorf("row %s selected %v, want %v", k, got, want)
		}
	}
}

// A row at rest is carried from frame to frame: while the hover fades from row to row, only those rows paint, so the
// rest of the table costs nothing.
func TestAHoverPaintsOnlyTheRowsItLights(t *testing.T) {
	calls := 0
	tbl := rowTable(200, &calls)
	w, run := stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	run(5)
	shown := 0
	for _, r := range tbl.list.live {
		if _, ok := r.child.(*tableRow); ok {
			shown++
		}
	}
	for _, i := range []int{2, 3, 7} {
		w.Input(input.PointerMove{Pos: geom.Pt(100, tbl.Header()+tbl.rowH*float32(i)+tbl.rowH/2)})
		run(2)
		for f := range 30 {
			calls = 0
			run(1)
			if calls > 2 {
				t.Fatalf("hover to row %d, frame %d: %d of the %d rows built painted, want only the 2 it lights and "+
					"leaves", i, f, calls, shown)
			}
		}
	}
	tcalls := 0
	tr := rowTree(200, &tcalls)
	w, run = stage(t, &frame{child: tr, size: geom.Sz(600, 400)})
	run(5)
	// A row lays out each frame, which reads its item; what paints reads it again.
	tcalls = 0
	run(1)
	rest := tcalls
	for _, i := range []int{2, 3, 7} {
		w.Input(input.PointerMove{Pos: geom.Pt(100, tr.rowH*float32(i)+tr.rowH/2)})
		run(2)
		for f := range 30 {
			tcalls = 0
			run(1)
			// The two rows whose light moves lay out and paint.
			if tcalls > rest+4 {
				t.Fatalf("tree hover to row %d, frame %d: %d item reads, %d at rest, want those of the 2 rows it "+
					"lights more", i, f, tcalls, rest)
			}
		}
	}
}

// With no theme value for a row token, its colour comes from the theme's own colours, so a light theme built from a
// terminal's palette, which sets only its base colours, gets rows and titles that match it.
func TestRowInksComeFromALightThemesOwnColours(t *testing.T) {
	ink := color.NRGBA{R: 0x20, G: 0x24, B: 0x30, A: 0xff}
	accent := color.NRGBA{R: 0x00, G: 0x6e, B: 0x3c, A: 0xff}
	quiet := color.NRGBA{R: 0x70, G: 0x74, B: 0x7c, A: 0xff}
	th := theme.NewLive(theme.Make("paper",
		theme.Set(Background, color.NRGBA{R: 0xfa, G: 0xf8, B: 0xf0, A: 0xff}),
		theme.Set(Ink, ink), theme.Set(Accent, accent), theme.Set(Placeholder, quiet)))
	for _, c := range []struct {
		what      string
		got, want color.NRGBA
	}{
		{"hover", RowInk(RowHover, th), alpha(ink, 0x0d)},
		{"selection", RowInk(RowSelect, th), alpha(accent, 0x24)},
		{"selection without the keyboard", RowInk(RowSelectIdle, th), alpha(ink, 0x24)},
		{"cursor", RowInk(RowCursor, th), accent},
		{"tree hover", fieldColor(TreeHover, th, rowHoverInk), alpha(ink, 0x0d)},
		{"branch icon", colorOr(TreeBranch, Accent, th), accent},
		{"header fill", headerLookIn(th).fill, alpha(ink, 0x08)},
		{"header rule", headerLookIn(th).rule, alpha(ink, 0x17)},
		{"titles", headerLookIn(th).ink, quiet},
		{"sorted title", headerLookIn(th).sorted, ink},
		{"sort chevron", headerLookIn(th).chevron, accent},
	} {
		if c.got != c.want {
			t.Errorf("the %s is %v in a theme of only base colours, want %v", c.what, c.got, c.want)
		}
	}
	// A theme that sets a row token has it as it is.
	set := color.NRGBA{R: 1, G: 2, B: 3, A: 4}
	own := theme.NewLive(theme.Make("own", theme.Set(RowSelect, set), theme.Set(Accent, accent)))
	if got := RowInk(RowSelect, own); got != set {
		t.Errorf("a theme's own selection fill is %v, want %v", got, set)
	}
	// What a selected, lit, ringed row paints holds only those colours.
	calls := 0
	tbl := rowTable(3, &calls)
	tbl.focused = true
	r := newTableRow(tbl, "0")
	r.sel.Jump(1)
	r.focus.Jump(1)
	r.hot.Jump(1)
	r.ring.Jump(1)
	want := map[color.NRGBA]bool{alpha(ink, 0x0d): true, alpha(accent, 0x24): true, accent: true}
	for _, op := range rrects(paintedIn(r, geom.Sz(400, 26), th)) {
		c := op.Fill.Solid
		if op.Stroke.Width > 0 {
			c = op.Stroke.Color
		}
		if !want[c] {
			t.Errorf("the row paints %v, a colour the theme never gave", c)
		}
	}
}

// Focus shows once: the cursor's ring while a row has the cursor, and the group's ring only while none does.
func TestTheGroupRingShowsOnlyWithNoCursorRow(t *testing.T) {
	th := theme.NewLive(Dark())
	box := geom.Sz(400, 300)
	ringed := func(ops []paint.Op) bool {
		for _, op := range rrects(ops) {
			if op.Stroke.Width > 0 && op.Rect.Size().W > box.W-4 && op.Rect.Size().H > box.H-4 {
				return true
			}
		}
		return false
	}
	calls := 0
	tbl := rowTable(5, &calls)
	tbl.focused, tbl.cue = true, ringCue{on: true, whole: true}
	if ringed(paintedIn(tbl, box, th)) {
		t.Error("a table with a cursor row draws the group's ring too")
	}
	tbl.SetKeys(nil, nil)
	if !ringed(paintedIn(tbl, box, th)) {
		t.Error("an empty table with the keyboard draws no ring")
	}
	g := rowGrid(5)
	g.focused, g.cue, g.selected = true, ringCue{on: true, whole: true}, 2
	g.th, g.rowH, g.view = th, 22, box
	if ringed(paintedIn(g, box, th)) {
		t.Error("a grid with a cursor row draws the group's ring too")
	}
	g.selected = -1
	if !ringed(paintedIn(g, box, th)) {
		t.Error("a grid with no row selected, and the keyboard, draws no ring")
	}
	tr := rowTree(5, &calls)
	tr.cue = ringCue{on: true, whole: true}
	if !ringed(paintedIn(tr, box, th)) {
		t.Error("a tree with no cursor row, and the keyboard, draws no ring")
	}
}

// A grid's cursor is a ring inside the row the keyboard is on: it shows as the grid has the keyboard by Tab, at the
// selected row, single or Multi, and fades in on every frame.
func TestAGridsCursorIsARingThatFadesIn(t *testing.T) {
	for _, multi := range []bool{false, true} {
		g := rowGrid(30)
		g.Multi = multi
		w, run := stage(t, &frame{child: g, size: geom.Sz(600, 400)})
		g.SetSelected(3, nil)
		run(5)
		if g.curIn.Value() != 0 {
			t.Fatalf("multi %v: the ring shows %v before the grid has the keyboard", multi, g.curIn.Value())
		}
		w.Input(input.KeyPress{Key: input.KeyTab})
		in := fades(t, "the cursor's ring", 1)
		for f := range 40 {
			run(1)
			in(f, g.curIn.Value())
		}
		if g.curIn.Value() < 0.999 || g.curY.Value() != 3 {
			t.Fatalf("multi %v: the ring is at %v on row %v, want 1 on row 3", multi, g.curIn.Value(), g.curY.Value())
		}
	}
}

// The Empty node shows in the middle of a view with no rows, fades out on every frame as rows come, and back in as
// they go.
func TestTheEmptyNodeFadesWithTheRows(t *testing.T) {
	calls := 0
	tbl := rowTable(0, &calls)
	tbl.Empty = NewLabel("Nothing here")
	_, run := stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	run(5)
	if !tbl.blank.held() || tbl.blank.in.Value() != 1 {
		t.Fatal("an empty table shows no Empty node")
	}
	if len(tbl.Children()) != 3 {
		t.Fatalf("an empty table holds %d children, want the titles, the rows and the note", len(tbl.Children()))
	}
	// Rows set with no UI jump in, so start the note's fade as a setter with one does.
	tbl.SetKeys(keys(10), nil)
	tbl.blank.in.Jump(1)
	tbl.blank.show(false, false, theme.NewLive(Dark()))
	out := fades(t, "the note going", 0)
	for f := range 40 {
		run(1)
		if tbl.blank.held() {
			out(f, tbl.blank.in.Value())
		}
	}
	if tbl.blank.held() || len(tbl.Children()) != 2 {
		t.Fatal("the note stays with rows in the table")
	}
	g := rowGrid(0)
	g.Empty = NewLabel("No messages")
	_, run = stage(t, &frame{child: g, size: geom.Sz(600, 400)})
	run(3)
	if len(g.Children()) != 1 || g.blank.in.Value() != 1 {
		t.Fatal("an empty grid shows no Empty node")
	}
	tr := rowTree(0, &calls)
	tr.Empty = NewLabel("No files")
	_, run = stage(t, &frame{child: tr, size: geom.Sz(600, 400)})
	run(3)
	if len(tr.Children()) != 2 || tr.blank.in.Value() != 1 {
		t.Fatal("an empty tree shows no Empty node")
	}
}

// A row's hover, its selection without the keyboard and its selection with it read apart in every theme, so a
// window that lost the keyboard keeps its selection plain and the pointer's light never passes for it.
func TestARowsHoverAndSelectionsReadApart(t *testing.T) {
	ground := color.NRGBA{R: 0xfa, G: 0xf8, B: 0xf0, A: 0xff}
	paper := theme.Make("paper",
		theme.Set(Background, ground),
		theme.Set(Ink, color.NRGBA{R: 0x20, G: 0x24, B: 0x30, A: 0xff}),
		theme.Set(Accent, color.NRGBA{R: 0x00, G: 0x6e, B: 0x3c, A: 0xff}))
	for name, th := range map[string]theme.Theme{"dark": Dark(), "light": Light(), "only base colours": paper} {
		live := theme.NewLive(th)
		bg := Background.Get(live)
		hover := onGround(RowInk(RowHover, live), bg)
		idle := onGround(RowInk(RowSelectIdle, live), bg)
		sel := onGround(RowInk(RowSelect, live), bg)
		for _, c := range []struct {
			what string
			a, b color.NRGBA
			min  float64
		}{
			{"the hover and the ground", hover, bg, 1.04},
			{"the selection without the keyboard and the hover", idle, hover, 1.15},
			{"the selection and the hover", sel, hover, 1.06},
		} {
			if r := paint.ContrastRatio(c.a, c.b); r < c.min {
				t.Errorf("%s: %s are %.3f:1 apart, want %.2f:1 or more", name, c.what, r, c.min)
			}
		}
	}
}

// A contrast theme fills a selected row with a tint of its highlight, the ring of the row the keys are on with the
// highlight, and a row under the pointer with half that tint, so the selection reads above the hover.
func TestAContrastThemeKeepsRowSelection(t *testing.T) {
	for name, th := range contrastThemes() {
		live := theme.NewLive(th)
		c := blackContrast
		if name == "Desert" {
			c = desertContrast
		}
		for _, tok := range []theme.Token[color.NRGBA]{RowSelect, RowSelectIdle} {
			under := onGround(RowInk(tok, live), c.Window)
			if r := paint.ContrastRatio(under, c.Window); r < 1.3 {
				t.Errorf("%s: %s is %.2f:1 from the window, want 1.3:1 or more", name, tok.Key(), r)
			}
			for _, hover := range []color.NRGBA{RowInk(RowHover, live), fieldColor(TreeHover, live, rowHoverInk)} {
				lit := onGround(hover, c.Window)
				if paint.ContrastRatio(under, c.Window) <= paint.ContrastRatio(lit, c.Window) {
					t.Errorf("%s: the hover %v reads as strong as %s %v", name, hover, tok.Key(), RowInk(tok, live))
				}
			}
		}
		if got := RowInk(RowCursor, live); got != c.Highlight {
			t.Errorf("%s: the cursor is %v, want the highlight %v", name, got, c.Highlight)
		}
		if got := headerLookIn(live).rule; got != c.WindowText {
			t.Errorf("%s: the title rule is %v, want the window text %v", name, got, c.WindowText)
		}
		if got := headerLookIn(live).fill; got.A != 0 {
			t.Errorf("%s: the titles are filled with %v, want nothing", name, got)
		}
	}
}

// HeightFor is the height a table lays out to show that many rows under its titles.
func TestATablesHeightForFitsItsRows(t *testing.T) {
	var calls int
	tb := rowTable(5, &calls)
	th := theme.NewLive(Dark())
	if got := tb.HeightFor(-1, th); got != TableHeaderHeight.Get(th) {
		t.Errorf("HeightFor(-1) = %v, want the titles' height", got)
	}
	_, run := stageLook(t, tb, Dark(), 1)
	run(2)
	if got, want := tb.HeightFor(5, th), tb.Header()+5*tb.rowH; got != want {
		t.Fatalf("HeightFor(5) = %v, want the %v the table lays its titles and 5 rows out in", got, want)
	}
}
