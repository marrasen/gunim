package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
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
