package widget

import (
	"image/color"
	"math"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

var chipNames = []string{"Activity log.txt", "Notes.md", "Pair work.md", "Pairing setup.md", "Photos", "Relays.json"}

// chipGrid stages a grid of names, n rows, in a box 400 by 300, that selects the row the text typed finds, and
// gives it the keyboard.
func chipGrid(t *testing.T, n int) (g *DataGrid, w *gunim.Window, run func(int)) {
	g = NewDataGrid(GridColumn{Title: "Name"})
	g.Row = func(i int) (GridRow, bool) {
		return GridRow{Cells: [][]GridSpan{{{Text: chipNames[i%len(chipNames)]}}}}, true
	}
	g.rows = n
	g.OnType = func(text string, u *gunim.UI) gunim.Intent {
		if i := FindTyped(text, g.rows, g.Selected(), func(i int) string { return chipNames[i%len(chipNames)] }); i >= 0 {
			g.SetSelected(i, u)
		}
		return nil
	}
	w, run = stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	type focus struct{}
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ focus, u *gunim.UI) { u.Focus(g) })
	if err := w.Client().Patch("stage", focus{}); err != nil {
		t.Fatal(err)
	}
	run(30)
	return g, w, run
}

// chipStatus returns the status the chip tells a screen reader of, or nil.
func chipStatus(w *gunim.Window) *access.Node {
	for _, n := range findAll(w.Access().Root, access.RoleStatus) {
		if strings.HasPrefix(n.Name, "Find") {
			return n
		}
	}
	return nil
}

func TestADataGridShowsWhatWasTypedInAChipThatFadesAfterThePause(t *testing.T) {
	g, w, run := chipGrid(t, 6)
	chip := g.typed.Chip().(*typeChip)
	w.Input(input.TextInput{Text: "p"})
	w.Input(input.TextInput{Text: "a"})
	run(1)
	if g.Selected() != 2 {
		t.Fatalf("typing pa selected row %d, want 2", g.Selected())
	}
	// It fades in, and shows on every frame while the search is under way, saying what was typed.
	for f := range int(TypeAheadPause / (time.Second / 60)) {
		// The spring may swing a little past 1; the paint keeps the fade between 0 and 1.
		if v := chip.in.Value(); v < -0.001 || v > 1.05 {
			t.Fatalf("frame %d: the chip is at %v, far outside 0 to 1", f, v)
		}
		if s := chipStatus(w); s == nil || s.Name != "Find pa" {
			t.Fatalf("frame %d: a screen reader hears %v, want a status \"Find pa\"", f, s)
		} else if f > 15 {
			// At rest, at the bottom right, TypeAheadInset in from the corner: no scroll bar shows for 6 rows.
			in := TypeAheadInset.Default()
			if d := s.Bounds.Max.Sub(geom.Pt(400-in, 300-in)); d.X*d.X+d.Y*d.Y > 0.25 {
				t.Fatalf("frame %d: the chip ends at %v, want %v", f, s.Bounds.Max, geom.Pt(400-in, 300-in))
			}
			if s.Bounds.Size().H != TypeAheadHeight.Default() {
				t.Fatalf("frame %d: the chip is %v tall, want %v", f, s.Bounds.Size().H, TypeAheadHeight.Default())
			}
		}
		if f > 15 && chip.in.Value() < 0.99 {
			t.Fatalf("frame %d: the chip is at %v while the search is under way, want 1", f, chip.in.Value())
		}
		run(1)
	}
	// Then it fades out on its own, and the grid itself stays still the while: only the chip moves.
	for f := range 60 {
		if g.Step(0) {
			t.Fatalf("frame %d of the fade: the grid moves with its chip", f)
		}
		run(1)
	}
	if v := chip.in.Value(); v > 0.005 {
		t.Fatalf("the chip is still at %v a second after the search ended", v)
	}
	if s := chipStatus(w); s != nil {
		t.Fatalf("a screen reader still hears %q after the search ended", s.Name)
	}
	if chip.WakeIn() != 0 {
		t.Fatalf("the chip asks for a frame in %v once it is gone", chip.WakeIn())
	}
}

