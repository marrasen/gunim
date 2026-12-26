package widget

import (
	"testing"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/paint"
)

// A divider between two groups of rows is a thin line with room above and below: it draws no words and no hover, a
// click on it chooses nothing, Down passes over it, and a screen reader hears the rows round it alone, its Press
// choosing the row it names.
func TestANavListsDividerIsALineEverythingPassesBy(t *testing.T) {
	n := NewNavList(
		NavItem{Label: "Shares", Icon: icon.Folder},
		NavItem{Label: "Recent", Icon: icon.Clock},
		NavItem{Divider: true},
		NavItem{Label: "Storage", Icon: icon.HardDrive},
	)
	n.SetSelected(0, nil)
	w, run := stageNav(t, n)
	run(1)
	room := NavDividerRoom.Default()
	if h := n.height(2); h != 2*room+1 || n.top(3) < n.top(2)+h {
		t.Fatalf("the divider is %v high from %v, the row after it starts at %v; want %v", h, n.top(2), n.top(3),
			2*room+1)
	}
	var lines []*paint.RRectOp
	ops := painted(n, n.size)
	for _, op := range ops {
		o, ok := op.(*paint.RRectOp)
		if ok && o.Rect.Min.Y >= n.top(2) && o.Rect.Max.Y <= n.top(2)+n.height(2) {
			lines = append(lines, o)
		}
		if to, ok := op.(*paint.TextOp); ok && to.Transform.F > n.top(2) && to.Transform.F < n.top(2)+n.height(2) {
			t.Fatalf("the divider draws words: %+v", to)
		}
	}
	if len(lines) != 1 || lines[0].Rect.Size().H > 1.01 || lines[0].Rect.Size().W < n.size.W/2 {
		t.Fatalf("the divider draws %d shapes in its row, want one line across: %+v", len(lines), lines)
	}
	click(w, 100, n.top(2)+n.height(2)/2)
	run(5)
	if n.Selected() != 0 || n.hot == 2 {
		t.Fatalf("a click on the divider chose row %d, and the pointer lights row %d", n.Selected(), n.hot)
	}
	w.Input(input.KeyPress{Key: input.KeyTab})
	run(1)
	n.SetCursor(1, nil)
	w.Input(input.KeyPress{Key: input.KeyDown})
	run(1)
	if n.Cursor() != 3 {
		t.Fatalf("Down from Recent put the ring on row %d, want Storage, past the divider", n.Cursor())
	}
	info := n.Access()
	if len(info.Parts) != 3 || info.Parts[2].Name != "Storage" || info.Active != 3 {
		t.Fatalf("a screen reader hears %d rows, the last %q, the ring on %d; want 3 with Storage last, the ring on it",
			len(info.Parts), info.Parts[len(info.Parts)-1].Name, info.Active)
	}
	for _, p := range info.Parts {
		if p.Name == "" {
			t.Fatalf("a screen reader hears a row with no name: %+v", p)
		}
	}
	if !n.AccessAct(access.Request{Action: access.ActionPress, Part: 2}, nil) || n.Selected() != 3 {
		t.Fatalf("the screen reader's Press on Storage chose row %d", n.Selected())
	}
}
