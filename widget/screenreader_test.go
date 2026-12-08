package widget

import (
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
	"github.com/marrasen/gunim/theme"
)

// treeText is n and the nodes under it as indented lines of role and name, for a failure to show.
func treeText(n *access.Node) string {
	var b strings.Builder
	dump(n, 0, &b)
	return b.String()
}

// A menu item with an avatar as its lead reads once, as its label: the avatar says nothing of its own, on every
// frame from the menu's first, as the leads are built.
func TestAMenuReadsAnItemWithALeadOnce(t *testing.T) {
	names := []string{"Anna Berg", "Erik Ek", "Sara Lind"}
	items := make([]MenuItem, 0, len(names))
	for _, name := range names {
		a := NewAvatar(name)
		a.Size = theme.Fixed[float32](20)
		items = append(items, MenuItem{Label: name, Lead: a})
	}
	m := NewMenu(items)
	w, run := stage(t, &frame{child: Column(m), size: geom.Sz(400, 300)})
	w.Offscreen().ListenForAccess()
	for i := range 30 {
		run(1)
		tree := w.Offscreen().AccessTree()
		menu := find(tree.Root, access.RoleMenu, "")
		if menu == nil {
			t.Fatalf("frame %d: no menu in the tree:\n%s", i, treeText(tree.Root))
		}
		if imgs := findAll(tree.Root, access.RoleImage); len(imgs) != 0 {
			t.Fatalf("frame %d: the leads read as %d images:\n%s", i, len(imgs), treeText(tree.Root))
		}
		for _, name := range names {
			if n := len(named(tree.Root, name)); n != 1 {
				t.Fatalf("frame %d: %q is read %d times, want once:\n%s", i, name, n, treeText(tree.Root))
			}
		}
	}
	if n := len(avatarRounds(w.Offscreen().Ops())); n != len(names) {
		t.Fatalf("the menu draws %d avatars, want %d", n, len(names))
	}
}

// named returns every node under n called name.
func named(n *access.Node, name string) []*access.Node {
	var out []*access.Node
	if n.Name == name {
		out = append(out, n)
	}
	for _, k := range n.Children {
		out = append(out, named(k, name)...)
	}
	return out
}

// checkTableRows fails unless every node under table is its row of titles, a row in view with its cells, or a
// cell, and each row reads selected as want says and focused only for the cursor's.
func checkTableRows(t *testing.T, frame int, table *access.Node, selected func(name string) bool, cursor string) {
	t.Helper()
	if len(table.Children) < 2 {
		t.Fatalf("frame %d: the table reads %d rows:\n%s", frame, len(table.Children), treeText(table))
	}
	for i, r := range table.Children {
		if r.Role != access.RoleRow {
			t.Fatalf("frame %d: the table holds a %s:\n%s", frame, r.Role, treeText(table))
		}
		for _, c := range r.Children {
			if c.Role != access.RoleCell && c.Role != access.RoleColumnHeader || len(c.Children) != 0 {
				t.Fatalf("frame %d: row %q holds a %s:\n%s", frame, r.Name, c.Role, treeText(table))
			}
		}
		if i == 0 {
			continue
		}
		if got := r.State.Has(access.StateSelected); got != selected(r.Name) {
			t.Fatalf("frame %d: row %q reads selected %v", frame, r.Name, got)
		}
		if r.Focused != (r.Name == cursor) {
			t.Fatalf("frame %d: row %q reads focused %v, the cursor is on %q", frame, r.Name, r.Focused, cursor)
		}
	}
}

// A table reads as its rows in view and nothing else: every row marked reads selected, the cursor's row has the
// focus, and no list of its rows reads a second time, on every frame as it scrolls.
func TestATableReadsItsMarkedRowsOnceWhileItScrolls(t *testing.T) {
	w, tbl, _, run := newTableStage(t, 100)
	tbl.SetMarked([]Key{"3", "5", "40"})
	w.Offscreen().ListenForAccess()
	run(1)
	marked := map[string]bool{"row 3, 3 KB": true, "row 5, 5 KB": true, "row 40, 40 KB": true}
	for i := range 60 {
		if i < 30 {
			w.Input(input.Scroll{Pos: geom.Pt(200, 200), Delta: geom.Pt(0, -40)})
		}
		run(1)
		tree := w.Offscreen().AccessTree()
		table := find(tree.Root, access.RoleTable, "")
		if table == nil {
			t.Fatalf("frame %d: no table", i)
		}
		if l := findAll(tree.Root, access.RoleList); len(l) != 0 {
			t.Fatalf("frame %d: the table's rows read again as a list:\n%s", i, treeText(tree.Root))
		}
		checkTableRows(t, i, table, func(name string) bool { return marked[name] }, "row 0, 0 KB")
	}
	if tbl.list.Offset() <= 0 {
		t.Fatal("the table never scrolled")
	}
}

