package plugui

import (
	"testing"
	"time"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/gunimtest"
	"github.com/marrasen/gunim/widget"
)

// Once the column of groups leaves, as a child that removes itself does, the field and the column of presets keep
// their places on every frame. Before the fix, the presets moved up a slot and were laid out as the groups.
func TestTheGroupsLeavingLeaveTheRestInPlace(t *testing.T) {
	b := NewPresetBrowser(newPresetHost())
	w := mountBrowser(t, b)
	gunimtest.KeepsPlaces(t, w, gunimtest.UI(t, w, "browser"), b.gs, b.field, b.ps)
}

// Once a knob in the middle of a section leaves, the switch, the other knobs, the control after them and the bar
// keep their places on every frame. Before the fix, the knobs after it moved up a slot.
func TestAMiddleKnobLeavingLeavesTheSectionInPlace(t *testing.T) {
	h := newSoundHost(nil)
	extra := widget.NewButton("Learn")
	s := NewSection(h, &meterDesc, "GATE", 4, 3, 3, 3).Add(extra, 60).Meter(h, barColor, 12, 7)
	w, u := gunimtest.Show(t, geom.Sz(s.Width(), SectionH), s)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	gunimtest.KeepsPlaces(t, w, u, s.Knobs[1], s.Switch, s.Knobs[0], s.Knobs[2], extra, s.bar)
}

// Once a knob in the middle of the open tuner's card leaves, Reset and the other knobs keep their places on every
// frame. Before the fix, the knobs after it moved up a slot.
func TestAMiddleKnobLeavingLeavesTheTunerCardInPlace(t *testing.T) {
	tu := NewTuner("Look")
	tu.Card.in.Jump(1)
	w, u := gunimtest.Show(t, geom.Sz(TunerW, TunerH), tu.Card)
	for range 30 {
		w.Frame(time.Second / 60)
	}
	if len(tu.Card.Knobs) < 3 {
		t.Fatalf("the card has %d knobs; want three or more to take one from the middle", len(tu.Card.Knobs))
	}
	stay := make([]gunim.Node, 0, len(tu.Card.Knobs))
	stay = append(stay, tu.Card.Reset, tu.Card.Knobs[0])
	for _, k := range tu.Card.Knobs[2:] {
		stay = append(stay, k)
	}
	gunimtest.KeepsPlaces(t, w, u, tu.Card.Knobs[1], stay...)
}
