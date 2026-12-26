package widget

import (
	"testing"
	"time"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/input"
)

// A tooltip's words after TipHint show as a hint under the rest, and the card grows to hold it. A line break is no hint.
func TestATooltipsLastLineIsAHint(t *testing.T) {
	const plain, hinted = "What the knob does.", "What the knob does." + TipHint + "Drag"
	sizes := map[string]geom.Size{}
	for words, want := range map[string]bool{
		plain:                                 false,
		"What the knob does.\nA second line.": false,
		hinted:                                true,
	} {
		tip := NewTooltip(NewButton("Hover me"), words)
		w, run := stage(t, &frame{child: tip, size: geom.Sz(200, 36)})
		w.Input(input.PointerMove{Pos: geom.Pt(20, 18), Time: time.Now()})
		run(60)
		sizes[words] = cardSize(t, &tip.tip)
		if got := tip.tip.card.laid.hinted; got != want {
			t.Errorf("the words %q are hinted %v, want %v", words, got, want)
		}
	}
	if sizes[hinted].H <= sizes[plain].H {
		t.Errorf("the card with a hint is %v, no taller than %v without", sizes[hinted], sizes[plain])
	}
}
