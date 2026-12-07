//go:build linux || windows || darwin

package render

import (
	"image/color"
	"math"
	"testing"

	"github.com/marrasen/gunim/geom"
	"github.com/marrasen/gunim/paint"
	"github.com/marrasen/gunim/text"
)

// inkRow is one line of the ink specimen: its text and size, and how
// far below the row's top the text's top sits, in logical pixels.
type inkRow struct {
	s    string
	size float32
	top  float32
	h    float32
}

// inkRows are twelve lines of Inter Regular at 11, 13, 14 and 16 px,
// laid out as Chrome laid them out for the chromeInk measures.
var inkRows = func() []inkRow {
	lines := []string{
		"One-time links expire after 24 hours.",
		"Il1|0O ffi fl \"quoted\" ‘single’ 1234567890",
		"QW7P-3XKD a-b A-B 7-3 – —",
	}
	rows := make([]inkRow, 0, len(lines)*4)
	for _, sz := range []struct{ size, top, h float32 }{{11, 3, 21}, {13, 4, 24}, {14, 4, 26}, {16, 5, 30}} {
		for _, s := range lines {
			rows = append(rows, inkRow{s: s, size: sz.size, top: sz.top, h: sz.h})
		}
	}
	return rows
}()

// TestTextInkMatchesChrome pins how much ink greyscale text lays down
// against Chrome's greyscale text on Linux, for dark text on white,
// muted grey and light text on near black, so its weight can't drift.
// Ink is the sum over the specimen's pixels of how far each pixel's
// luma moved from the background toward the text's colour, over the
// share the text's colour moves it. chrome is Chrome 153's ink for the
// same twelve lines (headless on Linux, greyscale, the same Inter
// files), in device pixels at the scale.
func TestTextInkMatchesChrome(t *testing.T) {
	r, done := hiddenGL(t)
	defer done()
	tr := text.Rendering{Smoothing: text.Greyscale, Hinting: text.HintingLight, Gamma: 1.8}
	for _, c := range []struct {
		name   string
		fg, bg uint32
		scale  float32
		chrome float64
	}{
		{"dark on white at scale 1", 0x1b1d22, 0xffffff, 1, 7151.8},
		{"dark on white at scale 2", 0x1b1d22, 0xffffff, 2, 29135.6},
		{"muted grey on near black at scale 1", 0x8b91a0, 0x16181d, 1, 7367.5},
		{"light on near black at scale 1", 0xe6e8ee, 0x16181d, 1, 7701.0},
	} {
		fg, bg := hexColor(c.fg), hexColor(c.bg)
		r.SetText(tr, false)
		r.Under = bg
		r.canvasOK, r.direct = false, false
		w, h := 360, 300
		fbW, fbH := int(float32(w)*c.scale), int(float32(h)*c.scale)
		var p paint.Painter
		p.RRect(geom.Rc(0, 0, float32(w), float32(h)), 0, paint.Solid(bg))
		y := float32(0)
		for _, row := range inkRows {
			text.Inter(text.Regular, false).Shape(row.s, row.size).Paint(&p, geom.Pt(12, y+row.top), fg)
			y += row.h
		}
		// The first frame goes straight to the window; the second fills
		// the canvas, which a test can read.
		r.Draw(p.Ops(), paint.Everything, fbW, fbH, c.scale)
		r.Draw(p.Ops(), geom.Rc(0, 0, 1, 1), fbW, fbH, c.scale)
		pix := canvas(r)
		lf, lb := luma(fg), luma(bg)
		var ink float64
		for i := 0; i < len(pix); i += 4 {
			ink += math.Abs(0.299*float64(pix[i]) + 0.587*float64(pix[i+1]) + 0.114*float64(pix[i+2]) - lb)
		}
		ink /= math.Abs(lf - lb)
		// Light text sits about 4% under Chrome's, from its gamma and
		// rasterizing, which the contrast leaves alone.
		ratio := ink / c.chrome
		t.Logf("%s: ink is %.3f× Chrome's", c.name, ratio)
		if ratio < 0.94 || ratio > 1.05 {
			t.Errorf("%s: ink is %.3f× Chrome's, want 0.94× to 1.05×", c.name, ratio)
		}
	}
}

func hexColor(v uint32) color.NRGBA {
	return color.NRGBA{R: uint8(v >> 16), G: uint8(v >> 8), B: uint8(v), A: 0xff}
}

func luma(c color.NRGBA) float64 {
	return 0.299*float64(c.R) + 0.587*float64(c.G) + 0.114*float64(c.B)
}
