package text

import (
	"math"
	"testing"
)

func TestHintedZonesLandOnWholePixels(t *testing.T) {
	whole := func(v float64) bool { return math.Abs(v-math.Round(v)) < 0.02 }
	unhinted := 0
	for _, f := range []*Face{Default(), GoMono(false, false), Inter(Regular, false), Inter(SemiBold, false)} {
		for _, r := range []rune{'H', 'E', 'F', 'x', 'z'} {
			id := glyphOf(t, f, r)
			for _, size := range []float32{11, 12, 13, 14, 16, 32} {
				top, bottom := inkEdges(f.Rasterize(id, size, 0, Raster{Hint: true}))
				if !whole(top) || bottom != 0 {
					t.Errorf("%q at %v px runs from %.2f to %.2f px, want from 0 to a whole pixel", r, size, bottom, top)
				}
				if top, _ := inkEdges(f.Rasterize(id, size, 0, Raster{})); !whole(top) {
					unhinted++
				}
			}
		}
	}
	// Without hinting the same tops fall across pixels.
	if unhinted == 0 {
		t.Fatal("no top falls across a pixel unhinted either, so the test proves nothing")
	}
}

// TestHintedStrokesKeepTheirThickness checks a bar keeps its thickness,
// scaled with the x-height's fit, as FreeType's light hinter keeps it,
// and is not rounded to whole pixels.
func TestHintedStrokesKeepTheirThickness(t *testing.T) {
	f := Inter(Regular, false)
	id := glyphOf(t, f, 'H')
	mu.Lock()
	b := f.bluesLocked()
	mu.Unlock()
	// bar is the thickness of H's crossbar: the ink in its middle
	// column, which crosses the bar alone.
	bar := func(m Mask) float64 {
		sum := 0
		for y := range m.H {
			sum += int(m.Pix[y*m.W+m.W/2])
		}
		return float64(sum) / 255
	}
	fractional := 0
	for size := float32(11); size <= 28; size++ {
		got := bar(f.Rasterize(id, size, 0, Raster{Hint: true}))
		scale := size / f.upem
		want := bar(f.Rasterize(id, size, 0, Raster{})) * float64(b.fitScale(scale)/scale)
		if math.Abs(got-want) > 0.03 {
			t.Errorf("at %v px the crossbar is %.3f px thick, want %.3f", size, got, want)
		}
		if math.Abs(got-math.Round(got)) > 0.1 {
			fractional++
		}
	}
	if fractional == 0 {
		t.Error("the crossbar is a whole number of pixels thick at every size")
	}
}

// TestXHeightRoundsUpFromThreeEighths checks the x-height's fit
// against FreeType's: up from 0.375 of a pixel, in 64ths of a pixel,
// and no fit that would move the em by two pixels or more. The fit
// lands within a 64th of the pixel, since FreeType rounds the x-height
// to 64ths before it divides by it.
func TestXHeightRoundsUpFromThreeEighths(t *testing.T) {
	b := blues{zones: []zone{{ref: 990, over: 1000, top: true, xHeight: true}}, height: 2048}
	for _, c := range []struct{ over, want float32 }{
		{10.375, 11}, {10.36, 10}, {10.9, 11}, {10, 10}, {10.6, 11}, {10.2, 10},
	} {
		scale := c.over / 1000
		if got := 1000 * b.fitScale(scale); math.Abs(float64(got-c.want)) > 1.0/64 {
			t.Errorf("an x-height of %v px fits to %v px, want %v", c.over, got, c.want)
		}
	}
	b.height = 20000
	if got := b.fitScale(0.0104); got != 0.0104 {
		t.Errorf("a fit that moves the tallest height by 3.8 px changed the scale to %v", got)
	}
}

func TestHintedXHeightIsTheSameForEveryLetter(t *testing.T) {
	f := Default()
	for _, size := range []float32{11, 12, 13, 14} {
		top := map[rune]int{}
		for _, r := range []rune{'x', 'z', 'u', 'v', 'w'} {
			top[r] = f.Rasterize(glyphOf(t, Default(), r), size, 0, Raster{Hint: true}).Offset.Y
		}
		for r, y := range top {
			if y != top['x'] {
				t.Errorf("at %v px %q starts at row %d and x at row %d", size, r, y, top['x'])
			}
		}
	}
}

func TestLCDFilterSumsToOne(t *testing.T) {
	sum := 0
	for _, w := range lcdFilter {
		sum += w
	}
	if sum != 256 {
		t.Fatalf("the LCD filter sums to %d/256, want 1", sum)
	}
}

func TestLCDMaskHasThreeChannels(t *testing.T) {
	f := Default()
	id := glyphOf(t, Default(), 'H')
	grey := f.Rasterize(id, 32, 0, Raster{})
	m := f.Rasterize(id, 32, 0, Raster{LCD: true})
	if !m.LCD || len(m.Pix) != 3*m.W*m.H {
		t.Fatalf("LCD mask %dx%d holds %d bytes, want 3 a pixel", m.W, m.H, len(m.Pix))
	}
	if m.W != grey.W+2 || m.Offset.X != grey.Offset.X-1 || m.H != grey.H {
		t.Fatalf("LCD mask %dx%d at %v, want a pixel wider each side of %dx%d at %v",
			m.W, m.H, m.Offset, grey.W, grey.H, grey.Offset)
	}
	// Across a stem's edge the thirds of a pixel differ, which is what
	// the panel's subpixels show.
	row := m.Pix[(m.H/4)*m.W*3 : (m.H/4+1)*m.W*3]
	coloured, solid := false, false
	for x := range m.W {
		r, g, b := row[3*x], row[3*x+1], row[3*x+2]
		coloured = coloured || r != g || g != b
		solid = solid || r == 255 && g == 255 && b == 255
	}
	if !coloured || !solid {
		t.Fatalf("a row across the H's stems is coloured %v and solid %v, want both", coloured, solid)
	}
	// Filtering moves coverage about but keeps all of it.
	var lcd, gray int
	for _, c := range m.Pix {
		lcd += int(c)
	}
	for _, c := range grey.Pix {
		gray += int(c)
	}
	if d := float64(lcd)/3 - float64(gray); d > 0.02*float64(gray) || d < -0.02*float64(gray) {
		t.Fatalf("LCD coverage %v, greyscale %d: want the same ink", float64(lcd)/3, gray)
	}
}
