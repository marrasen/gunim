package widget

import (
	"fmt"
	"image/color"
	"slices"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// llRow is a row 30 tall that keeps every state its list tells it, and draws nothing, so what a frame draws is the
// list's own.
type llRow struct {
	key  Key
	told []RowState
}

func (r *llRow) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(c.Min.W, 30))
}

func (r *llRow) Paint(*paint.Painter, gunim.Frame, geom.Size, gunim.Children) {}

func (r *llRow) RowState(s RowState) { r.told = append(r.told, s) }

// now is the state the row was told last.
func (r *llRow) now() RowState {
	if len(r.told) == 0 {
		return RowState{}
	}
	return r.told[len(r.told)-1]
}

type llPicked struct{ Keys []Key }

// llList mounts l, 300 wide, at zoom in th, and fills it with rows 0 to n-1, 36 apart. It returns the window, a
// function that runs frames and the rows by key.
func llList(t *testing.T, l *List, n int, th theme.Theme, zoom float32) (w *gunim.Window, run func(int), rows map[Key]*llRow) {
	t.Helper()
	w, run = stageLook(t, &frame{child: l, size: geom.Sz(300, 400)}, th, zoom)
	rows = map[Key]*llRow{}
	run(1)
	do(t, w, func(u *gunim.UI) {
		Sync(l, u, keys(n), func(k Key) Key { return k }, func(k Key) *llRow {
			r := &llRow{key: k}
			rows[k] = r
			return r
		}, nil)
	})
	run(30)
	return w, run, rows
}

// llRect is where op's rectangle is drawn, in the window's logical pixels.
func llRect(op *paint.RRectOp) geom.Rect {
	return geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)}
}

// llSameRGB reports whether a and b are one colour, whatever their alpha.
func llSameRGB(a, b color.NRGBA) bool { return a.R == b.R && a.G == b.G && a.B == b.B }

// llFills returns the plain fills drawn in c's colour, at any alpha.
func llFills(ops []paint.Op, c color.NRGBA) []*paint.RRectOp {
	var out []*paint.RRectOp
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width == 0 && r.Fill.Solid.A > 0 && llSameRGB(r.Fill.Solid, c) &&
			r.Shadow.Blur == 0 && !llIsMark(r) {
			out = append(out, r)
		}
	}
	return out
}

// llIsMark reports whether r is a row mark: a fill no wider than a few pixels, which llFills leaves out.
func llIsMark(r *paint.RRectOp) bool { return llRect(r).Size().W < 2*RowMarkWidth.Default() }

// llMarks returns the row marks drawn in c's colour, at any alpha.
func llMarks(ops []paint.Op, c color.NRGBA) []*paint.RRectOp {
	var out []*paint.RRectOp
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width == 0 && r.Fill.Solid.A > 0 && llSameRGB(r.Fill.Solid, c) &&
			llIsMark(r) {
			out = append(out, r)
		}
	}
	return out
}

// llStrokes returns the rings drawn in c's colour, at any alpha.
func llStrokes(ops []paint.Op, c color.NRGBA) []*paint.RRectOp {
	var out []*paint.RRectOp
	for _, op := range ops {
		if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width > 0 && r.Stroke.Color.A > 0 && llSameRGB(r.Stroke.Color, c) {
			out = append(out, r)
		}
	}
	return out
}

// llRowRect is row i of a list of llRows, 300 wide. A window's zoom draws the same ops, at a scale of its own, and
// takes the pointer where they are.
func llRowRect(i int, _ float32) geom.Rect {
	return geom.Rc(0, float32(i)*36, 300, 30)
}

// llNear reports whether a and b are the same rectangle, to a pixel.
func llNear(a, b geom.Rect) bool {
	d := func(x, y float32) bool { return x-y < 1 && y-x < 1 }
	return d(a.Min.X, b.Min.X) && d(a.Min.Y, b.Min.Y) && d(a.Max.X, b.Max.X) && d(a.Max.Y, b.Max.Y)
}

