package widget

import (
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
)

// A picture on its way from a square tile is cut to it, never stretched: a pixel of it is as tall as it is wide all
// the way, and in its own shape the whole of it shows.
func TestAPictureOnItsWayFromATileIsCutNotStretched(t *testing.T) {
	tile, full := geom.Rc(10, 600, 100, 100), geom.Rc(0, 150, 400, 300)
	for _, come := range []float32{0, 0.25, 0.5, 0.75, 1} {
		r := lerpRect(tile, full, come)
		src := pictureSrc(4000, 3000, r, r)
		if src.Min.X < 0 || src.Min.Y < 0 || src.Max.X > 4000.5 || src.Max.Y > 3000.5 {
			t.Fatalf("%v of the way it shows %v, past the picture", come, src)
		}
		sx, sy := src.Size().W/r.Size().W, src.Size().H/r.Size().H
		if math.Abs(float64(sx/sy-1)) > 0.02 {
			t.Fatalf("%v of the way it is drawn %v pixels a dp across and %v down", come, sx, sy)
		}
	}
	if src := pictureSrc(4000, 3000, tile, tile); src != geom.Rc(500, 0, 3000, 3000) {
		t.Fatalf("in the tile it shows %v, want its middle square", src)
	}
	if src := pictureSrc(4000, 3000, full, full); src != geom.Rc(0, 0, 4000, 3000) {
		t.Fatalf("in place it shows %v, want the whole picture", src)
	}
	// The part in view of a picture zoomed past it.
	zoomed := geom.Rc(-400, -300, 1200, 900)
	if src := pictureSrc(4000, 3000, zoomed, geom.Rc(0, 0, 400, 300)); math.Abs(float64(src.Min.X-4000./3)) > 1 || math.Abs(float64(src.Size().H-1000)) > 1 {
		t.Fatalf("zoomed in it shows %v", src)
	}
}
