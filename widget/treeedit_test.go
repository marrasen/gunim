package widget

import (
	"fmt"
	"image/color"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

type (
	treeNamed struct {
		Key  Key
		Name string
	}
	treeUnnamed struct{ Key Key }
	treeMenu    struct {
		Key Key
		At  geom.Point
	}
)

// treeNameStage is the tree stage with every row but c renamed in place, and "taken" a name in use.
func treeNameStage(t *testing.T) (*gunim.Window, *Tree, func(int)) {
	t.Helper()
	w, tr, run, _ := newTreeStage(t)
	item := tr.Item
	tr.Item = func(k Key) TreeItem {
		it := item(k)
		it.Renames = k != "c"
		return it
	}
	tr.OnRename = func(k Key, name string, _ *gunim.UI) gunim.Intent { return treeNamed{k, name} }
	tr.OnRenameCancel = func(k Key, _ *gunim.UI) gunim.Intent { return treeUnnamed{k} }
	tr.CheckName = func(_ Key, name string) string {
		if name == "taken" {
			return "Name already used"
		}
		return ""
	}
	return w, tr, run
}

// renamesSent are the renames and cancels sent since last asked.
func renamesSent(w *gunim.Window) []any {
	var out []any
	for _, in := range sent(w) {
		switch in.(type) {
		case treeNamed, treeUnnamed:
			out = append(out, in)
		}
	}
	return out
}

// With DoubleClick, a double click on a row that renames opens it, and F2 alone renames it.
func TestADoubleClickTreeRenamesByF2Alone(t *testing.T) {
	w, tr, run := treeNameStage(t)
	tr.DoubleClick = true
	doubleClick(w, 60, tr.rowH*1.5)
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (treeActivated{"b"}) || tr.Renaming() != "" {
		t.Fatalf("the double click sent %v and renames %q, want b opened", got, tr.Renaming())
	}
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(1)
	if tr.Renaming() != "b" {
		t.Fatalf("F2 renames %q, want b", tr.Renaming())
	}
}

// A double click on a row opens a field over it, which fades in as the row's text fades out under it, and Enter keeps
// the name typed. The first click still activates the row.
func TestADoubleClickRenamesATreesRow(t *testing.T) {
	w, tr, run := treeNameStage(t)
	h := tr.rowH
	doubleClick(w, 60, h*1.5)
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (treeActivated{"b"}) {
		t.Fatalf("the double click sent %v, want one activation of b", got)
	}
	if tr.Renaming() != "b" {
		t.Fatalf("renaming %q after a double click on b", tr.Renaming())
	}
	e, row := tr.edit, treeRowOf(tr, "b")
	in, out := fades(t, "the field", 1), fades(t, "b's text", 1)
	if e.shown.Value() > 0.9 {
		t.Fatal("the field showed at once")
	}
	for f := range 30 {
		run(1)
		in(f, e.shown.Value())
		out(f, row.hide.Value())
		if top, _, _ := tr.list.drawn("b"); e.at.Min.Y != top {
			t.Fatalf("frame %d: the field is at %v, its row at %v", f, e.at.Min.Y, top)
		}
	}
	if e.shown.Value() < 0.99 || row.hide.Value() < 0.99 {
		t.Fatalf("settled, the field shows %v and the text is hidden %v", e.shown.Value(), row.hide.Value())
	}
	// The whole name is selected, so typing writes over it.
	w.Input(input.TextInput{Text: " garage "})
	w.Input(input.KeyPress{Key: input.KeyEnter})
	run(1)
	if got := renamesSent(w); len(got) != 1 || got[0] != (treeNamed{"b", "garage"}) {
		t.Fatalf("sent %v, want b named garage", got)
	}
	back := fades(t, "the field leaving", 0)
	for f := range 30 {
		run(1)
		back(f, e.shown.Value())
	}
	if tr.Renaming() != "" || row.hide.Value() > 0.01 {
		t.Fatalf("after Enter, renaming %q with the text hidden %v", tr.Renaming(), row.hide.Value())
	}
	// The tree has the keyboard again.
	w.Input(input.KeyPress{Key: input.KeyUp})
	run(1)
	if k, _ := tr.Cursor(); k != "a" {
		t.Fatalf("Up after the rename put the cursor on %q", k)
	}
}

// F2 renames the cursor's row; Escape leaves it as it was and says so; a row that does not rename takes neither.
func TestF2RenamesATreesRowAndEscapeLeavesIt(t *testing.T) {
	w, tr, run := treeNameStage(t)
	tr.SetCursor("a", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(2)
	if tr.Renaming() != "a" {
		t.Fatalf("F2 on a renames %q", tr.Renaming())
	}
	w.Input(input.TextInput{Text: "x"})
	w.Input(input.KeyPress{Key: input.KeyEscape})
	run(1)
	if got := renamesSent(w); len(got) != 1 || got[0] != (treeUnnamed{"a"}) {
		t.Fatalf("Escape sent %v", got)
	}
	tr.SetCursor("c", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	doubleClick(w, 60, tr.rowH*2.5)
	run(2)
	if tr.Renaming() != "" {
		t.Fatalf("c, which does not rename, renames %q", tr.Renaming())
	}
}

// A name with a problem stays in the field with the words under it, growing in a frame at a time inside the tree,
// until it is put right.
func TestATreesRowKeepsItsFieldWhileTheNameHasAProblem(t *testing.T) {
	w, tr, run := treeNameStage(t)
	tr.SetCursor("b", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(20)
	w.Input(input.TextInput{Text: "taken"})
	run(5)
	if tr.edit.field.Problem != "" {
		t.Fatal("the problem showed before Enter")
	}
	w.Input(input.KeyPress{Key: input.KeyEnter})
	last := tr.edit.at.Size().H
	for f := range 30 {
		run(1)
		h := tr.edit.at.Size().H
		if h < last-0.01 || h-last > tr.rowH/2 {
			t.Fatalf("frame %d: the field went from %v to %v tall", f, last, h)
		}
		last = h
	}
	if last <= tr.rowH || tr.edit.field.Problem != "Name already used" {
		t.Fatalf("the field is %v tall with the problem %q", last, tr.edit.field.Problem)
	}
	if got := renamesSent(w); len(got) != 0 {
		t.Fatalf("a name with a problem sent %v", got)
	}
	w.Input(input.TextInput{Text: "2"})
	w.Input(input.KeyPress{Key: input.KeyEnter})
	run(1)
	if got := renamesSent(w); len(got) != 1 || got[0] != (treeNamed{"b", "taken2"}) {
		t.Fatalf("put right, it sent %v", got)
	}
}

// A click elsewhere keeps the name typed, and an empty one is given up. A row that goes ends its rename.
func TestATreesRenameEndsAsTheKeyboardOrTheRowGoes(t *testing.T) {
	w, tr, run := treeNameStage(t)
	tr.SetCursor("a", nil)
	rename := func(text string) {
		t.Helper()
		w.Input(input.KeyPress{Key: input.KeyF2})
		run(2)
		if tr.Renaming() != "a" {
			t.Fatalf("renaming %q", tr.Renaming())
		}
		if text == "" {
			w.Input(input.KeyPress{Key: input.KeyBackspace})
		} else {
			w.Input(input.TextInput{Text: text})
		}
		run(1)
	}
	rename("kept")
	click(w, 60, tr.rowH*2.5)
	run(3)
	if got := renamesSent(w); len(got) != 1 || got[0] != (treeNamed{"a", "kept"}) {
		t.Fatalf("a click elsewhere sent %v", got)
	}
	tr.SetCursor("a", nil)
	rename("")
	click(w, 60, tr.rowH*2.5)
	run(3)
	if got := renamesSent(w); len(got) != 1 || got[0] != (treeUnnamed{"a"}) {
		t.Fatalf("an empty name sent %v", got)
	}
	tr.SetCursor("a", nil)
	rename("gone")
	run(20)
	e := tr.edit
	tr.SetKeys([]Key{"b", "c"}, nil)
	out := fades(t, "the field of a row gone", 0)
	for f := range 30 {
		run(1)
		out(f, e.shown.Value())
	}
	if tr.Renaming() != "" || e.shown.Value() > 0.01 {
		t.Fatalf("renaming %q, which has gone, the field at %v", tr.Renaming(), e.shown.Value())
	}
	// The next key finds the tree.
	w.Input(input.KeyPress{Key: input.KeyUp})
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(2)
	if tr.Renaming() != "b" {
		t.Fatalf("after the row went, the keys rename %q", tr.Renaming())
	}
}

// A right click asks for the menu of the row it is on, which takes the cursor, or of the room under the rows. The Menu
// key and Shift+F10 ask for the cursor's row's, under it.
func TestATreeAsksForARowsMenu(t *testing.T) {
	w, tr, run, _ := newTreeStage(t)
	h := tr.rowH
	rightClick(w, 60, h*1.5)
	run(1)
	if got := sent(w); len(got) != 0 {
		t.Fatalf("with no OnMenu a right click sent %v", got)
	}
	tr.OnMenu = func(k Key, at geom.Point, _ *gunim.UI) gunim.Intent { return treeMenu{k, at} }
	last := func() treeMenu {
		t.Helper()
		run(1)
		got := sent(w)
		if len(got) != 1 {
			t.Fatalf("sent %v, want one menu", got)
		}
		return got[0].(treeMenu)
	}
	rightClick(w, 60, h*1.5)
	if m := last(); m != (treeMenu{"b", geom.Pt(60, h*1.5)}) {
		t.Fatalf("a right click on b asked for %v", m)
	}
	if k, _ := tr.Cursor(); k != "b" {
		t.Fatalf("the cursor is on %q", k)
	}
	for _, k := range []input.KeyPress{{Key: input.KeyMenu}, {Key: input.KeyF10, Mods: input.ModShift}} {
		w.Input(k)
		if m := last(); m.Key != "b" || m.At.Y != h*2 {
			t.Fatalf("%v asked for %v", k, m)
		}
	}
	rightClick(w, 60, h*5)
	if m := last(); m != (treeMenu{"", geom.Pt(60, h*5)}) {
		t.Fatalf("a right click under the rows asked for %v", m)
	}
}

type treePut struct {
	Key  Key
	Spot TreeSpot
	Data any
}

// treeDragStage is the tree stage with its rows dragged to places between and onto each other, a's branch open.
func treeDragStage(t *testing.T) (*gunim.Window, *Tree, func(int)) {
	t.Helper()
	w, tr, run, apply := newTreeStage(t)
	tr.DragRow = func(k Key, _ geom.Point) (any, gunim.Node, geom.Point) {
		if k == "c" {
			return nil, nil, geom.Point{}
		}
		return k, &block{h: 20}, geom.Point{}
	}
	tr.AcceptDropAt = func(k Key, s TreeSpot, data any) bool { return k != data && (s != TreeInto || k != "c") }
	tr.OnDropAt = func(k Key, s TreeSpot, d input.Drop, _ *gunim.UI) gunim.Intent { return treePut{k, s, d.Data} }
	tr.SetCursor("a", nil)
	w.Input(input.KeyPress{Key: input.KeyRight})
	run(1)
	apply()
	run(60)
	return w, tr, run
}

// A row dragged dims while it is away. The line fades in at the first place between rows, glides to the next, and
// goes as the drag comes over the middle of a row, which rings; each a frame at a time. A drop lands where it showed.
func TestATreesRowIsDraggedBetweenRows(t *testing.T) {
	w, tr, run := treeDragStage(t)
	h := tr.rowH
	// The rows: a, a/1, a/2, b, c.
	move := func(row, frac float32) {
		w.Input(input.PointerMove{Pos: geom.Pt(100, h*(row+frac)), Time: time.Now()})
	}
	w.Input(input.PointerDown{Pos: geom.Pt(100, h*3.5), Clicks: 1, Time: time.Now()})
	move(3.5, 0.1)
	move(1, 0.1)
	b := treeRowOf(tr, "b")
	dims, in := fades(t, "b dimming", 1), fades(t, "the line", 1)
	for f := range 30 {
		run(1)
		dims(f, b.away.Value())
		in(f, tr.mark.show.Value())
		if f == 0 && tr.mark.show.Value() > 0.9 {
			t.Fatal("the line popped in")
		}
		if y := tr.mark.y.Value(); y != h {
			t.Fatalf("frame %d: the line is at %v, want %v from the start", f, y, h)
		}
	}
	// Under a/2, a place further down: the line glides there.
	move(2, 0.9)
	last := tr.mark.y.Value()
	for f := range 40 {
		run(1)
		y := tr.mark.y.Value()
		if y-last > h {
			t.Fatalf("frame %d: the line jumped from %v to %v", f, last, y)
		}
		last = y
	}
	if last != h*3 || tr.mark.x.Value() != RowInset.Default()+TreePadding.Default()+TreeIndent.Default() {
		t.Fatalf("the line rests at %v, %v", tr.mark.x.Value(), last)
	}
	// Onto the middle of a: it rings and the line goes.
	move(0, 0.5)
	ring, out := fades(t, "a ringing", 1), fades(t, "the line going", 0)
	for f := range 40 {
		run(1)
		ring(f, treeRowOf(tr, "a").drop.Value())
		out(f, tr.mark.show.Value())
	}
	// The bottom of a, which is open, is the place before its first row.
	move(0, 0.9)
	run(2)
	sent(w)
	w.Input(input.PointerUp{Pos: geom.Pt(100, h*0.9), Time: time.Now()})
	run(2)
	if got := sent(w); len(got) != 1 || got[0] != (treePut{"a/1", TreeBefore, Key("b")}) {
		t.Fatalf("the drop sent %v", got)
	}
	run(60)
	if b.away.Value() > 0.01 || tr.mark.show.Value() > 0.01 {
		t.Fatalf("after the drop b is dimmed %v and the line shows %v", b.away.Value(), tr.mark.show.Value())
	}
}

// Every height down a row is one of its places: in three parts where the row takes the drop, and two where it does
// not. The room under the rows is a place of its own.
func TestEveryPlaceATreeTakesADrop(t *testing.T) {
	for _, c := range []struct {
		row, frac float32
		want      treePut
	}{
		{0, 0.1, treePut{Key: "a", Spot: TreeBefore}},
		{0, 0.5, treePut{Key: "a", Spot: TreeInto}},
		{0, 0.9, treePut{Key: "a/1", Spot: TreeBefore}},
		{1, 0.4, treePut{Key: "a/1", Spot: TreeInto}},
		{2, 0.9, treePut{Key: "a/2", Spot: TreeAfter}},
		{4, 0.4, treePut{Key: "c", Spot: TreeBefore}},
		{4, 0.6, treePut{Key: "c", Spot: TreeAfter}},
		{6, 0, treePut{Key: "", Spot: TreeInto}},
	} {
		w, tr, run := treeDragStage(t)
		h := tr.rowH
		sent(w)
		w.Input(input.PointerDown{Pos: geom.Pt(100, h*3.5), Clicks: 1, Time: time.Now()})
		w.Input(input.PointerMove{Pos: geom.Pt(100, h*3.5+9), Time: time.Now()})
		at := geom.Pt(100, h*(c.row+c.frac))
		w.Input(input.PointerMove{Pos: at, Time: time.Now()})
		run(2)
		w.Input(input.PointerUp{Pos: at, Time: time.Now()})
		run(2)
		c.want.Data = Key("b")
		if got := sent(w); len(got) != 1 || got[0] != c.want {
			t.Errorf("row %v at %v sent %v, want %v", c.row, c.frac, got, c.want)
		}
	}
}

// A row with nothing to drag still takes its click, however far the press moves on it.
func TestATreesRowWithNothingToDragIsClicked(t *testing.T) {
	w, tr, run := treeDragStage(t)
	h := tr.rowH
	sent(w)
	w.Input(input.PointerDown{Pos: geom.Pt(50, h*4.5), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(90, h*4.5), Time: time.Now()})
	run(1)
	w.Input(input.PointerUp{Pos: geom.Pt(90, h*4.5), Time: time.Now()})
	run(1)
	if got := sent(w); len(got) != 1 || got[0] != (treeActivated{"c"}) {
		t.Fatalf("sent %v, want c activated", got)
	}
}

// longTreeStage is the tree stage with forty rows, more than fit, each renamed in place and dragged.
func longTreeStage(t *testing.T) (w *gunim.Window, tr *Tree, run func(int), set func(...Key)) {
	t.Helper()
	w, tr, run = treeNameStage(t)
	keys := make([]Key, 40)
	for i := range keys {
		keys[i] = Key(fmt.Sprintf("row %02d", i))
	}
	set = func(keys ...Key) {
		tr.SetKeys(keys, tr.list.u)
		run(1)
	}
	set(keys...)
	tr.SetCursor(keys[0], nil)
	run(60)
	sent(w)
	return w, tr, run, set
}

// drawnInk returns the alpha the last frame drew the first shape of c's colour at, its place, and false for none.
func drawnInk(w *gunim.Window, c color.NRGBA, fits func(geom.Size) bool) (alpha float32, at geom.Rect, ok bool) {
	for _, op := range w.Offscreen().Ops() {
		r, ok := op.(*paint.RRectOp)
		if !ok || r.Fill.Gradient != nil || !fits(r.Rect.Size()) {
			continue
		}
		if f := r.Fill.Solid; f.R == c.R && f.G == c.G && f.B == c.B && f.A > 0 {
			return float32(f.A) / float32(max(c.A, 1)), r.Rect.Add(geom.Pt(r.Transform.C, r.Transform.F)), true
		}
	}
	return 0, geom.Rect{}, false
}

// The field keeps inside the tree with its row part way out of view, and the wheel over it scrolls the rows under it.
func TestATreesFieldScrollsWithItsRowInsideTheTree(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(30)
	w.Input(input.PointerMove{Pos: geom.Pt(100, tr.rowH/2), Time: time.Now()})
	w.Input(input.Scroll{Pos: geom.Pt(100, tr.rowH/2), Delta: geom.Pt(0, -tr.rowH/2)})
	for f := range 60 {
		run(1)
		if top, _, _ := tr.list.drawn("row 00"); tr.edit == nil || tr.edit.at.Min.Y != top {
			t.Fatalf("frame %d: the field left its row, at %v", f, top)
		}
		for _, s := range shownOps(w.Offscreen().Ops()) {
			if s.r.Min.Y < 0 {
				t.Fatalf("frame %d: %v is drawn above the tree at %v", f, s.what, s.r)
			}
		}
	}
	if tr.edit.at.Min.Y > -tr.rowH/4 {
		t.Fatalf("the wheel over the field left it at %v", tr.edit.at.Min.Y)
	}
	clipped := false
	for _, op := range w.Offscreen().Ops() {
		if l, ok := op.(*paint.LayerOp); ok && l.Opts.Clip {
			clipped = true
		}
	}
	if !clipped {
		t.Fatal("nothing clips the field")
	}
}

// The keys that move the tree's cursor leave it alone while a name is typed.
func TestTheTreesCursorStaysWhileANameIsTyped(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	w.Input(input.KeyPress{Key: input.KeyDown})
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(2)
	tr.OnMenu = func(k Key, at geom.Point, _ *gunim.UI) gunim.Intent { return treeMenu{k, at} }
	w.Input(input.KeyPress{Key: input.KeyF10, Mods: input.ModShift})
	for _, k := range []input.Key{input.KeyUp, input.KeyDown, input.KeyPageUp, input.KeyPageDown, input.KeyHome, input.KeyEnd,
		input.KeyLeft, input.KeyRight} {
		// Twice, as the second finds the caret at its end.
		w.Input(input.KeyPress{Key: k})
		w.Input(input.KeyPress{Key: k})
		run(1)
		if c, _ := tr.Cursor(); c != "row 01" || tr.Renaming() != "row 01" {
			t.Fatalf("key %v moved the cursor to %q, renaming %q", k, c, tr.Renaming())
		}
	}
	if got := sent(w); len(got) != 0 {
		t.Fatalf("the keys sent %v", got)
	}
}

// The row being renamed moves in the order: the field glides to its new place.
func TestATreesFieldGlidesWithARowThatMoves(t *testing.T) {
	w, tr, run, set := longTreeStage(t)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(30)
	last := tr.edit.at.Min.Y
	set("row 01", "row 02", "row 03", "row 00", "row 04", "row 05")
	for f := range 60 {
		y := tr.edit.at.Min.Y
		if d := y - last; d < -0.5 || d > tr.rowH {
			t.Fatalf("frame %d: the field jumped from %v to %v", f, last, y)
		}
		last = y
		run(1)
	}
	if top, _, _ := tr.list.drawn("row 00"); last < tr.rowH*2.5 || last-top > 0.5 || top-last > 0.5 {
		t.Fatalf("the field came to rest at %v, its row at %v", last, top)
	}
}

// The rows sorted another way cross-fade, and the field glides to its row's new place.
func TestATreesFieldGlidesAsTheRowsAreSorted(t *testing.T) {
	w, tr, run, set := longTreeStage(t)
	set("row 00", "row 01", "row 02", "row 03", "row 04", "row 05")
	run(60)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(30)
	last := tr.edit.at.Min.Y
	set("row 05", "row 04", "row 03", "row 02", "row 01", "row 00")
	for f := range 60 {
		y := tr.edit.at.Min.Y
		if d := y - last; d < -0.5 || d > tr.rowH*1.5 {
			t.Fatalf("frame %d: the field jumped from %v to %v", f, last, y)
		}
		last = y
		run(1)
	}
	if top, _, _ := tr.list.drawn("row 00"); top != tr.rowH*5 || last-top > 0.5 || top-last > 0.5 {
		t.Fatalf("the field came to rest at %v, its row at %v", last, top)
	}
}

// A finger, which leaves the keyboard where it is, ends the rename on another row and in the room under the rows.
func TestATapElsewhereEndsATreesRename(t *testing.T) {
	for _, at := range []float32{2.5, 5.5} {
		w, tr, run := treeNameStage(t)
		tr.SetCursor("a", nil)
		w.Input(input.KeyPress{Key: input.KeyF2})
		run(2)
		w.Input(input.TextInput{Text: "kept"})
		w.Input(input.PointerDown{Pos: geom.Pt(100, tr.rowH*at), Clicks: 1, Touch: true, Time: time.Now()})
		w.Input(input.PointerUp{Pos: geom.Pt(100, tr.rowH*at), Touch: true, Time: time.Now()})
		run(2)
		if got := renamesSent(w); tr.Renaming() != "" || len(got) != 1 || got[0] != (treeNamed{"a", "kept"}) {
			t.Fatalf("a tap at row %v sent %v, renaming %q", at, got, tr.Renaming())
		}
	}
}

// Tab keeps the name typed.
func TestTabKeepsATreesName(t *testing.T) {
	w, tr, run := treeNameStage(t)
	tr.SetCursor("a", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(2)
	w.Input(input.TextInput{Text: "kept"})
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(3)
	if got := renamesSent(w); tr.Renaming() != "" || len(got) != 1 || got[0] != (treeNamed{"a", "kept"}) {
		t.Fatalf("Tab sent %v, renaming %q", got, tr.Renaming())
	}
}

// A screen reader hears which row the field renames, and the field leaves the window once its row goes, with the
// keyboard back on the tree and no key pressed.
func TestATreesFieldIsNamedAndLeavesWithItsRow(t *testing.T) {
	w, tr, run := treeNameStage(t)
	w.Access()
	tr.SetCursor("a", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(2)
	if !hasAccessName(w.Access().Root, "Rename a") {
		t.Fatal("no field is called Rename a")
	}
	tr.SetKeys([]Key{"b", "c"}, nil)
	run(60)
	if hasAccessName(w.Access().Root, "Rename a") {
		t.Fatal("the field stays after its row has gone")
	}
	if !tr.focused {
		t.Fatal("the tree has not the keyboard back")
	}
}

// The words of a problem under a row half out of view come in without the field jumping.
func TestATreesProblemAtTheBottomEdgeSlidesIn(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	_, own, _ := tr.list.drawn("row 00")
	i := int(200 / own)
	k := Key(fmt.Sprintf("row %02d", i))
	tr.SetCursor(k, nil)
	tr.Rename(k, tr.list.u)
	run(60)
	// Scrolled so half the row is past the bottom.
	top, _, _ := tr.list.drawn(k)
	w.Input(input.Scroll{Pos: geom.Pt(100, 10), Delta: geom.Pt(0, 200-own/2-top)})
	run(60)
	w.Input(input.TextInput{Text: "taken"})
	run(1)
	last := tr.edit.at.Min.Y
	w.Input(input.KeyPress{Key: input.KeyEnter})
	for f := range 60 {
		run(1)
		y := tr.edit.at.Min.Y
		if d := y - last; d < -own/3 || d > 0.5 {
			t.Fatalf("frame %d: the field jumped from %v to %v", f, last, y)
		}
		last = y
	}
	if b := tr.edit.at.Max.Y; b > 200.5 || tr.edit.field.trouble.below() == 0 {
		t.Fatalf("the problem ends at %v, past the tree's 200", b)
	}
}

// What a drag draws, frame by frame: the row dims, the line fades in and, as the drag leaves the rows, out again. The
// drag's end is told.
func TestATreesDragIsDrawnAndItsEndTold(t *testing.T) {
	w, tr, run := treeDragStage(t)
	var ends []input.DragEnd
	tr.OnDragEnd = func(e input.DragEnd, _ *gunim.UI) gunim.Intent { ends = append(ends, e); return nil }
	h := tr.rowH
	move := func(x, y float32) { w.Input(input.PointerMove{Pos: geom.Pt(x, y), Time: time.Now()}) }
	ink := colorOr(TreeMarkInk, Accent, tr.list.th)
	line := func() float32 {
		a, r, ok := drawnInk(w, ink, func(s geom.Size) bool { return s.H <= TreeMarkWidth.Default()+0.01 && s.W > 50 })
		if ok && (r.Min.Y < h-3 || r.Min.Y > h+3) {
			t.Fatalf("the line is drawn at %v, want about %v", r, h)
		}
		return a
	}
	dimmed := func() float32 {
		least := float32(1)
		for _, op := range w.Offscreen().Ops() {
			if l, ok := op.(*paint.LayerOp); ok && l.Transform.F == h*3 && l.Opts.Bounds.Size().H == h {
				least = min(least, l.Opts.Opacity)
			}
		}
		return least
	}
	w.Input(input.PointerDown{Pos: geom.Pt(100, h*3.5), Clicks: 1, Time: time.Now()})
	move(100, h*3.6)
	move(100, h*1.1)
	in, dims := fades(t, "the line", 1), fades(t, "b", 0)
	for f := range 40 {
		run(1)
		in(f, line())
		dims(f, dimmed())
	}
	if line() < 0.95 || dimmed() > 0.4 {
		t.Fatalf("the line is drawn at %v and b at %v", line(), dimmed())
	}
	// Off the window: the line goes.
	move(-50, -50)
	out := fades(t, "the line leaving", 0)
	for f := range 60 {
		run(1)
		out(f, line())
	}
	if line() > 0.02 {
		t.Fatalf("with the drag away the line is drawn at %v", line())
	}
	// The room under the rows shows it under the last row, and leaving that takes it away again.
	move(100, h*6)
	run(40)
	if tr.mark.show.Value() < 0.95 {
		t.Fatal("no line for the room under the rows")
	}
	move(-50, -50)
	run(60)
	if tr.mark.show.Value() > 0.02 {
		t.Fatal("the line stays after the drag left the room under the rows")
	}
	w.Input(input.PointerUp{Pos: geom.Pt(-50, -50), Time: time.Now()})
	run(60)
	if len(ends) != 1 || dimmed() != 1 {
		t.Fatalf("the drag's end was told %d times, with b drawn at %v", len(ends), dimmed())
	}
}

// The row's text is drawn fading out as the field comes over it.
func TestATreesTextIsDrawnFadingUnderItsField(t *testing.T) {
	w, tr, run := treeNameStage(t)
	ink := func() float32 {
		// The row draws its text first, the field over it later.
		for _, op := range w.Offscreen().Ops() {
			if x, ok := op.(*paint.TextOp); ok && x.Transform.F < tr.rowH*2 && x.Transform.F >= tr.rowH {
				return float32(x.Color.A) / 255
			}
		}
		return 0
	}
	if ink() < 0.9 {
		t.Fatalf("b's text is drawn at %v", ink())
	}
	tr.SetCursor("b", nil)
	w.Input(input.KeyPress{Key: input.KeyF2})
	e := fades(t, "b's text", 0)
	for f := range 6 {
		run(1)
		e(f, ink())
	}
	if ink() > 0.9 {
		t.Fatalf("b's text is still drawn at %v", ink())
	}
}

// A press whose release was lost does not make a drag of the same row built anew.
func TestAStalePressDragsNoTreeRow(t *testing.T) {
	w, tr, run, set := longTreeStage(t)
	dragged := 0
	tr.DragRow = func(Key, geom.Point) (any, gunim.Node, geom.Point) {
		dragged++
		return "x", &block{h: 20}, geom.Point{}
	}
	w.Input(input.PointerDown{Pos: geom.Pt(100, tr.rowH/2), Clicks: 1, Time: time.Now()})
	set("row 01")
	set("row 00", "row 01")
	run(60)
	treeRowOf(tr, "row 00").Handle(input.PointerMove{Pos: geom.Pt(200, 5)}, tr.list.u)
	if dragged != 0 {
		t.Fatal("a press on the row as it was before started a drag")
	}
}

// A phone's Back gives a rename up, and leaves the program only with none going on.
func TestBackGivesATreesRenameUp(t *testing.T) {
	tr := NewTree()
	tr.Item = func(k Key) TreeItem { return TreeItem{Text: string(k), Renames: true} }
	tr.OnRename = func(Key, string, *gunim.UI) gunim.Intent { return nil }
	tr.SetKeys([]Key{"a", "b"}, nil)
	w, g, run := backStage(t, tr)
	g.ui.Focus(tr)
	run(1)
	if !w.Offscreen().BackLeaves() {
		t.Fatal("Back stays with no name being typed")
	}
	tr.Rename("a", g.ui)
	run(1)
	if w.Offscreen().BackLeaves() {
		t.Fatal("Back would leave with a name being typed")
	}
	w.Input(driver.BackAsked{Time: time.Now()})
	run(1)
	if tr.Renaming() != "" || w.Offscreen().AppLeft() != 0 || !w.Offscreen().BackLeaves() {
		t.Fatalf("after Back, renaming %q, the program left %d times", tr.Renaming(), w.Offscreen().AppLeft())
	}
}

// Scrolled out of view and back, the field stays with its row, however often the rows are set again.
func TestATreesFieldStaysWithItsRowAsItScrollsAwayAndBack(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(30)
	seen := false
	for _, dy := range []float32{-600, 600} {
		w.Input(input.Scroll{Pos: geom.Pt(100, 100), Delta: geom.Pt(0, dy)})
		for f := range 60 {
			tr.SetKeys(append([]Key(nil), tr.keys...), tr.list.u)
			run(1)
			if tr.list.live["row 00"] == nil {
				seen = true
				continue
			}
			if top, _, _ := tr.list.drawn("row 00"); tr.edit.at.Min.Y != top {
				t.Fatalf("scrolled %v, frame %d: the field is at %v, its row at %v", dy, f, tr.edit.at.Min.Y, top)
			}
		}
	}
	if !seen {
		t.Fatal("the row never left the view")
	}
}

// A rename whose callback starts the next leaves one field, the next one's, whatever ended it.
func TestARenameThatStartsAnotherLeavesOneField(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	next := map[Key]Key{"row 00": "row 01", "row 01": "row 02"}
	tr.OnRename = func(k Key, _ string, u *gunim.UI) gunim.Intent {
		if n := next[k]; n != "" {
			tr.Rename(n, u)
		}
		return nil
	}
	fields := func() int {
		n := 0
		for _, name := range []string{"Rename row 00", "Rename row 01", "Rename row 02", "Rename row 03"} {
			if hasAccessName(w.Access().Root, name) {
				n++
			}
		}
		return n
	}
	w.Access()
	tr.Rename("row 00", tr.list.u)
	run(5)
	if tr.Rename("row 03", tr.list.u) {
		t.Fatal("row 03 is said to be renamed")
	}
	run(60)
	if tr.Renaming() != "row 01" || fields() != 1 {
		t.Fatalf("renaming %q with %d fields", tr.Renaming(), fields())
	}
	// A tap elsewhere ends it, and the one it starts stands.
	click(w, 60, tr.rowH*4.5)
	run(60)
	if tr.Renaming() != "row 02" || fields() != 1 {
		t.Fatalf("after a click, renaming %q with %d fields", tr.Renaming(), fields())
	}
	w.Input(input.KeyPress{Key: input.KeyEnter})
	run(60)
	if tr.Renaming() != "" || fields() != 0 {
		t.Fatalf("after Enter, renaming %q with %d fields", tr.Renaming(), fields())
	}
}

// A row indented or outdented in its place glides in or out to its depth, its guide fading with it, and the field over
// it goes along. One that arrives stands at its depth at once.
func TestATreesRowGlidesToItsDepth(t *testing.T) {
	w, tr, run, set := longTreeStage(t)
	depth := 1
	item := tr.Item
	tr.Item = func(k Key) TreeItem {
		it := item(k)
		if k == "row 02" {
			it.Depth = depth
		}
		return it
	}
	// The rows but row 02 change nothing, and it is new to the tree
	set("row 00", "row 01")
	run(60)
	set("row 00", "row 01", "row 02")
	row := tr.list.live["row 02"].child.(*treeRow)
	if row.depth.Value() != 1 {
		t.Fatalf("a row that arrives starts at depth %v", row.depth.Value())
	}
	run(60)
	tr.SetCursor("row 02", tr.list.u)
	w.Input(input.KeyPress{Key: input.KeyF2})
	run(30)
	guide := func() float32 {
		a, _, _ := drawnInk(w, TreeGuide.Get(tr.list.u.Theme()), func(s geom.Size) bool { return s.W == 1 })
		return a
	}
	indent := TreeIndent.Get(tr.list.u.Theme())
	for _, to := range []int{0, 1} {
		was, fieldWas := row.depth.Value(), tr.edit.at.Min.X
		depth = to
		set("row 00", "row 01", "row 02")
		seen := false
		for f := range 60 {
			at, x := row.depth.Value(), tr.edit.at.Min.X
			if d := at - was; d > 0.5 || d < -0.5 {
				t.Fatalf("to depth %d, frame %d: the row jumped from %v to %v", to, f, was, at)
			}
			if d := (x - fieldWas) - (at-was)*indent; d > 0.5 || d < -0.5 {
				t.Fatalf("to depth %d, frame %d: the row went %v and the field %v", to, f, (at-was)*indent, x-fieldWas)
			}
			if at > 0.2 && at < 0.8 {
				if g := guide(); g <= 0 || g >= 0.95 {
					t.Fatalf("at depth %v its guide is drawn at %v", at, g)
				}
				seen = true
			}
			was, fieldWas = at, x
			run(1)
		}
		if !seen || was != float32(to) {
			t.Fatalf("to depth %d, the row came to rest at %v, seen on its way %v", to, was, seen)
		}
	}
}

// Where a menu of the cursor's row opens from the keyboard follows the row as the tree is scrolled, inside the tree.
func TestATreesMenuSpotIsUnderTheRowAsScrolled(t *testing.T) {
	w, tr, run, _ := longTreeStage(t)
	u := tr.list.u
	if at := tr.MenuSpot(u); at.Y != tr.rowH {
		t.Fatalf("under the first row is %v", at)
	}
	tr.SetCursor("row 30", u)
	run(90)
	top, h, _ := tr.list.drawn("row 30")
	if at := tr.MenuSpot(u); at.Y < top || at.Y > top+h+0.5 || at.Y > 200 || at.Y < 100 {
		t.Fatalf("scrolled, under the row drawn at %v is %v", top, at)
	}
	w.Input(input.PointerMove{Pos: geom.Pt(60, 60)})
	w.Input(input.Scroll{Pos: geom.Pt(60, 60), Delta: geom.Pt(0, -2000)})
	run(90)
	if at := tr.MenuSpot(u); at.Y != 0 && at.Y != 200 {
		t.Fatalf("scrolled away, the spot is %v, out of the tree or inside it", at)
	}
}
