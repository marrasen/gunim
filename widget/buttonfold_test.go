package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// A button with an icon and a label folds down to the square of its icon alone
// and opens out again: on every frame it is no wider than with its label and no
// narrower than the square, it narrows or widens the one way, and it paints
// inside its box. Its name stays its label.
func TestAButtonFoldsItsLabelAwayAndBack(t *testing.T) {
	b := NewButton("Recently deleted")
	b.Icon = icon.Trash2
	w, run := stage(t, &frame{child: Row(b), size: geom.Sz(600, 100)})
	run(2)
	full := b.size.W
	var th *theme.Live
	do(t, w, func(u *gunim.UI) { th = u.Theme() })
	square := ButtonHeight.Get(th)
	if full <= square {
		t.Fatalf("with its label the button is %v wide, no wider than the square %v", full, square)
	}
	for _, folded := range []bool{true, false} {
		do(t, w, func(u *gunim.UI) { b.SetLabelFolded(folded, u) })
		last, moved := b.size.W, false
		for i := range 60 {
			run(1)
			got := b.size.W
			if got < square-0.01 || got > full+0.01 || folded && got > last+0.01 || !folded && got < last-0.01 {
				t.Fatalf("frame %d of folding %v: the button is %v wide after %v, between %v and %v", i, folded, got, last, square, full)
			}
			if got != last {
				moved = true
			}
			if s := spills(paintedIn(b, b.size, th), b.size, ringReach); len(s) > 0 {
				t.Fatalf("frame %d of folding %v: it paints outside its box: %v", i, folded, s)
			}
			last = got
		}
		if want := map[bool]float32{true: square, false: full}[folded]; !moved || last != want {
			t.Fatalf("folding %v moved %v and ends %v wide; want %v", folded, moved, last, want)
		}
		if b.LabelFolded() != folded || b.Access().Name != "Recently deleted" {
			t.Fatalf("folded %v, it says folded %v, and is called %q", folded, b.LabelFolded(), b.Access().Name)
		}
	}
}

// Folded before its first layout, a button is the square of its icon at once,
// and paints no label.
func TestAButtonFoldedBeforeItIsLaidOutStartsSquare(t *testing.T) {
	b := NewButton("Type")
	b.Icon = icon.Keyboard
	b.SetLabelFolded(true, nil)
	w, run := stage(t, &frame{child: Row(b), size: geom.Sz(600, 100)})
	run(1)
	if b.size.W != b.size.H {
		t.Fatalf("folded before it was laid out, the button is %v", b.size)
	}
	var th *theme.Live
	do(t, w, func(u *gunim.UI) { th = u.Theme() })
	for _, op := range paintedIn(b, b.size, th) {
		if _, ok := op.(*paint.TextOp); ok {
			t.Fatal("folded, it paints its label")
		}
	}
}

// A button with a chevron folds down to its icon and the chevron, neither over the other.
func TestAButtonWithAChevronKeepsItsRoomFolded(t *testing.T) {
	b := NewButton("Sort by")
	b.Icon, b.Chevron = icon.Trash2, true
	b.SetLabelFolded(true, nil)
	w, run := stage(t, &frame{child: Row(b), size: geom.Sz(600, 100)})
	run(1)
	var th *theme.Live
	do(t, w, func(u *gunim.UI) { th = u.Theme() })
	if want := b.size.H + b.chevronRoom(th); b.size.W != want {
		t.Fatalf("folded, the button with a chevron is %v wide, not %v", b.size.W, want)
	}
}

// Buttons side by side in a row fold their labels away and back together: on
// every frame each stays against the one before, the gap between them as the
// row has it, none over the next nor apart from it.
func TestButtonsFoldingInARowStayAgainstEachOther(t *testing.T) {
	bs := make([]*Button, 0, 3)
	kids := make([]gunim.Node, 0, 3)
	for _, l := range []string{"Show", "Edit", "Remove"} {
		b := NewButton(l)
		b.Icon = icon.Trash2
		bs, kids = append(bs, b), append(kids, b)
	}
	row := Row(kids...)
	row.Gap = theme.Fixed[float32](8)
	w, run := stage(t, &frame{child: row, size: geom.Sz(600, 100)})
	u := stageUI(t, w, run)
	for _, folded := range []bool{true, false, true} {
		do(t, w, func(u *gunim.UI) {
			for _, b := range bs {
				b.SetLabelFolded(folded, u)
			}
		})
		for i := range 40 {
			run(1)
			for j := 1; j < len(bs); j++ {
				a, _ := u.Bounds(bs[j-1])
				b, _ := u.Bounds(bs[j])
				if gap := b.Min.X - a.Max.X; gap < 8-0.5 || gap > 8+0.5 {
					t.Fatalf("frame %d of folding %v: %s and %s are %v apart", i, folded, bs[j-1].Label, bs[j].Label, gap)
				}
			}
		}
	}
}