// inside reports whether a lies inside b, to a hundredth of a pixel.
func llInside(a, b geom.Rect) bool {
	return a.Min.X >= b.Min.X-0.01 && a.Min.Y >= b.Min.Y-0.01 && a.Max.X <= b.Max.X+0.01 && a.Max.Y <= b.Max.Y+0.01
}

var llZooms = []float32{1, 1.5}

// The row under the pointer lights on a fill of RowHover that fades in on every frame, and out again as the
// pointer goes on; the row picked sits on the accent at 14%, and gets no hover over it. Each row learns its state.
func TestAListLightsTheRowUnderThePointerAndTellsItsRows(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.OnActivate = func(Key, *gunim.UI) gunim.Intent { return nil }
			l.SetSelected("2", nil)
			w, run, rows := llList(t, l, 5, Dark(), z)
			ink, accent := Ink.Default(), Accent.Default()
			if s := rows["2"].now(); !s.Selected || s.Hot || s.Cursor {
				t.Fatalf("the row picked was told %+v", s)
			}
			sel := llFills(w.Offscreen().Ops(), accent)
			if len(sel) != 1 || sel[0].Fill.Solid.A != 0x24 || !llNear(llRect(sel[0]), llRowRect(2, z)) {
				t.Fatalf("the selection is %v, want one fill of the accent at 14%% over row 2", sel)
			}
			// The row mark shows the row picked at 3:1 or more, at the middle of its left side.
			mark := llMarks(w.Offscreen().Ops(), accent)
			if len(mark) != 1 || mark[0].Fill.Solid.A != 0xff || !llInside(llRect(mark[0]), llRowRect(2, z)) {
				t.Fatalf("the row mark is %v, want one mark of the accent inside row 2", mark)
			}

			w.Input(input.PointerMove{Pos: geom.Pt(100, 15), Time: time.Now()})
			was := uint8(0)
			for f := range 30 {
				run(1)
				hot := llFills(w.Offscreen().Ops(), ink)
				if len(hot) > 1 {
					t.Fatalf("frame %d: %d hover fills", f, len(hot))
				}
				if len(hot) == 0 {
					if was > 0 {
						t.Fatalf("frame %d: the hover went out under a still pointer", f)
					}
					continue
				}
				if a := hot[0].Fill.Solid.A; a < was || a > 0x0d {
					t.Fatalf("frame %d: the hover's alpha went from %#x to %#x, want it rising to 0x0d", f, was, a)
				}
				if !llNear(llRect(hot[0]), llRowRect(0, z)) {
					t.Fatalf("frame %d: the hover is at %v, want row 0 at %v", f, llRect(hot[0]), llRowRect(0, z))
				}
				was = hot[0].Fill.Solid.A
			}
			if was != 0x0d || !rows["0"].now().Hot {
				t.Fatalf("the hover settled at %#x with row 0 told %+v; want Ink at 6%% and Hot", was, rows["0"].now())
			}

			// Over the row picked, the hover leaves row 0, fading, and shows nothing over the selection.
			w.Input(input.PointerMove{Pos: geom.Pt(100, (72 + 15)), Time: time.Now()})
			for f := range 60 {
				run(1)
				for _, h := range llFills(w.Offscreen().Ops(), ink) {
					if !llNear(llRect(h), llRowRect(0, z)) {
						t.Fatalf("frame %d: a hover at %v, over the row picked", f, llRect(h))
					}
					if h.Fill.Solid.A > was {
						t.Fatalf("frame %d: the hover leaving row 0 grew from %#x to %#x", f, was, h.Fill.Solid.A)
					}
					was = h.Fill.Solid.A
				}
			}
			if h := llFills(w.Offscreen().Ops(), ink); len(h) != 0 {
				t.Fatalf("hover fills %v after the pointer left the row", h)
			}
			if s := rows["2"].now(); !s.Selected || !s.Hot {
				t.Fatalf("the row picked, under the pointer, was told %+v", s)
			}
			if rows["0"].now().Hot {
				t.Fatal("row 0 still thinks the pointer is over it")
			}
		})
	}
}

