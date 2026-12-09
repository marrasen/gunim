package widget

import (
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/geom"
)

// A form sets a label level with the first line of a checkbox that has a detail, alone or first in a column, and of a
// radio group's first choice: beside the control's own label, not the middle of its label and detail (gunim#724).
func TestAFormLabelStandsLevelWithACheckboxsLabelOverItsDetail(t *testing.T) {
	quiet := NewCheckbox("Quiet logo")
	quiet.Detail = "The logo at the top left doesn't animate: no wave, no thumbs up."
	alone := NewCheckbox("Splash on start")
	alone.Detail = "A splash of colour as the program opens, then the song."
	radios := NewRadioGroup(
		RadioItem{Label: "The demo song", Detail: "A short song to play with."},
		RadioItem{Label: "A new song", Detail: "An empty song."},
	)
	form := NewForm().
		Add("Logo", Column(quiet, NewCheckbox("Splash on start"))).
		Add("Splash", alone).
		Add("Open", radios)
	w, run := stage(t, &frame{child: form, size: geom.Sz(560, 500)})
	run(10)
	u := stageUI(t, w, run)
	at := func(n gunim.Node) geom.Rect {
		r, ok := u.Bounds(n)
		if !ok {
			t.Fatal("a part of the form does not show")
		}
		return r
	}
	for i, c := range []*Checkbox{quiet, alone} {
		label := at(form.allRows()[i].label).Center().Y
		line := at(c).Min.Y + c.row/2
		if d := label - line; d < -1 || d > 1 {
			t.Errorf("%q stands %v px off the checkbox's label line", form.allRows()[i].label.Text, d)
		}
	}
	label := at(form.allRows()[2].label).Center().Y
	in := at(radios).Min.Y + RadioPadding.Default().Top + radios.labels[0].p.LineHeight/2
	if d := label - in; d < -1 || d > 1 {
		t.Errorf("%q stands %v px off the first choice's label line", form.allRows()[2].label.Text, d)
	}
}
