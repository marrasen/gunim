package widget

import (
	"fmt"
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

// smallChips is the scope a phone's row of places sets: chips 32 high, each taking a finger's press 48 high.
var smallChips = theme.Make("chips.small", theme.Set(ChipHeight, 32), theme.Set(ChipBox, 48))

// placeChips are a row of places, each a chip that opens one, and the places their presses opened.
func placeChips(n int) ([]gunim.Node, []*Chip, *[]string) {
	var opened []string
	nodes, chips := make([]gunim.Node, 0, n), make([]*Chip, 0, n)
	for i := range n {
		c := NewChip("", fmt.Sprintf("Place %d", i))
		c.Icon = icon.Folder
		c.SetCross(false, nil)
		c.OnClick = func(*gunim.UI) gunim.Intent { opened = append(opened, c.Label); return nil }
		nodes, chips = append(nodes, c), append(chips, c)
	}
	return nodes, chips, &opened
}

// chipStage stands root over a page of words in a phone window 360 wide, in the touch theme.
func chipStage(t *testing.T, root gunim.Node) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	g := &grab{child: NewScroll(Column(root, NewLabel("Field notes")))}
	w := gunimtest.NewWith(t, gunim.WindowOptions{Size: geom.Sz(360, 700), Root: NewSurface(), Theme: Light().With(Touch()...)})
	w.PaintWhenLooked(false)
	gunim.RegisterView(w, "phone", func(struct{}) gunim.Node { return g }, nil)
	if err := w.Client().Mount(gunim.Root, "phone", "phone", struct{}{}); err != nil {
		t.Fatal(err)
	}
	w.TimeByFrames(true)
	run := func(n int) {
		for range n {
			w.Frame(time.Second / 60)
		}
	}
	run(3)
	return w, g, run
}

// A chip with OnClick shows 32 high and takes a finger's press anywhere in its 48 high box; Enter and Space press it
// too. A screen reader hears a button named by its label. While it shows its cross, a press on the cross removes it
// and opens nothing, and the screen reader offers Remove besides.
func TestAChipWithOnClickIsAButton(t *testing.T) {
	nodes, chips, opened := placeChips(2)
	removed := 0
	chips[1].SetCross(true, nil)
	chips[1].OnRemove = func(*gunim.UI) gunim.Intent { removed++; return nil }
	w, g, run := chipStage(t, NewThemed(NewChipRow(nodes...), smallChips))
	r, _ := g.ui.Bounds(chips[0])
	if abs32(r.Size().H-48) > 0.5 || abs32(chips[0].face-32) > 0.5 {
		t.Fatalf("the chip's box is %v with the chip %v high", r.Size(), chips[0].face)
	}
	tap(w, run, geom.Pt(r.Center().X, r.Min.Y+3))
	if fmt.Sprint(*opened) != "[Place 0]" {
		t.Fatalf("a tap at the box's top edge opened %v", *opened)
	}
	g.ui.Focus(chips[0])
	run(1)
	key(w, run, input.KeyEnter, 0)
	key(w, run, input.KeySpace, 0)
	if len(*opened) != 3 {
		t.Fatalf("Enter and Space opened %v", *opened)
	}
	if info := chips[0].Access(); info.Role != access.RoleButton || info.Name != "Place 0" || len(info.Actions) != 1 {
		t.Fatalf("a screen reader hears %+v", info)
	}
	r1, _ := g.ui.Bounds(chips[1])
	tap(w, run, geom.Pt(r1.Min.X+chips[1].crossX, r1.Center().Y))
	if removed != 1 || len(*opened) != 3 {
		t.Fatalf("a tap on the cross removed %d and opened %v", removed, *opened)
	}
	info := chips[1].Access()
	if len(info.Actions) != 2 || info.Actions[1] != "Remove" ||
		!chips[1].AccessAct(access.Request{Action: "Remove"}, g.ui) || removed != 2 {
		t.Fatalf("with its cross, the chip offers %v, and Remove removed %d", info.Actions, removed)
	}
}

