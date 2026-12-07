package driver

import (
	"errors"
	"image"
	"image/color"
	"testing"

	"github.com/marrasen/gunim/driver/internal/systemtext"
	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

// ink sums how far img is from ground, over its three colour channels.
func ink(img *image.RGBA, ground color.NRGBA) int {
	n := 0
	apart := func(a, b uint8) int { return max(int(a)-int(b), int(b)-int(a)) }
	for i := 0; i < len(img.Pix); i += 4 {
		n += apart(img.Pix[i], ground.R) + apart(img.Pix[i+1], ground.G) + apart(img.Pix[i+2], ground.B)
	}
	return n
}

// A picture of an offscreen window draws its text as a window on a display does: hinted and gamma corrected as the
// system says. That changes the ink by some percent from the unhinted, uncorrected glyphs a renderer draws when left
// to itself: on Linux, dark text on white loses about 5% and light text on a dark ground gains about 4%.
func TestPixelsDrawTextAsAWindowOnADisplayDoes(t *testing.T) {
	const fbW, fbH = 420, 40
	for _, c := range []struct {
		name         string
		ground, fore color.NRGBA
	}{
		{"dark on light", color.NRGBA{R: 0xff, G: 0xff, B: 0xff, A: 0xff}, color.NRGBA{A: 0xff}},
		{"light on dark", color.NRGBA{R: 0x1e, G: 0x1e, B: 0x22, A: 0xff}, color.NRGBA{R: 0xe8, G: 0xe8, B: 0xea, A: 0xff}},
	} {
		t.Run(c.name, func(t *testing.T) {
			var p paint.Painter
			p.RRect(geom.Rect{Max: geom.Pt(fbW, fbH)}, 0, paint.Solid(c.ground))
			text.Default().Shape("The quick brown fox jumps over the lazy dog", 13).Paint(&p, geom.Pt(10, 12), c.fore)
			ops := p.Ops()

			w := Offscreen(geom.Sz(fbW, fbH))
			if err := w.Present(ops, []geom.Rect{paint.Everything}); err != nil {
				t.Fatal(err)
			}
			got, err := w.Pixels()
			if errors.Is(err, ErrCannotDraw) {
				t.Skipf("nothing can draw here: %v", err)
			}
			if err != nil {
				t.Fatal(err)
			}
			draw := func(tr text.Rendering) *image.RGBA {
				t.Helper()
				img, err := drawOps(ops, fbW, fbH, 1, c.ground, tr, false)
				if err != nil {
					t.Fatal(err)
				}
				return img
			}
			sys, err := systemtext.Default()
			if err != nil {
				t.Fatal(err)
			}
			if !samePixels(got, draw(sys)) {
				t.Fatal("the picture's text differs from text drawn as the system draws it")
			}
			// A renderer never told how to draw text draws it unhinted, with no gamma ratios: as gamma 1.
			old := draw(text.Rendering{Smoothing: text.Greyscale, Hinting: text.HintingNone, Gamma: 1})
			now, before := ink(got, c.ground), ink(old, c.ground)
			t.Logf("ink: %d as the system draws text, %d unhinted and uncorrected, %+.1f%%", now, before,
				100*float64(now-before)/float64(before))
			if now == 0 {
				t.Fatal("the picture holds no text")
			}
			if sys.Hinting != text.HintingNone && sys.Gamma > 1 && abs(now-before)*100 < 2*before {
				t.Fatalf("text as the system draws it has ink %d, and %d unhinted and uncorrected: want 2%% apart "+
					"at least", now, before)
			}
		})
	}
}

// abs returns n without its sign.
func abs(n int) int { return max(n, -n) }

// samePixels reports whether a and b hold the same picture.
func samePixels(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
