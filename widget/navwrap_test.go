package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/theme"
)

// At twice the text size, a label too long for its row takes two lines, or three in a phone's narrow drawer, whole, in a row tall enough for them, with
// the rows under it below; a label that fits keeps one line and the row its height. Back at the usual size, the label
// is one line again.
func TestANavListsLongLabelTakesTwoLines(t *testing.T) {
	items := []NavItem{
		{Label: "Shares", Icon: icon.Server},
		{Label: "Kept on this phone", Icon: icon.Smartphone, Count: 12},
		{Label: "Transfers", Icon: icon.ArrowUpDown},
	}
	n := NewNavList(items...)
	big := theme.ScaleText(Dark().With(Touch()...), 2)
	// As wide as a navigation drawer's list, inside its padding.
	lay := func(th theme.Theme) *theme.Live {
		live := theme.NewLive(th)
		n.Layout(gunim.Loose(geom.Sz(NavDrawerWidth.Default()-24, 0)), gunim.Frame{Scale: 1, Theme: live}, gunim.Children{})
		return live
	}
	live := lay(big)
	if wr := n.wraps[1]; wr.lines != 2 || n.height(1) < wr.h || n.wraps[0].lines != 1 || n.height(0) != n.rowH {
		t.Fatalf("at 200%% the long label takes %d lines in a row %v high for %v; the short one %d in %v, a row being %v",
			wr.lines, n.height(1), wr.h, n.wraps[0].lines, n.height(0), n.rowH)
	}
	if n.top(2) < n.top(1)+n.height(1) {
		t.Fatalf("the row under the long one starts at %v, inside it, which ends at %v", n.top(2), n.top(1)+n.height(1))
	}
	ops := paintedIn(n, n.size, live)
	if out := spills(ops, n.size, 3); len(out) > 0 {
		t.Fatalf("the list draws outside its box: %v", out)
	}
	lines := 0
	ts := TextSize.Get(live)
	for _, op := range ops {
		if o, ok := op.(*paint.TextOp); ok && o.Size == ts && o.Transform.F > n.top(1) && o.Transform.F < n.top(1)+n.height(1) {
			lines++
		}
	}
	if wr := n.wraps[1]; lines != 2 || wr.para.p.Truncated {
		t.Fatalf("the long label draws in %d lines, cut %v; want two whole lines", lines, wr.para.p.Truncated)
	}
	// In the drawer of a phone 360 wide, the label takes three lines, still whole.
	narrow := gunim.Loose(geom.Sz(360-NavDrawerGap.Default()-24, 0))
	n.Layout(narrow, gunim.Frame{Scale: 1, Theme: theme.NewLive(big)}, gunim.Children{})
	if wr := n.wraps[1]; wr.lines < 2 || wr.para.p.Truncated {
		t.Fatalf("in a narrow drawer the long label takes %d lines, cut %v; want it whole", wr.lines, wr.para.p.Truncated)
	}
	lay(Dark().With(Touch()...))
	if n.wraps[1].lines != 1 || n.height(1) != n.rowH {
		t.Fatalf("at the usual size the long label takes %d lines in a row %v high, want 1 in %v", n.wraps[1].lines,
			n.height(1), n.rowH)
	}
}