// The list shows the keyboard with one mark: the ring inside the cursor's row while it has one, and the group's
// ring round the list only while it has none.
func TestAListShowsItsFocusWithOneMark(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.OnActivate = func(Key, *gunim.UI) gunim.Intent { return nil }
			w, run, rows := llList(t, l, 5, Dark(), z)
			ring := focusInk(theme.NewLive(Dark()))
			w.Input(input.KeyPress{Key: input.KeyTab})
			for f := range 40 {
				run(1)
				marks := llStrokes(w.Offscreen().Ops(), ring)
				if len(marks) > 1 {
					for _, m := range marks {
						t.Logf("%v %+v", llRect(m), m.Stroke)
					}
					t.Fatalf("frame %d: %d focus marks, want one", f, len(marks))
				}
				for _, m := range marks {
					if !llInside(llRect(m), llRowRect(0, z)) {
						t.Fatalf("frame %d: the focus mark at %v leaves the cursor's row %v", f, llRect(m), llRowRect(0, z))
					}
				}
			}
			marks := llStrokes(w.Offscreen().Ops(), ring)
			if len(marks) != 1 || marks[0].Stroke.Color.A != 0xff {
				t.Fatalf("focus marks %v, want the cursor's ring in full", marks)
			}
			if !rows["0"].now().Cursor {
				t.Fatal("the cursor's row was not told it has the cursor")
			}
			w.Input(input.KeyPress{Key: input.KeyDown})
			run(40)
			if rows["0"].now().Cursor || !rows["1"].now().Cursor {
				t.Fatalf("after Down rows 0 and 1 were told %+v and %+v", rows["0"].now(), rows["1"].now())
			}
			if m := llStrokes(w.Offscreen().Ops(), ring); len(m) != 1 || !llInside(llRect(m[0]), llRowRect(1, z)) {
				t.Fatalf("after Down the focus marks are %v, want one inside row 1", m)
			}

			// A list with no rows has no cursor row: the group's ring shows round it.
			e := NewList()
			e.OnActivate = func(Key, *gunim.UI) gunim.Intent { return nil }
			w2, run2 := stageLook(t, &frame{child: e, size: geom.Sz(300, 200)}, Dark(), z)
			run2(2)
			w2.Input(input.KeyPress{Key: input.KeyTab})
			run2(40)
			var group *paint.RRectOp
			for _, op := range w2.Offscreen().Ops() {
				if r, ok := op.(*paint.RRectOp); ok && r.Stroke.Width > 0 {
					group = r
				}
			}
			if group == nil || !llNear(llRect(group).Inset(geom.Uniform(-0.5)), geom.Rc(0, 0, 300, 200)) {
				t.Fatalf("an empty list with the keyboard drew %v, want the group's ring round it", group)
			}
		})
	}
}

