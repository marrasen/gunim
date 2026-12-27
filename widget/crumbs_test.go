package widget

import (
	"fmt"
	"strconv"
	"testing"
	"time"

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
		if n.Role == access.RoleButton || n.Role == access.RoleLabel && n.Description == "Current place" {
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

// Places with names alone are kept by place and take the new names; a place kept by its path takes its new name.
func TestCrumbsShowTheNewNames(t *testing.T) {
	names := func(ns ...string) []Crumb {
		cs := make([]Crumb, len(ns))
		for i, n := range ns {
			cs[i] = Crumb{Name: n}
		}
		return cs
	}
	c := NewCrumbs(names("Music", "Rock", "1970s"))
	_, g, run := crumbsAt(t, c)
	c.SetItems(names("Photos", "2026"), g.ui)
	run(30)
	labels := func() []string {
		out := make([]string, 0, len(c.bar.crumbs))
		for _, n := range c.bar.crumbs {
			out = append(out, n.btn.Label)
		}
		return out
	}
	if got := fmt.Sprint(labels()); got != "[Photos 2026]" {
		t.Errorf("the row shows %v, want [Photos 2026]", got)
	}
	c.SetItems([]Crumb{{Name: "Home", Path: "/"}, {Name: "Docs", Path: "/d"}}, g.ui)
	run(30)
	c.SetItems([]Crumb{{Name: "Home", Path: "/"}, {Name: "Documents", Path: "/d"}}, g.ui)
	run(30)
	if got := fmt.Sprint(labels()); got != "[Home Documents]" {
		t.Errorf("the renamed folder shows %v", got)
	}
}

// A swipe mostly up on the row scrolls the page it sits in, and leaves the row where it was.
func TestASwipeUpOnCrumbsScrollsThePage(t *testing.T) {
	c := NewCrumbs(longPath())
	rows := make([]gunim.Node, 0, 41)
	rows = append(rows, c)
	for i := range 40 {
		rows = append(rows, NewLabel(fmt.Sprintf("Row %d", i)))
	}
	sc := NewScroll(Column(rows...))
	w, g, run := phoneStage(t, geom.Sz(390, 700), NewThemed(sc, Dark().With(Touch()...)))
	run(5)
	r, _ := g.ui.Bounds(c)
	shift := c.bar.shift.Value()
	y := r.Center().Y
	fingerDrag(w, run, geom.Pt(194, y), geom.Pt(200, y-300), 10, 300*time.Millisecond, 200*time.Millisecond)
	run(20)
	if sc.Offset() < 100 {
		t.Errorf("a swipe up on the row scrolled the page %v", sc.Offset())
	}
	if v := c.bar.shift.Value(); abs32(v-shift) > 0.5 {
		t.Errorf("the row slid from %v to %v under a swipe up", shift, v)
	}
}

// With no places, the row takes no room.
func TestEmptyCrumbsTakeNoRoom(t *testing.T) {
	c := NewCrumbs(nil)
	_, g, run := crumbsAt(t, c)
	run(2)
	if r, _ := g.ui.Bounds(c); r.Size().H != 0 {
		t.Errorf("the empty row is %v tall", r.Size().H)
	}
}

// A place's own icon shows before its name, in the place's ink, and with IconOnly in place of it; a screen reader
// hears the name either way. A path set again takes the icons of the places it keeps.
func TestACrumbsIconShowsBeforeOrInPlaceOfItsName(t *testing.T) {
	cs := longPath()[:3]
	cs[0].Icon = icon.House
	cs[1].Icon, cs[1].IconOnly = icon.Folder, true
	c := NewCrumbs(cs)
	w, g, run := crumbsAt(t, c)
	w.Offscreen().ListenForAccess()
	run(30)
	home, docs, trips := c.bar.crumbs[0].btn, c.bar.crumbs[1].btn, c.bar.crumbs[2].btn
	if home.Icon != icon.House || home.folded || home.IconInk.Key() != home.Ink.Key() {
		t.Errorf("the first place shows icon %v, folded %v, in %v of %v", home.Icon, home.folded, home.IconInk.Key(),
			home.Ink.Key())
	}
	if docs.Icon != icon.Folder || !docs.folded || trips.Icon != nil {
		t.Errorf("the icon alone: %v folded %v; the third has icon %v", docs.Icon, docs.folded, trips.Icon)
	}
	label, folded := home.Widths(g.ui.Theme())
	if r, _ := g.ui.Bounds(home); r.Size().W < label-0.5 || label <= folded {
		t.Errorf("the first place is %v wide, want its icon and name, %v", r.Size().W, label)
	}
	// The icon alone is as narrow as a finger's place lets it be.
	label, _ = docs.Widths(g.ui.Theme())
	if r, _ := g.ui.Bounds(docs); r.Size().W > max(label-20, 48)+0.5 {
		t.Errorf("the icon alone is %v wide; with its name it is %v", r.Size().W, label)
	}
	tree := w.Offscreen().AccessTree()
	grp := find(tree.Root, access.RoleGroup, "Path")
	var names []string
	for _, n := range grp.Children {
		var walk func(n *access.Node)
		walk = func(n *access.Node) {
			if n.Role == access.RoleButton || n.Role == access.RoleLabel && n.Description == "Current place" {
				names = append(names, n.Name)
			}
			for _, k := range n.Children {
				walk(k)
			}
		}
		walk(n)
	}
	if fmt.Sprint(names) != "[Home Documents Field trips]" {
		t.Errorf("the path reads %v", names)
	}
	cs[1].Icon, cs[1].IconOnly = nil, false
	c.SetItems(cs, g.ui)
	run(30)
	if docs.Icon != nil || docs.folded {
		t.Errorf("set again with no icon, the place shows %v, folded %v", docs.Icon, docs.folded)
	}
	// A row's Home takes the place of the first place's own icon.
	c.Home = icon.Inbox
	run(30)
	if home.Icon != icon.Inbox || !home.folded {
		t.Errorf("with Home, the first place shows %v, folded %v", home.Icon, home.folded)
	}
}

// The last place is the one that shows: a tap, a click or Enter on it goes nowhere, the arrows still pass over it,
// and a screen reader hears it as text, the current place, with nothing to press. A place tapped becomes it.
func TestTheLastCrumbIsTheCurrentPlace(t *testing.T) {
	cs := longPath()[:3]
	c := NewCrumbs(cs)
	gone := 0
	c.OnGo = func(i int, _ *gunim.UI) gunim.Intent { gone++; return nil }
	w, g, run := crumbsAt(t, c)
	last := c.bar.crumbs[2]
	b, _ := g.ui.Bounds(last.btn)
	tap(w, run, b.Center())
	w.Input(input.PointerMove{Pos: b.Center(), Time: time.Now()})
	w.Input(input.PointerDown{Pos: b.Center(), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: b.Center(), Button: input.ButtonPrimary, Time: time.Now()})
	run(30)
	if gone != 0 || last.btn.hover.Value() > 0.01 || last.btn.squash.Value() > 0.01 {
		t.Fatalf("presses on the last place went %d times, and lit it %v, squashed %v; want none", gone,
			last.btn.hover.Value(), last.btn.squash.Value())
	}
	g.ui.Focus(last.btn)
	run(1)
	key(w, run, input.KeyEnter, 0)
	key(w, run, input.KeySpace, 0)
	run(2)
	if gone != 0 {
		t.Fatalf("Enter and Space on the last place went %d times, want none", gone)
	}
	key(w, run, input.KeyLeft, 0)
	if g.ui.Focused() != gunim.Node(c.bar.crumbs[1].btn) {
		t.Fatalf("Left from the last place put the keyboard on %v", g.ui.Focused())
	}
	w.Offscreen().ListenForAccess()
	run(2)
	grp := find(w.Offscreen().AccessTree().Root, access.RoleGroup, "Path")
	here := find(grp, access.RoleLabel, "Field trips")
	if here == nil || here.Description != "Current place" || len(here.Actions) != 0 {
		t.Fatalf("the last place reads as %+v, want text, the current place, with nothing to press", here)
	}
	if find(grp, access.RoleButton, "Field trips") != nil || find(grp, access.RoleButton, "Documents") == nil {
		t.Fatal("the last place reads as a button, or the one before it does not")
	}
	if last.btn.AccessAct(access.Request{Action: access.ActionPress}, g.ui) || gone != 0 {
		t.Fatal("a screen reader's press on the last place went there")
	}
	// Documents clicked, the app shows it: it is the last place now, and the light of the mouse on it fades.
	b, _ = g.ui.Bounds(c.bar.crumbs[1].btn)
	w.Input(input.PointerMove{Pos: b.Center(), Time: time.Now()})
	w.Input(input.PointerDown{Pos: b.Center(), Button: input.ButtonPrimary, Clicks: 1, Time: time.Now()})
	w.Input(input.PointerUp{Pos: b.Center(), Button: input.ButtonPrimary, Time: time.Now()})
	run(30)
	if gone != 1 || c.bar.crumbs[1].btn.hover.Value() < 0.99 {
		t.Fatalf("a click on Documents went %d times, and lit it %v; want once, lit", gone,
			c.bar.crumbs[1].btn.hover.Value())
	}
	c.SetItems(cs[:2], g.ui)
	run(60)
	now := c.bar.crumbs[1]
	if !now.btn.still || c.bar.crumbs[0].btn.still || now.btn.hover.Value() > 0.01 {
		t.Fatalf("after going to Documents it is still %v, Home %v, Documents lit %v; want Documents alone, unlit",
			now.btn.still, c.bar.crumbs[0].btn.still, now.btn.hover.Value())
	}
	tap(w, run, b.Center())
	if gone != 1 {
		t.Fatalf("a tap on Documents, the last place now, went %d times in all, want once", gone)
	}
}

// An address bar's last place still edits the path, as before.
func TestAnAddressBarsLastPlaceStillEdits(t *testing.T) {
	a := NewAddressBar()
	a.SetPath("/a/b", []Crumb{{Name: "a", Path: "/a"}, {Name: "b", Path: "/a/b"}}, nil)
	for _, n := range a.crumbs.crumbs {
		if n.btn.still {
			t.Fatalf("the address bar's place %q takes no press", n.btn.Label)
		}
	}
}
