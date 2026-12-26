package widget

import (
	"fmt"
	"strconv"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/icon"
	"github.com/marrasen/gunim/input"
)

// longPath is a path deeper than a phone is wide.
func longPath() []Crumb {
	names := []string{"Home", "Documents", "Field trips", "2026", "Spring meadow survey", "Photos", "Raw"}
	cs := make([]Crumb, len(names))
	for i, n := range names {
		cs[i] = Crumb{Name: n, Path: strconv.Itoa(i)}
	}
	return cs
}

// crumbsAt mounts c at the top of a phone window under the touch theme.
func crumbsAt(t *testing.T, c *Crumbs) (*gunim.Window, *grab, func(int)) {
	t.Helper()
	return phoneStage(t, geom.Sz(390, 700), NewThemed(Column(c), Dark().With(Touch()...)))
}

// On a long path the row shows its end: the last place whole at the right, the first cut off at the left.
func TestCrumbsShowTheEndOfALongPath(t *testing.T) {
	c := NewCrumbs(longPath())
	c.Home = icon.House
	_, g, _ := crumbsAt(t, c)
	row, _ := g.ui.Bounds(c)
	last, _ := g.ui.Bounds(c.bar.crumbs[len(c.bar.crumbs)-1])
	first, _ := g.ui.Bounds(c.bar.crumbs[0])
	if last.Max.X > row.Max.X+0.5 || last.Max.X < row.Max.X-crumbEdge-0.5 {
		t.Errorf("the last place %v, want it whole at the row's end %v", last, row)
	}
	if first.Min.X >= row.Min.X {
		t.Errorf("the first place %v shows, want it slid off the start", first)
	}
}

// Each place is as tall as the row to the touch, and a tap goes there.
func TestCrumbsTapGoesThere(t *testing.T) {
	cs := longPath()[:3]
	c := NewCrumbs(cs)
	c.Home = icon.House
	got := -1
	c.OnGo = func(i int, _ *gunim.UI) gunim.Intent { got = i; return nil }
	w, g, run := crumbsAt(t, c)
	row, _ := g.ui.Bounds(c)
	if h := row.Size().H; h < 48 {
		t.Errorf("row %v tall, want 48 or more", h)
	}
	for i, n := range c.bar.crumbs {
		b, _ := g.ui.Bounds(n.btn)
		if b.Size().H < 48 || b.Size().W < 48 {
			t.Errorf("place %d is %v to the touch, want 48 by 48 or more", i, b.Size())
		}
	}
	b, _ := g.ui.Bounds(c.bar.crumbs[1].btn)
	tap(w, run, b.Center())
	if got != 1 {
		t.Errorf("a tap on Documents went to %d", got)
	}
	b, _ = g.ui.Bounds(c.bar.crumbs[0].btn)
	tap(w, run, b.Center())
	if got != 0 {
		t.Errorf("a tap on the home icon went to %d", got)
	}
}

// A finger's drag slides a long path along, to show its start.
func TestCrumbsSlideUnderAFinger(t *testing.T) {
	c := NewCrumbs(longPath())
	w, g, run := crumbsAt(t, c)
	before, _ := g.ui.Bounds(c.bar.crumbs[0])
	row, _ := g.ui.Bounds(c)
	y := row.Center().Y
	fingerDrag(w, run, geom.Pt(100, y), geom.Pt(300, y), 8, 0, 0)
	run(30)
	after, _ := g.ui.Bounds(c.bar.crumbs[0])
	if after.Min.X <= before.Min.X+100 {
		t.Errorf("the first place moved from %v to %v under a drag right of 200", before.Min.X, after.Min.X)
	}
}

// The arrow keys move between the places, and Enter goes.
func TestCrumbsKeys(t *testing.T) {
	c := NewCrumbs(longPath()[:4])
	got := -1
	c.OnGo = func(i int, _ *gunim.UI) gunim.Intent { got = i; return nil }
	w, g, run := crumbsAt(t, c)
	g.ui.Focus(c.bar.crumbs[3].btn)
	run(1)
	key(w, run, input.KeyLeft, 0)
	key(w, run, input.KeyLeft, 0)
	if g.ui.Focused() != gunim.Node(c.bar.crumbs[1].btn) {
		t.Fatalf("two Lefts from the last put the keyboard on %v", g.ui.Focused())
	}
	key(w, run, input.KeyEnter, 0)
	run(2)
	if got != 1 {
		t.Errorf("Enter went to %d", got)
	}
}

// A screen reader reads the path: a group named Path holding the places in order, the home icon by its name.
func TestCrumbsReadAsThePath(t *testing.T) {
	c := NewCrumbs(longPath()[:3])
	c.Home = icon.House
	w, _, run := crumbsAt(t, c)
	w.Offscreen().ListenForAccess()
	run(2)
	tree := w.Offscreen().AccessTree()
	grp := find(tree.Root, access.RoleGroup, "Path")
	if grp == nil {
		t.Fatalf("no group named Path in\n%s", treeText(tree.Root))
	}
	var names []string
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Role == access.RoleButton {
			names = append(names, n.Name)
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(grp)
	if fmt.Sprint(names) != "[Home Documents Field trips]" {
		t.Errorf("the path reads %v", names)
	}
}

// A new path keeps the places it shares, and the row shows its new end.
func TestCrumbsSetItemsKeepsWhatItShares(t *testing.T) {
	c := NewCrumbs(longPath()[:2])
	_, g, run := crumbsAt(t, c)
	keep := c.bar.crumbs[1]
	c.SetItems(longPath(), g.ui)
	run(40)
	if c.bar.crumbs[1] != keep || len(c.Items()) != 7 {
		t.Errorf("the shared place was rebuilt, or items are %d", len(c.Items()))
	}
	row, _ := g.ui.Bounds(c)
	last, _ := g.ui.Bounds(c.bar.crumbs[6])
	if last.Max.X > row.Max.X+0.5 {
		t.Errorf("the new last place %v runs past the row %v", last, row)
	}
}

// Places set with a live UI before the row is mounted, and set again while it shows, all show in order.
func TestCrumbsSetBeforeMountingAndAfter(t *testing.T) {
	_, g, run := phoneStage(t, geom.Sz(390, 700), NewLabel("page"))
	c := NewCrumbs(nil)
	c.SetItems(longPath()[:3], g.ui)
	g.ui.Insert(g.ui.Root(), NewThemed(Column(c), Dark().With(Touch()...)))
	run(30)
	for i, n := range c.bar.crumbs {
		if _, ok := g.ui.Bounds(n); !ok {
			t.Fatalf("place %d is not in the tree", i)
		}
	}
	third := c.bar.crumbs[2]
	c.SetItems(longPath()[:2], g.ui)
	run(30)
	if _, ok := g.ui.Bounds(third); ok || len(c.bar.crumbs) != 2 {
		t.Errorf("the third place stays in the tree %v, with %d places", ok, len(c.bar.crumbs))
	}
	c.SetItems(longPath()[:4], g.ui)
	run(30)
	prev := float32(-1e9)
	for i, n := range c.bar.crumbs {
		r, ok := g.ui.Bounds(n)
		if !ok || r.Min.X < prev {
			t.Fatalf("place %d is in the tree %v at %v, after %v", i, ok, r, prev)
		}
		prev = r.Min.X
	}
}