func TestATypeAheadChipStandsClearOfTheScrollBarAndGoesOnAClick(t *testing.T) {
	g, w, run := chipGrid(t, 600)
	chip := g.typed.Chip().(*typeChip)
	w.Input(input.TextInput{Text: "n"})
	run(20)
	s := chipStatus(w)
	if s == nil || s.Name != "Find n" {
		t.Fatalf("a screen reader hears %v, want \"Find n\"", s)
	}
	in := TypeAheadInset.Default()
	if want := 400 - GridBarWidth.Default() - in; s.Bounds.Max.X > want+0.5 {
		t.Fatalf("the chip ends at %v, over the scroll bar; want %v", s.Bounds.Max.X, want)
	}
	// A press of the pointer ends the search, and the chip goes with it.
	w.Input(input.PointerDown{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary})
	w.Input(input.PointerUp{Pos: geom.Pt(100, 100), Button: input.ButtonPrimary})
	run(40)
	if v := chip.in.Value(); v > 0.005 {
		t.Fatalf("the chip is at %v after a click", v)
	}
}

func TestATileGridShowsWhatWasTypedInAChip(t *testing.T) {
	g := NewTileGrid(geom.Sz(80, 80))
	g.Tile = func(int) gunim.Node { return newSpot(80, 80) }
	g.SetLen(12, nil)
	g.OnType = func(string, *gunim.UI) gunim.Intent { return nil }
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	type focus struct{}
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ focus, u *gunim.UI) { u.Focus(g) })
	if err := w.Client().Patch("stage", focus{}); err != nil {
		t.Fatal(err)
	}
	run(2)
	w.Input(input.TextInput{Text: "ph"})
	run(20)
	s := chipStatus(w)
	if s == nil || s.Name != "Find ph" {
		t.Fatalf("a screen reader hears %v, want \"Find ph\"", s)
	}
	in := TypeAheadInset.Default()
	if d := s.Bounds.Max.Sub(geom.Pt(400-in, 300-in)); d.X*d.X+d.Y*d.Y > 0.25 {
		t.Fatalf("the chip ends at %v, want %v", s.Bounds.Max, geom.Pt(400-in, 300-in))
	}
	run(90)
	if chipStatus(w) != nil {
		t.Fatal("the chip still shows after the search ended")
	}
}

// chipOps lays out and paints a chip showing "pa" in th.
func chipOps(t *testing.T, th *theme.Live) (geom.Size, []*paint.RRectOp) {
	t.Helper()
	a := &TypeAhead{}
	c := a.Chip().(*typeChip)
	c.shown = "pa"
	c.in.Jump(1)
	size := c.Layout(gunim.Loose(geom.Sz(400, 300)), gunim.Frame{Scale: 1, Theme: th}, gunim.Children{})
	return size, rrects(paintedIn(c, size, th))
}

// chipCard returns the chip's fill and its edge among ops.
func chipCard(t *testing.T, ops []*paint.RRectOp) (fill, edge color.NRGBA) {
	t.Helper()
	for _, op := range ops {
		if op.Fill.Solid.A > 0 && fill.A == 0 {
			fill = op.Fill.Solid
		}
		if op.Stroke.Width > 0 {
			edge = op.Stroke.Color
		}
	}
	if fill.A == 0 || edge.A == 0 {
		t.Fatalf("no card among %d shapes", len(ops))
	}
	return fill, edge
}