// Chips wider than the row slide sideways with a finger's drag that is mostly sideways, and a drag up or down leaves
// them and scrolls the page. Tab to the last chip brings it into view.
func TestAChipRowSlidesSideways(t *testing.T) {
	nodes, chips, _ := placeChips(8)
	row := NewChipRow(nodes...)
	w, g, run := chipStage(t, NewThemed(row, smallChips))
	if row.most <= 0 {
		t.Fatalf("eight places fit in 360: most %v", row.most)
	}
	rr, _ := g.ui.Bounds(row)
	mid := rr.Center()
	fingerDrag(w, run, mid, geom.Pt(mid.X-150, mid.Y+10), 10, time.Second/4, time.Second/5)
	run(30)
	if s := row.shift.Value(); s < 100 {
		t.Fatalf("a drag 150 left slid the chips %v", s)
	}
	was := row.shift.Value()
	fingerDrag(w, run, mid, geom.Pt(mid.X+10, mid.Y-150), 10, time.Second/4, time.Second/5)
	run(30)
	if s := row.shift.Value(); abs32(s-was) > 0.5 {
		t.Fatalf("a drag up slid the chips from %v to %v", was, s)
	}
	g.ui.Focus(chips[6])
	run(1)
	key(w, run, input.KeyTab, 0)
	run(30)
	if g.ui.Focused() != gunim.Node(chips[7]) {
		t.Fatalf("Tab from the seventh chip went to %v", g.ui.Focused())
	}
	if r, _ := g.ui.Bounds(chips[7]); r.Max.X > rr.Max.X+0.5 || r.Min.X < rr.Min.X-0.5 {
		t.Fatalf("the last chip, with the keyboard, stands at %v, outside the row %v", r, rr)
	}
	if info := row.Access(); info.Role != access.RoleGroup {
		t.Fatalf("the row reads %+v", info)
	}
}

// A screen reader finds a chip slid partly past the row's end where it shows, as a finger can press it, and one slid
// wholly past whole, to scroll into view. A view that scrolls cuts its rows so too.
func TestAChipRowsChipsReadWhereTheyShow(t *testing.T) {
	long := NewChip("", "A very long chip here indeed")
	row := NewChipRow(NewChip("", "First chip"), NewChip("", "Second chip"), long)
	w, run := stage(t, &frame{child: row, size: geom.Sz(200, 48)})
	run(2)
	u := stageUI(t, w, run)
	at, _ := u.Bounds(row)
	second := find(w.Access().Root, access.RoleButton, "Remove Second chip")
	whole, _ := u.Bounds(row.kids[1])
	if second == nil || whole.Max.X <= at.Max.X || second.Bounds.Max.X != at.Max.X || second.Bounds.Min.X != whole.Min.X {
		t.Fatalf("the chip cut at the row's end, drawn at %v, reads at %v; want it cut to the row at %v", whole,
			second, at)
	}
	gone := find(w.Access().Root, access.RoleButton, "Remove A very long chip here indeed")
	if box, _ := u.Bounds(long); gone == nil || gone.Bounds != box {
		t.Fatalf("the chip past the row's end reads at %v, want its whole box %v", gone, box)
	}
	b := NewButton("Deep")
	s := NewScroll(Column(&wideRow{pressRow{block: block{h: 300}, presses: new(int)}}, b,
		&wideRow{pressRow{block: block{h: 600}, presses: new(int)}}))
	w, run = stage(t, &frame{child: s, size: geom.Sz(300, 320)})
	run(2)
	if n := find(w.Access().Root, access.RoleButton, "Deep"); n == nil || n.Bounds.Max.Y != 320 || n.Bounds.Min.Y != 308 {
		t.Fatalf("the button cut at the view's foot reads at %v, want it cut at 320", n)
	}
}
