package text

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"testing"
)

// inkEdges returns the top and bottom of the ink in m, in device
// pixels above the baseline. It reads each column that has a stroke
// in it, and finds the partly covered row at each end of the column's
// ink: the row's coverage over the row inside it says how much of it
// the edge covers. That way a stem that straddles two columns still
// reads whole. Of all columns it takes the highest top and the lowest
// bottom.
func inkEdges(m Mask) (top, bottom float64) {
	top, bottom = math.Inf(-1), math.Inf(1)
	at := func(x, y int) float64 { return float64(m.Pix[y*m.W+x]) / 255 }
	for x := range m.W {
		r0, r1, peak := -1, -1, 0.0
		for y := range m.H {
			c := at(x, y)
			peak = max(peak, c)
			if c > 0.02 {
				if r0 < 0 {
					r0 = y
				}
				r1 = y
			}
		}
		if peak < 0.3 || r0 < 0 || r1-r0 < 2 {
			continue
		}
		t := float64(r0) + 1 - min(1, at(x, r0)/max(at(x, r0+1), 1e-6))
		b := float64(r1) + min(1, at(x, r1)/max(at(x, r1-1), 1e-6))
		top = max(top, -(float64(m.Offset.Y) + t))
		bottom = min(bottom, -(float64(m.Offset.Y) + b))
	}
	return top, bottom
}

// chromeHeights are Chrome 153's light-hinted, greyscale glyphs of
// Inter, measured as inkEdges measures gunim's: the tops of x o H O h
// d p I and the bottom of p, in device pixels above the bottom of H.
// Chrome drew them with fontconfig's hintslight, which runs
// FreeType's light autohinter. The key is the device scale, the
// weight and the size in CSS pixels.
var chromeHeights = map[string]string{
	"1/400/11": "6 6 8 8 8 8 6 8 -2", "1/400/12": "7 7 9 9 9 9 7 9 -3", "1/400/13": "7 7 9 9 9 9 7 9 -3",
	"1/400/14": "8 8 11 11 11 11 8 11 -3", "1/400/15": "8 8 11 11 11 11 8 11 -3", "1/400/16": "9 9 12 12 12 12 9 12 -3",
	"1/400/17": "10 10 13 13 13 13 10 13 -4", "1/400/18": "10 10 13 13 13 13 10 13 -4",
	"1/400/20": "11 11 14 14 14 14 11 14 -4", "1/400/22": "12 12 16 15.96 16 16 12 16 -4",
	"1/400/24": "13 13 17 16.95 17 17 13 17 -5", "1/400/26": "15 14.95 20 19.94 20 20 15 20 -6",
	"1/400/28": "16 15.96 21 20.96 21 21 16 21 -6",
	"1/600/11": "6 6 8 8 8 8 6 8 -2", "1/600/12": "7 7 9 9 9 9 7 9 -3", "1/600/13": "7 7 9 9 9 9 7 9 -3",
	"1/600/14": "8 8 11 11 11 11 8 11 -3", "1/600/15": "8 8 11 11 11 11 8 11 -3",
	"1/600/16": "9 9 12 11.93 12 12 9 12 -3", "1/600/17": "10 10 13 12.95 13 13 10 13 -4",
	"1/600/18": "10 10 13 12.94 13 13 10 13 -4", "1/600/20": "11 10.92 14 13.95 14 14 11 14 -4",
	"1/600/22": "12 11.96 16 15.96 16 16 12 16 -4", "1/600/24": "13 12.95 17 16.96 17 17 13 17 -5",
	"1/600/26": "15 14.94 20 19.94 20 20 15 20 -6", "1/600/28": "16 15.96 21 20.96 21 21 16 21 -6",
	"2/400/11": "12 12 16 15.96 16 16 12 16 -4", "2/400/12": "13 13 17 16.95 17 17 13 17 -5",
	"2/400/13": "15 14.95 20 19.94 20 20 15 20 -6", "2/400/14": "16 15.96 21 20.96 21 21 16 21 -6",
	"2/400/15": "17 16.93 22 21.98 22 22 17 22 -6", "2/400/16": "18 17.97 24 23.97 24 24 18 24 -7",
	"2/400/17": "19 18.95 25 24.91 25 25 19 25 -7", "2/400/18": "20 19.96 26 25.94 26 26 20 26 -7",
	"2/400/20": "22 21.95 29 28.95 29 29 22 29 -8", "2/400/22": "24 23.93 32 31.95 32 32 24 32 -9",
	"2/400/24": "27 26.95 36 36 36 36 27 36 -10", "2/400/26": "29 28.96 38 38.45 38 38 29 38 -11",
	"2/400/28": "31 30.95 41 41.46 41 41 31 41 -11",
	"2/600/11": "12 11.96 16 15.96 16 16 12 16 -4", "2/600/12": "13 12.95 17 16.96 17 17 13 17 -5",
	"2/600/13": "15 14.94 20 19.94 20 20 15 20 -6", "2/600/14": "16 15.96 21 20.96 21 21 16 21 -6",
	"2/600/15": "17 16.95 22 21.98 22 22 17 22 -6", "2/600/16": "18 17.96 24 23.97 24 24 18 24 -7",
	"2/600/17": "19 18.97 25 24.92 25 25 19 25 -7", "2/600/18": "20 19.95 26 25.93 26 26 20 26 -7",
	"2/600/20": "22 21.96 29 28.96 29 29 22 29 -8", "2/600/22": "24 23.95 32 31.93 32 32 24 32 -9",
	"2/600/24": "27 26.96 36 36 36 36 27 36 -10", "2/600/26": "29 28.95 38 38.44 38 38 29 38 -11",
	"2/600/28": "31 30.93 41 41.46 41 41 31 41 -11",
}

// TestHintedHeightsMatchChrome checks the light hinter puts the
// x-height, the cap height, the ascender, the descender and the round
// overshoots of Inter where Chrome on Linux puts them, at 11 to 28 CSS
// pixels, scales 1 and 2, regular and semibold. Flat edges must land
// on the same pixel. A round edge may differ by a fifth of a pixel,
// where the two rasterizers shade a curve's top differently.
func TestHintedHeightsMatchChrome(t *testing.T) {
	const glyphs = "xoHOhdpI"
	for key, want := range chromeHeights {
		var scale, weight, size int
		if _, err := fmt.Sscanf(key, "%d/%d/%d", &scale, &weight, &size); err != nil {
			t.Fatal(err)
		}
		w := Regular
		if weight == 600 {
			w = SemiBold
		}
		f := Inter(w, false)
		px := float32(scale * size)
		ws := strings.Fields(want)
		edge := func(r rune) (top, bottom float64) {
			return inkEdges(f.Rasterize(glyphOf(t, f, r), px, 0, Raster{Hint: true}))
		}
		_, base := edge('H')
		for i, r := range glyphs {
			top, bottom := edge(r)
			top -= base
			check := func(what string, got float64, s string) {
				w, _ := strconv.ParseFloat(s, 64)
				tol := 0.05
				if w != math.Round(w) || r == 'o' || r == 'O' {
					tol = 0.2
				}
				if math.Abs(got-w) > tol {
					t.Errorf("%s: %q %s at %.2f px, Chrome %.2f", key, r, what, got, w)
				}
			}
			check("top", top, ws[i])
			if r == 'p' {
				check("bottom", bottom-base, ws[len(glyphs)])
			}
		}
	}
}