// A data grid with several rows selected reads each as selected, on every frame as it scrolls, and only the rows
// in view.
func TestADataGridReadsItsSelectedRowsWhileItScrolls(t *testing.T) {
	g := NewDataGrid(GridColumn{Title: "Name", Width: 120}, GridColumn{Title: "Size"})
	g.Multi = true
	g.Row = func(i int) (GridRow, bool) {
		return GridRow{Cells: [][]GridSpan{{{Text: "file" + strconv.Itoa(i)}}, {{Text: strconv.Itoa(i) + " KB"}}}}, true
	}
	g.SetRows(100_000, nil)
	g.SetSelectedRows([][2]int{{2, 4}, {9, 10}}, 9, nil)
	w, run := stage(t, &frame{child: g, size: geom.Sz(400, 300)})
	w.Offscreen().ListenForAccess()
	run(1)
	sel := func(name string) bool {
		i, err := strconv.Atoi(strings.TrimPrefix(strings.Split(name, ",")[0], "file"))
		return err == nil && (i >= 2 && i < 4 || i == 9)
	}
	for i := range 40 {
		if i < 20 {
			w.Input(input.Scroll{Pos: geom.Pt(200, 150), Delta: geom.Pt(0, -20)})
		}
		run(1)
		table := find(w.Offscreen().AccessTree().Root, access.RoleTable, "")
		if table == nil {
			t.Fatalf("frame %d: no table", i)
		}
		if n := len(table.Children); n > 20 {
			t.Fatalf("frame %d: the grid reads %d rows of 100 000, want those in view", i, n)
		}
		checkTableRows(t, i, table, sel, "")
		if table.Description != "100000 rows" {
			t.Fatalf("frame %d: the grid says %q, want how many rows it has", i, table.Description)
		}
	}
	if g.top <= 0 {
		t.Fatal("the grid never scrolled")
	}
}

// A tree reads as a tree of its rows in view, each an item with its text, its level and where it stands among its
// branch's rows, and a screen reader follows the cursor from row to row as the keys move it, on every frame.
func TestATreeReadsItsRowsAsItemsAndFollowsTheCursor(t *testing.T) {
	w, tr, run, _ := newTreeStage(t)
	w.Offscreen().ListenForAccess()
	run(1)
	check := func(frame int) {
		t.Helper()
		tree := w.Offscreen().AccessTree()
		lists := findAll(tree.Root, access.RoleTree)
		if len(lists) != 1 || len(findAll(tree.Root, access.RoleList)) != 0 {
			t.Fatalf("frame %d: %d trees, want one and no list:\n%s", frame, len(lists), treeText(tree.Root))
		}
		cursor, _ := tr.Cursor()
		for _, item := range lists[0].Children {
			if item.Role != access.RoleTreeItem || item.Name == "" || len(item.Children) != 0 {
				t.Fatalf("frame %d: the tree holds %s %q:\n%s", frame, item.Role, item.Name, treeText(lists[0]))
			}
			if want := treePlaceOf(item.Name); item.Level != want.level || item.PosInSet != want.pos ||
				item.SetSize != want.size {
				t.Fatalf("frame %d: row %q reads level %d, %d of %d, want level %d, %d of %d", frame, item.Name,
					item.Level, item.PosInSet, item.SetSize, want.level, want.pos, want.size)
			}
			on := item.Name == string(cursor)
			if item.Focused != on || item.State.Has(access.StateSelected) != on {
				t.Fatalf("frame %d: row %q reads focused %v and selected %v, the cursor is on %q", frame, item.Name,
					item.Focused, item.State.Has(access.StateSelected), cursor)
			}
		}
		if f := tree.Focus; cursor != "" && (f == nil || f.Name != string(cursor)) {
			t.Fatalf("frame %d: the focus is on %+v, the cursor on %q", frame, f, cursor)
		}
	}
	for i, k := range []input.Key{input.KeyDown, input.KeyDown, input.KeyDown, input.KeyUp} {
		w.Input(input.KeyPress{Key: k})
		for j := range 6 {
			run(1)
			check(i*6 + j)
		}
	}
	if c, _ := tr.Cursor(); c != "b" {
		t.Fatalf("the keys left the cursor on %q, want b", c)
	}
}

