package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A tooltip's last line after a line break shows as a hint under the words, and the card grows to hold it.
func TestATooltipsLastLineIsAHint(t *testing.T) {
	sizes := map[bool]geom.Size{}
	for _, hinted := range []bool{false, true} {
		words := "What the knob does."
		if hinted {
			words += "\nDrag · Wheel"
		}
		tip := NewTooltip(NewButton("Hover me"), words)
		w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
		w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
		run(60)
		sizes[hinted] = cardSize(t, &tip.tip)
		if got := tip.tip.card.laid.hinted; got != hinted {
			t.Errorf("the words %q are hinted %v, want %v", words, got, hinted)
		}
	}
	if sizes[true].H <= sizes[false].H {
		t.Errorf("the card with a hint is %v, no taller than %v without", sizes[true], sizes[false])
	}
}
