package widget

import (
	"slices"
	"testing"
)

// SetKeys with no UI, on a table in a window, takes a row in view out as it does with one: the row collapses from the
// next frame, its height falling on every frame and never rising, until it is gone. Set back with no UI while it
// collapses, it opens again.
func TestATableInAWindowTakesKeysWithNoUI(t *testing.T) {
	_, tb, _, run := newTableStage(t, 8)
	all := slices.Clone(tb.keys)
	if tb.list.live["3"] == nil {
		t.Fatal("row 3 is not built")
	}
	tb.SetKeys(slices.DeleteFunc(slices.Clone(all), func(k Key) bool { return k == "3" }), nil)
	r := tb.list.live["3"]
	last := r.height.Value()
	for f := 0; ; f++ {
		run(1)
		if tb.list.live["3"] == nil {
			break
		}
		if h := r.height.Value(); h > last {
			t.Fatalf("frame %d: the row going grew from %v to %v", f, last, h)
		} else {
			last = h
		}
		if f > 120 {
			t.Fatalf("row 3 still collapses after %d frames, %v tall", f, last)
		}
	}
	if _, ok := tb.RowRect("3"); ok {
		t.Fatal("the table still holds row 3")
	}
	// Taken out and set back, with no UI, while it collapses: it turns round on its spring, as with a UI, and once
	// growing never shrinks again.
	tb.SetKeys(slices.DeleteFunc(slices.Clone(all), func(k Key) bool { return k == "5" }), nil)
	run(3)
	r = tb.list.live["5"]
	tb.SetKeys(all, nil)
	last = r.height.Value()
	grew, full := false, TableRowHeight.Default()
	for f := range 60 {
		run(1)
		if tb.list.live["5"] != r {
			t.Fatalf("frame %d: row 5, set back while it collapsed, is gone", f)
		}
		h := r.height.Value()
		// Past its full height, the spring may overshoot a little and come back.
		if d := h - last; d > 4 || d < -4 || grew && d < -0.001 && h < full-0.01 {
			t.Fatalf("frame %d: row 5, set back, went from %v to %v tall", f, last, h)
		}
		grew = grew || h > last
		last = h
	}
	if last < full-0.01 || last > full+0.5 {
		t.Fatalf("row 5, set back, is %v tall, want %v", last, full)
	}
}

// BenchmarkTableRowRectFarUnbuilt times RowRect of a row far from the cursor and out of view, in a table of 100 000
// rows: one walk from the cursor to the row.
func BenchmarkTableRowRectFarUnbuilt(b *testing.B) {
	t, _ := benchTable(b, 100_000)
	k := t.keys[50_000]
	if _, ok := t.RowRect(k); !ok {
		b.Fatal("no rect for the far row")
	}
	b.ReportAllocs()
	b.ResetTimer()
	for range b.N {
		_, _ = t.RowRect(k)
	}
}
