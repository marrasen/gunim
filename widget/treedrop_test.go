package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

type treeDropped struct {
	Key   Key
	Paths []string
}

// treeDropStage is the tree stage with its branches a and b taking files dropped on them.
func treeDropStage(t *testing.T) (*gunim.Window, *Tree, func(int)) {
	t.Helper()
	w, tr, run, _ := newTreeStage(t)
	tr.AcceptDrop = func(k Key, data any) bool {
		_, files := data.(input.Files)
		return files && (k == "a" || k == "b")
	}
	tr.OnDrop = func(k Key, d input.Drop, u *gunim.UI) gunim.Intent { return treeDropped{k, d.Paths} }
	return w, tr, run
}

// A row that takes a drag rings as it comes over it, fading in and out a frame at a time, and a drop on it is the
// tree's intent. A row that takes none never rings.
func TestATreeRowRingsUnderADragItTakes(t *testing.T) {
	w, tr, run := treeDropStage(t)
	b, c := treeRowOf(tr, "b"), treeRowOf(tr, "c")
	rowH := tr.rowH
	at := func(i int) geom.Point { return geom.Pt(100, rowH*float32(i)+rowH/2) }
	files := input.Files{Paths: []string{"/tmp/sun.png"}}
	w.Input(driver.FilesOver{Pos: at(1), Paths: files.Paths})
	in := fades(t, "b ringing", 1)
	for f := range 30 {
		run(1)
		if f == 0 && b.drop.Value() >= 1 {
			t.Fatal("b rang at once, with no fade")
		}
		in(f, b.drop.Value())
	}
	if v := b.drop.Value(); v < 0.99 {
		t.Fatalf("b's ring settled at %v", v)
	}
	w.Input(driver.FilesOver{Pos: at(2), Paths: files.Paths})
	out := fades(t, "b's ring going", 0)
	for f := range 30 {
		run(1)
		out(f, b.drop.Value())
		if c.drop.Value() > 0 {
			t.Fatalf("frame %d: c rang for a drag it takes none of", f)
		}
	}
	if v := b.drop.Value(); v > 0.01 {
		t.Fatalf("b's ring stayed at %v", v)
	}
	sent(w)
	w.Input(input.Drop{Pos: at(2), Data: files, Paths: files.Paths, Time: time.Now()})
	w.Input(input.Drop{Pos: at(1), Data: files, Paths: files.Paths, Time: time.Now()})
	run(1)
	got := sent(w)
	if len(got) != 1 || got[0].(treeDropped).Key != "b" {
		t.Fatalf("intents %v, want one drop on b", got)
	}
}

// A tree with no AcceptDrop takes no drop.
func TestATreeTakesNoDropUnasked(t *testing.T) {
	w, tr, run, _ := newTreeStage(t)
	rowH := tr.rowH
	files := input.Files{Paths: []string{"/tmp/sun.png"}}
	w.Input(driver.FilesOver{Pos: geom.Pt(100, rowH/2), Paths: files.Paths})
	run(10)
	if v := treeRowOf(tr, "a").drop.Value(); v != 0 {
		t.Fatalf("a rang at %v", v)
	}
	sent(w)
	w.Input(input.Drop{Pos: geom.Pt(100, rowH/2), Data: files, Paths: files.Paths})
	run(1)
	for _, in := range sent(w) {
		if _, ok := in.(treeDropped); ok {
			t.Fatalf("a drop was sent: %v", in)
		}
	}
}

// answers is a drag's picture that keeps the answers it hears.
type answers struct {
	block
	got []any
}

func (a *answers) Handle(e input.Event, _ *gunim.UI) bool {
	if e, ok := e.(input.DragAnswer); ok {
		a.got = append(a.got, e.Answer)
	}
	return false
}

// A value dragged in the application over a row that refuses it tells the picture why and rings nothing. Onto a row
// that takes it, it rings the row a frame at a time, the picture hears the row's hint, and the drop carries the value.
func TestAValueDraggedOntoATreeRow(t *testing.T) {
	m := treeModel{open: map[Key]bool{}}
	tr := NewTree()
	tr.Item = m.item
	tr.AcceptDrop = func(k Key, data any) bool { return data == "apple" && k == "b" }
	tr.HintDrop = func(k Key, _ input.DragOver) any {
		switch k {
		case "b":
			return DropHint{Text: "Move to " + string(k), Effect: DropMove}
		case "a":
			return DropHint{Text: "In a already", Effect: DropRefused}
		}
		return nil
	}
	tr.OnDrop = func(k Key, d input.Drop, u *gunim.UI) gunim.Intent { return treeDropped{Key: k} }
	pic := &answers{block: block{h: 20}}
	d := NewDraggable(&block{h: 50}, "apple")
	d.Ghost = func() gunim.Node { return pic }
	row := Row(d, tr).Grow(d, 1).Grow(tr, 1)
	row.Cross = CrossStart
	w, run := stage(t, &frame{child: row, size: geom.Sz(400, 200)})
	tr.SetKeys(m.keys("", nil), nil)
	run(5)
	rowH := tr.rowH
	overB := geom.Pt(300, rowH+rowH/2)
	w.Input(input.PointerDown{Pos: geom.Pt(5, 10), Clicks: 1, Time: time.Now()})
	w.Input(input.PointerMove{Pos: geom.Pt(20, 10), Time: time.Now()})
	// Over a, which refuses it: the picture hears why, and a never rings.
	overA := geom.Pt(300, rowH/2)
	w.Input(input.PointerMove{Pos: overA, Time: time.Now()})
	for f := range 10 {
		run(1)
		if v := treeRowOf(tr, "a").drop.Value(); v != 0 {
			t.Fatalf("frame %d: a rang at %v for a drag it refuses", f, v)
		}
	}
	if want := (DropHint{Text: "In a already", Effect: DropRefused}); len(pic.got) == 0 || pic.got[len(pic.got)-1] != want {
		t.Fatalf("over a the picture heard %v, want %v", pic.got, want)
	}
	w.Input(input.PointerMove{Pos: overB, Time: time.Now()})
	in := fades(t, "b ringing", 1)
	for f := range 20 {
		run(1)
		in(f, treeRowOf(tr, "b").drop.Value())
	}
	if v := treeRowOf(tr, "b").drop.Value(); v < 0.99 {
		t.Fatalf("b's ring is at %v under the drag", v)
	}
	if want := (DropHint{Text: "Move to b", Effect: DropMove}); pic.got[len(pic.got)-1] != want {
		t.Fatalf("over b the picture heard %v, want %v", pic.got, want)
	}
	w.Input(input.PointerUp{Pos: overB, Time: time.Now()})
	out := fades(t, "b's ring after the drop", 0)
	for f := range 30 {
		run(1)
		out(f, treeRowOf(tr, "b").drop.Value())
	}
	if got := sent(w); len(got) != 1 || got[0].(treeDropped).Key != "b" {
		t.Fatalf("intents %v, want a drop on b", got)
	}
	if v := treeRowOf(tr, "b").drop.Value(); v > 0.01 {
		t.Fatalf("b's ring stayed at %v after the drop", v)
	}
}
