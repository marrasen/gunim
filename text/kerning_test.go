package text

import (
	"math"
	"testing"
)

// Inter's kerning pairs reach the advances: a pair is as wide as its two
// letters apart plus the font's kerning value for it. The values are
// Inter 4.1's GPOS 'kern' pair values in font units (2048 to the em),
// read with fontTools. go-text v0.3.5 dropped every pair whose left glyph
// comes after glyph 141 ("G"), so "To", "Te" and "P-" came out with no
// kerning (gunim #546).
func TestInterKerning(t *testing.T) {
	const size = 2048 // one pixel per font unit
	for _, c := range []struct {
		pair     string
		semibold bool
		kern     float32 // font units
	}{
		{"To", false, -160},
		{"AV", false, -140},
		{"Te", false, -160},
		{"ff", false, -80},
		{"P-", false, -93},
		{"-3", false, -23},
		{"To", true, -160},
		{"AV", true, -154},
		{"Te", true, -160},
		{"ff", true, -84},
		{"P-", true, -60},
		{"-3", true, -15},
	} {
		weight := Regular
		if c.semibold {
			weight = SemiBold
		}
		f := Inter(weight, false)
		r := []rune(c.pair)
		apart := f.Shape(string(r[0]), size).Advance + f.Shape(string(r[1]), size).Advance
		got := f.Shape(c.pair, size).Advance - apart
		if math.Abs(float64(got-c.kern)) > 0.5 {
			t.Errorf("%q (semibold %v) is kerned by %v, want %v", c.pair, c.semibold, got, c.kern)
		}
	}
	// The three letters together take both of their pairs.
	f := Inter(Regular, false)
	apart := f.Shape("P", size).Advance + f.Shape("-", size).Advance + f.Shape("3", size).Advance
	if got, want := f.Shape("P-3", size).Advance-apart, float32(-93-23); math.Abs(float64(got-want)) > 0.5 {
		t.Errorf(`"P-3" is kerned by %v, want %v`, got, want)
	}
}