// With Multi, clicks with Ctrl and Shift pick rows, and each run of rows picked next to each other shows as one
// band; while a row fades in or out, no two bands lie over each other.
func TestAListWithMultiPicksRowsAndShowsRuns(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.Multi = true
			l.OnSelect = func(keys []Key, _ *gunim.UI) gunim.Intent { return llPicked{keys} }
			w, run, rows := llList(t, l, 6, Dark(), z)
			accent := Accent.Default()
			at := func(i int) geom.Point { return geom.Pt(100, (float32(i)*36 + 15)) }
			bands := func(f int) []geom.Rect {
				var out []geom.Rect
				for _, op := range llFills(w.Offscreen().Ops(), accent) {
					r := llRect(op)
					for _, o := range out {
						if r.Min.Y < o.Max.Y-0.5 && o.Min.Y < r.Max.Y-0.5 {
							t.Fatalf("frame %d: bands %v and %v lie over each other", f, o, r)
						}
					}
					out = append(out, r)
				}
				return out
			}
			step := func(n int) {
				for f := range n {
					run(1)
					bands(f)
				}
			}
			press(w, at(1), 1, 0)
			step(2)
			press(w, at(2), 1, input.ModControl)
			step(2)
			press(w, at(4), 1, input.ModControl)
			step(40)
			if got := l.SelectedKeys(); !slices.Equal(got, []Key{"1", "2", "4"}) {
				t.Fatalf("picked %v, want 1, 2 and 4", got)
			}
			if !rows["4"].now().Selected || rows["3"].now().Selected {
				t.Fatalf("rows 3 and 4 told %+v and %+v", rows["3"].now(), rows["4"].now())
			}
			b := bands(0)
			want := []geom.Rect{{Min: llRowRect(1, z).Min, Max: llRowRect(2, z).Max}, llRowRect(4, z)}
			if len(b) != 2 || !llNear(b[0], want[0]) || !llNear(b[1], want[1]) {
				t.Fatalf("bands %v, want one over rows 1 and 2 and one over row 4: %v", b, want)
			}
			var last llPicked
			for _, in := range sent(w) {
				if p, ok := in.(llPicked); ok {
					last = p
				}
			}
			if !slices.Equal(last.Keys, []Key{"1", "2", "4"}) {
				t.Fatalf("OnSelect last told %v", last.Keys)
			}

			// Shift from row 4, the last picked, to row 0 picks the run between.
			press(w, at(0), 1, input.ModShift)
			step(40)
			if got := l.SelectedKeys(); !slices.Equal(got, []Key{"0", "1", "2", "3", "4"}) {
				t.Fatalf("Shift picked %v, want 0 to 4", got)
			}
			if b := bands(0); len(b) != 1 || !llNear(b[0], geom.Rect{Min: llRowRect(0, z).Min, Max: llRowRect(4, z).Max}) {
				t.Fatalf("bands %v, want one over rows 0 to 4", b)
			}

			// Escape lets them all go, and Ctrl+A picks every row.
			w.Input(input.KeyPress{Key: input.KeyEscape})
			step(40)
			if got := l.SelectedKeys(); len(got) != 0 || len(bands(0)) != 0 {
				t.Fatalf("after Escape %v picked, with bands %v", got, bands(0))
			}
			w.Input(input.KeyPress{Key: input.KeyA, Mods: input.ModControl})
			step(40)
			if got := l.SelectedKeys(); len(got) != 6 {
				t.Fatalf("Ctrl+A picked %v", got)
			}
			// Shift+Down from the cursor's row, row 0 where the last click was, picks it and the row under it.
			w.Input(input.KeyPress{Key: input.KeyEscape})
			w.Input(input.KeyPress{Key: input.KeyDown, Mods: input.ModShift})
			step(40)
			if got := l.SelectedKeys(); !slices.Equal(got, []Key{"0", "1"}) {
				t.Fatalf("Shift+Down from row 0 picked %v, want 0 and 1", got)
			}
		})
	}
}

