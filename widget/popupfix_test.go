package widget

import (
	"image/color"
	"math"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// toggleStage mounts a context menu round a column of before and b, b opening the menu by ToggleBy, and returns the
// window, the frames, the UI and the menu.
func toggleStage(t *testing.T, b Opener, click *func(u *gunim.UI) gunim.Intent, before ...gunim.Node) (
	w *gunim.Window, run func(int), u *gunim.UI, c *ContextMenu) {
	t.Helper()
	*click = func(u *gunim.UI) gunim.Intent { c.ToggleBy(b, u); return nil }
	c = NewContextMenu(Column(append(before, b)...), Labels("Rename", "Duplicate"))
	w, run = stageLook(t, &frame{child: Column(c, NewButton("other")), size: geom.Sz(800, 600)}, Dark(), 1)
	run(2)
	return w, run, stageUI(t, w, run), c
}

// menuOpen reports whether c's menu is open.
func menuOpen(c *ContextMenu) bool { return c.popup != nil && c.popup.Open() }

// A plain Button and a plain IconButton, which take the focus as they are pressed, open a menu by ToggleBy on one
// press, close it on the next, and open it again on the third, holding their open look exactly while it shows.
func TestASecondPressOnAButtonThatTakesFocusClosesItsMenu(t *testing.T) {
	plain := NewButton("Actions")
	glyph := NewIconButton(icon.Ellipsis, "More")
	for _, c := range []struct {
		name  string
		b     Opener
		click *func(u *gunim.UI) gunim.Intent
		open  func() bool
	}{
		{"Button", plain, &plain.OnClick, plain.Open},
		{"IconButton", glyph, &glyph.OnClick, glyph.Open},
	} {
		w, run, u, ctx := toggleStage(t, c.b, c.click)
		r, _ := u.Bounds(c.b)
		for press, want := range []bool{true, false, true} {
			click(w, r.Center().X, r.Center().Y)
			for f := range 30 {
				run(1)
				if menuOpen(ctx) != want || c.open() != want {
					t.Fatalf("%s: frame %d after press %d, the menu is open %v and the button %v, want %v", c.name,
						f, press+1, menuOpen(ctx), c.open(), want)
				}
			}
		}
	}
}

// A menu opened by ToggleBy closes, and lets the button go, on a press outside it, and as the window loses the
// keyboard.
func TestAToggleByMenuClosesOnAPressOutsideAndABlur(t *testing.T) {
	for _, how := range []string{"outside", "blur", "focus lost"} {
		b := NewIconButton(icon.Ellipsis, "More")
		w, run, u, c := toggleStage(t, b, &b.OnClick)
		r, _ := u.Bounds(b)
		click(w, r.Center().X, r.Center().Y)
		run(30)
		switch how {
		case "outside":
			click(w, 700, 500)
		case "blur":
			w.Input(driver.WindowFocus{Focused: false})
		case "focus lost":
			w.Input(input.FocusLost{})
		}
		run(30)
		if b.Open() || menuOpen(c) {
			t.Errorf("%s: the button is open %v, the menu %v", how, b.Open(), menuOpen(c))
		}
	}
}

// A button that moved while its menu shows closes the menu on its next press.
func TestAButtonThatMovedStillClosesItsMenu(t *testing.T) {
	b := NewIconButton(icon.Ellipsis, "More")
	gap := newSpot(10, 20)
	w, run, u, c := toggleStage(t, b, &b.OnClick, gap)
	r, _ := u.Bounds(b)
	click(w, r.Center().X, r.Center().Y)
	run(30)
	gap.size.H = 60
	u.Invalidate()
	run(2)
	r, _ = u.Bounds(b)
	click(w, r.Center().X, r.Center().Y)
	run(30)
	if b.Open() || menuOpen(c) {
		t.Fatalf("pressed again where it moved to, the button is open %v and the menu %v", b.Open(), menuOpen(c))
	}
}

// The menu and the button leave the tree with the menu open and come back: the button holds no open look with no
// menu.
func TestAToggleByButtonLetsGoWhenItsMenuGoesWithTheTree(t *testing.T) {
	b := NewIconButton(icon.Ellipsis, "More")
	b.KeepFocus = true
	var c *ContextMenu
	b.OnClick = func(u *gunim.UI) gunim.Intent { c.ToggleBy(b, u); return nil }
	c = NewContextMenu(Column(b), Labels("Rename", "Duplicate"))
	sw := &switcher{a: c, b: NewLabel("away")}
	w, run := stageLook(t, &frame{child: sw, size: geom.Sz(800, 600)}, Dark(), 1)
	run(2)
	u := stageUI(t, w, run)
	r, _ := u.Bounds(b)
	click(w, r.Center().X, r.Center().Y)
	run(30)
	sw.showB = true
	u.Invalidate()
	run(60)
	sw.showB = false
	u.Invalidate()
	run(60)
	if b.Open() && !menuOpen(c) {
		t.Fatal("back in the tree, the button holds its open look with no menu open")
	}
}

// switcher shows a or b.
type switcher struct {
	a, b  gunim.Node
	showB bool
}

func (s *switcher) Children() []gunim.Node {
	if s.showB {
		return []gunim.Node{s.b}
	}
	return []gunim.Node{s.a}
}

func (s *switcher) Layout(c gunim.Constraints, _ gunim.Frame, k gunim.Children) geom.Size {
	sz := k.At(0).Layout(c)
	k.At(0).Place(geom.Point{})
	return sz
}

func (s *switcher) Paint(p *paint.Painter, _ gunim.Frame, _ geom.Size, k gunim.Children) {
	k.At(0).Paint(p)
}

// A tooltip's arrow points at the pointer over a small button at either edge of the window, where the window's edge
// pushes the card sideways.
func TestATooltipsArrowPointsAtThePointerAtTheWindowsEdges(t *testing.T) {
	th := Dark().With(theme.Set(TooltipArrow, 5))
	for _, right := range []bool{false, true} {
		b := NewIconButton(icon.Ellipsis, "")
		tip := NewTooltip(b, "Delete this share for everyone")
		row := Row(tip)
		if right {
			row = Row(&sized{w: 766, child: NewLabel("")}, tip)
		}
		w, run := stageLook(t, &frame{child: Column(row), size: geom.Sz(800, 600)}, th, 1)
		w.Offscreen().SetWorkArea(geom.Rc(-800, 0, 2400, 1200))
		run(2)
		u := stageUI(t, w, run)
		r, _ := u.Bounds(b)
		at := r.Center()
		if !right {
			// Near the left edge, left of the button's middle
			at.X = r.Min.X + 4
		}
		w.Input(input.PointerMove{Pos: at, Time: time.Now()})
		pointer := w.Offscreen().ToScreen(at)
		for range 90 {
			tickPopup(tip.tip.popup)
			run(1)
		}
		if tip.tip.popup == nil || tip.tip.popup.Offscreen() == nil {
			t.Fatalf("right %v: no tooltip shows", right)
		}
		pw := tip.tip.popup.Offscreen()
		l := lookOf(pw.Ops())
		_, point := arrowOf(t, l)
		point = pw.ToScreen(point)
		card := geom.Rect{Min: pw.ToScreen(l.cardRect.Min), Max: pw.ToScreen(l.cardRect.Max)}
		// The arrow keeps clear of the card's corners: where that leaves it short of the pointer, it stands as near
		// as it can.
		lo, hi := card.Min.X+TooltipRadius.Default()+5, card.Max.X-TooltipRadius.Default()-5
		want := min(max(pointer.X, lo), hi)
		if math.Abs(float64(point.X-want)) > 0.5 {
			t.Errorf("right %v: the arrow points at x %v, the pointer is at %v, the card %v", right, point.X,
				pointer.X, card)
		}
		if right && math.Abs(float64(point.X-pointer.X)) > 0.5 {
			t.Errorf("at the right edge the arrow is %v px from the pointer", point.X-pointer.X)
		}
	}
}

// With tooltip.border set, the border runs on round the arrow: a ribbon a line wider, under the arrow, in the
// border's colour.
func TestATipsBorderRunsRoundItsArrow(t *testing.T) {
	edge := color.NRGBA{R: 0x3d, G: 0x44, B: 0x52, A: 0xff}
	th := Dark().With(theme.Set(TooltipArrow, 5), theme.Set(TooltipBorder, edge))
	tp := NewTip("Words")
	tp.Arrow = TipArrowDown
	w, run := stageLook(t, &frame{child: Column(tp), size: geom.Sz(800, 600)}, th, 1)
	run(30)
	l := lookOf(w.Offscreen().Ops())
	if len(l.ribbons) != 2 {
		t.Fatalf("the tip draws %d ribbons, want the border's under the arrow", len(l.ribbons))
	}
	under, over := l.ribbons[0].Points, l.ribbons[1].Points
	if under[0].Color != edge || under[0].Width <= over[0].Width || under[1].At.Y <= over[1].At.Y {
		t.Fatalf("the border's ribbon %v does not run round the arrow %v", under, over)
	}
}

// An in-tree Menu and Tip take the pointer on their cards only: the room round each for its shadow lets it through.
func TestMenusAndTipsLetThePointerThroughTheirMargin(t *testing.T) {
	m := NewMenu(Labels("Rename"))
	tp := NewTip("Words")
	w, run := stageLook(t, &frame{child: Column(m, tp), size: geom.Sz(800, 600)}, Dark(), 1)
	run(30)
	u := stageUI(t, w, run)
	for _, n := range []interface {
		gunim.Node
		Covers(geom.Point) bool
	}{m, tp} {
		r, _ := u.Bounds(n)
		mid := r.Size().Point().Mul(0.5)
		if !n.Covers(mid) || n.Covers(geom.Pt(4, 4)) || n.Covers(r.Size().Point().Sub(geom.Pt(4, 4))) {
			t.Fatalf("%T takes the pointer in its middle %v, and in its margin %v", n, n.Covers(mid),
				n.Covers(geom.Pt(4, 4)))
		}
	}
}

// An open drop-down whose list has captions keeps the width its list measured, laid out again and again: it shapes
// the captions once, not on every layout.
func TestAnOpenDropdownWithCaptionsMeasuresItsListOnce(t *testing.T) {
	th := Dark().With(theme.Set(MenuCaptionUpper, true))
	d := NewDropdown([]MenuItem{{Label: "Nearby", Caption: true}, {Label: "relay.example.com"}, {Label: "other"}})
	d.SetSelected(1, nil)
	w, run := stageLook(t, &frame{child: Column(d), size: geom.Sz(800, 600)}, th, 1)
	run(2)
	click(w, 20, 10)
	for range 30 {
		tickPopup(d.popup)
		run(1)
	}
	m := d.menu
	if m == nil || !d.IsOpen() || m.widthOf.caption.face == nil {
		t.Fatal("the list is not open, or measured with no captions")
	}
	key := m.widthOf
	d.sync(m)
	if m.widthOf != key {
		t.Fatal("laid out again, the drop-down throws away its list's measure, which then shapes its captions again")
	}
}
