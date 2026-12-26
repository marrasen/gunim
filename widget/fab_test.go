package widget

import (
	"fmt"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
)

// fabMore is a folder page's small buttons.
func fabMore() []BarAction {
	return []BarAction{
		{Key: "folder", Icon: icon.FolderPlus, Label: "New folder"},
		{Key: "photos", Icon: icon.ImageUp, Label: "Upload photos and videos"},
		{Key: "files", Icon: icon.FileUp, Label: "Upload files"},
	}
}

// fabStage stands b over a page of rows with a button at its bottom end, in a phone window.
func fabStage(t *testing.T, b *FloatingButton) (*gunim.Window, *grab, func(int), *Button) {
	t.Helper()
	under := NewButton("Under")
	rows := make([]gunim.Node, 0, 31)
	for i := range 30 {
		rows = append(rows, NewLabel(fmt.Sprintf("Row %d", i)))
	}
	rows = append(rows, under)
	page := NewOverlay(NewScroll(Column(rows...))).Add(b, Align{}, geom.Point{})
	w, g, run := phoneStage(t, geom.Sz(412, 700), NewThemed(page, Dark().With(Touch()...)))
	run(5)
	return w, g, run, under
}

// With no More, a tap on the button runs OnClick; the button stands in the end corner, a margin in, and a tap beside
// it reaches the page.
func TestAFloatingButtonRunsOnClick(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	clicks := 0
	b.OnClick = func(*gunim.UI) gunim.Intent { clicks++; return nil }
	w, g, run, _ := fabStage(t, b)
	r, _ := g.ui.Bounds(b.main)
	m := FabMargin.Default()
	if abs32(r.Max.X-(412-m)) > 0.5 || abs32(r.Max.Y-(700-m)) > 0.5 || r.Size().H < 55.5 {
		t.Fatalf("the button stands at %v", r)
	}
	tap(w, run, r.Center())
	if clicks != 1 {
		t.Errorf("a tap ran OnClick %d times", clicks)
	}
	if b.Open() {
		t.Error("a button with no More opened")
	}
}

// With More, a tap opens the small buttons over a shade, nearest first; a tap on one runs OnAction with its key and
// closes; a tap on the shade closes, and Escape too.
func TestAFloatingButtonOpensItsSmallButtons(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	b.SetMore(fabMore(), nil)
	var got Key
	b.OnAction = func(k Key, _ *gunim.UI) gunim.Intent { got = k; return nil }
	w, g, run, under := fabStage(t, b)
	r, _ := g.ui.Bounds(b.main)
	tap(w, run, r.Center())
	run(40)
	if !b.Open() || b.shown() < 0.99 {
		t.Fatalf("the button is open %v at %v", b.Open(), b.shown())
	}
	last := r.Min.Y
	for i, it := range b.items {
		ir, ok := g.ui.Bounds(it.icon)
		if !ok || ir.Max.Y > last+0.5 || ir.Size().H < 47.5 {
			t.Fatalf("small button %d is at %v, want 48 high above %v", i, ir, last)
		}
		last = ir.Min.Y
	}
	// A tap on a label runs its small button.
	lr, _ := g.ui.Bounds(b.items[1].label)
	tap(w, run, lr.Center())
	run(40)
	if got != "photos" || b.Open() {
		t.Fatalf("a tap on the label ran %q, and the button is open %v", got, b.Open())
	}
	// A tap on the shade closes, and reaches nothing under it.
	tap(w, run, r.Center())
	run(40)
	ur, _ := g.ui.Bounds(under)
	clicked := false
	under.OnClick = func(*gunim.UI) gunim.Intent { clicked = true; return nil }
	tap(w, run, geom.Pt(60, 300))
	run(40)
	if b.Open() || clicked {
		t.Fatalf("a tap on the shade left it open %v, clicked under %v (%v)", b.Open(), clicked, ur)
	}
	tap(w, run, r.Center())
	run(40)
	key(w, run, input.KeyEscape, 0)
	run(40)
	if b.Open() {
		t.Error("Escape left it open")
	}
}

