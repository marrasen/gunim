package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// columnFoldStage is a table 600 wide of three rows under Name, which shares the room, Kind, 110 wide, and Where, 170.
func columnFoldStage(t *testing.T) (tbl *Table, w *gunim.Window, run func(int)) {
	t.Helper()
	tbl = NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Kind", Width: 110}, TableColumn{Title: "Where", Width: 170})
	tbl.Row = func(k Key) TableRow { return TableRow{Cells: []string{"Bank " + string(k), "password", "everywhere"}} }
	w, run = stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	do(t, w, func(u *gunim.UI) { tbl.SetKeys([]Key{"a", "b", "c"}, u) })
	run(30)
	return tbl, w, run
}

// textsAt returns the text ops that start between x0 and x1, across the table.
func textsAt(ops []paint.Op, x0, x1 float32) []*paint.TextOp {
	var out []*paint.TextOp
	for _, r := range glyphRuns(ops) {
		if len(r.Glyphs) == 0 {
			continue
		}
		if x := r.Transform.C + r.Glyphs[0].At.X; x >= x0-0.5 && x < x1 {
			out = append(out, r)
		}
	}
	return out
}

// A column taken away fades its title and cells out at its full width, on every frame, and only then narrows, the
// columns round it gliding without a jump: no frame shows a word of it cut short. Brought back, it widens
// first, and its text fades in only once it is as wide as it was. Rows at rest draw anew on every frame of it.
func TestATableColumnFadesOutWholeBeforeItNarrows(t *testing.T) {
	tbl, w, run := columnFoldStage(t)
	full := tbl.xs[1]
	where, name := tbl.xs[2][0], tbl.xs[0][1]
	if n := len(textsAt(w.Offscreen().Ops(), full[0], full[0]+full[1])); n != 4 {
		t.Fatalf("Kind shows %d texts, want its title and three cells", n)
	}
	do(t, w, func(u *gunim.UI) { tbl.SetColumnShown(1, false, u) })
	lastA, lastW, lastX, faded := uint8(255), full[1], where, 0
	for i := range 90 {
		run(1)
		col := tbl.xs[1]
		texts := textsAt(w.Offscreen().Ops(), col[0], col[0]+max(col[1], 1))
		if col[1] > lastW+0.01 {
			t.Fatalf("frame %d: Kind widened from %v to %v as it went", i, lastW, col[1])
		}
		if col[1] < full[1]-0.01 && len(texts) > 0 {
			t.Fatalf("frame %d: Kind is %v wide, narrower than %v, and still shows %d texts", i, col[1], full[1], len(texts))
		}
		for _, r := range texts {
			if r.FadeTo > r.FadeFrom {
				t.Fatalf("frame %d: Kind's text is cut short as it fades", i)
			}
		}
		if len(texts) > 0 {
			a := texts[len(texts)-1].Color.A
			if a > lastA {
				t.Fatalf("frame %d: Kind's text grew stronger as it went: %d after %d", i, a, lastA)
			}
			if a < lastA {
				faded++
			}
			lastA = a
		}
		if len(texts) != 0 && len(texts) != 4 {
			t.Fatalf("frame %d: Kind shows %d texts: its title and cells fade together", i, len(texts))
		}
		if d := lastX - tbl.xs[2][0]; d < -0.01 || d > 20 {
			t.Fatalf("frame %d: Where moved from x=%v to %v in one frame", i, lastX, tbl.xs[2][0])
		}
		lastW, lastX = col[1], tbl.xs[2][0]
	}
	if faded < 4 {
		t.Fatalf("Kind's text faded over %d frames, want a fade drawn on every frame", faded)
	}
	if tbl.xs[1][1] != 0 || tbl.ColumnShown(1) {
		t.Fatalf("Kind is %v wide, shown %v, after it went", tbl.xs[1][1], tbl.ColumnShown(1))
	}
	if got := tbl.xs[0][1]; got < name+full[1]-0.5 || got > name+full[1]+0.5 {
		t.Fatalf("Name is %v wide, want its %v and Kind's %v", got, name, full[1])
	}
	if got := tbl.xs[2][0]; got != where {
		t.Fatalf("Where starts at %v, want at %v still: Name takes Kind's room", got, where)
	}

	do(t, w, func(u *gunim.UI) { tbl.SetColumnShown(1, true, u) })
	lastA, lastW = 0, 0
	for i := range 90 {
		run(1)
		col := tbl.xs[1]
		texts := textsAt(w.Offscreen().Ops(), col[0], col[0]+max(col[1], 1))
		if col[1] < lastW-0.01 {
			t.Fatalf("frame %d: Kind narrowed from %v to %v as it came", i, lastW, col[1])
		}
		if col[1] < full[1]-0.01 && len(texts) > 0 {
			t.Fatalf("frame %d: Kind shows text at %v wide, before it is %v", i, col[1], full[1])
		}
		if len(texts) > 0 {
			if a := texts[len(texts)-1].Color.A; a < lastA {
				t.Fatalf("frame %d: Kind's text grew fainter as it came: %d after %d", i, a, lastA)
			} else {
				lastA = a
			}
		}
		lastW = col[1]
	}
	if tbl.xs[1] != full || tbl.xs[2][0] != where || !tbl.ColumnShown(1) {
		t.Fatalf("back, Kind is at %v and Where at %v, want %v and %v", tbl.xs[1], tbl.xs[2][0], full, where)
	}
	if n := len(textsAt(w.Offscreen().Ops(), full[0], full[0]+full[1])); n != 4 {
		t.Fatalf("back, Kind shows %d texts", n)
	}
}

