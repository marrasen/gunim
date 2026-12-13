package plugui

import (
	"testing"

	"github.com/marrasen/gunim/widget"
)

// A power lamp's Tooltip is its description for a screen reader, with a hint on a line of its own; while disabled,
// Why describes it instead.
func TestAPowerLampsTooltipIsItsDescription(t *testing.T) {
	p := NewPower("Gate")
	if got := p.Access().Description; got != "" {
		t.Errorf("with no tooltip, the lamp reads %q, want nothing", got)
	}
	p.Tooltip = "Turns the gate on or off." + widget.TipHint + "Shift: solo"
	if got, want := p.Access().Description, "Turns the gate on or off.\nShift: solo"; got != want {
		t.Errorf("the lamp reads %q, want %q", got, want)
	}
	p.Disabled = true
	if got, want := p.Access().Description, "Turns the gate on or off.\nShift: solo"; got != want {
		t.Errorf("disabled with no Why, the lamp reads %q, want %q", got, want)
	}
	p.Why = "Works only with the compressor on."
	if got := p.Access().Description; got != p.Why {
		t.Errorf("disabled, the lamp reads %q, want %q", got, p.Why)
	}
}
