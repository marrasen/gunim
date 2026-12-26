package widget

import (
	"fmt"
	"math"
	"testing"

	"github.com/marrasen/gunim"
	"github.com/marrasen/gunim/access"
	"github.com/marrasen/gunim/geom"
)

// A screen reader hears a progress bar by its Label, with its share as the value, so a person hears what is in
// progress: "Uploading 3 photos, 40 percent". The name follows a new Label, and an indeterminate bar keeps it. Unset,
// a label beside the bar in a form names it.
func TestAProgressBarIsNamedByItsLabel(t *testing.T) {
	bar := NewProgressBar()
	bar.Label = "Uploading 3 photos"
	bar.SetValue(0.4, nil)
	plain := NewProgressBar()
	w, run := stage(t, &frame{child: Column(bar, NewForm().Add("Copying", plain)), size: geom.Sz(300, 200)})
	w.Offscreen().ListenForAccess()
	run(2)
	reads := func(name string, value float64, ranged bool) {
		t.Helper()
		n := find(w.Offscreen().AccessTree().Root, access.RoleProgressBar, name)
		if n == nil || (n.Range != nil) != ranged || ranged && math.Abs(n.Range.Value-value) > 1e-6 {
			bars := findAll(w.Offscreen().AccessTree().Root, access.RoleProgressBar)
			got := make([]string, 0, len(bars))
			for _, b := range bars {
				got = append(got, fmt.Sprintf("%q %+v", b.Name, b.Range))
			}
			t.Fatalf("no progress bar reads %q at %v: %v", name, value, got)
		}
	}
	reads("Uploading 3 photos", 0.4, true)
	reads("Copying", 0, true)
	do(t, w, func(u *gunim.UI) {
		bar.Label = "Uploading 2 photos"
		bar.SetValue(0.7, u)
		u.Invalidate()
	})
	run(2)
	reads("Uploading 2 photos", 0.7, true)
	do(t, w, func(u *gunim.UI) {
		bar.Indeterminate = true
		u.Invalidate()
	})
	run(2)
	reads("Uploading 2 photos", 0, false)
}
