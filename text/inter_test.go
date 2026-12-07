package text

import (
	"sync"
	"testing"

	"github.com/go-text/typesetting/font"
)

// Inter reads each style once, however many goroutines ask at the same moment, and hands out the same four.
func TestInterIsReadOnce(t *testing.T) {
	var wg sync.WaitGroup
	got := make([]*Face, 16)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = Inter(i&1 != 0, i&2 != 0)
		}()
	}
	wg.Wait()
	for i, f := range got {
		if want := Inter(i&1 != 0, i&2 != 0); f != want || f == nil {
			t.Fatalf("call %d returned %p, want %p", i, f, want)
		}
	}
	seen := map[*Face]bool{}
	for i := range 4 {
		seen[Inter(i&1 != 0, i&2 != 0)] = true
	}
	if len(seen) != 4 {
		t.Fatalf("Inter's four styles are %d faces, want 4", len(seen))
	}
}

// Inter's italics are Inter's own italic cuts, from the same release: slanted, with the same metrics as the upright.
func TestInterHasItalics(t *testing.T) {
	for _, semibold := range []bool{false, true} {
		upright, italic := Inter(semibold, false), Inter(semibold, true)
		if a := italic.face.Describe().Aspect; a.Style != font.StyleItalic {
			t.Errorf("Inter(%v, true) has style %v, want italic", semibold, a.Style)
		}
		if a, b := upright.face.Describe().Aspect.Weight, italic.face.Describe().Aspect.Weight; a != b {
			t.Errorf("Inter(%v, true) weighs %v, its upright %v", semibold, b, a)
		}
		ua, ud, _ := upright.Metrics(14)
		ia, id, _ := italic.Metrics(14)
		if ua != ia || ud != id {
			t.Errorf("Inter(%v, true) is %v above and %v below at 14, its upright %v and %v", semibold, ia, id, ua, ud)
		}
	}
}

// The default face is Inter Regular.
func TestTheDefaultFaceIsInter(t *testing.T) {
	if Default() != Inter(false, false) {
		t.Fatal("Default is another face than Inter Regular")
	}
}

// Inter's semibold is wider than its regular: the two are different weights, each with metrics of its own.
func TestInterHasTwoWeights(t *testing.T) {
	regular, semibold := Inter(false, false).Shape("Plants", 24), Inter(true, false).Shape("Plants", 24)
	if semibold.Advance <= regular.Advance {
		t.Fatalf("semibold is %v wide, regular %v; want semibold wider", semibold.Advance, regular.Advance)
	}
	if a, d, _ := Inter(false, false).Metrics(17); a <= 0 || d <= 0 {
		t.Fatalf("Inter's extents at 17 are %v above and %v below, want both above 0", a, d)
	}
}
