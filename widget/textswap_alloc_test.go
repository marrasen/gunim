package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/theme"
)

// A text field at rest lays out with no allocation, so a window that lays
// it out on every frame something else moves allocates nothing for it.
func TestATextFieldAtRestLaysOutWithNoAllocation(t *testing.T) {
	tf := NewTextField()
	tf.Placeholder = "Search"
	tf.SetText("Kick", nil)
	_, run := stage(t, tf)
	run(60)
	f := gunim.Frame{Scale: 1, Theme: theme.NewLive(Dark())}
	c := gunim.Loose(geom.Sz(300, 40))
	tf.Layout(c, f, gunim.Children{})
	if n := testing.AllocsPerRun(20, func() { tf.Layout(c, f, gunim.Children{}) }); n != 0 {
		t.Fatalf("a text field at rest allocates %v times a layout", n)
	}
}

// A text swap told the same text, ink and size again calls on no spring,
// and allocates nothing. Label, Badge and Avatar call set on every layout.
func TestATextSwapToldTheSameAgainAllocatesNothing(t *testing.T) {
	th := theme.NewLive(Dark())
	s := newTextSwap()
	s.set("One", "ink", geom.Sz(30, 12), th, false)
	if n := testing.AllocsPerRun(20, func() { s.set("One", "ink", geom.Sz(30, 12), th, false) }); n != 0 {
		t.Fatalf("set with nothing new allocates %v times", n)
	}
	// Mid-fade too: a new text, then the same text again.
	s.set("Two", "ink", geom.Sz(40, 12), th, false)
	s.Step(time.Second / 60)
	if n := testing.AllocsPerRun(20, func() { s.set("Two", "ink", geom.Sz(40, 12), th, false) }); n != 0 {
		t.Fatalf("set with nothing new mid-fade allocates %v times", n)
	}
}

// A text area, a fading label and a badge at rest lay out with no
// allocation too.
func TestTextNodesAtRestLayOutWithNoAllocation(t *testing.T) {
	area := NewTextArea()
	area.SetText("One line\nand another", nil)
	label := NewLabel("Level")
	label.Fades = true
	badge := NewBadge("3")
	for _, n := range []gunim.Node{area, label, badge} {
		_, run := stage(t, n)
		run(60)
		f := gunim.Frame{Scale: 1, Theme: theme.NewLive(Dark())}
		c := gunim.Loose(geom.Sz(300, 120))
		n.Layout(c, f, gunim.Children{})
		if a := testing.AllocsPerRun(20, func() { n.Layout(c, f, gunim.Children{}) }); a != 0 {
			t.Errorf("a %T at rest allocates %v times a layout", n, a)
		}
	}
}
