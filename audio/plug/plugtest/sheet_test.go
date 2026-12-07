package plugtest

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

// A picture whose bounds start before 0, 0, as one with a popup past the window's left edge, lies whole in its slot.
func TestASheetLaysAPictureWithAPopupPastItsLeftEdgeInItsSlot(t *testing.T) {
	red := color.RGBA{R: 0xff, A: 0xff}
	p := image.NewRGBA(image.Rect(-20, -5, 40, 30))
	draw.Draw(p, p.Bounds(), image.NewUniform(red), image.Point{}, draw.Src)
	sheet := image.NewRGBA(image.Rect(0, 0, 120, 80))
	lay(sheet, p, image.Pt(16, 34))
	for _, c := range []struct {
		x, y int
		want color.RGBA
	}{
		{16, 34, red}, {75, 68, red},
		{15, 34, color.RGBA{}}, {16, 33, color.RGBA{}}, {76, 50, color.RGBA{}}, {40, 69, color.RGBA{}},
	} {
		if got := sheet.RGBAAt(c.x, c.y); got != c.want {
			t.Errorf("at %d, %d the sheet holds %v, want %v", c.x, c.y, got, c.want)
		}
	}
}
