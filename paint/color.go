package paint

import (
	"image/color"
	"math"
)

// RGB is the opaque colour r, g, b.
func RGB(r, g, b uint8) color.NRGBA { return color.NRGBA{R: r, G: g, B: b, A: 0xff} }

// Faded is c at a share a of its own alpha, from 0 to 1.
func Faded(c color.NRGBA, a float32) color.NRGBA {
	c.A = uint8(float32(c.A)*min(max(a, 0), 1) + 0.5)
	return c
}

// Luminance is c's relative luminance as WCAG defines it, from 0 for black to 1 for white. It reads c's red, green
// and blue as sRGB and leaves out its alpha: lay a faded colour over what it sits on first.
func Luminance(c color.NRGBA) float64 {
	return 0.2126*linear(c.R) + 0.7152*linear(c.G) + 0.0722*linear(c.B)
}

// ContrastRatio is the contrast between a and b as WCAG measures it, from 1 for one colour against itself to 21 for
// black against white. Body text reads at 4.5 or more on its ground, large text and the edges of controls at 3. The
// order of a and b makes no difference.
func ContrastRatio(a, b color.NRGBA) float64 {
	la, lb := Luminance(a), Luminance(b)
	return (max(la, lb) + 0.05) / (min(la, lb) + 0.05)
}

// linear is an sRGB channel's value as light, from 0 to 1.
func linear(v uint8) float64 {
	s := float64(v) / 255
	if s <= 0.04045 {
		return s / 12.92
	}
	return math.Pow((s+0.055)/1.055, 2.4)
}
