package widget

import (
	"fmt"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// pressNote is a tile, a header or a row that notes the presses it takes, by its name.
type pressNote struct {
	blank
	name string
	got  *[]string
}

func (n *pressNote) Handle(e input.Event, _ *gunim.UI) bool {
	if _, ok := e.(input.PointerDown); ok {
		*n.got = append(*n.got, n.name)
		return true
	}
	return false
}

// noteRow is a list's row of h that notes its presses.
type noteRow struct {
	block
	got *[]string
}

func (r *noteRow) Handle(e input.Event, _ *gunim.UI) bool {
	if _, ok := e.(input.PointerDown); ok {
		*r.got = append(*r.got, string(r.key))
		return true
	}
	return false
}

// firstPress presses at p and reports what took it, from got.
func firstPress(w *gunim.Window, got *[]string, p geom.Point) string {
	*got = (*got)[:0]
	w.Input(input.PointerDown{Pos: p, Button: input.ButtonPrimary, Clicks: 1})
	w.Input(input.PointerUp{Pos: p, Button: input.ButtonPrimary})
	if len(*got) != 1 {
		return fmt.Sprint(*got)
	}
	return (*got)[0]
}

// noteGrid is a sticky grid of n tiles 80 by 60 in groups of 13 under headers 40 tall, each noting its presses.
func noteGrid(n int, got *[]string) (g *TileGrid, starts []int) {
	g = NewTileGrid(geom.Sz(80, 60))
	g.Tile = func(i int) gunim.Node { return &pressNote{name: fmt.Sprintf("tile %d", i), got: got} }
	g.Header = func(k int) gunim.Node { return &pressNote{name: fmt.Sprintf("header %d", k), got: got} }
	g.HeaderHeight = 40
	g.StickyHeaders = true
	g.SetLen(n, nil)
	for i := 0; i < n; i += 13 {
		starts = append(starts, i)
	}
	return g, starts
}

// On the very first frame of a sticky grid built already scrolled into a group, a press on the header held at the
// top is the header's, and one just under it a tile's: also where the next header pushes it up, and where the tiles and
// their groups come after the grid's first layout, as a page built again as its pictures come in.
func TestTheFirstFramesPressesGoWhereTheHeaderIsHeld(t *testing.T) {
	// Where group 20's header and the next stand, from a grid laid out alike.
	var none []string
	ref, refStarts := noteGrid(2000, &none)
	ref.SetGroups(refStarts, nil)
	_, refRun := stage(t, &frame{child: ref, size: geom.Sz(400, 300)})
	refRun(2)
	h20, h21, head := ref.lay.headerY(20), ref.lay.headerY(21), ref.lay.head
	for _, c := range []struct {
		name  string
		later bool
		at    float32
		// stuckY is where the header held stands in the view.
		stuckY float32
	}{
		{"in a group", false, h20 + 100, 0},
		{"pushed up", false, h21 - head + 15, -15},
		// Where the groups come later, the grid keeps what shows still as the header over the first tile in view
		// arrives, moving the view on by it.
		{"groups later", true, h20 + 100 - head, 0},
		{"groups later, pushed up", true, h21 - 2*head + 15, -15},
	} {
		var got []string
		g, starts := noteGrid(2000, &got)
		if c.later {
			// The pictures, and their days, come after the page's first frame.
			g.SetLen(0, nil)
		} else {
			g.SetGroups(starts, nil)
		}
		g.JumpTo(c.at)
		w, run := stage(t, &frame{child: g, size: geom.Sz(400, 300)})
		if c.later {
			run(2)
			do(t, w, func(u *gunim.UI) {
				g.SetLen(2000, u)
				g.SetGroups(starts, u)
				g.JumpTo(c.at)
			})
		}
		run(1)
		if g.stuck == nil || g.stuckK != 20 || g.stuckY != c.stuckY {
			t.Fatalf("%s: the header held is %v, group %d at %v; want group 20 at %v (at %v, %v; ref %v)", c.name,
				g.stuck != nil, g.stuckK, g.stuckY, c.stuckY, g.Offset(), g.lay.headerY(21), h21)
		}
		x := g.target(g.lay.starts[20]).Center().X
		if who := firstPress(w, &got, geom.Pt(x, g.stuckY+head/2)); who != "header 20" {
			t.Fatalf("%s: on the first frame a press on the header held went to %s", c.name, who)
		}
		under := geom.Pt(x, g.stuckY+head+3)
		// Just under it, the next header where it pushes, unless it fades in from nothing as the groups come;
		// else the tile drawn there, or nothing where the tiles still grow in.
		want := "header 21"
		if c.later && g.headers[21] != nil && g.headers[21].fade.Value() <= 0.001 {
			want = "[]"
		}
		if c.stuckY == 0 {
			want = "[]"
			if i := g.at(under); i >= 0 {
				want = fmt.Sprintf("tile %d", i)
			}
		}
		if !c.later && want == "[]" {
			t.Fatalf("%s: setup: no tile just under the header held", c.name)
		}
		if who := firstPress(w, &got, under); who != want {
			t.Fatalf("%s: on the first frame a press just under the header held went to %s, want %s", c.name, who,
				want)
		}
	}
}

// On the very first frame of a sticky list built already scrolled into a group, or given its rows just now, a press
// on the header held at the top is the header's, and one just under it a row's.
func TestTheFirstFramesPressesGoWhereAListsHeaderIsHeld(t *testing.T) {
	for _, later := range []bool{false, true} {
		var got []string
		l := NewVirtualList(func(k Key) gunim.Node {
			h := float32(40)
			if isHead(k) {
				h = 30
			}
			return &noteRow{block: block{key: k, h: h}, got: &got}
		})
		l.Spacing = theme.Fixed[float32](0)
		l.Sticky = isHead
		if !later {
			l.SetKeys(stickyKeys(50, 20), nil)
			l.JumpTo(830*3 + 100)
		}
		w, run := stage(t, &frame{child: l, size: geom.Sz(300, 400)})
		if later {
			run(2)
			do(t, w, func(u *gunim.UI) {
				l.SetKeys(stickyKeys(50, 20), u)
				l.JumpTo(830*3 + 100)
			})
		}
		run(1)
		if l.pinned == nil || l.pinned.key != "h3" {
			t.Fatalf("later %v: the header held is %v, want h3", later, l.pinned)
		}
		if who := firstPress(w, &got, geom.Pt(100, 15)); who != "h3" {
			t.Fatalf("later %v: on the first frame a press on the header held went to %s", later, who)
		}
		// Just under the header held, a row of group 3 shows.
		if who := firstPress(w, &got, geom.Pt(100, 33)); who == "h3" || !isRow(who) {
			t.Fatalf("later %v: on the first frame a press just under the header held went to %s, want a row", later,
				who)
		}
	}
}

func isRow(name string) bool { return name != "" && name[0] == 'r' }
