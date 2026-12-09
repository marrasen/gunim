//go:build windows && (amd64 || arm64)

package desktop

import (
	"testing"

	"github.com/marrasen/gunim/access"
)

// A tree and its rows are UI Automation's Tree and TreeItem, and a row that offers a select takes the selection
// pattern, as a list's item does.
func TestATreeIsATreeToUIAutomation(t *testing.T) {
	for r, want := range map[access.Role]int32{access.RoleTree: ctTree, access.RoleTreeItem: ctTreeItem} {
		if got := controlType(&access.Node{Info: access.Info{Role: r}}); got != want {
			t.Errorf("%v is control type %d, want %d", r, got, want)
		}
	}
	row := &access.Node{Info: access.Info{Role: access.RoleTreeItem, Actions: []string{access.ActionPress, access.ActionSelect}}}
	if !selectable(row) {
		t.Error("a tree's row that offers a select takes no selection pattern")
	}
	row.Actions = []string{access.ActionPress}
	if selectable(row) {
		t.Error("a tree's row with no select takes the selection pattern")
	}
}

// treeWindow returns a window whose tree is a window holding nodes.
func treeWindow(nodes ...*access.Node) *uiaWindow {
	uw, _ := queued()
	uw.tree.Store(access.NewTree(&access.Node{ID: 1, Info: access.Info{Role: access.RoleWindow}, Children: nodes}))
	return uw
}

// readInt reads property prop of node id as UI Automation does, and reports whether it was set.
func readInt(uw *uiaWindow, id uint64, prop int32) (int32, bool) {
	e := uw.element(id)
	defer e.release()
	v := e.property(prop)
	defer v.clear()
	return int32(uint32(v.val)), v.vt == vtI4
}

// A tree's row reads its level and where it stands among its branch's rows; a row with no place leaves both to UI
// Automation, and a radio button still counts its place among its group's.
func TestATreeRowReadsItsLevelAndPlace(t *testing.T) {
	row := &access.Node{ID: 2, Info: access.Info{Role: access.RoleTreeItem, Name: "a/1", Level: 2, PosInSet: 1, SetSize: 2}}
	bare := &access.Node{ID: 3, Info: access.Info{Role: access.RoleTreeItem, Name: "gone", Level: 2}}
	radios := &access.Node{ID: 4, Info: access.Info{Role: access.RoleGroup}, Children: []*access.Node{
		{ID: 5, Info: access.Info{Role: access.RoleRadioButton, Name: "Low"}},
		{ID: 6, Info: access.Info{Role: access.RoleRadioButton, Name: "High"}},
	}}
	uw := treeWindow(row, bare, radios)
	parents := map[uint64]uint64{2: 1, 3: 1, 4: 1, 5: 4, 6: 4}
	uw.parents.Store(&parents)
	for _, c := range []struct {
		what string
		id   uint64
		prop int32
		want int32
		set  bool
	}{
		{"the row's level", 2, propLevel, 2, true},
		{"the row's place", 2, propPositionInSet, 1, true},
		{"the row's set", 2, propSizeOfSet, 2, true},
		{"the placeless row's level", 3, propLevel, 2, true},
		{"the placeless row's place", 3, propPositionInSet, 0, false},
		{"the second radio button's place", 6, propPositionInSet, 2, true},
		{"the radio buttons' set", 6, propSizeOfSet, 2, true},
		{"a group's level", 4, propLevel, 0, false},
	} {
		got, set := readInt(uw, c.id, c.prop)
		if set != c.set || set && got != c.want {
			t.Errorf("%s reads %d (set %v), want %d (set %v)", c.what, got, set, c.want, c.set)
		}
	}
}

// A busy node reads "busy=true" in its AriaProperties, and turning busy or ending raises their change, once.
func TestABusyNodeReadsBusyToUIAutomation(t *testing.T) {
	node := func(st access.State) *access.Node {
		return &access.Node{ID: 2, Info: access.Info{Role: access.RoleSwitch, Name: "connecting", State: st}}
	}
	idle, busy := node(access.StateCheckable), node(access.StateCheckable|access.StateBusy)
	if ariaProperties(idle) != "" || ariaProperties(busy) != "busy=true" {
		t.Fatalf("AriaProperties read %q at rest and %q busy", ariaProperties(idle), ariaProperties(busy))
	}
	e := treeWindow(busy).element(2)
	v := e.property(propAriaProperties)
	if v.vt != vtBSTR {
		t.Errorf("a busy node's AriaProperties are of type %d, want a string", v.vt)
	}
	v.clear()
	e.release()
	uw, count := queued()
	for _, c := range []struct {
		what    string
		was, is *access.Node
		events  int
	}{{"turning busy", idle, busy, 1}, {"staying busy", busy, busy, 0}, {"ending", busy, idle, 1}} {
		uw.diff(c.was, c.is, false)
		if n := count(); n != c.events {
			t.Errorf("a node %s raised %d events, want %d", c.what, n, c.events)
		}
	}
}

// A tree's branch takes the expand and collapse pattern and a leaf does not; opening one raises its state's change.
func TestATreeBranchExpandsAndCollapses(t *testing.T) {
	branch := &access.Node{ID: 2, Info: access.Info{Role: access.RoleTreeItem, State: access.StateExpandable}}
	leaf := &access.Node{ID: 3, Info: access.Info{Role: access.RoleTreeItem}}
	uw := treeWindow(branch, leaf)
	for _, c := range []struct {
		id   uint64
		want bool
	}{{2, true}, {3, false}} {
		e := uw.element(c.id)
		if got := e.supports(ifExpandCollapse); got != c.want {
			t.Errorf("node %d takes ExpandCollapse %v, want %v", c.id, got, c.want)
		}
		e.release()
	}
	q, count := queued()
	open := &access.Node{ID: 2, Info: access.Info{Role: access.RoleTreeItem, State: access.StateExpandable | access.StateExpanded}}
	q.diff(branch, open, false)
	if n := count(); n != 1 {
		t.Errorf("opening a branch raised %d events, want ExpandCollapseState's change", n)
	}
}
