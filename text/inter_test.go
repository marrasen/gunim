package text

import (
	"sync"
	"testing"

	"github.com/go-text/typesetting/font"
)

var interWeights = []Weight{Regular, Medium, SemiBold}

// Inter reads each style once, however many goroutines ask at the same moment, and hands out the same six.
func TestInterIsReadOnce(t *testing.T) {
	style := func(i int) (Weight, bool) { return interWeights[i%3], i/3%2 != 0 }
	var wg sync.WaitGroup
	got := make([]*Face, 24)
	for i := range got {
		wg.Add(1)
		go func() {
			defer wg.Done()
			got[i] = Inter(style(i))
		}()
	}
	wg.Wait()
	for i, f := range got {
		if want := Inter(style(i)); f != want || f == nil {
			t.Fatalf("call %d returned %p, want %p", i, f, want)
		}
	}
	seen := map[*Face]bool{}
	for i := range 6 {
		seen[Inter(style(i))] = true
	}
	if len(seen) != 6 {
		t.Fatalf("Inter's six styles are %d faces, want 6", len(seen))
	}
}

// Each weight is the file of that weight: its font says the weight it is asked for, upright and italic.
func TestInterWeightsAreTheirFiles(t *testing.T) {
	for _, w := range interWeights {
		for _, italic := range []bool{false, true} {
			a := Inter(w, italic).face.Describe().Aspect
			if int(a.Weight) != w.Number() {
				t.Errorf("Inter(%d, %v) weighs %v", w.Number(), italic, a.Weight)
			}
			if (a.Style == font.StyleItalic) != italic {
				t.Errorf("Inter(%d, %v) has style %v", w.Number(), italic, a.Style)
			}
		}
	}
	if Medium.Number() != 500 || Regular.Number() != 400 || SemiBold.Number() != 600 {
		t.Fatalf("the weights are numbered %d, %d and %d, want 400, 500 and 600",
			Regular.Number(), Medium.Number(), SemiBold.Number())
	}
}

// The zero Weight is Regular.
func TestTheZeroWeightIsRegular(t *testing.T) {
	var w Weight
	if Inter(w, false) != Inter(Regular, false) || Inter(w, true) != Inter(Regular, true) || w.Number() != 400 {
		t.Fatal("the zero Weight gives another face than Regular")
	}
}

// Inter's italics are Inter's own italic cuts, from the same release: slanted, with the same metrics as the upright.
func TestInterHasItalics(t *testing.T) {
	for _, w := range interWeights {
		upright, italic := Inter(w, false), Inter(w, true)
		if a := italic.face.Describe().Aspect; a.Style != font.StyleItalic {
			t.Errorf("Inter(%d, true) has style %v, want italic", w.Number(), a.Style)
		}
		if a, b := upright.face.Describe().Aspect.Weight, italic.face.Describe().Aspect.Weight; a != b {
			t.Errorf("Inter(%d, true) weighs %v, its upright %v", w.Number(), b, a)
		}
		ua, ud, _ := upright.Metrics(14)
		ia, id, _ := italic.Metrics(14)
		if ua != ia || ud != id {
			t.Errorf("Inter(%d, true) is %v above and %v below at 14, its upright %v and %v", w.Number(), ia, id, ua, ud)
		}
	}
}

// The default face is Inter Regular.
func TestTheDefaultFaceIsInter(t *testing.T) {
	if Default() != Inter(Regular, false) {
		t.Fatal("Default is another face than Inter Regular")
	}
}

// Each weight shapes a line, and a heavier weight sets it wider: the three are different weights, each with metrics
// of its own.
func TestInterWeightsShapeWider(t *testing.T) {
	var last float32
	for _, w := range interWeights {
		for _, italic := range []bool{false, true} {
			run := Inter(w, italic).Shape("Plants", 24)
			if len(run.Glyphs) != 6 || run.Advance <= 0 {
				t.Fatalf("Inter(%d, %v) shapes \"Plants\" into %d glyphs, %v wide", w.Number(), italic, len(run.Glyphs),
					run.Advance)
			}
		}
		adv := Inter(w, false).Shape("Plants", 24).Advance
		if adv <= last {
			t.Errorf("Inter(%d) sets \"Plants\" %v wide, the lighter weight %v; want it wider", w.Number(), adv, last)
		}
		last = adv
	}
	if a, d, _ := Inter(Regular, false).Metrics(17); a <= 0 || d <= 0 {
		t.Fatalf("Inter's extents at 17 are %v above and %v below, want both above 0", a, d)
	}
}

// Each weight draws, and a heavier weight lays down more ink: Medium's stems sit between Regular's and SemiBold's.
func TestInterWeightsRasterizeHeavier(t *testing.T) {
	ink := func(w Weight, italic bool) int {
		f, sum := Inter(w, italic), 0
		for _, r := range "Hamburgefonstiv" {
			for _, b := range f.Rasterize(glyphOf(t, f, r), 14, 0, Raster{Hint: true}).Pix {
				sum += int(b)
			}
		}
		return sum
	}
	for _, italic := range []bool{false, true} {
		regular, medium, semibold := ink(Regular, italic), ink(Medium, italic), ink(SemiBold, italic)
		if regular == 0 || regular >= medium || medium >= semibold {
			t.Errorf("italic %v: Regular draws %d of ink, Medium %d and SemiBold %d; want each heavier than the last",
				italic, regular, medium, semibold)
		}
		t.Logf("italic %v: Medium draws %.3f× Regular's ink, SemiBold %.3f×", italic,
			float64(medium)/float64(regular), float64(semibold)/float64(regular))
	}
}
