//go:build linux

package desktop

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/driver"
	"github.com/marrasen/gunim/geom"
)

// has reports whether AT-SPI state bit b is among states.
func has(states []uint32, b uint) bool { return states[b/32]&(1<<(b%32)) != 0 }

// A tree and its rows are AT-SPI's tree and tree item. A row is selectable; a shut branch reads expandable and
// collapsed, an open one expandable and expanded, and a busy node busy.
func TestATreeIsATreeToATSPI(t *testing.T) {
	for r, want := range map[access.Role]uint32{access.RoleTree: 65, access.RoleTreeItem: 91} {
		if got := atspiRole(&access.Node{Info: access.Info{Role: r}}); got != want {
			t.Errorf("%v is AT-SPI role %d, want %d", r, got, want)
		}
	}
	const busy, collapsed, expandable, expanded, selectable = 3, 5, 9, 10, 22
	for _, c := range []struct {
		what  string
		state access.State
		set   []uint
		unset []uint
	}{
		{"a leaf", 0, []uint{selectable}, []uint{busy, collapsed, expandable, expanded}},
		{"a shut branch", access.StateExpandable, []uint{expandable, collapsed}, []uint{expanded}},
		{"an open branch", access.StateExpandable | access.StateExpanded, []uint{expandable, expanded}, []uint{collapsed}},
		{"a busy row", access.StateBusy, []uint{busy}, nil},
	} {
		st := nodeStates(&access.Node{Info: access.Info{Role: access.RoleTreeItem, State: c.state}}, false)
		for _, b := range c.set {
			if !has(st, b) {
				t.Errorf("%s lacks state %d", c.what, b)
			}
		}
		for _, b := range c.unset {
			if has(st, b) {
				t.Errorf("%s has state %d", c.what, b)
			}
		}
	}
}

// A tree's row gives its level and place as attributes, as GTK's do; a node without them gives the toolkit alone.
func TestATreeRowGivesItsLevelAndPlaceToATSPI(t *testing.T) {
	row := &access.Node{Info: access.Info{Role: access.RoleTreeItem, Level: 2, PosInSet: 1, SetSize: 3}}
	want := map[string]string{"toolkit": "gunim", "level": "2", "posinset": "1", "setsize": "3"}
	if got := attributes(row); !maps.Equal(got, want) {
		t.Errorf("a row's attributes are %v, want %v", got, want)
	}
	for _, n := range []*access.Node{nil, {Info: access.Info{Role: access.RoleButton}}} {
		if got := attributes(n); !maps.Equal(got, map[string]string{"toolkit": "gunim"}) {
			t.Errorf("%v gives attributes %v", n, got)
		}
	}
}

// A screen reader on the accessibility bus reads a tree's row as a tree item with its level, hears a node turn busy
// and end once each, as the state's change, hears a branch open and shut as both expanded and collapsed changing,
// and hears the window's announcements.
func TestATSPITellsOfTreeRowsBusyNodesAndAnnouncements(t *testing.T) {
	if display == nil {
		t.Skip("no display")
	}
	a := startATSPI()
	if a == nil {
		t.Skip("no accessibility bus")
	}
	defer func() { _ = a.conn.Close() }()
	dw, err := display.NewWindow(driver.Options{Title: "gunim tree", Size: geom.Sz(200, 100)})
	if err != nil {
		t.Fatal(err)
	}
	w, isDesktop := dw.(*Window)
	if !isDesktop {
		t.Fatalf("NewWindow returned a %T", dw)
	}
	defer func() { _ = w.Close() }()
	aw := a.add(w, false)
	w.acc.aw.Store(aw)
	defer a.remove(aw)
	publish := func(st access.State) {
		row := &access.Node{ID: 3, Bounds: geom.Rc(0, 0, 200, 20), Info: access.Info{Role: access.RoleTreeItem,
			Name: "a/1", Level: 2, PosInSet: 1, SetSize: 2, State: st}}
		a.publish(aw, access.NewTree(&access.Node{ID: 1, Info: access.Info{Role: access.RoleWindow, Name: "gunim tree"},
			Children: []*access.Node{{ID: 2, Info: access.Info{Role: access.RoleTree}, Children: []*access.Node{row}}}}))
	}
	publish(0)

	session, err := dbus.ConnectSessionBus()
	if err != nil {
		t.Skip(err)
	}
	defer func() { _ = session.Close() }()
	var addr string
	if err = session.Object("org.a11y.Bus", "/org/a11y/bus").Call("org.a11y.Bus.GetAddress", 0).Store(&addr); err != nil {
		t.Fatal(err)
	}
	reader, err := dbus.Connect(addr)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = reader.Close() }()
	row := reader.Object(a.name, aw.path(3))
	var role uint32
	if err = row.Call(ifAccessible+".GetRole", 0).Store(&role); err != nil || role != 91 {
		t.Fatalf("the row's role is %d (%v), want 91, a tree item", role, err)
	}
	var attrs map[string]string
	if err = row.Call(ifAccessible+".GetAttributes", 0).Store(&attrs); err != nil || attrs["level"] != "2" ||
		attrs["posinset"] != "1" || attrs["setsize"] != "2" {
		t.Fatalf("the row's attributes are %v (%v), want level 2, 1 of 2", attrs, err)
	}

	events := make(chan *dbus.Signal, 16)
	reader.Signal(events)
	if err = reader.AddMatchSignal(dbus.WithMatchSender(a.name), dbus.WithMatchInterface("org.a11y.atspi.Event.Object")); err != nil {
		t.Fatal(err)
	}
	// heard returns the events that came, as member, kind, detail and data: it waits for n, and then a moment for any
	// more. It leaves out the window turning active or not, which tells of the keyboard: any other window on the display
	// may take that or give it back meanwhile.
	heard := func(n int) []string {
		var out []string
		const moment = 300 * time.Millisecond
		quiet := time.NewTimer(10 * time.Second)
		defer quiet.Stop()
		if n == 0 {
			quiet.Reset(moment)
		}
		for {
			select {
			case s := <-events:
				if s.Path == aw.path(0) && s.Body[0] == "active" {
					continue
				}
				out = append(out, fmt.Sprintf("%s %v %v %v", s.Name[strings.LastIndex(s.Name, ".")+1:], s.Body[0],
					s.Body[1], s.Body[3].(dbus.Variant).Value()))
				if len(out) == n {
					quiet.Reset(moment)
				}
			case <-quiet.C:
				return out
			}
		}
	}
	for _, c := range []struct {
		what  string
		state access.State
		want  []string
	}{
		{"turning busy", access.StateBusy, []string{"StateChanged busy 1 0"}},
		{"staying busy", access.StateBusy, nil},
		{"ending", 0, []string{"StateChanged busy 0 0"}},
		{"turning a shut branch", access.StateExpandable, []string{"StateChanged collapsed 1 0"}},
		{"opening", access.StateExpandable | access.StateExpanded,
			[]string{"StateChanged expanded 1 0", "StateChanged collapsed 0 0"}},
		{"shutting", access.StateExpandable, []string{"StateChanged expanded 0 0", "StateChanged collapsed 1 0"}},
	} {
		publish(c.state)
		if got := heard(len(c.want)); !slices.Equal(got, c.want) {
			t.Errorf("a row %s sent %q, want %q", c.what, got, c.want)
		}
	}
	if !w.Announce("Saved") {
		t.Fatal("the window passed no announcement on")
	}
	want := []string{"Announcement  1 Saved"}
	if got := heard(len(want)); !slices.Equal(got, want) {
		t.Errorf("an announcement sent %q, want %q", got, want)
	}
}
