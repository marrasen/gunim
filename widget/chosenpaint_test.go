package widget

import (
	"image/color"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// The widgets draw the cues chosenStates counts on. Each test here looks for the cue in what the widget paints.

// marksIn returns the row marks among ops, where they are drawn: fills RowMarkWidth wide in the mark's ink, at any
// strength.
func marksIn(ops []paint.Op, th *theme.Live) []geom.Rect {
	var out []geom.Rect
	ink := rowMarkInk(th)
	for _, r := range rrects(ops) {
		box := geom.Rect{Min: r.Transform.Apply(r.Rect.Min), Max: r.Transform.Apply(r.Rect.Max)}
		c := r.Fill.Solid
		if r.Stroke.Width == 0 && c.A > 0 && c.R == ink.R && c.G == ink.G && c.B == ink.B &&
			abs32(r.Rect.Size().W-RowMarkWidth.Get(th)) < 0.01 {
			out = append(out, box)
		}
	}
	return out
}

// A menu's lit row carries the row mark at its left, at its middle, and the other rows none.
func TestAMenusLitRowCarriesTheRowMark(t *testing.T) {
	for name, base := range map[string]theme.Theme{"dark": Dark(), "light": Light()} {
		m, size, live := settledMenu(base)
		// In the menu's own units: the card draws under a scale while it is open.
		var marks []geom.Rect
		for _, r := range rrects(paintedIn(m, size, live)) {
			if r.Fill.Solid == rowMarkInk(live) && r.Rect.Size().W == RowMarkWidth.Get(live) {
				marks = append(marks, r.Rect)
			}
		}
		if len(marks) != 1 {
			t.Fatalf("%s: the menu drew %d row marks, want 1 on its lit row", name, len(marks))
		}
		top, mid := m.rowY(1), m.rowY(1)+m.row/2
		if c := marks[0].Center(); c.Y < mid-0.5 || c.Y > mid+0.5 || marks[0].Min.Y < top {
			t.Fatalf("%s: the mark is %v, want it at the middle of the lit row, %v down", name, marks[0], mid)
		}
		if h := marks[0].Size().H; h != min(RowMark.Get(live), m.row) {
			t.Fatalf("%s: the mark is %v tall, want RowMark", name, h)
		}
	}
}

// A palette's lit row carries the row mark, faded in with the row's light.
func TestAPalettesLitRowCarriesTheRowMark(t *testing.T) {
	w, o, run := newPaletteStage(t)
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(20)
	c := o.p.card
	th := theme.NewLive(Dark())
	r := newPaletteRow(c, c.p.keyOf(1))
	marks := func() []geom.Rect {
		var p paint.Painter
		r.Paint(&p, gunim.Frame{Theme: th, Scale: 1}, geom.Sz(500, PaletteRowHeight.Get(th)), gunim.Children{})
		return marksIn(p.Ops(), th)
	}
	if marks := marks(); len(marks) != 0 {
		t.Fatalf("a row at rest drew the marks %v", marks)
	}
	r.hot.Jump(1)
	if marks := marks(); len(marks) != 1 || marks[0].Min.X != 0 {
		t.Fatalf("the lit row drew the marks %v, want one at its left", marks)
	}
}

// A table, a data grid and a tree draw the row mark on the row picked.
func TestViewsOfRowsMarkTheRowPicked(t *testing.T) {
	dark := theme.NewLive(Dark())

	w, tbl, _, run := newTableStage(t, 5)
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(30)
	if k, ok := tbl.Cursor(); !ok || len(marksIn(w.Offscreen().Ops(), dark)) != 1 {
		t.Fatalf("the table's row %q is picked, and it drew the marks %v, want one", k, marksIn(w.Offscreen().Ops(), dark))
	}

	g, w, run := chipGrid(t, 6)
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(30)
	r, _ := g.RowRect(g.Selected())
	marks := marksIn(w.Offscreen().Ops(), dark)
	if len(marks) != 1 || marks[0].Min.Y < r.Min.Y || marks[0].Max.Y > r.Max.Y {
		t.Fatalf("the grid's row %v is picked, and it drew the marks %v, want one inside it", r, marks)
	}

	w, _, run, _ = newTreeStage(t)
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(30)
	if marks := marksIn(w.Offscreen().Ops(), dark); len(marks) != 1 {
		t.Fatalf("the tree drew the marks %v, want one on its row", marks)
	}
}

// With Multi, every row picked carries a mark, so a run shows how many rows it holds.
func TestAListWithMultiMarksEachRowPicked(t *testing.T) {
	l := NewList()
	l.Multi = true
	w, run, _ := llList(t, l, 6, Dark(), 1)
	click(w, 100, 15)
	run(5)
	w.Input(input.KeyPress{Key: input.KeyA, Mods: input.ModControl})
	run(40)
	if marks := marksIn(w.Offscreen().Ops(), theme.NewLive(Dark())); len(marks) != 6 {
		t.Fatalf("with 6 rows picked the list drew %d marks, want 6", len(marks))
	}
}

// A contrast theme rings a selected row in the highlight, inside its band, where the tint under it is faint. The
// dark theme draws no ring.
func TestAContrastThemeRingsASelectedRow(t *testing.T) {
	band := geom.Rc(4, 10, 200, 28)
	for _, c := range []struct {
		name string
		th   theme.Theme
		ring bool
	}{
		{"dark", Dark(), false},
		{"night sky", ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast}), true},
	} {
		th := theme.NewLive(c.th)
		var rings []*paint.RRectOp
		for _, r := range rrects(paintRowOps(band, RowLook{Select: 1, Focus: 1}, th)) {
			if r.Stroke.Width > 0 {
				rings = append(rings, r)
			}
		}
		if !c.ring {
			if len(rings) != 0 {
				t.Fatalf("%s: a selected row drew the rings %v, want none", c.name, rings)
			}
			continue
		}
		w := RowSelectEdgeWidth.Get(th)
		if len(rings) != 1 || rings[0].Stroke.Color != blackContrast.Highlight || rings[0].Stroke.Width != w ||
			rings[0].Rect != band.Inset(geom.Uniform(w/2)) {
			t.Fatalf("%s: a selected row drew the rings %v, want one in the highlight inside its band", c.name, rings)
		}
	}
}