// A lifted row has a body of its own, so the rows it passes stay hidden under it, an edge and a shadow, and the
// place it lands in is outlined. A drag carried back and let go where it began leaves the order, and the lift and
// the outline fade out on every frame.
func TestALiftedRowHasABodyAndMarksWhereItLands(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.OnReorder = func(keys []Key, u *gunim.UI) gunim.Intent { return reordered{keys} }
			w, run, _ := llList(t, l, 5, Dark(), z)
			th := theme.NewLive(Dark())
			body, slot := raisedFill(th), groundMix(ReorderSlot, th, 0.12)
			lifted := func() *paint.RRectOp {
				for _, op := range w.Offscreen().Ops() {
					if r, ok := op.(*paint.RRectOp); ok && r.Shadow.Blur > 0 && llSameRGB(r.Fill.Solid, body) {
						return r
					}
				}
				return nil
			}
			w.Input(input.PointerDown{Pos: geom.Pt(100, 15), Button: input.ButtonPrimary, Clicks: 1})
			for y := float32(15); y <= 75; y += 10 {
				w.Input(input.PointerMove{Pos: geom.Pt(100, y)})
				run(1)
				// The outline starts at the row's own place, and only ever lies on a row's place or between two.
				for _, o := range llStrokes(w.Offscreen().Ops(), slot) {
					if r := llRect(o); r.Min.Y < -0.01 || r.Max.Y > 5*36 || r.Size().W < 299 {
						t.Fatalf("at y %v the landing outline is at %v", y, r)
					}
				}
			}
			run(30)
			op := lifted()
			if op == nil || op.Fill.Solid.A != 0xff || op.Inset[0].Spread != 1 || op.Shadow.Color.A == 0 {
				t.Fatalf("the lifted row drew %+v, want an opaque body with a 1 px edge and a shadow", op)
			}
			if got := llRect(op); !llNear(got, geom.Rc(0, 60, 300, 30)) {
				t.Fatalf("the lifted body is at %v, want under the pointer at %v", got, geom.Rc(0, 60, 300, 30))
			}
			if s := llStrokes(w.Offscreen().Ops(), slot); len(s) != 1 || !llInside(llRect(s[0]), llRowRect(2, z)) {
				t.Fatalf("the landing outline is %v, want one inside row 2's place %v", s, llRowRect(2, z))
			}
			// Back where it began, and let go: nothing moves.
			for y := float32(65); y >= 15; y -= 10 {
				w.Input(input.PointerMove{Pos: geom.Pt(100, y)})
				run(1)
			}
			w.Input(input.PointerUp{Pos: geom.Pt(100, 15), Button: input.ButtonPrimary})
			was := uint8(0xff)
			for f := range 60 {
				run(1)
				if op := lifted(); op != nil {
					if op.Fill.Solid.A > was {
						t.Fatalf("frame %d: the lift came back, from %#x to %#x", f, was, op.Fill.Solid.A)
					}
					was = op.Fill.Solid.A
				}
			}
			if lifted() != nil || len(llStrokes(w.Offscreen().Ops(), slot)) != 0 {
				t.Fatal("the lift or the landing outline stayed after the drop")
			}
			if !slices.Equal(l.Keys(), keys(5)) {
				t.Fatalf("a drag let go where it began left the order %v", l.Keys())
			}
			for _, in := range sent(w) {
				if _, ok := in.(reordered); ok {
					t.Fatalf("a drag let go where it began sent %v", in)
				}
			}
		})
	}
}

// A row taken out of the list while the pointer carries it ends the drag: the drop that follows sends nothing, and
// the key gone stays gone.
func TestARowRemovedMidDragStaysGone(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.OnReorder = func(keys []Key, u *gunim.UI) gunim.Intent { return reordered{keys} }
			w, run, _ := llList(t, l, 5, Dark(), z)
			w.Input(input.PointerDown{Pos: geom.Pt(100, 15), Button: input.ButtonPrimary, Clicks: 1})
			for y := float32(15); y <= 95; y += 10 {
				w.Input(input.PointerMove{Pos: geom.Pt(100, y)})
				run(1)
			}
			do(t, w, func(u *gunim.UI) {
				Sync(l, u, []Key{"1", "2", "3", "4"}, func(k Key) Key { return k },
					func(k Key) *llRow { return &llRow{key: k} }, nil)
			})
			for y := float32(95); y <= 135; y += 10 {
				w.Input(input.PointerMove{Pos: geom.Pt(100, y)})
				run(1)
			}
			w.Input(input.PointerUp{Pos: geom.Pt(100, 135), Button: input.ButtonPrimary})
			run(90)
			if want := []Key{"1", "2", "3", "4"}; !slices.Equal(l.Keys(), want) {
				t.Fatalf("keys %v after the drop, want %v", l.Keys(), want)
			}
			for _, in := range sent(w) {
				if _, ok := in.(reordered); ok {
					t.Fatalf("the drop of a row gone sent %v", in)
				}
			}
			if l.lift.Value() > 0.001 || l.DragHeld() {
				t.Fatalf("the lift is at %v, held %v, after the row went", l.lift.Value(), l.DragHeld())
			}
		})
	}
}

