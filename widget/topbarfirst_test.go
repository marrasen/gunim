package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// barPaintedAt returns where the bar's lead and each of its actions' buttons and its menu's button painted in the last
// frame, by name, leaving out those that painted nothing.
func barPaintedAt(b *TopBar, u *gunim.UI) map[string]geom.Rect {
	out := map[string]geom.Rect{}
	add := func(name string, n gunim.Node) {
		if r, ok := u.Bounds(n); ok {
			out[name] = r
		}
	}
	add("lead", b.leadButton)
	for i, ib := range b.buttons {
		add(string(b.actions[i].Key), ib)
	}
	add("menu", b.more)
	return out
}

// A bar that opens with a page paints its lead and its actions where they stand from its first frame on: never at
// the window's corner first, nor a frame late, where each would flicker as a page opens. A lead given after the bar
// was put in the tree, which the bar builds in its layout, does the same.
func TestANewTopBarPaintsItsButtonsInPlaceFromItsFirstFrame(t *testing.T) {
	for _, late := range []bool{false, true} {
		page := Column(newSpot(10, 10))
		_, g, run := phoneStage(t, geom.Sz(390, 600), page)
		b := NewTopBar("Documents")
		if !late {
			b.Lead = LeadBack
		}
		b.SetActions(topBarActions(), nil)
		g.ui.InsertAt(page, 0, b)
		if late {
			// A lead given once the bar is in the tree, before its first layout.
			b.Lead = LeadBack
		}
		frames := make([]map[string]geom.Rect, 0, 30)
		for range 30 {
			run(1)
			frames = append(frames, barPaintedAt(b, g.ui))
		}
		final := frames[len(frames)-1]
		if _, ok := final["lead"]; !ok || len(final) < 3 {
			t.Fatalf("late lead %v: the settled bar painted only %v", late, final)
		}
		for name := range final {
			if _, ok := frames[0][name]; !ok {
				t.Fatalf("late lead %v: the first frame left out %s, which shows from the next", late, name)
			}
		}
		for i, got := range frames {
			for name, r := range got {
				if r != final[name] {
					t.Fatalf("late lead %v: frame %d painted %s at %v, before it stood at %v", late, i, name, r,
						final[name])
				}
			}
		}
	}
}