func TestATypeAheadChipTakesTheMenusColoursInAnAppsTheme(t *testing.T) {
	white := color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}
	edge := color.NRGBA{R: 0xd5, G: 0xd9, B: 0xe0, A: 0xff}
	green := color.NRGBA{R: 0x1f, G: 0x6f, B: 0x3a, A: 0xff}
	th := theme.NewLive(theme.Make("app", theme.Set(Background, white),
		theme.Set(Ink, color.NRGBA{R: 0x1d, G: 0x22, B: 0x2b, A: 0xff}), theme.Set(Accent, green),
		theme.Set(MenuFill, white), theme.Set(MenuBorder, edge)))
	_, ops := chipOps(t, th)
	if f, e := chipCard(t, ops); f != white || e != edge {
		t.Errorf("the chip is %v edged %v, want the menu's %v edged %v", f, e, white, edge)
	}
	if got := colorOr(GridMark, Accent, th); got != green {
		t.Errorf("a grid's mark is %v, want the app's accent %v", got, green)
	}

	hc := theme.NewLive(theme.Make("contrast", Contrast(blackContrast)...))
	_, ops = chipOps(t, hc)
	if f, e := chipCard(t, ops); f != blackContrast.Window || e != blackContrast.WindowText {
		t.Errorf("in a contrast theme the chip is %v edged %v, want the window %v edged in its text %v", f, e,
			blackContrast.Window, blackContrast.WindowText)
	}
	if got := colorOr(GridMark, Accent, hc); got != blackContrast.Highlight {
		t.Errorf("in a contrast theme a grid's mark is %v, want the highlight %v", got, blackContrast.Highlight)
	}
	if got := colorOr(TypeAheadInk, Ink, hc); got != blackContrast.WindowText {
		t.Errorf("in a contrast theme the text typed is %v, want the window text %v", got, blackContrast.WindowText)
	}
}

func TestATypeAheadChipGrowsWithTheText(t *testing.T) {
	size, _ := chipOps(t, theme.NewLive(Dark()))
	big, _ := chipOps(t, theme.NewLive(theme.ScaleText(Dark(), 1.25)))
	if want := TypeAheadHeight.Default() * 1.25; big.H != want {
		t.Errorf("at 125%% text the chip is %v tall, want %v", big.H, want)
	}
	if big.W <= size.W {
		t.Errorf("at 125%% text the chip is %v wide, no wider than %v", big.W, size.W)
	}
}

func TestADataGridsSelectionRunsTheWholeWidthWhileNoScrollBarShows(t *testing.T) {
	for _, c := range []struct {
		rows int
		want float32
	}{{6, 400}, {600, 400 - GridBarWidth.Default()}} {
		g, w, run := chipGrid(t, c.rows)
		w.Input(input.KeyPress{Key: input.KeyDown})
		run(30)
		r, ok := g.RowRect(g.Selected())
		if !ok || r.Size().W != c.want {
			t.Fatalf("%d rows: row %d is %v wide, want %v", c.rows, g.Selected(), r.Size().W, c.want)
		}
		// The selection's band stands RowInset in from the edge the rows end at. Its mark, a few pixels wide, is apart.
		band := false
		for _, op := range rrects(w.Offscreen().Ops()) {
			b := geom.Rect{Min: op.Transform.Apply(op.Rect.Min), Max: op.Transform.Apply(op.Rect.Max)}
			if op.Fill.Solid.A > 0 && b.Min.Y >= r.Min.Y-0.5 && b.Max.Y <= r.Max.Y+0.5 && b.Size().H > r.Size().H/2 &&
				b.Min.X == RowInset.Default() && b.Size().W > 2*RowMarkWidth.Default() {
				band = true
				if want := c.want - RowInset.Default(); b.Max.X < want-0.5 || b.Max.X > want+0.5 {
					t.Errorf("%d rows: the selection ends at %v, want %v", c.rows, b.Max.X, want)
				}
			}
		}
		if !band {
			t.Errorf("%d rows: no selection band was drawn", c.rows)
		}
	}
}