// treePlaceOf is where the row named name stands in the tree of newTreeStage, with a open: its level, and its
// place among its branch's rows.
func treePlaceOf(name string) (p struct{ level, pos, size int }) {
	at := map[string][3]int{"a": {1, 1, 3}, "a/1": {2, 1, 2}, "a/2": {2, 2, 2}, "b": {1, 2, 3}, "c": {1, 3, 3}}[name]
	p.level, p.pos, p.size = at[0], at[1], at[2]
	return p
}

// A screen reader's open on a shut branch opens it, and its close on the open branch shuts it, with the cursor left
// where it was: on every frame of the motion, each row reads its level and its place, and the branch whether it is
// open. An open on an open branch or on a leaf, and a close on a shut one, do nothing.
func TestATreeOpensAndShutsABranchForAScreenReader(t *testing.T) {
	w, tr, run, apply := newTreeStage(t)
	w.Offscreen().ListenForAccess()
	run(1)
	ask := func(name, action string) {
		t.Helper()
		row := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, name)
		if row == nil {
			t.Fatalf("no row %q", name)
		}
		w.Input(access.Request{ID: row.ID, Action: action})
	}
	check := func(frame int, open bool) {
		t.Helper()
		tree := findAll(w.Offscreen().AccessTree().Root, access.RoleTree)[0]
		for _, item := range tree.Children {
			want := treePlaceOf(item.Name)
			if item.Level != want.level || item.PosInSet != want.pos || item.SetSize != want.size {
				t.Fatalf("frame %d: row %q reads level %d, %d of %d, want level %d, %d of %d:\n%s", frame, item.Name,
					item.Level, item.PosInSet, item.SetSize, want.level, want.pos, want.size, treeText(tree))
			}
			branch := item.Name == "a" || item.Name == "b"
			if item.State.Has(access.StateExpandable) != branch {
				t.Fatalf("frame %d: row %q reads expandable %v", frame, item.Name, !branch)
			}
			if item.Name == "a" && item.State.Has(access.StateExpanded) != open {
				t.Fatalf("frame %d: a reads expanded %v, want %v", frame, !open, open)
			}
		}
	}
	ask("a", access.ActionOpen)
	run(1)
	if got := apply(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("an open on a activated %v, want a", got)
	}
	if c, ok := tr.Cursor(); ok {
		t.Fatalf("an open put the cursor on %q", c)
	}
	for i := range 30 {
		run(1)
		check(i, true)
	}
	if find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "a/2") == nil {
		t.Fatal("a opened without its rows")
	}
	for _, no := range []struct{ row, action string }{
		{"a", access.ActionOpen}, {"b", access.ActionClose}, {"c", access.ActionOpen}, {"a/1", access.ActionClose},
	} {
		ask(no.row, no.action)
		run(1)
		if got := apply(); len(got) != 0 {
			t.Fatalf("%s on %s activated %v", no.action, no.row, got)
		}
	}
	ask("a", access.ActionClose)
	run(1)
	if got := apply(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("a close on a activated %v, want a", got)
	}
	for i := range 30 {
		run(1)
		check(30+i, false)
	}
}

// A log reads as a list of its lines, each an item with its words.
func TestALogReadsItsLinesAsItems(t *testing.T) {
	v := NewLogView()
	v.SetLines([]LogLine{{Lead: "09:00", Text: "started"}, {Text: "ready"}}, 2, nil)
	w, run := stage(t, &frame{child: v, size: geom.Sz(400, 200)})
	w.Offscreen().ListenForAccess()
	run(3)
	tree := w.Offscreen().AccessTree()
	log := find(tree.Root, access.RoleList, "Log")
	if log == nil || len(findAll(tree.Root, access.RoleList)) != 1 {
		t.Fatalf("the log reads as:\n%s", treeText(tree.Root))
	}
	if len(log.Children) != 2 || log.Children[0].Role != access.RoleListItem || log.Children[0].Name != "09:00 started" ||
		log.Children[1].Name != "ready" {
		t.Fatalf("the log's lines read as:\n%s", treeText(log))
	}
}

