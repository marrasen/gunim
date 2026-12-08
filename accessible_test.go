package gunim

import (
	"slices"
	"strings"
	"testing"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
)

// Once every keyed number has been given, the numbers that go again
// are ones missing from the parts being published, so no two parts
// published together share one.
func TestKeyedNumbersGoAgainOnlyFromPartsNotShown(t *testing.T) {
	kp := &keyedParts{at: map[int]int{}}
	for key := uint64(1); key <= partsEnd-keyedFrom; key++ {
		kp.number(key)
	}
	// A publish showing the first ten keys, then a key never seen.
	clear(kp.at)
	for key := uint64(1); key <= 10; key++ {
		kp.at[kp.number(key)] = int(key)
	}
	n := kp.number(1 << 40)
	if _, taken := kp.at[n]; taken || n < keyedFrom || n >= partsEnd {
		t.Fatalf("the new key took %d, a number of a part being published", n)
	}
}

// many is a node of a great many parts, which records the part asked
// for.
type many struct {
	parts  int
	pushed int
}

func (m *many) Layout(c Constraints, _ Frame, _ Children) geom.Size { return c.Max }
func (m *many) Paint(*paint.Painter, Frame, geom.Size, Children)    {}

func (m *many) Access() access.Info {
	info := access.Info{Role: access.RoleList, Parts: make([]access.Info, m.parts)}
	for i := range info.Parts {
		info.Parts[i] = access.Info{Role: access.RoleListItem, Actions: []string{access.ActionPress}}
	}
	return info
}

func (m *many) AccessAct(r access.Request, _ *UI) bool {
	m.pushed = r.Part
	return true
}

// A node of more parts than the numbers parts take by their place still
// gives every part an ID of its own, and a request for a part past
// those numbers reaches it.
func TestEveryPartOfAGreatManyHasItsOwnID(t *testing.T) {
	m := &many{parts: keyedFrom + 200, pushed: -1}
	w := newTestWindow()
	w.ui.Insert(w.ui.Root(), m)
	w.Offscreen().ListenForAccess()
	run(w, 2)
	list := w.Offscreen().AccessTree().Root
	for list != nil && list.Role != access.RoleList {
		if len(list.Children) == 0 {
			t.Fatal("no list in the tree")
		}
		list = list.Children[0]
	}
	seen := map[uint64]bool{}
	for _, p := range list.Children {
		if seen[p.ID] {
			t.Fatalf("two parts share the ID %x", p.ID)
		}
		seen[p.ID] = true
	}
	if len(seen) != m.parts {
		t.Fatalf("%d parts have IDs, want %d", len(seen), m.parts)
	}
	want := keyedFrom + 100
	w.Input(access.Request{ID: list.Children[want].ID, Action: access.ActionPress})
	run(w, 1)
	if m.pushed != want {
		t.Fatalf("a press on part %d reached part %d", want, m.pushed)
	}
}

// says is a node that says info, round the nodes in kids.
type says struct {
	info access.Info
	kids []Node
}

func (s *says) Children() []Node                                    { return s.kids }
func (s *says) Layout(c Constraints, _ Frame, k Children) geom.Size { return layKids(c, k) }
func (s *says) Paint(p *paint.Painter, _ Frame, _ geom.Size, k Children) {
	for i := range k.Len() {
		k.At(i).Paint(p)
	}
}
func (s *says) Access() access.Info { return s.info }

// layKids lays out each child in c's largest size, and takes it.
func layKids(c Constraints, kids Children) geom.Size {
	for i := range kids.Len() {
		kids.At(i).Layout(Tight(c.Max))
	}
	return c.Max
}