// The keyboard opens the button with Enter, the arrows move up among the small buttons and back, Enter on one runs
// it, and the keyboard comes back to the button.
func TestAFloatingButtonsKeys(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	b.SetMore(fabMore(), nil)
	var got Key
	b.OnAction = func(k Key, _ *gunim.UI) gunim.Intent { got = k; return nil }
	w, g, run, _ := fabStage(t, b)
	g.ui.Focus(b.main)
	run(1)
	key(w, run, input.KeyEnter, 0)
	run(20)
	if !b.Open() {
		t.Fatal("Enter did not open it")
	}
	key(w, run, input.KeyUp, 0)
	key(w, run, input.KeyUp, 0)
	if g.ui.Focused() != gunim.Node(b.items[1].icon) {
		t.Fatalf("two Ups went to %v", g.ui.Focused())
	}
	key(w, run, input.KeyDown, 0)
	key(w, run, input.KeyDown, 0)
	if g.ui.Focused() != gunim.Node(b.main) {
		t.Fatalf("two Downs went to %v", g.ui.Focused())
	}
	key(w, run, input.KeyUp, 0)
	key(w, run, input.KeyEnter, 0)
	run(30)
	if got != "folder" || b.Open() {
		t.Errorf("Enter on the first ran %q, open %v", got, b.Open())
	}
	if g.ui.Focused() != gunim.Node(b.main) {
		t.Errorf("the keyboard went to %v, not back to the button", g.ui.Focused())
	}
}

// The button keeps above the keyboard, and above a snackbar's card as it slides in.
func TestAFloatingButtonKeepsClear(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	lift := &fixedLift{}
	b.Clears(lift)
	w, g, run, _ := fabStage(t, b)
	w.Offscreen().SetKeyboardCover(300)
	run(3)
	r, _ := g.ui.Bounds(b.main)
	if r.Max.Y > 400-FabMargin.Default()+0.5 {
		t.Fatalf("the button at %v is under a keyboard from 400", r)
	}
	lift.v = 64
	run(3)
	r2, _ := g.ui.Bounds(b.main)
	if abs32(r.Min.Y-r2.Min.Y-64) > 0.5 {
		t.Errorf("a card 64 high moved the button from %v to %v", r.Min.Y, r2.Min.Y)
	}
}

type fixedLift struct{ v float32 }

func (l *fixedLift) Lift() float32 { return l.v }

// The label folds away as the page scrolls from its top, and comes back.
func TestAFloatingButtonShrinksAsThePageScrolls(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	sc := &fixedOffset{}
	b.Shrinks(sc)
	_, g, run, _ := fabStage(t, b)
	wide, _ := g.ui.Bounds(b.main)
	sc.v = 100
	run(30)
	narrow, _ := g.ui.Bounds(b.main)
	if !b.main.LabelFolded() || narrow.Size().W > 56.5 || wide.Size().W < 80 {
		t.Fatalf("scrolled, the button is %v wide, from %v", narrow.Size().W, wide.Size().W)
	}
	sc.v = 0
	run(30)
	if b.main.LabelFolded() {
		t.Error("the label stayed folded at the top")
	}
}

type fixedOffset struct{ v float32 }

func (o *fixedOffset) Offset() float32 { return o.v }

// A screen reader hears the button and, open, each small button once, by its label.
func TestAScreenReaderHearsAFloatingButton(t *testing.T) {
	b := NewFloatingButton(icon.Plus, "New")
	b.SetMore(fabMore(), nil)
	w, g, run, _ := fabStage(t, b)
	w.Offscreen().ListenForAccess()
	b.SetOpen(true, g.ui)
	run(40)
	count := map[string]int{}
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Role == access.RoleButton {
			count[n.Name]++
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(w.Offscreen().AccessTree().Root)
	for _, a := range fabMore() {
		if count[a.Label] != 1 {
			t.Errorf("%q is heard %d times", a.Label, count[a.Label])
		}
	}
	_ = time.Second
}
