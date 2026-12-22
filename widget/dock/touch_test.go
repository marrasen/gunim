package dock

import (
	"math"
	"slices"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// swipe drags a finger between two points in steps, and lifts it.
func swipe(w *gunim.Window, run func(int), from, to geom.Point) {
	w.Input(input.PointerDown{Pos: from, Button: input.ButtonPrimary, Clicks: 1, Touch: true})
	run(1)
	for i := 1; i <= 8; i++ {
		w.Input(input.PointerMove{Pos: from.Add(to.Sub(from).Mul(float32(i) / 8)), Touch: true})
		run(1)
	}
	w.Input(input.PointerUp{Pos: to, Button: input.ButtonPrimary, Touch: true})
	run(2)
}

// A finger drags a tab to another pane's edge, and a divider from beside it, whether the dock holds the views or draws
// the bars alone.
func TestAFingerDragsATabAndADivider(t *testing.T) {
	for _, bars := range []bool{false, true} {
		d, _ := hosting()
		if bars {
			d.Content = nil
		}
		l := NewLayout(true, "a", "b", "c")
		l.Move("c", Target{At: "a", Side: Right})
		l.Show("a")
		w, run, sent := stage(t, d, l)
		right := l.GroupOf("c").ID
		area := groupArea(t, d, right)
		// Without content, the application passes the drags over the views on; the tab lands on the other bar.
		to, want := geom.Pt(area.Center().X, area.Max.Y-10), Move{ID: "b", To: Target{At: right, Side: Bottom}}
		if bars {
			to, want = tabAt(t, d, "c").Add(geom.Pt(40, 0)), Move{ID: "b", To: Target{At: right, Index: 1}}
		}
		swipe(w, run, tabAt(t, d, "b"), to)
		if got := sent(); !slices.Contains(got, gunim.Intent(want)) {
			t.Errorf("bars alone %v: a finger dragging a tab sent %v, want %v", bars, got, want)
		}
		run(30)
		dv := d.dividers[0].rect
		from := geom.Pt(dv.Max.X+8, dv.Center().Y)
		swipe(w, run, from, from.Sub(geom.Pt(120, 0)))
		if by := float64(dv.Center().X - d.dividers[0].rect.Center().X); math.Abs(by-120) > 1 {
			t.Errorf("bars alone %v: a finger 8 px beside the divider moved it by %g px, want 120", bars, by)
		}
	}
}

// A finger held on a tab opens the tab's menu, and drags nothing.
func TestAFingerHeldOnATabOpensItsMenu(t *testing.T) {
	d, _ := hosting()
	d.TabMenu = true
	d.Face = func(n *Node) Face { return Face{Title: n.ID, Closable: true} }
	w, run, _ := stage(t, d, NewLayout(true, "a", "b"))
	w.Input(input.PointerDown{Pos: tabAt(t, d, "b"), Button: input.ButtonPrimary, Clicks: 1, Touch: true})
	run(60)
	b := d.groups[0].bar
	if b.pressed >= 0 || b.carried != "" {
		t.Error("held for long, the tab is still pressed")
	}
	if b.menu == nil || len(b.menu.Items()) == 0 {
		t.Error("held for long, the tab opened no menu")
	}
}