// A slider's value reads as its row's readout shows it, through the row's Format, the slider's own, or the
// decimals of its Snap.
func TestASliderReadsItsValueAsTheReadoutShowsIt(t *testing.T) {
	pct := NewSlider(0, 1)
	pct.SetValue(0.72, nil)
	pctRow := NewSliderRow("Opacity", pct)
	pctRow.Format = func(v float32) string { return strconv.Itoa(int(v*100+0.5)) + "%" }
	db := NewSlider(-12, 12)
	db.Format = func(v float32) string { return strconv.FormatFloat(float64(v), 'f', 1, 32) + " dB" }
	db.SetValue(-3, nil)
	dbRow := NewSliderRow("Gain", db)
	snap := NewSlider(0, 10)
	snap.Snap = 0.5
	snap.SetValue(2.5, nil)
	snapRow := NewSliderRow("Radius", snap)
	alone := NewSlider(0, 100)
	alone.Label, alone.Snap = "Volume", 1
	alone.SetValue(40, nil)
	w, run := stage(t, &frame{child: Column(pctRow, dbRow, snapRow, alone), size: geom.Sz(500, 400)})
	w.Offscreen().ListenForAccess()
	run(3)
	root := w.Offscreen().AccessTree().Root
	for _, want := range []struct{ name, value, readout string }{
		{"Opacity", "72%", "72%"}, {"Gain", "-3.0 dB", "-3.0 dB"}, {"Radius", "2.5", "2.5"}, {"Volume", "40", ""},
	} {
		s := find(root, access.RoleSlider, want.name)
		if s == nil || s.Value != want.value {
			t.Fatalf("slider %s reads %+v, want the value %q", want.name, s, want.value)
		}
		if want.readout != "" && find(root, access.RoleLabel, want.readout) == nil {
			t.Fatalf("no readout shows %q:\n%s", want.readout, treeText(root))
		}
	}
}

// Shift reads as a toggle in each of its states: off, on for one letter, and locked on, which is named apart.
func TestAKeyboardTellsShiftsStatesApart(t *testing.T) {
	k, f, w, g, run := keyboardStage(t)
	g.ui.Focus(f)
	run(60)
	w.Offscreen().ListenForAccess()
	shift := kbIndex(t, k, "", keyShift)
	state := func() access.Info {
		t.Helper()
		run(1)
		part := k.Access().Parts[shift]
		node := find(w.Offscreen().AccessTree().Root, access.RoleButton, part.Name)
		if node == nil || node.State != part.State {
			t.Fatalf("the tree holds Shift as %+v, the keyboard says %+v", node, part)
		}
		return part
	}
	for i, want := range []struct {
		name    string
		checked bool
	}{{"Shift", false}, {"Shift", true}, {"Caps lock", true}, {"Shift", false}} {
		if i > 0 && !k.AccessAct(access.Request{Part: shift, Action: access.ActionPress}, g.ui) {
			t.Fatalf("press %d on Shift was refused", i)
		}
		got := state()
		if got.Name != want.name || !got.State.Has(access.StateCheckable) || got.State.Has(access.StateChecked) != want.checked {
			t.Fatalf("after %d presses Shift reads %q, state %b; want %q, checkable, checked %v", i, got.Name, got.State,
				want.name, want.checked)
		}
	}
}