// llEmpty paints one fill in a colour of its own, 120 by 40.
type llEmpty struct{}

var llEmptyInk = color.NRGBA{R: 0x12, G: 0x34, B: 0x56, A: 0xff}

func (llEmpty) Layout(c gunim.Constraints, _ gunim.Frame, _ gunim.Children) geom.Size {
	return c.Constrain(geom.Sz(120, 40))
}

func (llEmpty) Paint(p *paint.Painter, _ gunim.Frame, box geom.Size, _ gunim.Children) {
	p.RRect(geom.Rect{Max: box.Point()}, 0, paint.Solid(llEmptyInk))
}

// A list with no rows shows its empty node; rows coming fade it out, and the last row going fades it in again.
func TestAnEmptyListShowsItsEmptyNode(t *testing.T) {
	l := NewList()
	l.SetEmpty(llEmpty{}, nil)
	w, run := stageLook(t, &frame{child: l, size: geom.Sz(300, 200)}, Dark(), 1)
	run(2)
	if f := llFills(w.Offscreen().Ops(), llEmptyInk); len(f) != 1 {
		t.Fatalf("an empty list drew its empty node %d times", len(f))
	}
	do(t, w, func(u *gunim.UI) {
		Sync(l, u, keys(2), func(k Key) Key { return k }, func(k Key) *llRow { return &llRow{key: k} }, nil)
	})
	run(60)
	if f := llFills(w.Offscreen().Ops(), llEmptyInk); len(f) != 0 {
		t.Fatal("the empty node stayed with rows in the list")
	}
	do(t, w, func(u *gunim.UI) {
		Sync(l, u, nil, func(k Key) Key { return k }, func(k Key) *llRow { return &llRow{key: k} }, nil)
	})
	run(60)
	if f := llFills(w.Offscreen().Ops(), llEmptyInk); len(f) != 1 {
		t.Fatal("the empty node did not come back as the last row went")
	}
}

// A light theme that sets only its base colours gets rows made from them: the hover from its ink, the selection
// from its accent, and a lifted row from its ground.
func TestRowsFollowALightThemeThatSetsOnlyItsBaseColours(t *testing.T) {
	ink := color.NRGBA{R: 0x20, G: 0x22, B: 0x28, A: 0xff}
	accent := color.NRGBA{R: 0xc0, G: 0x40, B: 0x80, A: 0xff}
	ground := color.NRGBA{R: 0xfa, G: 0xf8, B: 0xf0, A: 0xff}
	paper := theme.Make("paper", theme.Set(Ink, ink), theme.Set(Accent, accent), theme.Set(Background, ground))
	th := theme.NewLive(paper)
	if got := rowHoverInk(th); got != (color.NRGBA{R: ink.R, G: ink.G, B: ink.B, A: 0x0d}) {
		t.Errorf("the hover is %v, want the ink at 6%%", got)
	}
	if got := rowSelectInk(th); got != (color.NRGBA{R: accent.R, G: accent.G, B: accent.B, A: 0x24}) {
		t.Errorf("the selection is %v, want the accent at 14%%", got)
	}
	if got := rowCursorInk(th); got != accent {
		t.Errorf("the cursor's ring is %v, want the accent", got)
	}
	for _, c := range []struct {
		name string
		got  color.NRGBA
	}{
		{"lifted edge", groundMix(ReorderLiftEdge, th, 0.16)},
		{"landing outline", groundMix(ReorderSlot, th, 0.12)},
	} {
		if c.got.R < 0xc0 || c.got.G < 0xc0 || c.got.B < 0xc0 {
			t.Errorf("the %s is %v, dark on a light ground", c.name, c.got)
		}
	}

	// The lifted row stands raised, lighter than the ground, as it is on a dark one.
	if lift := raisedFill(th); luma(lift) <= luma(ground) {
		t.Errorf("the lifted row is %v, sunk into the ground %v", lift, ground)
	}
	if lift, bg := raisedFill(theme.NewLive(Dark())), Background.Default(); luma(lift) <= luma(bg) {
		t.Errorf("on the dark theme the lifted row is %v, sunk into the ground %v", lift, bg)
	}

	l := NewList()
	l.OnActivate = func(Key, *gunim.UI) gunim.Intent { return nil }
	l.SetSelected("1", nil)
	w, run, _ := llList(t, l, 3, paper, 1)
	w.Input(input.PointerMove{Pos: geom.Pt(100, 15), Time: time.Now()})
	run(40)
	if f := llFills(w.Offscreen().Ops(), accent); len(f) != 1 || f[0].Fill.Solid.A != 0x24 {
		t.Errorf("the list's selection is %v, want the theme's accent at 14%%", f)
	}
	if f := llFills(w.Offscreen().Ops(), ink); len(f) != 1 || f[0].Fill.Solid.A != 0x0d {
		t.Errorf("the list's hover is %v, want the theme's ink at 6%%", f)
	}
}

