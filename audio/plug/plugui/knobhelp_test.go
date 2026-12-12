package plugui

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/audio/plug"
)

// A knob's tooltip says what its parameter's Help says, then how to turn it on a line of its own, and a screen
// reader reads the Help as the knob's description.
func TestAKnobsTooltipSaysWhatItDoesFirst(t *testing.T) {
	p := plug.Param{ID: 1, Name: "Curve", Max: 1, Help: "The shape of the rise"}
	k := NewKnobFunc(p, 0.5, func(*gunim.UI) {}, func(float64, *gunim.UI) {}, func(*gunim.UI) {})
	if got, want := k.tooltip(), "The shape of the rise.\n"+knobHow; got != want {
		t.Errorf("the tooltip says %q, want %q", got, want)
	}
	if got := k.Access().Description; got != p.Help {
		t.Errorf("a screen reader reads %q, want %q", got, p.Help)
	}
	k.Tooltip = "Set by the view."
	if got, want := k.tooltip(), "Set by the view.\n"+knobHow; got != want {
		t.Errorf("with a tooltip set, it says %q, want %q", got, want)
	}
	bare := NewKnobFunc(plug.Param{ID: 2, Name: "Gain", Max: 1}, 0.5, func(*gunim.UI) {}, func(float64, *gunim.UI) {},
		func(*gunim.UI) {})
	if got, want := bare.tooltip(), "Gain\n"+knobHow; got != want {
		t.Errorf("with no help, it says %q, want %q", got, want)
	}
}