// A screen reader hears a wait after a wrong PIN as it starts: an alert, its words still through the wait while
// the description counts down, and gone once the wait is over.
func TestAPinPadAlertsAsItsWaitStarts(t *testing.T) {
	p, w, _, run := pinStage(t)
	w.Offscreen().ListenForAccess()
	p.OnCommit = func(_ []byte, u *gunim.UI) gunim.Intent { p.SetWaiting(2*time.Second, u); return nil }
	for _, d := range []int{1, 2, 3, 4} {
		tapKey(w, run, p, pinKey(d))
	}
	if alerts := findAll(w.Offscreen().AccessTree().Root, access.RoleAlert); len(alerts) != 0 {
		t.Fatalf("before the wait the pad alerts %q", alerts[0].Name)
	}
	tapKey(w, run, p, pinEnter)
	const words = "Wrong PIN. Try again in 2 s"
	counted := map[string]bool{}
	for i := 0; p.Waiting(); i++ {
		alerts := findAll(w.Offscreen().AccessTree().Root, access.RoleAlert)
		if len(alerts) != 1 || alerts[0].Name != words || alerts[0].Bounds.Empty() {
			t.Fatalf("frame %d of the wait: alerts %+v, want one saying %q where the dots are", i, alerts, words)
		}
		counted[p.Access().Description] = true
		run(1)
		if i > 200 {
			t.Fatal("the wait never ends")
		}
	}
	if !counted["Wrong PIN. Try again in 1 s"] || !counted[words] {
		t.Fatalf("the description said %v through the wait, want it to count down", counted)
	}
	run(1)
	if alerts := findAll(w.Offscreen().AccessTree().Root, access.RoleAlert); len(alerts) != 0 {
		t.Fatalf("after the wait the pad still alerts %q", alerts[0].Name)
	}
}

// focused returns every node under n that has the focus.
func focused(n *access.Node) []*access.Node {
	var out []*access.Node
	if n.Focused {
		out = append(out, n)
	}
	for _, k := range n.Children {
		out = append(out, focused(k)...)
	}
	return out
}

// A tree keeps the screen reader's focus as the cursor's row scrolls out of view and back: on every frame exactly
// one node has it, the cursor's row while it shows, and else the tree itself.
func TestATreeKeepsTheFocusAsItsCursorsRowScrollsAway(t *testing.T) {
	tr, w := benchTree(t, 1000)
	w.Offscreen().ListenForAccess()
	w.Frame(time.Second / 60)
	click(w, 100, 10)
	w.Frame(time.Second / 60)
	if c, ok := tr.Cursor(); !ok || c != "0" {
		t.Fatalf("the click put the cursor on %q, want row 0", c)
	}
	away := 0
	for i := range 160 {
		dy := float32(-8)
		if i >= 80 {
			dy = 8
		}
		w.Input(input.Scroll{Pos: geom.Pt(100, 200), Delta: geom.Pt(0, dy)})
		w.Frame(time.Second / 60)
		tree := w.Offscreen().AccessTree()
		got := focused(tree.Root)
		if len(got) != 1 || tree.Focus != got[0] {
			t.Fatalf("frame %d: %d nodes have the focus, the tree says %+v:\n%s", i, len(got), tree.Focus, treeText(tree.Root))
		}
		list := findAll(tree.Root, access.RoleTree)[0]
		row := find(list, access.RoleTreeItem, "0")
		switch {
		case row != nil && got[0] != row:
			t.Fatalf("frame %d: row 0 shows, and the focus is on %s %q", i, got[0].Role, got[0].Name)
		case row == nil && got[0] != list:
			t.Fatalf("frame %d: row 0 is out of view, and the focus is on %s %q, want the tree", i, got[0].Role, got[0].Name)
		case row == nil:
			away++
		}
	}
	if away == 0 {
		t.Fatal("row 0 never left the view")
	}
}

// A screen reader's select on a tree's row puts the cursor on it and opens nothing; a press activates it.
func TestATreeRowSelectsWithoutOpening(t *testing.T) {
	w, tr, run, apply := newTreeStage(t)
	w.Offscreen().ListenForAccess()
	run(1)
	c := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "c")
	if c == nil {
		t.Fatal("no row c")
	}
	w.Input(access.Request{ID: c.ID, Action: access.ActionSelect})
	run(2)
	if k, _ := tr.Cursor(); k != "c" {
		t.Fatalf("a select left the cursor on %q, want c", k)
	}
	if got := apply(); len(got) != 0 {
		t.Fatalf("a select activated %v", got)
	}
	a := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "a")
	w.Input(access.Request{ID: a.ID, Action: access.ActionPress})
	run(2)
	if got := apply(); len(got) != 1 || got[0] != "a" {
		t.Fatalf("a press activated %v, want a", got)
	}
}

