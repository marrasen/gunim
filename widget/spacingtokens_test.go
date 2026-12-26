package widget

import (
	"testing"

	"github.com/marrasen/gunim/theme"
)

// A page's spacing keeps a label near its own field and well apart from the field above, on desktop and on touch,
// and the touch kit keeps it on its grid of 8.
func TestTheSpacingTokensGroupALabelWithItsField(t *testing.T) {
	for _, c := range []struct {
		name string
		th   theme.Theme
		grid float32
	}{
		{"desktop", Dark(), 0},
		{"touch", Dark().With(Touch()...), 8},
	} {
		th := theme.NewLive(c.th)
		title, group, field, label := TitleGap.Get(th), GroupGap.Get(th), FieldGap.Get(th), LabelGap.Get(th)
		if label <= 0 || field < 2*label {
			t.Errorf("%s: a label stands %v over its field and %v under the field above, want under half as far",
				c.name, label, field)
		}
		if group <= field || title < group {
			t.Errorf("%s: groups stand %v apart and the title %v over the first, want more than the %v between fields",
				c.name, group, title, field)
		}
		for _, v := range []float32{title, group, field, label} {
			if c.grid > 0 && int(v)%int(c.grid) != 0 {
				t.Errorf("%s: a gap of %v is off the grid of %v", c.name, v, c.grid)
			}
		}
	}
}

// The touch kit keeps a form's own gaps on its grid of 8, and a form's part gap follows the group gap.
func TestTheTouchKitPutsAFormsGapsOnTheGrid(t *testing.T) {
	th := theme.NewLive(Dark().With(Touch()...))
	gaps := map[string]float32{
		"row":     lengthOr(FormRowGap, FormGap, th),
		"label":   lengthOr(FormLabelGap, FormGap, th),
		"heading": FormHeadingGap.Get(th),
		"part":    lengthOr(FormPartGap, GroupGap, th),
	}
	for name, v := range gaps {
		if int(v)%8 != 0 || v != float32(int(v)) {
			t.Errorf("the form's %s gap is %v, off the grid of 8", name, v)
		}
	}
	if gaps["part"] != GroupGap.Get(th) {
		t.Errorf("the form's part gap is %v, want the group gap %v", gaps["part"], GroupGap.Get(th))
	}
}
