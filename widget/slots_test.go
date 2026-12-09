package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
)

// Each widget that holds its children in fixed slots finds them by node: once a child in an early slot leaves, as a
// child that removes itself does, the children after it keep their slots, on every frame. Before the fix, they moved
// up a slot and took the role of the one before them.
func TestAChildLeavingLeavesTheOthersInTheirSlots(t *testing.T) {
	cases := []struct {
		name string
		// build returns the node to mount, the child that leaves and those that stay.
		build func() (root, leaving gunim.Node, stay []gunim.Node)
	}{
		{"Tabs, a hidden page before the one shown", func() (gunim.Node, gunim.Node, []gunim.Node) {
			a, b, c := NewLabel("first"), NewLabel("second"), NewLabel("third")
			tabs := NewTabs([]string{"A", "B", "C"}, a, b, c)
			tabs.SetSelected(2, nil)
			return tabs, b, []gunim.Node{tabs.bar, a, c}
		}},
		{"Tabs, the page shown", func() (gunim.Node, gunim.Node, []gunim.Node) {
			a, b, c := NewLabel("first"), NewLabel("second"), NewLabel("third")
			tabs := NewTabs([]string{"A", "B", "C"}, a, b, c)
			tabs.SetSelected(1, nil)
			return tabs, b, []gunim.Node{tabs.bar, a, c}
		}},
		{"SliderRow", func() (gunim.Node, gunim.Node, []gunim.Node) {
			r := NewSliderRow("Gain", NewSlider(0, 10))
			return r, r.Slider, []gunim.Node{r.labelText, r.value}
		}},
		{"Table", func() (gunim.Node, gunim.Node, []gunim.Node) {
			tb := NewTable(TableColumn{Title: "Name"}, TableColumn{Title: "Size"})
			return tb, tb.header, []gunim.Node{tb.list}
		}},
		{"AddressBar", func() (gunim.Node, gunim.Node, []gunim.Node) {
			a := NewAddressBar()
			return a, a.themed, []gunim.Node{a.field}
		}},
		{"Form", func() (gunim.Node, gunim.Node, []gunim.Node) {
			f := NewForm()
			first, middle, last := NewTextField(), NewTextField(), NewTextField()
			f.Add("First name", first)
			f.Add("Age", middle)
			f.Add("Last name", last)
			return f, middle, []gunim.Node{f.allRows()[0].label, first}
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, leaving, stay := tc.build()
			w, run := stage(t, &frame{child: root, size: geom.Sz(600, 300)})
			run(30)
			u := stageUI(t, w, run)
			gunimtest.KeepsPlaces(t, w, u, leaving, stay...)
		})
	}
}

// A title bar's buttons keep their place at the end of the bar once its title leaves.
func TestATitleBarsButtonsStayOnceItsTitleLeaves(t *testing.T) {
	var bar *TitleBar
	gunim.RegisterTitleBar(func() gunim.TitleBar { bar = NewTitleBar(""); return bar })
	t.Cleanup(func() { gunim.RegisterTitleBar(func() gunim.TitleBar { return NewTitleBar("") }) })
	w := gunimtest.New(t, geom.Sz(600, 300), nil)
	w.MakeChromeless(true)
	gunim.RegisterView(w, "app", func(struct{}) gunim.Node { return newSpot(100, 50) }, nil)
	if err := w.Client().Mount(gunim.Root, "app", "app", nil); err != nil {
		t.Fatal(err)
	}
	for range 10 {
		w.Frame(time.Second / 60)
	}
	gunimtest.KeepsPlaces(t, w, gunimtest.UI(t, w, "app"), bar.title, bar.controls)
}

// A palette's list keeps its place under the query row once the row's field leaves, on every frame.
func TestAPalettesListStaysOnceItsFieldLeaves(t *testing.T) {
	o, run := newRoomPalette(t, 10, geom.Rc(0, 0, 800, 600))
	run(120)
	c := o.p.card
	h := c.list.viewport
	if h <= PaletteQueryHeight.Get(o.u.Theme()) {
		t.Fatalf("settled, the list is %v tall; want it taller than the query row", h)
	}
	o.u.Remove(c.field)
	for i := range 30 {
		run(1)
		if c.list.viewport != h {
			t.Fatalf("frame %d after the field left: the list is %v tall, want %v", i, c.list.viewport, h)
		}
	}
}

// A dialog's body and buttons keep their places once the line under its body that says what is wrong leaves, on
// every frame. Before the fix, the buttons moved up a slot: the first was laid out as that line, and the next ones
// went unplaced.
func TestADialogsButtonsStayOnceItsProblemLineLeaves(t *testing.T) {
	d := NewDialog("Rename")
	d.Body = NewTextField()
	d.AddButton("Help", nil)
	w, run := stage(t, d)
	run(120)
	u := stageUI(t, w, run)
	stay := make([]gunim.Node, 0, 1+len(d.standing()))
	stay = append(stay, d.held())
	for _, b := range d.standing() {
		stay = append(stay, d.slots[b])
	}
	if len(stay) < 3 {
		t.Fatalf("the dialog shows %d buttons; want two or more", len(stay)-1)
	}
	gunimtest.KeepsPlaces(t, w, u, d.problem, stay...)
}
