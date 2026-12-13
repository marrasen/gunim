package widget

import (
	"testing"

	"github.com/marrasen/gunim/icon"
)

// A button's tooltip is its description for a screen reader, with a hint on a line of its own, unless it only repeats
// the name; while disabled, Why describes it instead.
func TestAButtonsTooltipIsItsDescription(t *testing.T) {
	b := NewButton("Save")
	b.Tooltip = "Saves the song." + TipHint + "Ctrl+S"
	if got, want := b.Access().Description, "Saves the song.\nCtrl+S"; got != want {
		t.Errorf("a button reads %q, want %q", got, want)
	}
	b.Disabled, b.Why = true, "Nothing to save."
	if got := b.Access().Description; got != b.Why {
		t.Errorf("a disabled button reads %q, want %q", got, b.Why)
	}
	ib := NewIconButton(icon.Headphones, "Plays the band.")
	if info := ib.Access(); info.Name != "Plays the band." || info.Description != "" {
		t.Errorf("an icon button reads %q, %q; want its tooltip as its name alone", info.Name, info.Description)
	}
	mb := NewMenuButton("", nil)
	mb.Tooltip = "More actions"
	if info := mb.Access(); info.Name != "More actions" || info.Description != "" {
		t.Errorf("a menu button reads %q, %q; want its tooltip as its name alone", info.Name, info.Description)
	}
}