// typeFrames times frames of text typed at node, a letter every tenth frame, with the chip showing it.
func typeFrames(b *testing.B, w *gunim.Window, node gunim.Node) {
	type focus struct{}
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ focus, u *gunim.UI) { u.Focus(node) })
	if err := w.Client().Patch("stage", focus{}); err != nil {
		b.Fatal(err)
	}
	w.Frame(time.Second / 120)
	b.ReportAllocs()
	b.ResetTimer()
	for i := range b.N {
		if i%10 == 0 {
			w.Input(input.TextInput{Text: string(rune('a' + i/10%26))})
		}
		w.Frame(time.Second / 120)
	}
}

func BenchmarkDataGrid100000TypeAhead(b *testing.B) {
	g, w := benchGrid(b, 100_000)
	g.OnType = func(text string, u *gunim.UI) gunim.Intent { return nil }
	typeFrames(b, w, g)
}

func BenchmarkTileGrid100000TypeAhead(b *testing.B) {
	g := NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(int) gunim.Node { return &blank{} }
	g.n = 100_000
	g.OnType = func(text string, u *gunim.UI) gunim.Intent { return nil }
	w, _ := stage(b, &frame{child: g, size: geom.Sz(600, 500)})
	typeFrames(b, w, g)
}

// typedGrid is a grid of names in a box 400 by 300, staged in th at zoom, given the keyboard, with "pa" typed at it
// once settle frames have run. With late set, OnType is given only once the grid is mounted.
func typedGrid(t *testing.T, th theme.Theme, zoom float32, late bool) (g *DataGrid, w *gunim.Window, run func(int)) {
	t.Helper()
	g = NewDataGrid(GridColumn{Title: "Name"})
	g.Row = func(i int) (GridRow, bool) { return GridRow{Cells: [][]GridSpan{{{Text: chipNames[i]}}}}, true }
	g.rows = len(chipNames)
	onType := func(string, *gunim.UI) gunim.Intent { return nil }
	if !late {
		g.OnType = onType
	}
	w, run = stageLook(t, &frame{child: g, size: geom.Sz(400, 300)}, th, zoom)
	run(2)
	type focus struct{}
	gunim.RegisterPatch(w, "stage", func(_ gunim.Node, _ focus, u *gunim.UI) {
		g.OnType = onType
		u.Focus(g)
	})
	if err := w.Client().Patch("stage", focus{}); err != nil {
		t.Fatal(err)
	}
	run(10)
	w.Input(input.TextInput{Text: "pa"})
	run(20)
	return g, w, run
}

func TestATypeAheadChipAtRestStandsOnWholePixels(t *testing.T) {
	for _, zoom := range []float32{1, 1.5} {
		for name, th := range map[string]theme.Theme{"dark": Dark(), "text at 125%": theme.ScaleText(Dark(), 1.25)} {
			_, w, _ := typedGrid(t, th, zoom, false)
			var card *paint.RRectOp
			for _, op := range rrects(w.Offscreen().Ops()) {
				if op.Shadow.Color.A > 0 && op.Fill.Solid == MenuFill.Default() {
					card = op
				}
			}
			if card == nil {
				t.Fatalf("zoom %v, %s: no chip was drawn", zoom, name)
			}
			for _, pt := range []geom.Point{card.Transform.Apply(card.Rect.Min), card.Transform.Apply(card.Rect.Max)} {
				for _, v := range []float32{pt.X * zoom, pt.Y * zoom} {
					if d := v - float32(math.Round(float64(v))); d < -0.01 || d > 0.01 {
						t.Errorf("zoom %v, %s: the chip's card %v has an edge at %v device pixels, between pixels",
							zoom, name, card.Rect, v)
					}
				}
			}
		}
	}
}

func TestADataGridGivenOnTypeOnceMountedShowsTheChip(t *testing.T) {
	_, w, _ := typedGrid(t, Dark(), 1, true)
	if s := chipStatus(w); s == nil || s.Name != "Find pa" {
		t.Fatalf("a screen reader hears %v, want \"Find pa\"", s)
	}
}
