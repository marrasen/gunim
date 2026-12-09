package theme

import (
	"image/color"
	"testing"
)

// A fixed token gives its value in every theme, in a scope, and through a switch, and the zero token gives the zero
// value: neither needs a key declared, and two of other types never meet in one slot.
func TestAFixedTokenGivesItsValueEverywhere(t *testing.T) {
	gap := Fixed[float32](12)
	red := Fixed(color.NRGBA{R: 0xff, A: 0xff})
	var none Token[float32]
	var zeroColour Token[color.NRGBA]

	parent := NewLive(Make("one", Set(gap, 99)))
	scope := NewLive(Make("scope"))
	scope.Under(parent)
	for _, l := range []*Live{nil, parent, scope} {
		if got := gap.Get(l); got != 12 {
			t.Fatalf("a fixed gap reads %v, want 12", got)
		}
		if got := red.Get(l); got != (color.NRGBA{R: 0xff, A: 0xff}) {
			t.Fatalf("a fixed colour reads %v", got)
		}
		if got := none.Get(l); got != 0 {
			t.Fatalf("the zero length token reads %v, want 0", got)
		}
		if got := zeroColour.Get(l); got != (color.NRGBA{}) {
			t.Fatalf("the zero colour token reads %v, want clear", got)
		}
	}
	parent.Use(Make("two"))
	step(parent, 3)
	if got := gap.Get(scope); got != 12 {
		t.Fatalf("mid-switch a fixed gap reads %v, want 12", got)
	}
	if got := gap.In(Make("three", Set(gap, 5))); got != 12 {
		t.Fatalf("in a theme that sets it, a fixed gap is %v, want 12", got)
	}
	if gap.Key() == "" || gap.Key() == Fixed[float32](13).Key() || gap.Key() != Fixed[float32](12).Key() {
		t.Fatalf("fixed keys %q, %q: want one per value, never empty", gap.Key(), Fixed[float32](13).Key())
	}
}
