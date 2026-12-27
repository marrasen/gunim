package widget

import (
	"fmt"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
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
	// Open, the button is heard as the one that closes, expanded; shut, as New, which opens something.
	tree := w.Offscreen().AccessTree().Root
	open := access.StateExpandable | access.StateHasPopup | access.StateExpanded
	if n := find(tree, access.RoleButton, "Close"); n == nil || n.State&open != open || n.Description != "" {
		t.Fatalf("open, the button reads %+v", n)
	}
	if find(tree, access.RoleButton, "New") != nil {
		t.Fatal("open, a button is still heard as New")
	}
	b.SetOpen(false, g.ui)
	run(40)
	tree = w.Offscreen().AccessTree().Root
	n := find(tree, access.RoleButton, "New")
	if n == nil || n.State&access.StateHasPopup == 0 || n.State&access.StateExpanded != 0 {
		t.Fatalf("shut, the button reads %+v", n)
	}
}

// shortStage stands b over a page in a window of size, its text scaled by scale in the window's theme, as the phone's
// text size setting scales it, with a status bar statusBar high and the keyboard cover high.
func shortStage(t *testing.T, b *FloatingButton, size geom.Size, scale, statusBar, cover float32) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	g := &grab{child: NewOverlay(NewScroll(Column(NewLabel("Field notes")))).Add(b, Align{}, geom.Point{})}
	th := theme.ScaleText(Dark().With(Touch()...), scale)
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: size, Root: NewSurface(), Theme: th})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	w.Offscreen().SetSafeArea(geom.Insets{Top: statusBar})
	w.Offscreen().SetKeyboardCover(cover)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(3)
	return w, g, run
}

// Open in a short window, as a phone held sideways, the small buttons all stand on the screen, under the status bar
// and above the button and the keyboard, apart from each other and the button, each its full size: with large text,
// with the keyboard up, and with four of them. Where one column has no room they stand in more, side by side.
func TestAFloatingButtonsSmallButtonsStayOnAShortScreen(t *testing.T) {
	four := append(fabMore(), BarAction{Key: "scan", Icon: icon.ScanLine, Label: "Scan a page"})
	for _, c := range []struct {
		name                    string
		size                    geom.Size
		scale, statusBar, cover float32
		more                    []BarAction
	}{
		{"upright", geom.Sz(412, 800), 1, 24, 0, fabMore()},
		{"sideways, large text", geom.Sz(800, 360), 2, 24, 0, fabMore()},
		{"sideways, keyboard up", geom.Sz(800, 360), 1, 24, 150, fabMore()},
		{"sideways, four, tall status bar", geom.Sz(800, 360), 1, 40, 0, four},
		{"sideways, large text, keyboard up", geom.Sz(800, 360), 2, 24, 150, four},
	} {
		t.Run(c.name, func(t *testing.T) {
			b := NewFloatingButton(icon.Plus, "New")
			b.SetMore(c.more, nil)
			_, g, run := shortStage(t, b, c.size, c.scale, c.statusBar, c.cover)
			b.SetOpen(true, g.ui)
			run(60)
			main, _ := g.ui.Bounds(b.main)
			placed := make([]geom.Rect, 0, len(b.items)+1)
			placed = append(placed, main)
			top := c.statusBar
			for i, it := range b.items {
				r, ok := g.ui.Bounds(it)
				ir, _ := g.ui.Bounds(it.icon)
				switch {
				case !ok:
					t.Fatalf("small button %d is not on the screen", i)
				case r.Min.Y < top-0.5 || r.Min.X < -0.5 || r.Max.X > c.size.W+0.5 || r.Max.Y > c.size.H-c.cover+0.5:
					t.Fatalf("small button %d stands at %v, off the room from %v down to %v", i, r, top, c.size.H-c.cover)
				case ir.Size().H < FabItemSize.Default()-0.5:
					t.Fatalf("small button %d is %v", i, ir)
				}
				for j, o := range placed {
					if min(r.Max.X, o.Max.X)-max(r.Min.X, o.Min.X) > 0.5 && min(r.Max.Y, o.Max.Y)-max(r.Min.Y, o.Min.Y) > 0.5 {
						t.Fatalf("small button %d at %v stands over %v, part %d", i, r, o, j)
					}
				}
				placed = append(placed, r)
			}
		})
	}
}

// At 200% text in a phone's window, the button keeps its shape: the icon alone a 56 square, and a label folded away
// as the page scrolls folds to that square, though large text makes buttons taller.
func TestAFloatingButtonKeepsItsShapeAtLargeText(t *testing.T) {
	for _, base := range []theme.Theme{Dark(), Dark().With(Touch()...)} {
		b := NewFloatingButton(icon.Plus, "")
		_, run := stageIn(t, &frame{child: b, size: geom.Sz(360, 640)}, theme.ScaleText(base, 2))
		run(3)
		if s := b.mainRect.Size(); s != geom.Sz(56, 56) {
			t.Fatalf("at 200%% text the + button is %v, want 56 by 56", s)
		}
		labelled := NewFloatingButton(icon.Plus, "New")
		sc := &fixedOffset{}
		labelled.Shrinks(sc)
		_, run = stageIn(t, &frame{child: labelled, size: geom.Sz(360, 640)}, theme.ScaleText(base, 2))
		run(3)
		if s := labelled.mainRect.Size(); s.H != 56 || s.W <= 56 {
			t.Fatalf("at 200%% text the button with its label is %v, want 56 tall and wider", s)
		}
		sc.v = 100
		run(30)
		if s := labelled.mainRect.Size(); math.Abs(float64(s.W-56)) > 0.5 || s.H != 56 {
			t.Fatalf("its label folded away, the button is %v, want 56 by 56", s)
		}
	}
}