// With no Format, a slider writes the decimals that show its Snap exactly, or, with none, a hundredth of its range.
func TestASliderWritesTheDecimalsItsStepNeeds(t *testing.T) {
	for _, c := range []struct {
		lo, hi, snap, v float32
		want            string
	}{
		{0, 1, 0.25, 0.75, "0.75"}, {0, 10, 0.5, 2.5, "2.5"}, {0, 100, 1, 40, "40"}, {0, 1, 0.1, 0.3, "0.3"},
		{0, 0.01, 0, 0.005, "0.0050"}, {0, 1, 0, 0.72, "0.72"}, {0, 100, 0, 40, "40"}, {-12, 12, 0, -3, "-3.0"},
	} {
		s := NewSlider(c.lo, c.hi)
		s.Snap = c.snap
		s.SetValue(c.v, nil)
		if got := s.Access().Value; got != c.want {
			t.Errorf("a slider from %v to %v snapping to %v at %v reads %q, want %q", c.lo, c.hi, c.snap, c.v, got, c.want)
		}
	}
}

// heardEach runs n frames of w and checks what a screen reader hears on each: want on the first, nothing after, and
// check passes on every frame.
func heardEach(t *testing.T, w *gunim.Window, step string, n int, check func(frame int), want ...string) {
	t.Helper()
	for i := range n {
		before := len(w.Offscreen().Announced())
		w.Frame(time.Second / 60)
		got := w.Offscreen().Announced()[before:]
		if i > 0 {
			want = nil
		}
		if strings.Join(got, "|") != strings.Join(want, "|") {
			t.Fatalf("%s, frame %d: heard %q, want %q", step, i, got, want)
		}
		check(i)
	}
}

// A status switch reads busy on every frame its spinner shows or fades in, and a screen reader hears it once as it
// turns busy, with its words then, and once as it ends.
func TestAStatusSwitchIsHeardOnceAsItTurnsBusyAndAsItEnds(t *testing.T) {
	s := NewStatusSwitch("offline")
	w, run := stage(t, &frame{child: topRow(s), size: geom.Sz(400, 60)})
	w.Offscreen().ListenForAccess()
	run(2)
	reads := func(step, name string, busy bool) func(int) {
		return func(frame int) {
			t.Helper()
			n := find(w.Offscreen().AccessTree().Root, access.RoleSwitch, name)
			if n == nil || n.State.Has(access.StateBusy) != busy {
				t.Fatalf("%s, frame %d: the switch reads %+v, want %q busy %v:\n%s", step, frame, n, name, busy,
					treeText(w.Offscreen().AccessTree().Root))
			}
		}
	}
	do(t, w, func(u *gunim.UI) {
		s.Label = "connecting"
		s.SetBusy(true, u)
	})
	heardEach(t, w, "connecting", 40, reads("connecting", "connecting", true), "connecting, busy")
	do(t, w, func(u *gunim.UI) {
		s.Label = "connected"
		s.SetBusy(false, u)
		s.SetChecked(true, u)
	})
	heardEach(t, w, "connected", 40, reads("connected", "connected", false), "connected, done")
}

// A pull to refresh reads busy while it refreshes, and a screen reader hears the refresh start and end once each, in
// the pull's own words.
func TestAPullToRefreshIsHeardOnceAsItStartsAndEnds(t *testing.T) {
	r, _, w, g, _ := pullStage(t)
	w.Offscreen().ListenForAccess()
	w.Frame(time.Second / 60)
	reads := func(busy bool) func(int) {
		return func(frame int) {
			t.Helper()
			n := find(w.Offscreen().AccessTree().Root, access.RoleGroup, "")
			if n == nil || n.State.Has(access.StateBusy) != busy {
				t.Fatalf("frame %d: the pull reads %+v, want busy %v", frame, n, busy)
			}
		}
	}
	heardEach(t, w, "at rest", 3, reads(false))
	before := len(w.Offscreen().Announced())
	drag(w, 100, 400, 300*time.Millisecond)
	heardEach(t, w, "refreshing", 30, reads(true))
	if got := w.Offscreen().Announced()[before:]; strings.Join(got, "|") != "Refreshing" {
		t.Fatalf("as the refresh started, heard %q, want Refreshing alone", got)
	}
	before = len(w.Offscreen().Announced())
	r.Done(1, g.ui)
	heardEach(t, w, "done", 30, reads(false))
	if got := w.Offscreen().Announced()[before:]; strings.Join(got, "|") != "Refreshed" {
		t.Fatalf("as the refresh ended, heard %q, want Refreshed alone", got)
	}
}