// Before its first layout, or without the UI, a column goes and comes at once, and a table at rest asks no frames.
func TestATableColumnTakenAwayBeforeItsLayoutIsGoneAtOnce(t *testing.T) {
	tbl := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Kind", Width: 110})
	tbl.Row = func(k Key) TableRow { return TableRow{Cells: []string{"Bank", "password"}} }
	tbl.SetColumnShown(1, false, nil)
	w, run := stage(t, &frame{child: tbl, size: geom.Sz(600, 400)})
	do(t, w, func(u *gunim.UI) { tbl.SetKeys([]Key{"a"}, u) })
	run(2)
	if tbl.xs[1][1] != 0 || len(textsAt(w.Offscreen().Ops(), tbl.xs[1][0], tbl.xs[1][0]+1)) != 0 {
		t.Fatalf("taken away before its layout, Kind is %v wide", tbl.xs[1][1])
	}
	if tbl.Step(0) {
		t.Fatal("a table at rest still moves")
	}
	tbl.SetColumnShown(1, true, nil)
	run(1)
	if tbl.xs[1][1] != 110 {
		t.Fatalf("brought back without the UI, Kind is %v wide, want 110 at once", tbl.xs[1][1])
	}
	tbl.SetColumnShown(5, false, nil)
	tbl.SetColumnShown(-1, false, nil)
	if !tbl.ColumnShown(5) {
		t.Fatal("a column the table has not got reads as gone")
	}
}

// A column taken away is left out of what a screen reader hears: of the titles and of every row.
func TestATableColumnTakenAwayIsNotRead(t *testing.T) {
	tbl, w, run := columnFoldStage(t)
	do(t, w, func(u *gunim.UI) { tbl.SetColumnShown(1, false, u) })
	run(60)
	info := tbl.Access()
	if got := info.Parts[0].Name; got != "Name, Where" {
		t.Fatalf("the titles read %q, want Name, Where", got)
	}
	for _, r := range info.Parts[1:] {
		if r.Role != access.RoleRow {
			continue
		}
		if len(r.Parts) != 2 || r.Parts[1].Name != "everywhere" {
			t.Fatalf("a row reads %q in %d cells, want Kind left out", r.Name, len(r.Parts))
		}
	}
}

// A button's widths are the one it is laid out at with its label, and the square of its icon with the label
// folded; one without an icon is as wide both ways.
func TestAButtonSaysHowWideItIsWithItsLabelAndFolded(t *testing.T) {
	b := NewButton("Recently deleted")
	b.Icon = icon.Trash2
	plain := NewButton("OK")
	w, run := stage(t, &frame{child: Row(b, plain), size: geom.Sz(600, 100)})
	run(2)
	var th *theme.Live
	do(t, w, func(u *gunim.UI) { th = u.Theme() })
	label, folded := b.Widths(th)
	if label != b.size.W {
		t.Fatalf("Widths says %v with its label, laid out it is %v", label, b.size.W)
	}
	do(t, w, func(u *gunim.UI) { b.SetLabelFolded(true, u) })
	run(60)
	if folded != b.size.W || folded >= label {
		t.Fatalf("Widths says %v folded, folded it is %v", folded, b.size.W)
	}
	if l, f := plain.Widths(th); l != f || l != plain.size.W {
		t.Fatalf("a button without an icon says %v and %v, laid out at %v", l, f, plain.size.W)
	}
}

// A table made narrower at once while a column goes, as a pane jumps
// narrower, is for a moment wider than its room: the column it pushes past
// the edge draws none of its words, on every frame, and fades back in once
// it is inside, whole. At rest, a table wider than its room shows the
// columns it scrolls to, cut at the edge.
func TestATableColumnPushedPastTheEdgeAsAnotherGoesShowsNoWordCut(t *testing.T) {
	tbl := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Kind", Width: 200}, TableColumn{Title: "Where", Width: 170})
	tbl.Row = func(k Key) TableRow { return TableRow{Cells: []string{"Bank " + string(k), "password", "everywhere"}} }
	fr := &frame{child: tbl, size: geom.Sz(600, 400)}
	w, run := stage(t, fr)
	do(t, w, func(u *gunim.UI) { tbl.SetKeys([]Key{"a", "b", "c"}, u) })
	run(30)
	fr.size = geom.Sz(320, 400)
	do(t, w, func(u *gunim.UI) { tbl.SetColumnShown(1, false, u); u.Invalidate() })
	came, lastA := false, uint8(0)
	for i := range 90 {
		run(1)
		x, wd := tbl.xs[2][0], tbl.xs[2][1]
		texts := textsAt(w.Offscreen().Ops(), x, x+wd)
		past := x+wd > 320+0.5
		for _, r := range texts {
			if past && r.Color.A > 0 {
				t.Fatalf("frame %d: Where runs to %v, past the table's 320, and draws its words", i, x+wd)
			}
		}
		if !past && len(texts) > 0 {
			a := texts[len(texts)-1].Color.A
			if a < lastA {
				t.Fatalf("frame %d: Where fades out again, %d after %d", i, a, lastA)
			}
			lastA, came = a, true
		}
	}
	if !came || lastA != 255 {
		t.Fatalf("Where came back %v, drawn at %d", came, lastA)
	}
	// At rest, too narrow for its columns: Where is drawn, cut at the edge.
	fr.size = geom.Sz(200, 400)
	do(t, w, func(u *gunim.UI) { u.Invalidate() })
	run(30)
	x := tbl.xs[2][0]
	if texts := textsAt(w.Offscreen().Ops(), x, x+tbl.xs[2][1]); x < 200 && (len(texts) == 0 || texts[0].Color.A == 0) {
		t.Fatal("at rest, a table wider than its room hides the column at its edge")
	}
}
