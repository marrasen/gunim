package paint

import (
	"image/color"
	"testing"
)

func TestFadedTakesAShareOfTheColoursOwnAlpha(t *testing.T) {
	c := color.NRGBA{R: 10, G: 20, B: 30, A: 200}
	for _, v := range []struct {
		a    float32
		want uint8
	}{{-1, 0}, {0, 0}, {0.5, 100}, {1, 200}, {2, 200}} {
		got := Faded(c, v.a)
		if got.A != v.want || got.R != 10 || got.G != 20 || got.B != 30 {
			t.Fatalf("Faded(%v, %v) = %v, want alpha %d and the colour as it was", c, v.a, got, v.want)
		}
	}
	if got := Faded(RGB(1, 2, 3), 1); got != (color.NRGBA{R: 1, G: 2, B: 3, A: 255}) {
		t.Fatalf("an opaque colour at 1 came back as %v", got)
	}
}

func TestContrastRatioMatchesWCAGsKnownPairs(t *testing.T) {
	black, white := RGB(0, 0, 0), RGB(255, 255, 255)
	for _, v := range []struct {
		a, b color.NRGBA
		want float64
	}{
		{black, white, 21},
		{white, black, 21},
		{white, white, 1},
		// WCAG's own examples: #777 on white just misses 4.5, and #767676 just makes it.
		{RGB(0x77, 0x77, 0x77), white, 4.48},
		{RGB(0x76, 0x76, 0x76), white, 4.54},
		{RGB(0xff, 0, 0), white, 4.00},
		{RGB(0, 0, 0xff), white, 8.59},
	} {
		if got := ContrastRatio(v.a, v.b); got < v.want-0.005 || got > v.want+0.005 {
			t.Errorf("ContrastRatio(%v, %v) = %.3f, want %.2f", v.a, v.b, got, v.want)
		}
	}
	if got := Luminance(black); got != 0 {
		t.Errorf("black's luminance = %v, want 0", got)
	}
	if got := Luminance(white); got < 0.9999 || got > 1.0001 {
		t.Errorf("white's luminance = %v, want 1", got)
	}
	// Alpha is left out: a faded colour is laid over its ground first.
	if Luminance(color.NRGBA{R: 200, G: 100, B: 50}) != Luminance(RGB(200, 100, 50)) {
		t.Error("alpha changed the luminance")
	}
}