// A toolbar's button with Active set lights by its fill and its ink, and in a contrast theme a ring in the highlight
// shows it too, where its ink is the window text.
func TestAnActiveToolbarButtonIsRingedInAContrastTheme(t *testing.T) {
	night := ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast})
	for _, c := range []struct {
		name string
		th   theme.Theme
		ring bool
	}{{"dark", Dark(), false}, {"night sky", night, true}} {
		b := NewIconButton(icon.Bold, "Bold")
		b.Active = true
		bar := NewToolbar(b)
		w, run := stage(t, &frame{child: offAt(Column(bar)), size: geom.Sz(400, 200)})
		u := stageUI(t, w, run)
		u.UseTheme(c.th)
		run(60)
		fill := toolFill(t, w.Offscreen().Ops(), u, b, 1)
		got := fill.Inset[0].Color
		if c.ring && (got != blackContrast.Highlight || fill.Inset[0].Spread != ButtonEdgeWidth.Default()) {
			t.Fatalf("%s: the active button is ringed in %v, %v wide, want the highlight", c.name, got,
				fill.Inset[0].Spread)
		}
		if !c.ring && got.A != 0 {
			t.Fatalf("%s: the active button is ringed in %v, want no ring", c.name, got)
		}
	}
}

// The chip lit on a palette's lit row stands at 3:1 or more against the row: the accent, with dark words on it in
// the dark theme. In a contrast theme, where the row is the highlight, the chip turns round: the highlight text, with
// the highlight on it.
func TestAPalettesLitChipStandsOutOfItsRow(t *testing.T) {
	night := ForLook(Dark(), gunim.SystemLook{TextScale: 1, Contrast: &blackContrast})
	for _, c := range []struct {
		name      string
		th        theme.Theme
		fill, ink func(*theme.Live) color.NRGBA
	}{
		{"dark", Dark(), Accent.Get, PaletteChipInk.Get},
		{"night sky", night, func(*theme.Live) color.NRGBA { return blackContrast.HighlightText },
			func(*theme.Live) color.NRGBA { return blackContrast.Highlight }},
	} {
		th := theme.NewLive(c.th)
		fill, ink := colorOr(PaletteChipFill, Accent, th), PaletteChipInk.Get(th)
		if fill != c.fill(th) || ink != c.ink(th) {
			t.Fatalf("%s: the lit chip is %v with %v on it, want %v with %v", c.name, fill, ink, c.fill(th), c.ink(th))
		}
		row := laid(MenuHot.Get(th), MenuFill.Get(th))
		if r := paint.ContrastRatio(laid(fill, row), row); r < 3 {
			t.Fatalf("%s: the lit chip stands at %.2f:1 on its row, want 3:1 or more", c.name, r)
		}
		if r := paint.ContrastRatio(ink, fill); r < 4.5 {
			t.Fatalf("%s: the lit chip's words read at %.2f:1, want 4.5:1 or more", c.name, r)
		}
	}

	// The row draws the chip so.
	w, o, run := newPaletteStage(t)
	o.p.Items = append(o.p.Items, PaletteItem{Title: "skylake", Chips: []string{"Terminal", "Files"}, Chip: 1})
	focusOpener(w, run)
	w.Input(input.KeyPress{Key: input.KeyF1})
	run(20)
	w.Input(input.TextInput{Text: "sky"})
	run(20)
	c := o.p.card
	th := theme.NewLive(Dark())
	r := newPaletteRow(c, c.p.keyOf(4))
	r.refresh()
	r.hot.Jump(1)
	var p paint.Painter
	r.Paint(&p, gunim.Frame{Theme: th, Scale: 1}, geom.Sz(500, PaletteRowHeight.Get(th)), gunim.Children{})
	ops := rrects(p.Ops())
	fills := make([]color.NRGBA, 0, len(ops))
	for _, op := range ops {
		fills = append(fills, op.Fill.Solid)
	}
	if !slices.Contains(fills, Accent.Get(th)) || !slices.Contains(textColours(p.Ops(), -1, 100), PaletteChipInk.Get(th)) {
		t.Fatalf("the lit row drew the fills %v and the words %v, want the lit chip in the accent with %v on it",
			fills, textColours(p.Ops(), -1, 100), PaletteChipInk.Get(th))
	}
}