// A named icon that spins reads busy, and one at rest does not.
func TestASpinningIconReadsBusy(t *testing.T) {
	ic := &Icon{Name: "Loading"}
	if ic.Access().State.Has(access.StateBusy) {
		t.Fatal("an icon at rest reads busy")
	}
	ic.Spin = true
	if !ic.Access().State.Has(access.StateBusy) {
		t.Fatal("a spinning icon reads not busy")
	}
}

// A progress bar whose amount of work is unknown reads no value and is never busy, so a job that learns its size
// part way, as a copy that has counted its files, is heard saying nothing on any frame, never "done".
func TestAProgressBarThatLearnsItsSizeSaysNothing(t *testing.T) {
	bar := NewProgressBar()
	bar.Indeterminate = true
	w, _ := stage(t, &frame{child: bar, size: geom.Sz(300, 20)})
	w.Offscreen().ListenForAccess()
	reads := func(step string, ranged bool) func(int) {
		return func(frame int) {
			t.Helper()
			n := findAll(w.Offscreen().AccessTree().Root, access.RoleProgressBar)
			if len(n) != 1 || n[0].State.Has(access.StateBusy) || (n[0].Range != nil) != ranged {
				t.Fatalf("%s, frame %d: the bar reads %+v", step, frame, n)
			}
		}
	}
	heardEach(t, w, "unknown", 10, reads("unknown", false))
	do(t, w, func(u *gunim.UI) {
		bar.Indeterminate = false
		bar.SetValue(0.3, u)
	})
	heardEach(t, w, "sized", 30, reads("sized", true))
}

// A refresh that fails with no reason given is heard as failed, once, on every frame, and never as done; one that fails
// with a reason is heard saying it.
func TestAPullThatFailsIsHeardAsFailed(t *testing.T) {
	r, _, w, g, _ := pullStage(t)
	r.Label = "Feed"
	w.Offscreen().ListenForAccess()
	w.Frame(time.Second / 60)
	for n, why := range []string{"", "No network"} {
		drag(w, 100, 400, 300*time.Millisecond)
		heardEach(t, w, "refreshing", 10, func(int) {})
		before := len(w.Offscreen().Announced())
		r.Fail(n+1, why, g.ui)
		heardEach(t, w, "failed", 120, func(int) {})
		want := why
		if why == "" {
			want = "Refresh failed"
		}
		if got := w.Offscreen().Announced()[before:]; strings.Join(got, "|") != want {
			t.Fatalf("a refresh that failed with %q was heard as %q, want %q alone", why, got, want)
		}
	}
}

// Two opens a screen reader asks of a shut branch before the application answers open it once, and two closes then
// shut it once: on every frame after, the branch reads as asked.
func TestATreeBranchOpensOnceForTwoQuickOpens(t *testing.T) {
	w, _, run, apply := newTreeStage(t)
	w.Offscreen().ListenForAccess()
	run(1)
	for _, step := range []struct {
		action string
		open   bool
	}{{access.ActionOpen, true}, {access.ActionClose, false}} {
		a := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "a")
		w.Input(access.Request{ID: a.ID, Action: step.action})
		w.Input(access.Request{ID: a.ID, Action: step.action})
		run(1)
		if got := apply(); len(got) != 1 || got[0] != "a" {
			t.Fatalf("two %ss activated %v, want a once", step.action, got)
		}
		for i := range 30 {
			run(1)
			a := find(w.Offscreen().AccessTree().Root, access.RoleTreeItem, "a")
			if a == nil || a.State.Has(access.StateExpanded) != step.open {
				t.Fatalf("after two %ss, frame %d: a reads %+v, want open %v", step.action, i, a, step.open)
			}
		}
		if got := apply(); len(got) != 0 {
			t.Fatalf("after two %ss more was activated: %v", step.action, got)
		}
	}
}
