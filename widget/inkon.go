package widget

import (
	"image/color"
	"math"
)

// darkInk is what InkOn writes on a fill too light for the ink asked
// for: near black, as text on a light button is.
var darkInk = color.NRGBA{R: 0x14, G: 0x16, B: 0x1a, A: 0xff}

// InkOn is ink, unless it barely reads on fill, and then whichever of
// ink and a near black reads better on it. A mark or a word on the
// accent, as the pill of a Segmented or a checkbox's tick, is white on
// the usual blue; on an accent a theme makes light, as a yellow or a
// pale blue, white is lost, and InkOn turns it dark.
func InkOn(fill, ink color.NRGBA) color.NRGBA {
	// Below 2.5:1 a word is hard to make out at all. The usual blue
	// keeps its white, at 2.75:1.
	if contrastOf(fill, ink) >= 2.5 {
		return ink
	}
	dark := darkInk
	dark.A = ink.A
	if contrastOf(fill, dark) > contrastOf(fill, ink) {
		return dark
	}
	return ink
}

// contrastOf is WCAG's contrast ratio of two opaque colours, from 1 to
// 21.
func contrastOf(a, b color.NRGBA) float64 {
	la, lb := luminanceOf(a), luminanceOf(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// luminanceOf is a colour's relative luminance, as WCAG defines it.
func luminanceOf(c color.NRGBA) float64 {
	lin := func(v uint8) float64 {
		s := float64(v) / 255
		if s <= 0.04045 {
			return s / 12.92
		}
		return math.Pow((s+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(c.R) + 0.7152*lin(c.G) + 0.0722*lin(c.B)
}