// A lifted row lands in the nearest slot. Carried down or up, it passes its neighbour as its middle passes the
// middle of the way between its two places: 18 px for rows 30 tall and 36 apart, the same both ways.
func TestALiftedRowLandsInTheNearestSlot(t *testing.T) {
	for _, z := range llZooms {
		t.Run(fmt.Sprint(z), func(t *testing.T) {
			l := NewList()
			l.OnReorder = func(keys []Key, u *gunim.UI) gunim.Intent { return reordered{keys} }
			w, run, _ := llList(t, l, 5, Dark(), z)
			carry := func(k Key, from float32, dir float32, at func(d float32) int) {
				t.Helper()
				w.Input(input.PointerDown{Pos: geom.Pt(100, from), Button: input.ButtonPrimary, Clicks: 1})
				for d := float32(1); d <= 30; d++ {
					w.Input(input.PointerMove{Pos: geom.Pt(100, from+dir*d)})
					run(1)
					if !l.drag.active {
						continue
					}
					if got, want := slices.Index(l.dropOrder(), k), at(d); got != want {
						t.Fatalf("row %s carried %v px lands at %d, want %d", k, dir*d, got, want)
					}
				}
				w.Input(input.PointerUp{Pos: geom.Pt(100, from+dir*30), Button: input.ButtonPrimary})
				run(60)
			}
			carry("0", 15, 1, func(d float32) int {
				if d > 18 {
					return 1
				}
				return 0
			})
			if want := []Key{"1", "0", "2", "3", "4"}; !slices.Equal(l.Keys(), want) {
				t.Fatalf("after the drag down the order is %v, want %v", l.Keys(), want)
			}
			carry("3", 3*36+15, -1, func(d float32) int {
				if d >= 18 {
					return 2
				}
				return 3
			})
			if want := []Key{"1", "0", "3", "2", "4"}; !slices.Equal(l.Keys(), want) {
				t.Fatalf("after the drag up the order is %v, want %v", l.Keys(), want)
			}
		})
	}
}

// With NoHover the list draws no fill under the row under the pointer, and still tells the row it is hot, so the
// row lights itself.
func TestAListWithNoHoverLeavesTheHoverToItsRows(t *testing.T) {
	l := NewList()
	l.OnActivate = func(Key, *gunim.UI) gunim.Intent { return nil }
	l.NoHover = true
	w, run, rows := llList(t, l, 3, Dark(), 1)
	w.Input(input.PointerMove{Pos: geom.Pt(100, 15), Time: time.Now()})
	for f := range 30 {
		run(1)
		if h := llFills(w.Offscreen().Ops(), Ink.Default()); len(h) != 0 {
			t.Fatalf("frame %d: a list with NoHover drew hover fills %v", f, h)
		}
	}
	if !rows["0"].now().Hot {
		t.Fatal("the row under the pointer was not told it is hot")
	}
}