// A node that says it is a leaf reads with its parts and none of the nodes inside it, and one that says nothing and
// is a leaf leaves out everything inside it; a node that only says nothing hands its children to the node above.
func TestALeafLeavesOutTheNodesInsideIt(t *testing.T) {
	image := func(name string) Node { return &says{info: access.Info{Role: access.RoleImage, Name: name}} }
	menu := &says{info: access.Info{Role: access.RoleMenu, Leaf: true,
		Parts: []access.Info{{Role: access.RoleMenuItem, Name: "Anna"}}}, kids: []Node{image("Anna")}}
	hidden := &says{info: access.Info{Role: access.RoleNone, Leaf: true}, kids: []Node{image("Erik")}}
	through := &says{info: access.Info{Role: access.RoleNone}, kids: []Node{image("Sara")}}
	w := newTestWindow()
	w.ui.Insert(w.ui.Root(), &says{info: access.Info{Role: access.RoleGroup, Name: "All"},
		kids: []Node{menu, hidden, through}})
	w.Offscreen().ListenForAccess()
	run(w, 2)
	var all *access.Node
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Name == "All" {
			all = n
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(w.Offscreen().AccessTree().Root)
	if all == nil || len(all.Children) != 2 {
		t.Fatalf("the group holds %+v, want the menu and Sara's image", all)
	}
	m, sara := all.Children[0], all.Children[1]
	if m.Role != access.RoleMenu || len(m.Children) != 1 || m.Children[0].Role != access.RoleMenuItem {
		t.Fatalf("the menu holds %+v, want its item alone", m.Children)
	}
	if sara.Role != access.RoleImage || sara.Name != "Sara" {
		t.Fatalf("the node saying nothing handed up %+v, want Sara's image", sara)
	}
}

// takes is a node that takes the keyboard and says info.
type takes struct{ says }

func (*takes) Focusable() bool { return true }

// The focus on a node the tree leaves out, inside a leaf, is on the leaf, the nearest node round it in the tree.
func TestTheFocusInsideALeafIsOnTheLeaf(t *testing.T) {
	field := &takes{says{info: access.Info{Role: access.RoleTextField, Name: "Search"}}}
	leaf := &says{info: access.Info{Role: access.RoleMenu, Name: "People", Leaf: true}, kids: []Node{field}}
	w := newTestWindow()
	w.ui.Insert(w.ui.Root(), leaf)
	w.Offscreen().ListenForAccess()
	run(w, 2)
	w.ui.Focus(field)
	run(w, 2)
	tree := w.Offscreen().AccessTree()
	if tree.Focus == nil || tree.Focus.Name != "People" || !tree.Focus.Focused {
		t.Fatalf("the focus is on %+v, want the menu round the field", tree.Focus)
	}
}

// A node that turns busy is heard once as it does, with its name, and once as it ends, on every frame of the change
// and the frames after it. A node that comes busy, and one that goes while busy, say nothing. An announcement in the
// same frame, of another control's, hides nothing; a node that tells of its own changes says nothing of them.
func TestABusyNodeIsHeardOnceAsItStartsAndOnceAsItEnds(t *testing.T) {
	sync := &says{info: access.Info{Role: access.RoleButton, Name: "Sync"}}
	w := newTestWindow()
	w.ui.Insert(w.ui.Root(), sync)
	w.Offscreen().ListenForAccess()
	run(w, 2)
	// frames runs n frames, each with something to draw, and checks the words heard on each, counted from mark on
	// the first: want on the first, none after.
	mark := 0
	frames := func(step string, n int, want ...string) {
		t.Helper()
		for i := range n {
			before := len(w.Offscreen().Announced())
			if i == 0 {
				before = mark
			}
			w.ui.Invalidate()
			run(w, 1)
			got := w.Offscreen().Announced()[before:]
			if i > 0 {
				want = nil
			}
			if !slices.Equal(got, want) {
				t.Fatalf("%s, frame %d: heard %q, want %q", step, i, got, want)
			}
			busy := sync.info.State.Has(access.StateBusy)
			if n := find(w.Offscreen().AccessTree().Root, "Sync"); n != nil && n.State.Has(access.StateBusy) != busy {
				t.Fatalf("%s, frame %d: Sync reads busy %v, want %v", step, i, !busy, busy)
			}
		}
		mark = len(w.Offscreen().Announced())
	}
	frames("at rest", 3)
	sync.info.State = access.StateBusy
	frames("turned busy", 6, "Sync, busy")
	sync.info.State = 0
	frames("ended", 6, "Sync, done")
	sync.info.State = access.StateBusy
	w.ui.Announce("Moved to Week")
	frames("turned busy as another control spoke", 6, "Moved to Week", "Sync, busy")
	sync.info.State = 0
	frames("ended again", 6, "Sync, done")

	feed := &says{info: access.Info{Role: access.RoleGroup, Name: "Feed", TellsBusy: true}}
	w.ui.Insert(w.ui.Root(), feed)
	frames("a node that tells came", 2)
	feed.info.State = access.StateBusy
	w.ui.Announce("Refreshing")
	frames("the node that tells turned busy", 6, "Refreshing")
	feed.info.State = 0
	frames("the node that tells ended without words", 6)

	spinner := &says{info: access.Info{Role: access.RoleImage, State: access.StateBusy}}
	w.ui.Insert(w.ui.Root(), spinner)
	frames("a busy node came", 6)
	spinner.info.State = 0
	frames("the unnamed node ended", 6, "done")
	spinner.info.State = access.StateBusy
	frames("the unnamed node turned busy", 6, "busy")
	w.ui.Remove(spinner)
	frames("a busy node went", 6)
}

// find returns the node under n named name, or nil.
func find(n *access.Node, name string) *access.Node {
	if n.Name == name {
		return n
	}
	for _, k := range n.Children {
		if f := find(k, name); f != nil {
			return f
		}
	}
	return nil
}

// ordered is a node that says info and orders its children for a screen reader by their names, last first.
type ordered struct{ says }

func (o *ordered) AccessOrder(child Node) int {
	if s, ok := child.(*says); ok {
		return -int(s.info.Name[0])
	}
	if s, ok := child.(*ordered); ok {
		return -int(s.info.Name[0])
	}
	return 0
}

// An AccessOrderer's children reach a screen reader in its order, whatever order they joined the tree in, and so
// do the children of one inside another.
func TestAnAccessOrdererListsItsChildrenInItsOrder(t *testing.T) {
	image := func(name string) Node { return &says{info: access.Info{Role: access.RoleImage, Name: name}} }
	inner := &ordered{says{info: access.Info{Role: access.RoleGroup, Name: "b"},
		kids: []Node{image("x"), image("z"), image("y")}}}
	outer := &ordered{says{info: access.Info{Role: access.RoleGroup, Name: "All"},
		kids: []Node{image("a"), inner, image("c")}}}
	w := newTestWindow()
	w.ui.Insert(w.ui.Root(), outer)
	w.Offscreen().ListenForAccess()
	run(w, 2)
	var all *access.Node
	var walk func(n *access.Node)
	walk = func(n *access.Node) {
		if n.Name == "All" {
			all = n
		}
		for _, k := range n.Children {
			walk(k)
		}
	}
	walk(w.Offscreen().AccessTree().Root)
	names := func(n *access.Node) string {
		out := make([]string, 0, len(n.Children))
		for _, k := range n.Children {
			out = append(out, k.Name)
		}
		return strings.Join(out, " ")
	}
	if all == nil || names(all) != "c b a" {
		t.Fatalf("the group reads %q, want c b a", names(all))
	}
	if got := names(all.Children[1]); got != "z y x" {
		t.Fatalf("the group inside reads %q, want z y x", got)
	}
}
