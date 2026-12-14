package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// With LabelsAbove, each label stands LabelGap over its field, at the form's left, the field takes the form's width,
// and a field stands FieldGap over the next row's label. A row with no label words is its field alone.
func TestAFormWithLabelsAboveStandsEachLabelOverItsField(t *testing.T) {
	a, b, c := NewTextField(), NewTextField(), NewCheckbox("Remember")
	form := NewForm().Add("Name", a).Add("Address", b).Add("", c)
	form.LabelsAbove = true
	w, run := stage(t, &frame{child: form, size: geom.Sz(400, 400)})
	run(2)
	u := stageUI(t, w, run)
	at := func(n gunim.Node) geom.Rect {
		t.Helper()
		r, ok := u.Bounds(n)
		if !ok {
			t.Fatalf("%T is not drawn", n)
		}
		return r
	}
	rows := form.parts[0].rows
	for i, field := range []gunim.Node{a, b} {
		label, f := at(rows[i].label), at(field)
		if label.Min.X != 0 || f.Min.X != 0 || f.Size().W != 400 {
			t.Errorf("row %d: the label starts at x %v and the field spans x %v to %v, want both at 0, the field 400 wide",
				i+1, label.Min.X, f.Min.X, f.Max.X)
		}
		if gap := f.Min.Y - label.Max.Y; abs32(gap-LabelGap.Default()) > 0.5 {
			t.Errorf("row %d: the label stands %v over its field, want %v", i+1, gap, LabelGap.Default())
		}
	}
	if gap := at(rows[1].label).Min.Y - at(a).Max.Y; abs32(gap-FieldGap.Default()) > 0.5 {
		t.Errorf("the first field stands %v over the next label, want %v", gap, FieldGap.Default())
	}
	if gap := at(c).Min.Y - at(b).Max.Y; abs32(gap-FieldGap.Default()) > 0.5 {
		t.Errorf("the check box with no label stands %v under the field above, want %v", gap, FieldGap.Default())
	}
}
